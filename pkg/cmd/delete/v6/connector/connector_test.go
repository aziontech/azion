package connector

import (
	"fmt"
	"net/http"
	"testing"

	msg "github.com/aziontech/azion-cli/messages/connector"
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
			name:   "delete by ID",
			args:   []string{"--connector-id", "4312"},
			status: http.StatusNoContent,
			output: fmt.Sprintf(msg.DeleteOutputSuccess, 4312),
		},
		{
			name:    "the ID is asked for",
			answers: map[string]string{msg.AskConnectorID: "4312"},
			status:  http.StatusNoContent,
			output:  fmt.Sprintf(msg.DeleteOutputSuccess, 4312),
		},
		{
			name:    "invalid ID typed",
			answers: map[string]string{msg.AskConnectorID: "abc"},
			err:     msg.ErrorInvalidConnectorID.Error(),
		},
		{
			name: "non-positive ID",
			args: []string{"--connector-id", "-4312"},
			err:  msg.ErrorInvalidConnectorID.Error(),
		},
		{
			name:   "not found",
			args:   []string{"--connector-id", "4312"},
			status: http.StatusNotFound,
			body:   `{"errors":[{"detail":"Not found."}]}`,
			err:    fmt.Sprintf(msg.ErrorFailToDeleteConnector.Error(), utils.ErrorNotFound404),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mock := &httpmock.Registry{}
			if tt.status != 0 {
				mock.Register(
					httpmock.REST("DELETE", "workspace/connectors/4312"),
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
