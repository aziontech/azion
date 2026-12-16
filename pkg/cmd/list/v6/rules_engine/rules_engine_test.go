package rulesengine

import (
	"fmt"
	"testing"

	msg "github.com/aziontech/azion-cli/messages/list/rules_engine"
	"github.com/aziontech/azion-cli/pkg/httpmock"
	"github.com/aziontech/azion-cli/pkg/logger"
	"github.com/aziontech/azion-cli/pkg/testutils"
	"github.com/stretchr/testify/assert"
	"go.uber.org/zap/zapcore"
)

func TestList(t *testing.T) {
	logger.New(zapcore.DebugLevel)

	tests := []struct {
		name     string
		args     []string
		path     string
		fixture  string
		answers  map[string]string
		contains []string
		absent   []string
		err      error
		errText  string
	}{
		{
			name:     "list request rules, the default phase",
			args:     []string{"--application-id", "42"},
			path:     "workspace/applications/42/request_rules",
			fixture:  "./fixtures/response.json",
			contains: []string{"ID", "NAME", "1337", "redirect old blog", "1338", "deny admin"},
			absent:   []string{"PHASE", "someone@azion.com"},
		},
		{
			name:     "list response rules",
			args:     []string{"--application-id", "42", "--phase", "response"},
			path:     "workspace/applications/42/response_rules",
			fixture:  "./fixtures/response.json",
			contains: []string{"1337", "redirect old blog"},
		},
		{
			name:     "the application ID is asked for",
			answers:  map[string]string{msg.AskInputApplicationId: "42"},
			path:     "workspace/applications/42/request_rules",
			fixture:  "./fixtures/response.json",
			contains: []string{"1337"},
		},
		{
			name:     "no rules",
			args:     []string{"--application-id", "42"},
			path:     "workspace/applications/42/request_rules",
			fixture:  "./fixtures/no_items.json",
			contains: []string{"ID", "NAME"},
			absent:   []string{"1337"},
		},
		{
			name: "an invalid phase",
			args: []string{"--application-id", "42", "--phase", "both"},
			err:  msg.ErrorInvalidPhase,
		},
		{
			name:    "an invalid application ID typed",
			answers: map[string]string{msg.AskInputApplicationId: "abc"},
			err:     msg.ErrorConvertIdApplication,
		},
		{
			name:    "a negative page is refused before calling the API",
			args:    []string{"--application-id", "42", "--page", "-1"},
			errText: fmt.Sprintf(msg.ErrorGetRulesEngines.Error(), "the page must not be negative"),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mock := &httpmock.Registry{}
			if tt.path != "" {
				mock.Register(httpmock.REST("GET", tt.path), httpmock.JSONFromFile(tt.fixture))
			}
			f, out, _ := testutils.NewFactory(mock)

			listCmd := NewListCmd(f)
			listCmd.AskInput = func(prompt string) (string, error) {
				answer, ok := tt.answers[prompt]
				if !ok {
					t.Errorf("unexpected prompt %q", prompt)
				}
				return answer, nil
			}
			cmd := NewCobraCmd(listCmd, f)
			cmd.SetArgs(tt.args)
			err := cmd.Execute()

			switch {
			case tt.err != nil:
				assert.ErrorIs(t, err, tt.err)
			case tt.errText != "":
				assert.EqualError(t, err, tt.errText)
			default:
				assert.NoError(t, err)
			}
			for _, want := range tt.contains {
				assert.Contains(t, out.String(), want)
			}
			for _, notWant := range tt.absent {
				assert.NotContains(t, out.String(), notWant)
			}
			mock.Verify(t)
		})
	}
}

// --details shows the order, the phase, the description and the last change;
// a rule never edited shows empty cells, not "<nil>" or a zero date.
func TestDetails(t *testing.T) {
	logger.New(zapcore.DebugLevel)

	mock := &httpmock.Registry{}
	mock.Register(
		httpmock.REST("GET", "workspace/applications/42/response_rules"),
		httpmock.JSONFromFile("./fixtures/response.json"),
	)
	f, out, _ := testutils.NewFactory(mock)
	cmd := NewCmd(f)
	cmd.SetArgs([]string{"--application-id", "42", "--phase", "response", "--details"})

	assert.NoError(t, cmd.Execute())
	assert.Contains(t, out.String(), "LAST MODIFIED")
	assert.Regexp(t, `1337\s+redirect old blog\s+1\s+response\s+Sends the old blog to the new one\s+someone@azion.com\s+2026-11-23T15:00:39Z`, out.String())
	assert.Regexp(t, `1338\s+deny admin\s+2\s+response\s*\n`, out.String())
	assert.NotContains(t, out.String(), "0001-01-01")
}
