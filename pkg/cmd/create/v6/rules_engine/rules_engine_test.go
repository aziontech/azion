package rulesengine

import (
	"fmt"
	"net/http"
	"os"
	"testing"

	msg "github.com/aziontech/azion-cli/messages/create/rules_engine"
	"github.com/aziontech/azion-cli/pkg/httpmock"
	"github.com/aziontech/azion-cli/pkg/logger"
	"github.com/aziontech/azion-cli/pkg/testutils"
	"github.com/aziontech/azion-cli/utils"
	"github.com/stretchr/testify/assert"
	"go.uber.org/zap/zapcore"
)

func TestNewCmd(t *testing.T) {
	logger.New(zapcore.DebugLevel)

	response, err := os.ReadFile("./fixtures/response.json")
	if err != nil {
		t.Fatal(err)
	}

	// The body the API gets is the file, as the SDK sends it.
	payload := map[string]interface{}{
		"name":        "redirect old blog",
		"description": "Sends the old blog to the new one",
		"criteria": []interface{}{[]interface{}{map[string]interface{}{
			"conditional": "if",
			"variable":    "${uri}",
			"operator":    "starts_with",
			"argument":    "/blog",
		}}},
		"behaviors": []interface{}{map[string]interface{}{
			"type":       "redirect_to_301",
			"attributes": map[string]interface{}{"value": "https://blog.example.com"},
		}},
	}

	success := fmt.Sprintf(msg.OutputSuccess, 1337)

	tests := []struct {
		name    string
		args    []string
		answers map[string]string
		path    string
		output  string
		err     error
		apiErr  bool
	}{
		{
			name:   "create a request rule",
			args:   []string{"--application-id", "42", "--phase", "request", "--file", "./fixtures/create.json"},
			path:   "workspace/applications/42/request_rules",
			output: success,
		},
		{
			name:   "create a response rule",
			args:   []string{"--application-id", "42", "--phase", "response", "--file", "./fixtures/create.json"},
			path:   "workspace/applications/42/response_rules",
			output: success,
		},
		{
			name: "missing inputs are asked for",
			args: []string{},
			answers: map[string]string{
				msg.AskInputApplicationId: "42",
				msg.AskInputPhase:         "request",
				msg.AskInputPathFile:      "./fixtures/create.json",
			},
			path:   "workspace/applications/42/request_rules",
			output: success,
		},
		{
			name: "an invalid phase fails before the file is asked for",
			args: []string{"--application-id", "42", "--phase", "both"},
			err:  msg.ErrorInvalidPhase,
		},
		{
			name:    "an invalid application ID typed",
			args:    []string{"--phase", "request", "--file", "./fixtures/create.json"},
			answers: map[string]string{msg.AskInputApplicationId: "abc"},
			err:     msg.ErrorConvertApplicationId,
		},
		{
			name: "a file that does not exist",
			args: []string{"--application-id", "42", "--phase", "request", "--file", "./fixtures/no_exist.json"},
			err:  utils.ErrorUnmarshalReader,
		},
		{
			name:   "the API refuses the rule",
			args:   []string{"--application-id", "42", "--phase", "request", "--file", "./fixtures/create.json"},
			path:   "workspace/applications/42/request_rules",
			apiErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Every prompt must have an answer: an unexpected one fails.
			askInput = func(prompt string) (string, error) {
				answer, ok := tt.answers[prompt]
				if !ok {
					t.Errorf("unexpected prompt %q", prompt)
				}
				return answer, nil
			}
			t.Cleanup(func() { askInput = utils.AskInput })

			mock := &httpmock.Registry{}
			switch {
			case tt.apiErr:
				mock.Register(
					httpmock.REST("POST", tt.path),
					httpmock.StatusStringResponse(http.StatusBadRequest, `{"errors":[{"detail":"behaviors: invalid"}]}`),
				)
			case tt.path != "":
				mock.Register(
					httpmock.REST("POST", tt.path),
					httpmock.WithHeader(httpmock.RESTPayload(http.StatusCreated, string(response), func(got map[string]interface{}) {
						assert.Equal(t, payload, got)
					}), "Content-Type", "application/json"),
				)
			}
			f, out, _ := testutils.NewFactory(mock)

			cmd := NewCmd(f)
			cmd.SetArgs(tt.args)
			_, err := cmd.ExecuteC()

			switch {
			case tt.err != nil:
				assert.ErrorIs(t, err, tt.err)
			case tt.apiErr:
				assert.ErrorContains(t, err, "behaviors: invalid")
			default:
				assert.NoError(t, err)
			}
			assert.Equal(t, tt.output, out.String())
			mock.Verify(t)
		})
	}
}
