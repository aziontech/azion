package schedule

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/aziontech/azion-cli/pkg/api/v6/v6test"
	"github.com/aziontech/azion-cli/pkg/apiversion"
	"github.com/aziontech/azion-cli/pkg/cmdutil"
	"github.com/aziontech/azion-cli/pkg/config"
	"github.com/aziontech/azion-cli/pkg/iostreams"
	"github.com/aziontech/azion-cli/pkg/logger"
	"github.com/spf13/viper"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap/zapcore"
)

// A schedule that is not due must survive the run: ExecSchedules runs before
// every command, so dropping it lost every deletion before its retry.
func TestExecSchedulesKeepsWhatIsNotDueAndRunsV6(t *testing.T) {
	logger.New(zapcore.DebugLevel)

	cfg := viper.New()
	cfg.Set("storage_v6_url", v6test.URL)
	cfg.Set("token", "this-token")
	here := apiversion.TokenHash(v6test.URL + "\x00" + "this-token")
	elsewhere := apiversion.TokenHash(v6test.URL + "\x00" + "another-token")
	due := time.Now().Add(-25 * time.Hour)

	stored := []Schedule{
		{Name: "fresh", Time: time.Now().Add(-time.Hour), Kind: DELETE_BUCKET_V6, Target: here},
		{Name: "due", Time: due, Kind: DELETE_BUCKET_V6, Target: here},
		{Name: "still-full", Time: due, Kind: DELETE_BUCKET_V6, Target: here},
		{Name: "gone", Time: due, Kind: DELETE_BUCKET_V6, Target: here},
		{Name: "forbidden", Time: due, Kind: DELETE_BUCKET_V6, Target: here},
		// Scheduled with another token: kept for a run that has it, and
		// never sent with this one.
		{Name: "other-account", Time: due, Kind: DELETE_BUCKET_V6, Target: elsewhere},
		// No target to check it against: dropped, never sent.
		{Name: "untargeted", Time: due, Kind: DELETE_BUCKET_V6},
	}
	data, err := json.Marshal(stored)
	require.NoError(t, err)

	var written []Schedule
	InjectFactory(&Factory{
		Dir:        func() config.DirPath { return config.DirPath{} },
		Join:       func(elem ...string) string { return "" },
		Stat:       func(string) (os.FileInfo, error) { return nil, nil },
		IsNotExist: func(error) bool { return false },
		ReadFile:   func(string) ([]byte, error) { return data, nil },
		Unmarshal:  json.Unmarshal,
		Marshal:    json.Marshal,
		MarshalIndent: func(v any, prefix, indent string) ([]byte, error) {
			b, err := json.Marshal(v)
			if err == nil {
				err = json.Unmarshal(b, &written)
			}
			return b, err
		},
		WriteFile: func(string, []byte, os.FileMode) error { return nil },
	})

	api := &v6test.API{}
	api.On("DELETE", "/workspace/storage/buckets/due", v6test.Status(204))
	api.On("DELETE", "/workspace/storage/buckets/still-full", v6test.Status(400, map[string]any{
		"errors": []map[string]any{{"code": "17006", "detail": "Unable to delete a non-empty bucket."}},
	}))
	// Deleted through another client before the retry: done, not retried.
	api.On("DELETE", "/workspace/storage/buckets/gone", v6test.Status(404, map[string]any{
		"errors": []map[string]any{{"code": "10004", "detail": "Not found."}},
	}))
	// Any other failure keeps the job for the next run.
	api.On("DELETE", "/workspace/storage/buckets/forbidden", v6test.Status(403))

	f := &cmdutil.Factory{
		HttpClient: api.Client(),
		IOStreams:  &iostreams.IOStreams{Out: &bytes.Buffer{}, Err: &bytes.Buffer{}},
		Config:     cfg,
	}

	ExecSchedules(f)

	assert.Equal(t, 0, api.Count("DELETE", "/workspace/storage/buckets/fresh"), "a schedule that is not due must not run")
	assert.Equal(t, 1, api.Count("DELETE", "/workspace/storage/buckets/due"))
	var names []string
	for _, s := range written {
		names = append(names, s.Name)
	}
	assert.Equal(t, 1, api.Count("DELETE", "/workspace/storage/buckets/gone"))
	assert.Equal(t, 0, api.Count("DELETE", "/workspace/storage/buckets/other-account"), "a job for another target must not be sent")
	assert.Equal(t, 0, api.Count("DELETE", "/workspace/storage/buckets/untargeted"))
	assert.ElementsMatch(t, []string{"fresh", "still-full", "forbidden", "other-account"}, names)
}

// NewSchedule records where a v6 deletion was scheduled, as a hash: the token
// itself never reaches the file.
func TestNewScheduleRecordsTheV6Target(t *testing.T) {
	var written []Schedule
	var raw []byte
	fact := &Factory{
		Dir:        func() config.DirPath { return config.DirPath{} },
		Join:       func(elem ...string) string { return "" },
		Stat:       func(string) (os.FileInfo, error) { return nil, nil },
		IsNotExist: func(error) bool { return false },
		ReadFile:   func(string) ([]byte, error) { return []byte("[]"), nil },
		Unmarshal:  json.Unmarshal,
		Marshal:    json.Marshal,
		MarshalIndent: func(v any, prefix, indent string) ([]byte, error) {
			b, err := json.Marshal(v)
			raw = b
			if err == nil {
				err = json.Unmarshal(b, &written)
			}
			return b, err
		},
		WriteFile: func(string, []byte, os.FileMode) error { return nil },
	}
	cfg := viper.New()
	cfg.Set("storage_v6_url", "https://storage.example")
	cfg.Set("token", "secret-token")
	f := &cmdutil.Factory{Config: cfg, IOStreams: &iostreams.IOStreams{Out: &bytes.Buffer{}, Err: &bytes.Buffer{}}}

	require.NoError(t, NewSchedule(fact, f, "site", DELETE_BUCKET_V6))

	require.Len(t, written, 1)
	assert.Equal(t, apiversion.TokenHash("https://storage.example\x00secret-token"), written[0].Target)
	assert.NotContains(t, string(raw), "secret-token")
}

// fakeFile serves stored as the schedule file and records what is written.
func fakeFile(t *testing.T, stored []Schedule) *[]Schedule {
	t.Helper()
	data, err := json.Marshal(stored)
	require.NoError(t, err)
	written := &[]Schedule{}
	InjectFactory(&Factory{
		Dir:        func() config.DirPath { return config.DirPath{} },
		Join:       func(elem ...string) string { return "" },
		Stat:       func(string) (os.FileInfo, error) { return nil, nil },
		IsNotExist: func(error) bool { return false },
		ReadFile:   func(string) ([]byte, error) { return data, nil },
		Unmarshal:  json.Unmarshal,
		Marshal:    json.Marshal,
		MarshalIndent: func(v any, prefix, indent string) ([]byte, error) {
			b, err := json.Marshal(v)
			if err == nil {
				*written = nil
				err = json.Unmarshal(b, written)
			}
			return b, err
		},
		WriteFile: func(string, []byte, os.FileMode) error { return nil },
	})
	t.Cleanup(func() { InjectFactory(nil) })
	return written
}

// legacyAPI answers every request with a 204 and records the bucket path and
// the credential of each deletion.
type legacyAPI struct{ sent []string }

func (a *legacyAPI) RoundTrip(req *http.Request) (*http.Response, error) {
	a.sent = append(a.sent, req.Method+" "+req.URL.Path+" "+req.Header.Get("Authorization"))
	return &http.Response{StatusCode: 204, Header: http.Header{}, Body: io.NopCloser(strings.NewReader("")), Request: req}, nil
}

func legacyFactory(api *legacyAPI, tok string) *cmdutil.Factory {
	cfg := viper.New()
	cfg.Set("storage_url", "https://storage.legacy.example")
	cfg.Set("token", tok)
	return &cmdutil.Factory{
		HttpClient: &http.Client{Transport: api},
		IOStreams:  &iostreams.IOStreams{Out: &bytes.Buffer{}, Err: &bytes.Buffer{}},
		Config:     cfg,
	}
}

// Legacy deletions written by released CLIs record no target. Nothing says
// which account scheduled them, so they are never run: a due one is dropped
// without a request, and one not due yet is kept as it is, still untargeted.
func TestLegacyScheduleWithoutTargetIsNeverRun(t *testing.T) {
	logger.New(zapcore.DebugLevel)
	due := time.Now().Add(-25 * time.Hour)
	written := fakeFile(t, []Schedule{
		{Name: "due", Time: due, Kind: DELETE_BUCKET},
		{Name: "fresh", Time: time.Now(), Kind: DELETE_BUCKET},
	})
	api := &legacyAPI{}

	ExecSchedules(legacyFactory(api, "account-a"))

	assert.Empty(t, api.sent)
	require.Len(t, *written, 1)
	assert.Equal(t, "fresh", (*written)[0].Name)
	assert.Empty(t, (*written)[0].Target, "no target is guessed")
}

// A legacy deletion bound to the account that runs it is sent.
func TestLegacyScheduleForThisAccountRuns(t *testing.T) {
	logger.New(zapcore.DebugLevel)
	written := fakeFile(t, []Schedule{{
		Name: "site", Time: time.Now().Add(-25 * time.Hour), Kind: DELETE_BUCKET,
		Target: apiversion.TokenHash("https://storage.legacy.example\x00account-a"),
	}})
	api := &legacyAPI{}

	ExecSchedules(legacyFactory(api, "account-a"))

	require.Len(t, api.sent, 1)
	assert.Contains(t, api.sent[0], "/site")
	assert.Contains(t, api.sent[0], "account-a")
	assert.Empty(t, *written)
}

// A legacy deletion bound to another account is kept and never sent.
func TestLegacyScheduleForAnotherAccountIsNotSent(t *testing.T) {
	logger.New(zapcore.DebugLevel)
	other := apiversion.TokenHash("https://storage.legacy.example\x00account-a")
	written := fakeFile(t, []Schedule{
		{Name: "site", Time: time.Now().Add(-25 * time.Hour), Kind: DELETE_BUCKET, Target: other},
	})
	api := &legacyAPI{}

	ExecSchedules(legacyFactory(api, "account-b"))

	assert.Empty(t, api.sent)
	require.Len(t, *written, 1)
	assert.Equal(t, other, (*written)[0].Target)
}

func TestNewScheduleRecordsTheLegacyTarget(t *testing.T) {
	written := fakeFile(t, nil)
	f := legacyFactory(&legacyAPI{}, "account-a")

	require.NoError(t, NewSchedule(&factoryShedule, f, "site", DELETE_BUCKET))

	require.Len(t, *written, 1)
	assert.Equal(t, apiversion.TokenHash("https://storage.legacy.example\x00account-a"), (*written)[0].Target)
}

// A due job the API refuses waits another 24 hours from that attempt: it is
// not sent again by the next command, and it runs again once that day passes.
func TestFailedScheduleWaitsADayBeforeTheNextAttempt(t *testing.T) {
	logger.New(zapcore.DebugLevel)

	cfg := viper.New()
	cfg.Set("storage_v6_url", v6test.URL)
	cfg.Set("token", "this-token")
	here := apiversion.TokenHash(v6test.URL + "\x00" + "this-token")
	due := time.Now().Add(-25 * time.Hour)

	api := &v6test.API{}
	notEmpty := v6test.Status(400, map[string]any{
		"errors": []map[string]any{{"code": "17006", "detail": "Unable to delete a non-empty bucket."}},
	})
	api.On("DELETE", "/workspace/storage/buckets/still-full", notEmpty)
	api.On("DELETE", "/workspace/storage/buckets/retried-today", notEmpty)
	api.On("DELETE", "/workspace/storage/buckets/retried-yesterday", v6test.Status(204))
	f := &cmdutil.Factory{
		HttpClient: api.Client(),
		IOStreams:  &iostreams.IOStreams{Out: &bytes.Buffer{}, Err: &bytes.Buffer{}},
		Config:     cfg,
	}

	before := time.Now()
	written := fakeFile(t, []Schedule{
		{Name: "still-full", Time: due, Kind: DELETE_BUCKET_V6, Target: here},
		{Name: "retried-today", Time: due, Kind: DELETE_BUCKET_V6, Target: here, Attempted: time.Now().Add(-time.Hour)},
		{Name: "retried-yesterday", Time: due, Kind: DELETE_BUCKET_V6, Target: here, Attempted: due},
	})
	ExecSchedules(f)

	assert.Equal(t, 1, api.Count("DELETE", "/workspace/storage/buckets/still-full"))
	assert.Equal(t, 0, api.Count("DELETE", "/workspace/storage/buckets/retried-today"), "a job that failed less than 24 hours ago must not run")
	assert.Equal(t, 1, api.Count("DELETE", "/workspace/storage/buckets/retried-yesterday"))
	require.Len(t, *written, 2)
	for _, s := range *written {
		switch s.Name {
		case "still-full":
			assert.False(t, s.Attempted.Before(before), "a failed attempt is recorded")
			assert.False(t, s.due())
		case "retried-today":
			assert.True(t, s.Attempted.Before(before), "a job that did not run keeps its last attempt")
		default:
			t.Errorf("unexpected job %q kept", s.Name)
		}
	}

	// The next command, right after: the refused job is not sent again.
	written = fakeFile(t, *written)
	ExecSchedules(f)
	assert.Equal(t, 1, api.Count("DELETE", "/workspace/storage/buckets/still-full"))
	assert.Len(t, *written, 2)
}

// Scheduling a bucket that already has a job replaces it, so the deletion is
// tried once, 24 hours after the latest request.
func TestNewScheduleReplacesTheSameJob(t *testing.T) {
	cfg := viper.New()
	cfg.Set("storage_v6_url", "https://storage.example")
	cfg.Set("token", "secret-token")
	f := &cmdutil.Factory{Config: cfg, IOStreams: &iostreams.IOStreams{Out: &bytes.Buffer{}, Err: &bytes.Buffer{}}}
	here := apiversion.TokenHash("https://storage.example\x00secret-token")
	old := time.Now().Add(-30 * time.Hour)

	written := fakeFile(t, []Schedule{
		{Name: "site", Time: old, Kind: DELETE_BUCKET_V6, Target: here, Attempted: old},
		{Name: "site", Time: old, Kind: DELETE_BUCKET_V6, Target: "another-account"},
		{Name: "other", Time: old, Kind: DELETE_BUCKET_V6, Target: here},
	})
	require.NoError(t, NewSchedule(&factoryShedule, f, "site", DELETE_BUCKET_V6))

	require.Len(t, *written, 3)
	var mine []Schedule
	for _, s := range *written {
		if s.Name == "site" && s.Target == here {
			mine = append(mine, s)
		}
	}
	require.Len(t, mine, 1)
	assert.True(t, mine[0].Time.After(old))
	assert.True(t, mine[0].Attempted.IsZero())
}
