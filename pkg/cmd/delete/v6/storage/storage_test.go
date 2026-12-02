package storage

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/aziontech/azion-cli/pkg/api/v6/v6test"
	"github.com/aziontech/azion-cli/pkg/apiversion"
	"github.com/aziontech/azion-cli/pkg/cmdutil"
	"github.com/aziontech/azion-cli/pkg/iostreams"
	"github.com/aziontech/azion-cli/pkg/logger"
	"github.com/spf13/viper"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap/zapcore"
)

const buckets = "/workspace/storage/buckets"

func factory(api *v6test.API) (*cmdutil.Factory, *bytes.Buffer) {
	logger.New(zapcore.DebugLevel)
	out := &bytes.Buffer{}
	cfg := viper.New()
	cfg.Set("storage_v6_url", v6test.URL)
	cfg.Set("token", "token")
	return &cmdutil.Factory{
		HttpClient: api.Client(),
		IOStreams:  &iostreams.IOStreams{Out: out, Err: &bytes.Buffer{}},
		Config:     cfg,
		APIVersion: apiversion.V6,
	}, out
}

// notEmpty is the API's answer to deleting a bucket that holds objects, as
// captured from the v6 API: a 400 with code 17006.
func notEmpty() v6test.Response {
	return v6test.Status(http.StatusBadRequest, map[string]any{"errors": []map[string]any{{
		"code": "17006", "title": "Cannot Delete Non Empty Bucket", "status": "400",
		"detail": "Unable to delete a non-empty bucket. Additionally, objects deleted within the last 24 hours are also taken into consideration.",
	}}})
}

// runBucket runs `delete storage bucket` with the schedule and the
// confirmation recorded instead of touching the disk or the terminal.
func runBucket(t *testing.T, api *v6test.API, confirm bool, args ...string) (scheduled []string, asked bool, out string, err error) {
	t.Helper()
	f, buf := factory(api)
	b := NewBucket(f)
	b.Schedule = func(name string) error { scheduled = append(scheduled, name); return nil }
	b.prompts.Confirm = func(bool, string, bool) bool { asked = true; return confirm }
	cmd := NewBucketCmd(b)
	cmd.SetArgs(args)
	err = cmd.Execute()
	return scheduled, asked, buf.String(), err
}

func TestDeleteEmptyBucket(t *testing.T) {
	api := &v6test.API{}
	api.On("DELETE", buckets+"/site", v6test.Status(204))

	scheduled, asked, out, err := runBucket(t, api, false, "--name", "site")

	require.NoError(t, err)
	assert.Empty(t, scheduled)
	assert.False(t, asked)
	assert.Contains(t, out, "Bucket site was deleted successfully")
}

// What the bulk-delete script relies on: --force empties the bucket without
// asking, and since the API still counts the objects just deleted, the
// deletion is scheduled.
func TestDeleteBucketForceEmptiesAndSchedules(t *testing.T) {
	const objects = buckets + "/site/objects"
	api := &v6test.API{}
	api.On("DELETE", buckets+"/site", notEmpty())
	api.On("GET", objects, v6test.JSON(map[string]any{"continuation_token": nil, "results": []any{
		map[string]any{"key": "index.html"}, map[string]any{"key": "assets/app.js"},
	}}))
	api.On("DELETE", objects+"/index.html", v6test.Status(200, v6test.Data(map[string]any{"object_key": "index.html"})))
	api.On("DELETE", objects+"/assets/app.js", v6test.Status(200, v6test.Data(map[string]any{"object_key": "assets/app.js"})))

	scheduled, asked, out, err := runBucket(t, api, false, "--name", "site", "--force")

	require.NoError(t, err, api.Summary())
	assert.False(t, asked, "--force must not ask")
	assert.Equal(t, []string{"site"}, scheduled)
	assert.Equal(t, 2, api.Count("DELETE", buckets+"/site"))
	assert.Contains(t, out, "2 object(s) deleted from bucket site")
	assert.Contains(t, out, "deletion was scheduled")
}

func TestDeleteBucketEmptiedGoesAtOnce(t *testing.T) {
	api := &v6test.API{}
	api.On("DELETE", buckets+"/site", notEmpty(), v6test.Status(204))
	api.On("GET", buckets+"/site/objects", v6test.JSON(map[string]any{"continuation_token": nil, "results": []any{}}))

	scheduled, asked, out, err := runBucket(t, api, true, "--name", "site")

	require.NoError(t, err)
	assert.True(t, asked)
	assert.Empty(t, scheduled)
	assert.Contains(t, out, "Bucket site was deleted successfully")
}

func TestDeleteBucketDeclinedTouchesNothing(t *testing.T) {
	api := &v6test.API{}
	api.On("DELETE", buckets+"/site", notEmpty())

	scheduled, asked, _, err := runBucket(t, api, false, "--name", "site")

	require.NoError(t, err)
	assert.True(t, asked)
	assert.Empty(t, scheduled)
	assert.Equal(t, 0, api.Count("GET", buckets+"/site/objects"), "no object may be deleted without consent")
}

func TestDeleteBucketOtherErrorIsReturned(t *testing.T) {
	api := &v6test.API{}
	api.On("DELETE", buckets+"/site", v6test.Status(403))

	scheduled, asked, _, err := runBucket(t, api, true, "--name", "site", "--force")

	require.Error(t, err)
	assert.False(t, asked)
	assert.Empty(t, scheduled)
	assert.Equal(t, 0, api.Count("GET", buckets+"/site/objects"))
}

// A refusal that only reads like the not-empty one must not empty the bucket,
// even with --force.
func TestDeleteBucketLookalikeRefusalDeletesNoObject(t *testing.T) {
	api := &v6test.API{}
	api.On("DELETE", buckets+"/site", v6test.Status(http.StatusConflict, map[string]any{"errors": []map[string]any{{
		"detail": "Cannot delete a bucket referenced by another resource. References: my-non-empty-site (id: 239486)",
	}}}))

	scheduled, asked, _, err := runBucket(t, api, true, "--name", "site", "--force")

	require.Error(t, err)
	assert.Contains(t, err.Error(), "referenced by another resource")
	assert.False(t, asked)
	assert.Empty(t, scheduled)
	assert.Equal(t, 0, api.Count("GET", buckets+"/site/objects"), "no object may be listed or deleted")
	assert.Equal(t, 1, api.Count("DELETE", buckets+"/site"))
}

// With --format json the output is the result alone: the progress lines
// printed while the bucket is emptied would make it unparsable.
func TestDeleteBucketForceJSONOutputIsParsable(t *testing.T) {
	const objects = buckets + "/site/objects"
	api := &v6test.API{}
	api.On("DELETE", buckets+"/site", notEmpty())
	api.On("GET", objects, v6test.JSON(map[string]any{"continuation_token": nil, "results": []any{
		map[string]any{"key": "index.html"},
	}}))
	api.On("DELETE", objects+"/index.html", v6test.Status(200, v6test.Data(map[string]any{"object_key": "index.html"})))

	f, out := factory(api)
	f.Format = "json"
	b := NewBucket(f)
	var scheduled []string
	b.Schedule = func(name string) error { scheduled = append(scheduled, name); return nil }
	cmd := NewBucketCmd(b)
	cmd.SetArgs([]string{"--name", "site", "--force"})

	require.NoError(t, cmd.Execute(), api.Summary())
	assert.Equal(t, []string{"site"}, scheduled)
	var result map[string]any
	require.NoError(t, json.Unmarshal(out.Bytes(), &result), "output: %q", out.String())
	assert.NotContains(t, out.String(), "Deleting objects")
}

func TestDeleteObject(t *testing.T) {
	api := &v6test.API{}
	api.On("DELETE", buckets+"/site/objects/a/b.txt", v6test.Status(200, v6test.Data(map[string]any{"object_key": "a/b.txt"})))
	f, out := factory(api)

	cmd := NewObjectCmd(NewObject(f))
	cmd.SetArgs([]string{"--bucket-name", "site", "--object-key", "a/b.txt"})

	require.NoError(t, cmd.Execute())
	assert.Contains(t, out.String(), "Object a/b.txt was deleted successfully")
}

// Confirming in the terminal keeps --format json parsable: the question is
// asked on stderr and only the result goes to stdout.
func TestDeleteBucketConfirmedJSONOutputIsParsable(t *testing.T) {
	const objects = buckets + "/site/objects"
	api := &v6test.API{}
	api.On("DELETE", buckets+"/site", notEmpty())
	api.On("GET", objects, v6test.JSON(map[string]any{"continuation_token": nil, "results": []any{
		map[string]any{"key": "index.html"},
	}}))
	api.On("DELETE", objects+"/index.html", v6test.Status(200, v6test.Data(map[string]any{"object_key": "index.html"})))

	f, out := factory(api)
	f.Format = "json"
	f.IOStreams.In = io.NopCloser(strings.NewReader("y\n"))
	stderr := &bytes.Buffer{}
	f.IOStreams.Err = stderr
	b := NewBucket(f)
	var scheduled []string
	b.Schedule = func(name string) error { scheduled = append(scheduled, name); return nil }
	cmd := NewBucketCmd(b)
	cmd.SetArgs([]string{"--name", "site"})

	require.NoError(t, cmd.Execute(), api.Summary())
	assert.Equal(t, []string{"site"}, scheduled)
	var result map[string]any
	require.NoError(t, json.Unmarshal(out.Bytes(), &result), "output: %q", out.String())
	assert.NotEmpty(t, stderr.String(), "the question is asked on stderr")
}

// Without an answer (stdin closed), the bucket is not emptied.
func TestDeleteBucketNoAnswerTouchesNothing(t *testing.T) {
	api := &v6test.API{}
	api.On("DELETE", buckets+"/site", notEmpty())
	f, _ := factory(api)
	f.IOStreams.In = io.NopCloser(strings.NewReader(""))
	cmd := NewBucketCmd(NewBucket(f))
	cmd.SetArgs([]string{"--name", "site"})

	require.NoError(t, cmd.Execute())
	assert.Equal(t, 0, api.Count("GET", buckets+"/site/objects"))
}
