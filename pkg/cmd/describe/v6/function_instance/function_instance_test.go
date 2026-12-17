package functioninstance

import (
	"fmt"
	"net/http"
	"testing"

	msg "github.com/aziontech/azion-cli/messages/describe/function_instance"
	"github.com/aziontech/azion-cli/pkg/httpmock"
	"github.com/aziontech/azion-cli/pkg/logger"
	"github.com/aziontech/azion-cli/pkg/testutils"
	"github.com/aziontech/azion-cli/utils"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap/zapcore"
)

const describePath = "workspace/applications/42/functions/42069"

func TestDescribe(t *testing.T) {
	logger.New(zapcore.DebugLevel)

	tests := []struct {
		name     string
		response httpmock.Responder
		args     []string
		answers  map[string]string
		format   string
		contains []string
		err      string
	}{
		{
			name:     "describe a function instance",
			response: httpmock.JSONFromFile("./fixtures/response.json"),
			args:     []string{"--application-id", "42", "--instance-id", "42069"},
			contains: []string{"42069", "auth", "4312", "Args", `"realm":"admin"`, "dev@example.com", "Last Modified"},
		},
		{
			name:     "describe as json carries the args as they are",
			response: httpmock.JSONFromFile("./fixtures/response.json"),
			args:     []string{"--application-id", "42", "--instance-id", "42069"},
			format:   "json",
			contains: []string{`"id": 42069`, `"function": 4312`, `"realm": "admin"`, `"ttl": 60`},
		},
		{
			name:     "both IDs are asked for",
			response: httpmock.JSONFromFile("./fixtures/response.json"),
			answers:  map[string]string{msg.AskInputApplicationID: "42", msg.AskInputFunctionInstanceID: "42069"},
			contains: []string{"42069", "auth"},
		},
		{
			name:     "not found",
			response: httpmock.StatusStringResponse(http.StatusNotFound, `{"errors":[{"detail":"Not found."}]}`),
			args:     []string{"--application-id", "42", "--instance-id", "42069"},
			err:      fmt.Sprintf(msg.ErrorGetFunctionInstance, utils.ErrorNotFound404),
		},
		{
			name: "non-positive Function Instance ID is refused before calling the API",
			args: []string{"--application-id", "42", "--instance-id", "0"},
			err:  msg.ErrorInvalidInstanceID.Error(),
		},
		{
			name: "non-positive Application ID is refused before calling the API",
			args: []string{"--application-id", "0", "--instance-id", "42069"},
			err:  msg.ErrorInvalidApplicationID.Error(),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mock := &httpmock.Registry{}
			if tt.response != nil {
				mock.Register(httpmock.REST("GET", describePath), tt.response)
			}

			f, out, _ := testutils.NewFactory(mock)
			f.Flags.Format = tt.format
			describeCmd := NewDescribeCmd(f)
			describeCmd.AskInput = func(prompt string) (string, error) {
				answer, ok := tt.answers[prompt]
				if !ok {
					t.Errorf("unexpected prompt %q", prompt)
				}
				return answer, nil
			}
			cmd := NewCobraCmd(describeCmd, f)
			cmd.SetArgs(tt.args)

			err := cmd.Execute()

			if tt.err != "" {
				require.EqualError(t, err, tt.err)
				assert.Empty(t, out.String())
			} else {
				require.NoError(t, err)
			}
			for _, want := range tt.contains {
				assert.Contains(t, out.String(), want)
			}
			mock.Verify(t)
		})
	}
}
