package rulesengine

import (
	"fmt"
	"net/http"
	"os"
	"testing"

	msg "github.com/aziontech/azion-cli/messages/update/rules_engine"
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
			name:   "update a request rule sends only what the file sets",
			args:   []string{"--application-id", "42", "--rule-id", "1337", "--phase", "request", "--file", "./fixtures/update.json"},
			path:   "workspace/applications/42/request_rules/1337",
			output: success,
		},
		{
			name:   "update a response rule",
			args:   []string{"--application-id", "42", "--rule-id", "1337", "--phase", "response", "--file", "./fixtures/update.json"},
			path:   "workspace/applications/42/response_rules/1337",
			output: success,
		},
		{
			name: "missing inputs are asked for",
			args: []string{},
			answers: map[string]string{
				msg.AskInputApplicationID: "42",
				msg.AskInputRulesID:       "1337",
				msg.AskInputPhase:         "response",
				msg.AskInputPathFile:      "./fixtures/update.json",
			},
			path:   "workspace/applications/42/response_rules/1337",
			output: success,
		},
		{
			name: "an invalid phase fails before the file is asked for",
			args: []string{"--application-id", "42", "--rule-id", "1337", "--phase", "both"},
			err:  msg.ErrorInvalidPhase,
		},
		{
			name:    "an invalid rule ID typed",
			args:    []string{"--application-id", "42", "--phase", "request", "--file", "./fixtures/update.json"},
			answers: map[string]string{msg.AskInputRulesID: "abc"},
			err:     msg.ErrorConvertRulesID,
		},
		{
			name: "a file with no field sends no empty PATCH",
			args: []string{"--application-id", "42", "--rule-id", "1337", "--phase", "request", "--file", "./fixtures/no_field.json"},
			err:  msg.ErrorNoFieldInformed,
		},
		{
			name: "a file that does not exist",
			args: []string{"--application-id", "42", "--rule-id", "1337", "--phase", "request", "--file", "./fixtures/no_exist.json"},
			err:  utils.ErrorUnmarshalReader,
		},
		{
			name:   "the rule does not exist",
			args:   []string{"--application-id", "42", "--rule-id", "1337", "--phase", "request", "--file", "./fixtures/update.json"},
			path:   "workspace/applications/42/request_rules/1337",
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
					httpmock.REST("PATCH", tt.path),
					httpmock.StatusStringResponse(http.StatusNotFound, `{"errors":[{"detail":"Not found."}]}`),
				)
			case tt.path != "":
				mock.Register(
					httpmock.REST("PATCH", tt.path),
					httpmock.WithHeader(httpmock.RESTPayload(http.StatusOK, string(response), func(got map[string]interface{}) {
						assert.Equal(t, map[string]interface{}{"name": "renamed"}, got)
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
				assert.ErrorContains(t, err, utils.ErrorNotFound404.Error())
			default:
				assert.NoError(t, err)
			}
			assert.Equal(t, tt.output, out.String())
			mock.Verify(t)
		})
	}
}
