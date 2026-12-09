package wafexceptions

import (
	"errors"
	"fmt"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
	"go.uber.org/zap/zapcore"

	msg "github.com/aziontech/azion-cli/messages/create/waf_exceptions"
	"github.com/aziontech/azion-cli/pkg/httpmock"
	"github.com/aziontech/azion-cli/pkg/logger"
	"github.com/aziontech/azion-cli/pkg/testutils"
)

const (
	createPath     = "workspace/wafs/50965/exceptions"
	createResponse = `{"data":{"id":327496,"name":"E1","conditions":[{"match":"any_url"}],"active":true}}`
)

// stubPrompts answers the command's prompts from answers, keyed by prompt
// message, and records which prompts were shown. A prompt without an answer
// fails the test, so no test can block waiting for a terminal.
func stubPrompts(t *testing.T, answers map[string]string) *[]string {
	t.Helper()
	asked := []string{}
	previous := askInput
	askInput = func(prompt string) (string, error) {
		asked = append(asked, prompt)
		answer, ok := answers[prompt]
		if !ok {
			t.Errorf("unexpected prompt: %q", prompt)
			return "", errors.New("unexpected prompt")
		}
		return answer, nil
	}
	t.Cleanup(func() { askInput = previous })
	return &asked
}

func TestCreate(t *testing.T) {
	logger.New(zapcore.DebugLevel)
	stubPrompts(t, nil) // tests that give every value as a flag must not prompt

	t.Run("sends the conditions given in the flag", func(t *testing.T) {
		mock := &httpmock.Registry{}
		var payload map[string]interface{}
		mock.Register(
			httpmock.REST(http.MethodPost, createPath),
			jsonResponder(httpmock.RESTPayload(http.StatusCreated, createResponse, func(p map[string]interface{}) { payload = p })),
		)

		f, stdout, _ := testutils.NewFactory(mock)
		cmd := NewCmd(f)
		cmd.SetArgs([]string{
			"--waf-id", "50965",
			"--name", "E1",
			"--conditions", `[{"match":"specific_query_string_name","name":"q"},{"match":"any_url"}]`,
		})

		require.NoError(t, cmd.Execute())
		require.Equal(t, fmt.Sprintf(msg.OutputSuccess, int64(327496)), stdout.String())
		require.Equal(t, "E1", payload["name"])
		require.Equal(t, []interface{}{
			map[string]interface{}{"match": "specific_query_string_name", "name": "q"},
			map[string]interface{}{"match": "any_url"},
		}, payload["conditions"])
		mock.Verify(t)
	})

	t.Run("sends the optional fields", func(t *testing.T) {
		mock := &httpmock.Registry{}
		var payload map[string]interface{}
		mock.Register(
			httpmock.REST(http.MethodPost, createPath),
			jsonResponder(httpmock.RESTPayload(http.StatusCreated, createResponse, func(p map[string]interface{}) { payload = p })),
		)

		f, _, _ := testutils.NewFactory(mock)
		cmd := NewCmd(f)
		cmd.SetArgs([]string{
			"--waf-id", "50965",
			"--name", "E1",
			"--conditions", `[{"match":"any_url"}]`,
			"--rule-id", "1000",
			"--path", "/api",
			"--operator", "contains",
			"--active", "false",
		})

		require.NoError(t, cmd.Execute())
		require.Equal(t, float64(1000), payload["rule_id"])
		require.Equal(t, "/api", payload["path"])
		require.Equal(t, "contains", payload["operator"])
		require.Equal(t, false, payload["active"])
	})

	t.Run("creates from a file", func(t *testing.T) {
		mock := &httpmock.Registry{}
		var payload map[string]interface{}
		mock.Register(
			httpmock.REST(http.MethodPost, createPath),
			jsonResponder(httpmock.RESTPayload(http.StatusCreated, createResponse, func(p map[string]interface{}) { payload = p })),
		)

		f, stdout, _ := testutils.NewFactory(mock)
		cmd := NewCmd(f)
		cmd.SetArgs([]string{"--waf-id", "50965", "--file", "./fixtures/create.json"})

		require.NoError(t, cmd.Execute())
		require.Equal(t, fmt.Sprintf(msg.OutputSuccess, int64(327496)), stdout.String())
		require.Equal(t, []interface{}{
			map[string]interface{}{"match": "specific_query_string_name", "name": "q"},
		}, payload["conditions"])
	})

	invalid := []struct {
		name    string
		args    []string
		wantErr error
	}{
		{
			name:    "fails with an empty conditions list",
			args:    []string{"--waf-id", "50965", "--name", "E1", "--conditions", "[]"},
			wantErr: msg.ErrorConditionsRequired,
		},
		{
			name:    "fails when conditions is not a JSON array",
			args:    []string{"--waf-id", "50965", "--name", "E1", "--conditions", `{"match":"any_url"}`},
			wantErr: msg.ErrorConditionsFlag,
		},
		{
			name:    "fails when conditions is null",
			args:    []string{"--waf-id", "50965", "--name", "E1", "--conditions", "null"},
			wantErr: msg.ErrorConditionsFlag,
		},
		{
			name:    "fails on an unknown match",
			args:    []string{"--waf-id", "50965", "--name", "E1", "--conditions", `[{"match":"bogus"}]`},
			wantErr: msg.ErrorConditionsFlag,
		},
		{
			name:    "fails on an invalid active value",
			args:    []string{"--waf-id", "50965", "--name", "E1", "--conditions", `[{"match":"any_url"}]`, "--active", "maybe"},
			wantErr: msg.ErrorIsActiveFlag,
		},
	}
	for _, tt := range invalid {
		t.Run(tt.name, func(t *testing.T) {
			// No stubs: these must fail before any request is sent.
			mock := &httpmock.Registry{}
			f, _, _ := testutils.NewFactory(mock)
			cmd := NewCmd(f)
			cmd.SetArgs(tt.args)

			err := cmd.Execute()
			require.ErrorIs(t, err, tt.wantErr)
			require.Empty(t, mock.Requests)
		})
	}

	t.Run("asks for every value in interactive mode", func(t *testing.T) {
		asked := stubPrompts(t, map[string]string{
			msg.AskInputWafID:      "50965",
			msg.AskInputName:       "E1",
			msg.AskInputConditions: `[{"match":"specific_query_string_name","name":"q"}]`,
		})

		mock := &httpmock.Registry{}
		var payload map[string]interface{}
		mock.Register(
			httpmock.REST(http.MethodPost, createPath),
			jsonResponder(httpmock.RESTPayload(http.StatusCreated, createResponse, func(p map[string]interface{}) { payload = p })),
		)

		f, stdout, _ := testutils.NewFactory(mock)
		cmd := NewCmd(f)
		cmd.SetArgs([]string{})

		require.NoError(t, cmd.Execute())
		require.Equal(t, []string{msg.AskInputWafID, msg.AskInputName, msg.AskInputConditions}, *asked)
		require.Equal(t, fmt.Sprintf(msg.OutputSuccess, int64(327496)), stdout.String())
		require.Equal(t, "E1", payload["name"])
		require.Equal(t, []interface{}{
			map[string]interface{}{"match": "specific_query_string_name", "name": "q"},
		}, payload["conditions"])
		mock.Verify(t)
	})

	t.Run("asks only for the conditions when the flags give the rest", func(t *testing.T) {
		asked := stubPrompts(t, map[string]string{msg.AskInputConditions: `[{"match":"any_url"}]`})

		mock := &httpmock.Registry{}
		var payload map[string]interface{}
		mock.Register(
			httpmock.REST(http.MethodPost, createPath),
			jsonResponder(httpmock.RESTPayload(http.StatusCreated, createResponse, func(p map[string]interface{}) { payload = p })),
		)

		f, _, _ := testutils.NewFactory(mock)
		cmd := NewCmd(f)
		cmd.SetArgs([]string{"--waf-id", "50965", "--name", "E1"})

		require.NoError(t, cmd.Execute())
		require.Equal(t, []string{msg.AskInputConditions}, *asked)
		require.Equal(t, []interface{}{map[string]interface{}{"match": "any_url"}}, payload["conditions"])
	})

	invalidAnswers := []struct {
		name    string
		answer  string
		wantErr error
	}{
		{name: "fails on an empty list answered at the prompt", answer: `[]`, wantErr: msg.ErrorConditionsRequired},
		{name: "fails on a non-array answered at the prompt", answer: `{"match":"any_url"}`, wantErr: msg.ErrorConditionsFlag},
		{name: "fails on invalid JSON answered at the prompt", answer: `any_url`, wantErr: msg.ErrorConditionsFlag},
	}
	for _, tt := range invalidAnswers {
		t.Run(tt.name, func(t *testing.T) {
			stubPrompts(t, map[string]string{msg.AskInputConditions: tt.answer})

			// No stubs: these must fail before any request is sent.
			mock := &httpmock.Registry{}
			f, _, _ := testutils.NewFactory(mock)
			cmd := NewCmd(f)
			cmd.SetArgs([]string{"--waf-id", "50965", "--name", "E1"})

			require.ErrorIs(t, cmd.Execute(), tt.wantErr)
			require.Empty(t, mock.Requests)
		})
	}

	t.Run("reports an API error", func(t *testing.T) {
		mock := &httpmock.Registry{}
		mock.Register(
			httpmock.REST(http.MethodPost, createPath),
			httpmock.StatusStringResponse(http.StatusBadRequest, `{"errors":[{"code":"10049","title":"Min Length List Field","detail":"Ensure this field has at least 1 elements.","status":"400","source":{"pointer":"/data/conditions"}}]}`),
		)

		f, _, _ := testutils.NewFactory(mock)
		cmd := NewCmd(f)
		cmd.SetArgs([]string{"--waf-id", "50965", "--name", "E1", "--conditions", `[{"match":"any_url"}]`})

		require.Error(t, cmd.Execute())
	})
}

// jsonResponder sets the Content-Type the API sends; without it the SDK does
// not decode the response body.
func jsonResponder(r httpmock.Responder) httpmock.Responder {
	return httpmock.WithHeader(r, "Content-Type", "application/json")
}
