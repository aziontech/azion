package publisher

import (
	"bytes"
	"context"
	"errors"
	"io"
	"testing"
	"time"

	msg "github.com/aziontech/azion-cli/messages/publish"
	"github.com/aziontech/azion-cli/pkg/api/v6/version"
	"github.com/aziontech/azion-cli/pkg/logger"
	"github.com/aziontech/azion-cli/pkg/poll"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap/zapcore"
)

// fakeClient is a versioned resource whose version goes through states, one
// per read.
type fakeClient struct {
	states   []version.State
	reads    int
	buildErr error
	builds   []string
	cancels  []string
	stateErr error
	onRead   func()
}

func (c *fakeClient) CreateVersion(context.Context, int64, string, string) (string, error) {
	return "", errors.New("not used")
}

func (c *fakeClient) Build(_ context.Context, _ int64, versionID, comment string) error {
	c.builds = append(c.builds, versionID+" "+comment)
	return c.buildErr
}

func (c *fakeClient) CancelBuild(_ context.Context, _ int64, versionID string) error {
	c.cancels = append(c.cancels, versionID)
	return nil
}

func (c *fakeClient) VersionState(context.Context, int64, string) (version.State, error) {
	if c.onRead != nil {
		c.onRead()
	}
	if c.stateErr != nil {
		return "", c.stateErr
	}
	st := c.states[min(c.reads, len(c.states)-1)]
	c.reads++
	return st, nil
}

const testTimeout = time.Hour

// instant answers every interval at once and never times out.
func instant(d time.Duration) <-chan time.Time {
	if d >= testTimeout {
		return make(chan time.Time)
	}
	ch := make(chan time.Time, 1)
	ch <- time.Time{}
	return ch
}

func newPublisher(c *fakeClient, out io.Writer) *Publisher {
	return &Publisher{
		Kind:   "Application",
		Client: c,
		CurrentVersion: func(context.Context, int64) (string, error) {
			return "CUR", nil
		},
		Poll: poll.Options{Timeout: testTimeout, After: instant},
		Out:  out,
	}
}

func TestPublish(t *testing.T) {
	logger.New(zapcore.DebugLevel)

	t.Run("builds the current draft and waits until ready", func(t *testing.T) {
		c := &fakeClient{states: []version.State{version.Draft, version.Queued, version.Building, version.Ready}}
		out := &bytes.Buffer{}
		res, err := newPublisher(c, out).Publish(context.Background(), 42, "")

		require.NoError(t, err)
		assert.Equal(t, []string{"CUR " + BuildComment}, c.builds)
		assert.Equal(t, "CUR", res.VersionID)
		assert.Equal(t, version.Ready, res.State)
		assert.True(t, res.Built)
		assert.Contains(t, out.String(), "Building Application 42 version CUR (draft)")
		assert.Contains(t, out.String(), "queued -> building")
		assert.Contains(t, res.Message("Application", 42), "Application 42 was published: version CUR was built and is ready")
	})

	t.Run("builds the version that was named", func(t *testing.T) {
		c := &fakeClient{states: []version.State{version.Draft, version.Ready}}
		p := newPublisher(c, nil)
		p.CurrentVersion = func(context.Context, int64) (string, error) {
			t.Fatal("the current version was read although a version was named")
			return "", nil
		}
		res, err := p.Publish(context.Background(), 42, "V2")

		require.NoError(t, err)
		assert.Equal(t, []string{"V2 " + BuildComment}, c.builds)
		assert.Equal(t, "V2", res.VersionID)
	})

	t.Run("a ready version is not built again", func(t *testing.T) {
		c := &fakeClient{states: []version.State{version.Ready}}
		res, err := newPublisher(c, nil).Publish(context.Background(), 42, "")

		require.NoError(t, err)
		assert.Empty(t, c.builds)
		assert.False(t, res.Built)
		assert.Equal(t, "Application 42 version CUR is already ready: nothing to build", res.Message("Application", 42))
	})

	t.Run("a version already building is only waited on", func(t *testing.T) {
		c := &fakeClient{states: []version.State{version.Building, version.Ready}}
		out := &bytes.Buffer{}
		res, err := newPublisher(c, out).Publish(context.Background(), 42, "")

		require.NoError(t, err)
		assert.Empty(t, c.builds)
		assert.True(t, res.Built)
		assert.Contains(t, out.String(), "already building")
	})

	t.Run("a failed version cannot be published", func(t *testing.T) {
		c := &fakeClient{states: []version.State{version.Error}}
		_, err := newPublisher(c, nil).Publish(context.Background(), 42, "")

		require.ErrorIs(t, err, msg.ErrorCannotPublish)
		assert.Empty(t, c.builds)
	})

	t.Run("a build that ends in error fails", func(t *testing.T) {
		c := &fakeClient{states: []version.State{version.Draft, version.Building, version.Error}}
		res, err := newPublisher(c, nil).Publish(context.Background(), 42, "")

		require.ErrorIs(t, err, msg.ErrorBuildFailed)
		require.ErrorIs(t, err, version.ErrBuildFailed)
		assert.Equal(t, version.Error, res.State)
	})

	t.Run("the build request is refused", func(t *testing.T) {
		refused := errors.New("refused")
		c := &fakeClient{states: []version.State{version.Draft}, buildErr: refused}
		_, err := newPublisher(c, nil).Publish(context.Background(), 42, "")

		require.ErrorIs(t, err, refused)
	})

	t.Run("no current version", func(t *testing.T) {
		p := newPublisher(&fakeClient{}, nil)
		p.CurrentVersion = func(context.Context, int64) (string, error) { return "", nil }
		_, err := p.Publish(context.Background(), 42, "")

		require.ErrorIs(t, err, msg.ErrorNoVersion)
	})

	t.Run("the wait times out", func(t *testing.T) {
		c := &fakeClient{states: []version.State{version.Draft, version.Building}}
		p := newPublisher(c, nil)
		p.Poll.After = func(d time.Duration) <-chan time.Time {
			if d < testTimeout {
				return make(chan time.Time) // the next read never comes
			}
			ch := make(chan time.Time, 1)
			ch <- time.Time{}
			return ch
		}
		_, err := p.Publish(context.Background(), 42, "")

		require.ErrorIs(t, err, msg.ErrorBuildTimeout)
		require.ErrorIs(t, err, poll.ErrTimeout)
		assert.Empty(t, c.cancels, "a build that timed out keeps running")
	})

	t.Run("Ctrl-C cancels the build it started", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		c := &fakeClient{states: []version.State{version.Draft, version.Building}}
		p := newPublisher(c, nil)
		p.Poll.After = func(d time.Duration) <-chan time.Time {
			if d < testTimeout {
				cancel() // the user presses Ctrl-C while the CLI waits
			}
			return make(chan time.Time)
		}
		_, err := p.Publish(ctx, 42, "")

		require.ErrorIs(t, err, context.Canceled)
		assert.Equal(t, []string{"CUR"}, c.cancels)
	})

	t.Run("Ctrl-C does not cancel a build it did not start", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		c := &fakeClient{states: []version.State{version.Building}}
		p := newPublisher(c, nil)
		p.Poll.After = func(d time.Duration) <-chan time.Time {
			if d < testTimeout {
				cancel()
			}
			return make(chan time.Time)
		}
		_, err := p.Publish(ctx, 42, "")

		require.ErrorIs(t, err, context.Canceled)
		assert.Empty(t, c.cancels)
	})

	t.Run("progress is not written when the result is formatted", func(t *testing.T) {
		c := &fakeClient{states: []version.State{version.Draft, version.Ready}}
		out := &bytes.Buffer{}
		p := newPublisher(c, out)
		p.Format = "json"
		_, err := p.Publish(context.Background(), 42, "")

		require.NoError(t, err)
		assert.Empty(t, out.String())
	})
}
