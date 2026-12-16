package rulesengine

import (
	"net/http"
	"testing"

	msg "github.com/aziontech/azion-cli/messages/describe/rules_engine"
	"github.com/aziontech/azion-cli/pkg/httpmock"
	"github.com/aziontech/azion-cli/pkg/logger"
	"github.com/aziontech/azion-cli/pkg/testutils"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap/zapcore"
)

func TestDescribe(t *testing.T) {
	logger.New(zapcore.DebugLevel)

	tests := []struct {
		name     string
		request  httpmock.Matcher
		response httpmock.Responder
		args     []string
		format   string
		contains []string
		err      error
		apiErr   bool
	}{
		{
			name:     "describe a request rule",
			request:  httpmock.REST("GET", "workspace/applications/42/request_rules/1337"),
			response: httpmock.JSONFromFile("./fixtures/response.json"),
			args:     []string{"--application-id", "42", "--rule-id", "1337", "--phase", "request"},
			contains: []string{"1337", "redirect old blog", "Sends the old blog to the new one", "redirect_to_301", "starts_with"},
		},
		{
			name:     "describe a response rule as json carries the last editor",
			request:  httpmock.REST("GET", "workspace/applications/42/response_rules/1337"),
			response: httpmock.JSONFromFile("./fixtures/response.json"),
			args:     []string{"--application-id", "42", "--rule-id", "1337", "--phase", "response"},
			format:   "json",
			contains: []string{`"last_editor": "someone@azion.com"`, `"type": "redirect_to_301"`},
		},
		{
			name: "an invalid phase",
			args: []string{"--application-id", "42", "--rule-id", "1337", "--phase", "both"},
			err:  msg.ErrorInvalidPhase,
		},
		{
			name:     "not found",
			request:  httpmock.REST("GET", "workspace/applications/42/request_rules/1337"),
			response: httpmock.StatusStringResponse(http.StatusNotFound, `{"errors":[{"detail":"Not found."}]}`),
			args:     []string{"--application-id", "42", "--rule-id", "1337", "--phase", "request"},
			apiErr:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mock := &httpmock.Registry{}
			if tt.request != nil {
				mock.Register(tt.request, tt.response)
			}

			f, out, _ := testutils.NewFactory(mock)
			f.Flags.Format = tt.format
			cmd := NewCmd(f)
			cmd.SetArgs(tt.args)

			err := cmd.Execute()

			switch {
			case tt.err != nil:
				require.ErrorIs(t, err, tt.err)
			case tt.apiErr:
				require.Error(t, err)
			default:
				require.NoError(t, err)
			}
			for _, want := range tt.contains {
				assert.Contains(t, out.String(), want)
			}
			mock.Verify(t)
		})
	}
}

func TestDescribeWithAskInput(t *testing.T) {
	logger.New(zapcore.DebugLevel)

	tests := []struct {
		name    string
		answers map[string]string
		err     error
	}{
		{
			name:    "every input asked for",
			answers: map[string]string{msg.AskInputRulesId: "1337", msg.AskInputApplicationId: "42", msg.AskInputPhase: "request"},
		},
		{
			name:    "an invalid rule ID typed",
			answers: map[string]string{msg.AskInputRulesId: "abc"},
			err:     msg.ErrorConvertIdRule,
		},
		{
			name:    "an invalid application ID typed",
			answers: map[string]string{msg.AskInputRulesId: "1337", msg.AskInputApplicationId: "abc"},
			err:     msg.ErrorConvertIdApplication,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mock := &httpmock.Registry{}
			if tt.err == nil {
				mock.Register(
					httpmock.REST("GET", "workspace/applications/42/request_rules/1337"),
					httpmock.JSONFromFile("./fixtures/response.json"),
				)
			}

			f, _, _ := testutils.NewFactory(mock)
			describeCmd := NewDescribeCmd(f)
			describeCmd.AskInput = func(prompt string) (string, error) {
				answer, ok := tt.answers[prompt]
				if !ok {
					t.Errorf("unexpected prompt %q", prompt)
				}
				return answer, nil
			}
			cmd := NewCobraCmd(describeCmd, f)
			cmd.SetArgs([]string{})

			err := cmd.Execute()

			if tt.err != nil {
				require.ErrorIs(t, err, tt.err)
			} else {
				require.NoError(t, err)
			}
			mock.Verify(t)
		})
	}
}
