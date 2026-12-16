package rulesengine

import (
	"fmt"
	"net/http"
	"testing"

	msg "github.com/aziontech/azion-cli/messages/delete/rules_engine"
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
		name        string
		args        []string
		answers     map[string]string
		path        string
		status      int
		expectedOut string
		err         error
		expectError bool
	}{
		{
			name:        "delete a request rule, the default phase",
			args:        []string{"--application-id", "42", "--rule-id", "1337"},
			path:        "workspace/applications/42/request_rules/1337",
			status:      http.StatusNoContent,
			expectedOut: fmt.Sprintf(msg.DeleteOutputSuccess, 1337),
		},
		{
			name:        "delete a response rule",
			args:        []string{"--application-id", "42", "--rule-id", "1337", "--phase", "response"},
			path:        "workspace/applications/42/response_rules/1337",
			status:      http.StatusNoContent,
			expectedOut: fmt.Sprintf(msg.DeleteOutputSuccess, 1337),
		},
		{
			name:        "missing IDs are asked for",
			args:        []string{},
			answers:     map[string]string{msg.AskInputRulesId: "1337", msg.AskInputApplicationId: "42"},
			path:        "workspace/applications/42/request_rules/1337",
			status:      http.StatusNoContent,
			expectedOut: fmt.Sprintf(msg.DeleteOutputSuccess, 1337),
		},
		{
			name:        "an invalid phase fails before anything is asked",
			args:        []string{"--phase", "both"},
			err:         msg.ErrorInvalidPhase,
			expectError: true,
		},
		{
			name:        "an invalid rule ID typed",
			args:        []string{"--application-id", "42"},
			answers:     map[string]string{msg.AskInputRulesId: "abc"},
			err:         msg.ErrorConvertIdRule,
			expectError: true,
		},
		{
			name:        "not found",
			args:        []string{"--application-id", "42", "--rule-id", "1337"},
			path:        "workspace/applications/42/request_rules/1337",
			status:      http.StatusNotFound,
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mock := &httpmock.Registry{}
			if tt.path != "" {
				mock.Register(
					httpmock.REST("DELETE", tt.path),
					httpmock.StatusStringResponse(tt.status, ""),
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

			if tt.expectError {
				require.Error(t, err)
				if tt.err != nil {
					require.ErrorIs(t, err, tt.err)
				}
			} else {
				require.NoError(t, err)
				assert.Equal(t, tt.expectedOut, stdout.String())
			}
			mock.Verify(t)
		})
	}
}
