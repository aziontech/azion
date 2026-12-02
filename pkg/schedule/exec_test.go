package schedule

import (
	"bytes"
	"encoding/json"
	"os"
	"testing"
	"time"

	"github.com/aziontech/azion-cli/pkg/api/v6/v6test"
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

	stored := []Schedule{
		{Name: "fresh", Time: time.Now().Add(-time.Hour), Kind: DELETE_BUCKET_V6},
		{Name: "due", Time: time.Now().Add(-25 * time.Hour), Kind: DELETE_BUCKET_V6},
		{Name: "still-full", Time: time.Now().Add(-25 * time.Hour), Kind: DELETE_BUCKET_V6},
		{Name: "gone", Time: time.Now().Add(-25 * time.Hour), Kind: DELETE_BUCKET_V6},
		{Name: "forbidden", Time: time.Now().Add(-25 * time.Hour), Kind: DELETE_BUCKET_V6},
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

	cfg := viper.New()
	cfg.Set("storage_v6_url", v6test.URL)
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
	assert.ElementsMatch(t, []string{"fresh", "still-full", "forbidden"}, names)
}
