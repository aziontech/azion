package application

import (
	"fmt"
	"net/http"
	"testing"

	msg "github.com/aziontech/azion-cli/messages/delete/application"
	"github.com/aziontech/azion-cli/pkg/httpmock"
	"github.com/aziontech/azion-cli/pkg/logger"
	"github.com/aziontech/azion-cli/pkg/testutils"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap/zapcore"
)

func TestDeleteWithAskInput(t *testing.T) {
	logger.New(zapcore.DebugLevel)

	tests := []struct {
		name          string
		applicationID string
		method        string
		endpoint      string
		statusCode    int
		responseBody  string
		expectedOut   string
		expectError   bool
		mockInputs    func(string) (string, error)
		mockError     error
	}{
		{
			name:          "Delete application by ID",
			applicationID: "1234",
			method:        "DELETE",
			endpoint:      "workspace/applications/1234",
			statusCode:    http.StatusNoContent,
			responseBody:  "",
			expectedOut:   fmt.Sprintf(msg.OutputSuccess, 1234),
			expectError:   false,
		},
		{
			name:         "Delete application - ask for ID",
			method:       "DELETE",
			endpoint:     "workspace/applications/1234",
			statusCode:   http.StatusNoContent,
			responseBody: "",
			expectedOut:  fmt.Sprintf(msg.OutputSuccess, 1234),
			expectError:  false,
			mockInputs: func(string) (string, error) {
				return "1234", nil
			},
		},
		{
			name:        "Delete application - invalid ID typed",
			method:      "DELETE",
			endpoint:    "workspace/applications/1234",
			statusCode:  http.StatusNoContent,
			expectError: true,
			mockInputs: func(string) (string, error) {
				return "abc", nil
			},
			mockError: msg.ErrorConvertId,
		},
		{
			name:          "Delete application - not found",
			applicationID: "1234",
			method:        "DELETE",
			endpoint:      "workspace/applications/1234",
			statusCode:    http.StatusNotFound,
			responseBody:  `{"errors":[{"detail":"Not found."}]}`,
			expectError:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mock := &httpmock.Registry{}
			mock.Register(
				httpmock.REST(tt.method, tt.endpoint),
				httpmock.StatusStringResponse(tt.statusCode, tt.responseBody),
			)

			f, stdout, _ := testutils.NewFactory(mock)

			deleteCmd := NewDeleteCmd(f)
			deleteCmd.AskInput = tt.mockInputs
			cobraCmd := NewCobraCmd(deleteCmd)

			if tt.applicationID != "" {
				cobraCmd.SetArgs([]string{"--application-id", tt.applicationID})
			} else {
				cobraCmd.SetArgs([]string{})
			}

			err := cobraCmd.Execute()

			if tt.expectError {
				require.Error(t, err)
				if tt.mockError != nil {
					require.ErrorIs(t, err, tt.mockError)
				}
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.expectedOut, stdout.String())
		})
	}
}
