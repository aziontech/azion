package application

import (
	"bytes"
	"net/http"
	"testing"
	"time"

	publishmsg "github.com/aziontech/azion-cli/messages/publish"
	msg "github.com/aziontech/azion-cli/messages/publish/application"
	"github.com/aziontech/azion-cli/pkg/api/v6/v6test"
	"github.com/aziontech/azion-cli/pkg/apiversion"
	"github.com/aziontech/azion-cli/pkg/cmdutil"
	"github.com/aziontech/azion-cli/pkg/iostreams"
	"github.com/aziontech/azion-cli/pkg/logger"
	"github.com/aziontech/azion-cli/pkg/poll"
	"github.com/spf13/viper"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap/zapcore"
)

const (
	resource = "/workspace/applications/42"
	versions = resource + "/versions"
)

// item is the Application, and one of its versions, as the API returns them.
func item(versionID, state string) map[string]any {
	return map[string]any{
		"id": 42, "name": "site", "debug": true, "version_id": versionID, "version_state": state,
		"last_editor": "someone", "last_modified": "2026-11-23T15:00:39Z", "product_version": "1.0",
		"modules": map[string]any{
			"cache":                   map[string]any{"enabled": true},
			"functions":               map[string]any{"enabled": true},
			"application_accelerator": map[string]any{"enabled": false},
			"image_processor":         map[string]any{"enabled": false},
		},
	}
}

// instant answers every interval at once and never times out.
func instant(d time.Duration) <-chan time.Time {
	if d >= poll.DefaultTimeout {
		return make(chan time.Time)
	}
	ch := make(chan time.Time, 1)
	ch <- time.Time{}
	return ch
}

func factory(api *v6test.API) (*cmdutil.Factory, *bytes.Buffer) {
	out := &bytes.Buffer{}
	cfg := viper.New()
	cfg.Set("api_v6_url", v6test.URL)
	cfg.Set("token", "token")
	return &cmdutil.Factory{
		HttpClient: api.Client(),
		IOStreams:  &iostreams.IOStreams{Out: out, Err: &bytes.Buffer{}},
		Config:     cfg,
		APIVersion: apiversion.V6,
	}, out
}

func TestPublish(t *testing.T) {
	logger.New(zapcore.DebugLevel)

	tests := []struct {
		name        string
		args        []string
		askInput    func(string) (string, error)
		setup       func(*v6test.API)
		contains    []string
		builds      map[string]int
		err         error
		expectError bool
	}{
		{
			name: "publishes the current version",
			args: []string{"--application-id", "42"},
			setup: func(api *v6test.API) {
				api.On("GET", resource, v6test.JSON(v6test.Data(item("V1", "draft"))))
				api.On("GET", versions+"/V1",
					v6test.JSON(item("V1", "draft")), v6test.JSON(item("V1", "building")), v6test.JSON(item("V1", "ready")))
				api.On("POST", versions+"/V1/build", v6test.Status(http.StatusAccepted))
			},
			contains: []string{"Building Application 42 version V1 (draft)", "draft -> building", "Application 42 was published: version V1 was built and is ready"},
			builds:   map[string]int{versions + "/V1/build": 1},
		},
		{
			name: "publishes the version that was named",
			args: []string{"--application-id", "42", "--version-id", "V2"},
			setup: func(api *v6test.API) {
				api.On("GET", versions+"/V2", v6test.JSON(item("V2", "draft")), v6test.JSON(item("V2", "ready")))
				api.On("POST", versions+"/V2/build", v6test.Status(http.StatusAccepted))
			},
			contains: []string{"Application 42 was published: version V2"},
			builds:   map[string]int{versions + "/V2/build": 1},
		},
		{
			name:     "asks for the ID",
			askInput: func(string) (string, error) { return "42", nil },
			setup: func(api *v6test.API) {
				api.On("GET", versions+"/V2", v6test.JSON(item("V2", "ready")))
			},
			args:     []string{"--version-id", "V2"},
			contains: []string{"Application 42 version V2 is already ready: nothing to build"},
			builds:   map[string]int{versions + "/V2/build": 0},
		},
		{
			name:        "invalid ID typed",
			askInput:    func(string) (string, error) { return "abc", nil },
			err:         msg.ErrorInvalidApplicationID,
			expectError: true,
		},
		{
			name:        "non-positive timeout",
			args:        []string{"--application-id", "42", "--timeout", "0s"},
			err:         publishmsg.ErrorInvalidTimeout,
			expectError: true,
		},
		{
			name: "the build fails",
			args: []string{"--application-id", "42", "--version-id", "V1"},
			setup: func(api *v6test.API) {
				api.On("GET", versions+"/V1", v6test.JSON(item("V1", "draft")), v6test.JSON(item("V1", "error")))
				api.On("POST", versions+"/V1/build", v6test.Status(http.StatusAccepted))
			},
			err:         publishmsg.ErrorBuildFailed,
			expectError: true,
		},
		{
			name: "not found",
			args: []string{"--application-id", "42"},
			setup: func(api *v6test.API) {
				api.On("GET", resource, v6test.Status(http.StatusNotFound, map[string]any{"errors": []map[string]any{{"detail": "Not found."}}}))
			},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			api := &v6test.API{}
			if tt.setup != nil {
				tt.setup(api)
			}
			f, out := factory(api)

			publishCmd := NewPublishCmd(f)
			publishCmd.AskInput = tt.askInput
			publishCmd.Poll = poll.Options{After: instant}
			cmd := NewCobraCmd(publishCmd, f)
			cmd.SetArgs(tt.args)

			err := cmd.Execute()

			if tt.expectError {
				require.Error(t, err)
				if tt.err != nil {
					require.ErrorIs(t, err, tt.err)
				}
				return
			}
			require.NoError(t, err)
			for _, s := range tt.contains {
				assert.Contains(t, out.String(), s)
			}
			for path, n := range tt.builds {
				assert.Equal(t, n, api.Count("POST", path), path)
			}
		})
	}
}
