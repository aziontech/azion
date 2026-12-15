package workload

import (
	"fmt"
	"net/http"
	"testing"

	msg "github.com/aziontech/azion-cli/messages/delete/workloads"
	"github.com/aziontech/azion-cli/pkg/httpmock"
	"github.com/aziontech/azion-cli/pkg/logger"
	"github.com/aziontech/azion-cli/pkg/testutils"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap/zapcore"
)

func TestDelete(t *testing.T) {
	logger.New(zapcore.DebugLevel)

	tests := []struct {
		name         string
		workloadID   string
		statusCode   int
		responseBody string
		expectedOut  string
		askInput     func(string) (string, error)
		err          error
		expectError  bool
	}{
		{
			name:        "delete workload by ID",
			workloadID:  "1234",
			statusCode:  http.StatusNoContent,
			expectedOut: fmt.Sprintf(msg.OutputSuccess, 1234),
		},
		{
			name:        "delete workload - ask for ID",
			statusCode:  http.StatusNoContent,
			expectedOut: fmt.Sprintf(msg.OutputSuccess, 1234),
			askInput:    func(string) (string, error) { return "1234", nil },
		},
		{
			name:        "delete workload - invalid ID typed",
			statusCode:  http.StatusNoContent,
			askInput:    func(string) (string, error) { return "abc", nil },
			err:         msg.ErrorConvertId,
			expectError: true,
		},
		{
			name:         "delete workload - not found",
			workloadID:   "1234",
			statusCode:   http.StatusNotFound,
			responseBody: `{"errors":[{"detail":"Not found."}]}`,
			expectError:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mock := &httpmock.Registry{}
			mock.Register(
				httpmock.REST("DELETE", "workspace/workloads/1234"),
				httpmock.StatusStringResponse(tt.statusCode, tt.responseBody),
			)

			f, stdout, _ := testutils.NewFactory(mock)

			deleteCmd := NewDeleteCmd(f)
			deleteCmd.AskInput = tt.askInput
			cmd := NewCobraCmd(deleteCmd, f)

			args := []string{}
			if tt.workloadID != "" {
				args = []string{"--workload-id", tt.workloadID}
			}
			cmd.SetArgs(args)

			err := cmd.Execute()

			if tt.expectError {
				require.Error(t, err)
				if tt.err != nil {
					require.ErrorIs(t, err, tt.err)
				}
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.expectedOut, stdout.String())
		})
	}
}
