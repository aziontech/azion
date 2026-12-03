package storage

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	api "github.com/aziontech/azion-cli/pkg/api/v6/storage"
	sdk "github.com/aziontech/azionapi-v6-go-sdk/azion-api"

	"github.com/aziontech/azion-cli/pkg/api/v6/v6test"
	"github.com/aziontech/azion-cli/pkg/logger"
	"github.com/aziontech/azion-cli/pkg/registry"
	"github.com/spf13/viper"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap/zapcore"
)

func TestListBuckets(t *testing.T) {
	fake := &v6test.API{}
	fake.On("GET", buckets, v6test.JSON(v6test.Page(bucket("alpha"), bucket("beta"))))
	f, out := factory(t, fake)

	cmd := NewBucketCmd(NewBucket(f))
	cmd.SetArgs([]string{"--page-size", "1000", "--details"})

	require.NoError(t, cmd.Execute())
	for _, want := range []string{"NAME", "WORKLOADS ACCESS", "STATE", "alpha", "beta", "read_only", "executed"} {
		assert.Contains(t, out.String(), want)
	}
}

func TestListBucketsError(t *testing.T) {
	fake := &v6test.API{}
	fake.On("GET", buckets, v6test.Status(401))
	f, _ := factory(t, fake)

	cmd := NewBucketCmd(NewBucket(f))
	cmd.SetArgs([]string{})

	require.Error(t, cmd.Execute())
}

const objects = buckets + "/site/objects"

func page(next any, keys ...string) v6test.Response {
	results := []any{}
	for _, k := range keys {
		results = append(results, map[string]any{"key": k})
	}
	return v6test.JSON(map[string]any{"continuation_token": next, "results": results})
}

// lister runs `list storage object` against the fake with its cursors in a
// temporary directory, and records the options of each request.
type lister struct {
	t       *testing.T
	fake    *v6test.API
	cursors *fileCursors
	sent    []api.ObjectListOptions
}

func newLister(t *testing.T, fake *v6test.API) *lister {
	dir := t.TempDir()
	return &lister{t: t, fake: fake, cursors: &fileCursors{dir: func() string { return dir }}}
}

func (l *lister) run(args ...string) (string, error) {
	l.t.Helper()
	f, out := factory(l.t, l.fake)
	o := NewObject(f)
	o.Cursors = l.cursors
	list := o.List
	o.List = func(ctx context.Context, bucket string, opts api.ObjectListOptions) (*sdk.ResponseBucketObject, error) {
		l.sent = append(l.sent, opts)
		return list(ctx, bucket, opts)
	}
	cmd := NewObjectCmd(o)
	cmd.SetArgs(append([]string{"--bucket-name", "site"}, args...))
	err := cmd.Execute()
	return out.String(), err
}

// --next-page walks the listing page by page, and says so at the end instead
// of starting over at page one.
func TestListObjectsPagesThroughAndStopsAtTheEnd(t *testing.T) {
	fake := &v6test.API{}
	fake.On("GET", objects, page("t2", "a.txt"), page("t3", "b.txt"), page(nil, "c.txt"))
	l := newLister(t, fake)

	out, err := l.run()
	require.NoError(t, err)
	assert.Contains(t, out, "a.txt")
	out, err = l.run("--next-page")
	require.NoError(t, err)
	assert.Contains(t, out, "b.txt")
	out, err = l.run("--next-page")
	require.NoError(t, err)
	assert.Contains(t, out, "c.txt")

	_, err = l.run("--next-page")
	require.ErrorIs(t, err, ErrLastPage)

	require.Len(t, l.sent, 3, "no request after the last page")
	assert.Equal(t, []string{"", "t2", "t3"}, []string{l.sent[0].ContinuationToken, l.sent[1].ContinuationToken, l.sent[2].ContinuationToken})
}

// A token is only sent with the listing that returned it: listing another
// prefix in between does not change where the first one continues.
func TestListObjectsCursorBelongsToItsListing(t *testing.T) {
	fake := &v6test.API{}
	fake.On("GET", objects, page("assets-2", "assets/a.js"), page("images-2", "images/a.png"), page(nil, "assets/b.js"))
	l := newLister(t, fake)

	_, err := l.run("--prefix", "assets/")
	require.NoError(t, err)
	_, err = l.run("--prefix", "images/")
	require.NoError(t, err)
	_, err = l.run("--prefix", "assets/", "--next-page")
	require.NoError(t, err)

	require.Len(t, l.sent, 3)
	assert.Equal(t, "assets-2", l.sent[2].ContinuationToken)
	assert.Equal(t, "assets/", l.sent[2].Prefix)
}

func TestListObjectsNextPageNeedsAMatchingListing(t *testing.T) {
	fake := &v6test.API{}
	fake.On("GET", objects, page("t2", "a.txt"))
	l := newLister(t, fake)

	_, err := l.run("--next-page")
	require.ErrorIs(t, err, ErrNoListing, "nothing listed yet")

	_, err = l.run("--page-size", "10")
	require.NoError(t, err)
	for _, args := range [][]string{
		{"--page-size", "20"},
		{"--page-size", "10", "--first-level"},
		{"--page-size", "10", "--prefix", "x/"},
	} {
		_, err = l.run(append(args, "--next-page")...)
		require.ErrorIs(t, err, ErrNoListing, "%v is another listing", args)
	}
	assert.Len(t, l.sent, 1, "no request is sent without a matching cursor")
}

func TestListObjectsFirstLevelAndPrefix(t *testing.T) {
	fake := &v6test.API{}
	fake.On("GET", objects, page(nil))
	l := newLister(t, fake)

	_, err := l.run("--prefix", "assets/", "--first-level")

	require.NoError(t, err)
	require.Len(t, l.sent, 1)
	assert.Equal(t, "assets/", l.sent[0].Prefix)
	require.NotNil(t, l.sent[0].AllLevels)
	assert.False(t, *l.sent[0].AllLevels)
	assert.Empty(t, l.sent[0].ContinuationToken, "without --next-page the listing starts over")
}

func TestListObjectsWholeTreeIsTheDefault(t *testing.T) {
	fake := &v6test.API{}
	fake.On("GET", objects, page(nil, "a.txt"))
	l := newLister(t, fake)

	out, err := l.run("--details")

	require.NoError(t, err)
	assert.Nil(t, l.sent[0].AllLevels, "the whole tree is the API default")
	assert.Contains(t, out, "a.txt")
}

// A page that could not be delivered must not move the cursor: --out to a
// directory fails to write, and a retry with --next-page must get the same
// page again.
func TestListObjectsFailedOutputKeepsTheCursor(t *testing.T) {
	fake := &v6test.API{}
	fake.On("GET", objects, page("t2", "a.txt"), page("t3", "b.txt"))
	l := newLister(t, fake)
	_, err := l.run()
	require.NoError(t, err)

	f, _ := factory(t, fake)
	f.Out = t.TempDir()
	o := NewObject(f)
	o.Cursors = l.cursors
	cmd := NewObjectCmd(o)
	cmd.SetArgs([]string{"--bucket-name", "site", "--next-page"})
	require.Error(t, cmd.Execute())

	next, found, err := l.cursors.Load("", cursorQuery{Target: registry.StorageV6Target(f), Bucket: "site", PageSize: 50})
	require.NoError(t, err)
	assert.True(t, found)
	assert.Equal(t, "t2", next)
}

func TestCursorFileIsPrivate(t *testing.T) {
	fake := &v6test.API{}
	fake.On("GET", objects, page("t2", "a.txt"))
	l := newLister(t, fake)

	_, err := l.run()
	require.NoError(t, err)

	info, err := os.Stat(filepath.Join(l.cursors.dir(), "default", cursorFile))
	require.NoError(t, err)
	assert.Equal(t, os.FileMode(0o600), info.Mode().Perm())
}

// A cursor belongs to the account and endpoint that produced it: run with
// another token in the same profile, --next-page finds no listing to continue
// and sends nothing.
func TestListObjectsCursorBelongsToItsTarget(t *testing.T) {
	fake := &v6test.API{}
	fake.On("GET", objects, page("t2", "a.txt"))
	l := newLister(t, fake)
	_, err := l.run()
	require.NoError(t, err)

	f, _ := factory(t, fake)
	f.Config.(*viper.Viper).Set("token", "another-token")
	o := NewObject(f)
	o.Cursors = l.cursors
	cmd := NewObjectCmd(o)
	cmd.SetArgs([]string{"--bucket-name", "site", "--next-page"})

	require.ErrorIs(t, cmd.Execute(), ErrNoListing)
	assert.Equal(t, 1, fake.Count("GET", objects), "the other account's cursor is not sent")
}

type brokenStdout struct{ short bool }

func (b brokenStdout) Write(p []byte) (int, error) {
	if b.short {
		return len(p) / 2, nil
	}
	return 0, errors.New("no space left on device")
}

// A page that did not reach stdout must not move the cursor either: the
// output helpers drop stdout write errors, so the command catches them.
func TestListObjectsStdoutFailureKeepsTheCursor(t *testing.T) {
	for name, out := range map[string]brokenStdout{"write error": {}, "short write": {short: true}} {
		for _, format := range []string{"", "json"} {
			t.Run(name+" "+format, func(t *testing.T) {
				fake := &v6test.API{}
				fake.On("GET", objects, page("t2", "a.txt"), page("t3", "b.txt"))
				l := newLister(t, fake)
				_, err := l.run()
				require.NoError(t, err)

				f, _ := factory(t, fake)
				f.IOStreams.Out = out
				f.Format = format
				o := NewObject(f)
				o.Cursors = l.cursors
				cmd := NewObjectCmd(o)
				cmd.SetArgs([]string{"--bucket-name", "site", "--next-page"})

				require.Error(t, cmd.Execute())
				next, _, err := l.cursors.Load("", cursorQuery{Target: registry.StorageV6Target(f), Bucket: "site", PageSize: 50})
				require.NoError(t, err)
				assert.Equal(t, "t2", next)
			})
		}
	}
}

// --silent prints nothing, so the page was not delivered and the cursor stays.
func TestListObjectsSilentKeepsTheCursor(t *testing.T) {
	fake := &v6test.API{}
	fake.On("GET", objects, page("t2", "a.txt"), page("t3", "b.txt"))
	l := newLister(t, fake)
	_, err := l.run()
	require.NoError(t, err)

	f, _ := factory(t, fake)
	logger.New(zapcore.ErrorLevel)
	t.Cleanup(func() { logger.New(zapcore.DebugLevel) })
	o := NewObject(f)
	o.Cursors = l.cursors
	cmd := NewObjectCmd(o)
	cmd.SetArgs([]string{"--bucket-name", "site", "--next-page"})

	require.NoError(t, cmd.Execute())
	next, _, err := l.cursors.Load("", cursorQuery{Target: registry.StorageV6Target(f), Bucket: "site", PageSize: 50})
	require.NoError(t, err)
	assert.Equal(t, "t2", next)
}

// A negative --page-size fails before any request, and no cursor is saved.
func TestListObjectsRefusesNegativePageSize(t *testing.T) {
	for _, args := range [][]string{
		{"--page-size", "-1"},
		{"--page-size", "-1", "--next-page"},
	} {
		fake := &v6test.API{}
		fake.On("GET", objects, page("t2", "a.txt"))
		l := newLister(t, fake)

		_, err := l.run(args...)

		require.Error(t, err)
		assert.Contains(t, err.Error(), api.ErrInvalidObjectPageSize.Error(), "%v", args)
		assert.Empty(t, l.sent, "%v sends nothing", args)
		assert.Empty(t, fake.Calls)
		_, err = l.run("--page-size", "-1", "--next-page")
		assert.NotErrorIs(t, err, ErrNoListing)
	}
}

// With --out the page is delivered to the file: a failing stdout, which only
// gets the notice, still moves the cursor.
func TestListObjectsOutSavedWithBrokenStdoutMovesTheCursor(t *testing.T) {
	fake := &v6test.API{}
	fake.On("GET", objects, page("t2", "a.txt"), page("t3", "b.txt"))
	l := newLister(t, fake)
	_, err := l.run()
	require.NoError(t, err)

	f, _ := factory(t, fake)
	f.IOStreams.Out = brokenStdout{}
	f.Out = filepath.Join(t.TempDir(), "page.json")
	o := NewObject(f)
	o.Cursors = l.cursors
	cmd := NewObjectCmd(o)
	cmd.SetArgs([]string{"--bucket-name", "site", "--next-page"})

	require.NoError(t, cmd.Execute())
	data, err := os.ReadFile(f.Out)
	require.NoError(t, err)
	assert.Contains(t, string(data), "b.txt")
	next, _, err := l.cursors.Load("", cursorQuery{Target: registry.StorageV6Target(f), Bucket: "site", PageSize: 50})
	require.NoError(t, err)
	assert.Equal(t, "t3", next)
}

// With --out the cursor is saved before anything reaches stdout: a closed
// stdout pipe ends the process on its first write, so the notice comes last.
func TestListObjectsOutSavesTheCursorBeforeTheNotice(t *testing.T) {
	fake := &v6test.API{}
	fake.On("GET", objects, page("t2", "a.txt"), page("t3", "b.txt"))
	l := newLister(t, fake)
	_, err := l.run()
	require.NoError(t, err)

	f, _ := factory(t, fake)
	f.Out = filepath.Join(t.TempDir(), "page.json")
	var cursorAtFirstWrite string
	f.IOStreams.Out = writerFunc(func(p []byte) (int, error) {
		if cursorAtFirstWrite == "" {
			cursorAtFirstWrite, _, _ = l.cursors.Load("", cursorQuery{Target: registry.StorageV6Target(f), Bucket: "site", PageSize: 50})
		}
		return len(p), nil
	})
	o := NewObject(f)
	o.Cursors = l.cursors
	cmd := NewObjectCmd(o)
	cmd.SetArgs([]string{"--bucket-name", "site", "--next-page"})

	require.NoError(t, cmd.Execute())
	assert.Equal(t, "t3", cursorAtFirstWrite, "the cursor was saved before stdout was written")
}

type writerFunc func(p []byte) (int, error)

func (w writerFunc) Write(p []byte) (int, error) { return w(p) }
