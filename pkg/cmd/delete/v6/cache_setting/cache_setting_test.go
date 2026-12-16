package cachesetting

import (
	"fmt"
	"net/http"
	"testing"

	msg "github.com/aziontech/azion-cli/messages/cache_setting"
	"github.com/aziontech/azion-cli/pkg/httpmock"
	"github.com/aziontech/azion-cli/pkg/logger"
	"github.com/aziontech/azion-cli/pkg/testutils"
	"github.com/aziontech/azion-cli/utils"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap/zapcore"
)

func TestDelete(t *testing.T) {
	logger.New(zapcore.DebugLevel)

	tests := []struct {
		name    string
		args    []string
		answers map[string]string
		// status is the API's answer; zero means the API must not be called.
		status int
		body   string
		output string
		err    string
	}{
		{
			name:   "delete by IDs",
			args:   []string{"--application-id", "42", "--cache-setting-id", "107313"},
			status: http.StatusNoContent,
			output: fmt.Sprintf(msg.DeleteOutputSuccess, 107313),
		},
		{
			name:    "both IDs are asked for",
			answers: map[string]string{msg.ListAskInputApplicationID: "42", msg.DeleteAskInputCacheID: "107313"},
			status:  http.StatusNoContent,
			output:  fmt.Sprintf(msg.DeleteOutputSuccess, 107313),
		},
		{
			name:    "invalid Cache Setting ID typed",
			args:    []string{"--application-id", "42"},
			answers: map[string]string{msg.DeleteAskInputCacheID: "abc"},
			err:     msg.ErrorInvalidCacheSettingID.Error(),
		},
		{
			name: "non-positive Application ID",
			args: []string{"--application-id", "0", "--cache-setting-id", "107313"},
			err:  msg.ErrorInvalidApplicationID.Error(),
		},
		{
			name:   "not found",
			args:   []string{"--application-id", "42", "--cache-setting-id", "107313"},
			status: http.StatusNotFound,
			body:   `{"errors":[{"detail":"Not found."}]}`,
			err:    fmt.Sprintf(msg.ErrorFailToDelete.Error(), utils.ErrorNotFound404),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mock := &httpmock.Registry{}
			if tt.status != 0 {
				mock.Register(
					httpmock.REST("DELETE", "workspace/applications/42/cache_settings/107313"),
					httpmock.StatusStringResponse(tt.status, tt.body),
				)
			}

			f, stdout, _ := testutils.NewFactory(mock)

			deleteCmd := NewDeleteCmd(f)
			deleteCmd.AskInput = func(prompt string) (string, error) {
				answer, ok := tt.answers[prompt]
				if !ok {
					t.Errorf("unexpected prompt %q", prompt)
				}
				return answer, nil
			}
			cmd := NewCobraCmd(deleteCmd, f)
			cmd.SetArgs(tt.args)

			err := cmd.Execute()

			if tt.err != "" {
				require.EqualError(t, err, tt.err)
			} else {
				require.NoError(t, err)
			}
			assert.Equal(t, tt.output, stdout.String())
			mock.Verify(t)
		})
	}
}
