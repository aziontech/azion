package workloaddeployment

import (
	"fmt"
	"net/http"
	"testing"

	msg "github.com/aziontech/azion-cli/messages/delete/workload_deployment"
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
		args         []string
		statusCode   int
		responseBody string
		expectedOut  string
		answers      map[string]string
		err          error
		expectError  bool
	}{
		{
			name:         "delete workload deployment by ID",
			args:         []string{"--workload-id", "1234", "--deployment-id", "5678"},
			statusCode:   http.StatusAccepted,
			responseBody: `{"state":"pending"}`,
			expectedOut:  fmt.Sprintf(msg.OutputSuccess, 5678),
		},
		{
			name:        "delete workload deployment - ask for IDs",
			statusCode:  http.StatusNoContent,
			expectedOut: fmt.Sprintf(msg.OutputSuccess, 5678),
			answers:     map[string]string{msg.AskInputWorkloadID: "1234", msg.AskInputDeploymentID: "5678"},
		},
		{
			name:        "delete workload deployment - invalid Workload ID typed",
			args:        []string{"--deployment-id", "5678"},
			answers:     map[string]string{msg.AskInputWorkloadID: "abc"},
			err:         msg.ErrorConvertWorkloadId,
			expectError: true,
		},
		{
			name:        "delete workload deployment - invalid Deployment ID typed",
			args:        []string{"--workload-id", "1234"},
			answers:     map[string]string{msg.AskInputDeploymentID: "abc"},
			err:         msg.ErrorConvertDeploymentId,
			expectError: true,
		},
		{
			name:         "delete workload deployment - not found",
			args:         []string{"--workload-id", "1234", "--deployment-id", "5678"},
			statusCode:   http.StatusNotFound,
			responseBody: `{"errors":[{"detail":"Not found."}]}`,
			expectError:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mock := &httpmock.Registry{}
			mock.Register(
				httpmock.REST("DELETE", "workspace/workloads/1234/deployments/5678"),
				httpmock.WithHeader(httpmock.StatusStringResponse(tt.statusCode, tt.responseBody), "Content-Type", "application/json"),
			)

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
