package wafexceptions

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
	"go.uber.org/zap/zapcore"

	msg "github.com/aziontech/azion-cli/messages/update/waf_exceptions"
	"github.com/aziontech/azion-cli/pkg/httpmock"
	"github.com/aziontech/azion-cli/pkg/logger"
	"github.com/aziontech/azion-cli/pkg/testutils"
)

// The WAF ID must come before the exception ID in the path. The two used to be
// swapped, which sent the request to a path that does not exist.
const (
	updatePath     = "workspace/wafs/50965/exceptions/327496"
	updateResponse = `{"data":{"id":327496,"name":"E1","conditions":[{"match":"any_url"}],"active":true}}`
)

func TestUpdate(t *testing.T) {
	logger.New(zapcore.DebugLevel)

	t.Run("patches the exception under its WAF", func(t *testing.T) {
		mock := &httpmock.Registry{}
		var payload map[string]interface{}
		mock.Register(
			httpmock.REST(http.MethodPatch, updatePath),
			jsonResponder(httpmock.RESTPayload(http.StatusAccepted, updateResponse, func(p map[string]interface{}) { payload = p })),
		)

		f, stdout, _ := testutils.NewFactory(mock)
		cmd := NewCmd(f)
		cmd.SetArgs([]string{"--waf-id", "50965", "--exception-id", "327496", "--name", "E1 renamed"})

		require.NoError(t, cmd.Execute())
		require.Equal(t, fmt.Sprintf(msg.OutputSuccess, int64(327496)), stdout.String())
		require.Equal(t, map[string]interface{}{"name": "E1 renamed"}, payload)
		mock.Verify(t)
	})

	t.Run("sends the conditions given in the flag", func(t *testing.T) {
		mock := &httpmock.Registry{}
		var payload map[string]interface{}
		mock.Register(
			httpmock.REST(http.MethodPatch, updatePath),
			jsonResponder(httpmock.RESTPayload(http.StatusAccepted, updateResponse, func(p map[string]interface{}) { payload = p })),
		)

		f, _, _ := testutils.NewFactory(mock)
		cmd := NewCmd(f)
		cmd.SetArgs([]string{
			"--waf-id", "50965", "--exception-id", "327496",
			"--conditions", `[{"match":"specific_query_string_name","name":"q"}]`,
		})

		require.NoError(t, cmd.Execute())
		require.Equal(t, map[string]interface{}{
			"conditions": []interface{}{
				map[string]interface{}{"match": "specific_query_string_name", "name": "q"},
			},
		}, payload)
	})

	t.Run("updates from a file", func(t *testing.T) {
		mock := &httpmock.Registry{}
		var payload map[string]interface{}
		mock.Register(
			httpmock.REST(http.MethodPatch, updatePath),
			jsonResponder(httpmock.RESTPayload(http.StatusAccepted, updateResponse, func(p map[string]interface{}) { payload = p })),
		)

		f, _, _ := testutils.NewFactory(mock)
		cmd := NewCmd(f)
		cmd.SetArgs([]string{"--waf-id", "50965", "--exception-id", "327496", "--file", "./fixtures/update.json"})

		require.NoError(t, cmd.Execute())
		require.Equal(t, "E1 renamed", payload["name"])
		require.Equal(t, []interface{}{map[string]interface{}{"match": "any_url"}}, payload["conditions"])
	})

	invalid := []struct {
		name    string
		args    []string
		wantErr error
	}{
		{
			name:    "fails when conditions is not a JSON array",
			args:    []string{"--waf-id", "50965", "--exception-id", "327496", "--conditions", `{"match":"any_url"}`},
			wantErr: msg.ErrorConditionsFlag,
		},
		{
			name:    "fails when conditions is null",
			args:    []string{"--waf-id", "50965", "--exception-id", "327496", "--conditions", "null"},
			wantErr: msg.ErrorConditionsFlag,
		},
		{
			name:    "fails on an unknown match",
			args:    []string{"--waf-id", "50965", "--exception-id", "327496", "--conditions", `[{"match":"bogus"}]`},
			wantErr: msg.ErrorConditionsFlag,
		},
		{
			name:    "fails on an invalid active value",
			args:    []string{"--waf-id", "50965", "--exception-id", "327496", "--active", "maybe"},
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

	t.Run("reports a not found exception", func(t *testing.T) {
		mock := &httpmock.Registry{}
		mock.Register(
			httpmock.REST(http.MethodPatch, updatePath),
			httpmock.StatusStringResponse(http.StatusNotFound, `{"errors":[{"status":"404","detail":"Not found."}]}`),
		)

		f, _, _ := testutils.NewFactory(mock)
		cmd := NewCmd(f)
		cmd.SetArgs([]string{"--waf-id", "50965", "--exception-id", "327496", "--name", "E1"})

		require.Error(t, cmd.Execute())
	})
}

// jsonResponder sets the Content-Type the API sends; without it the SDK does
// not decode the response body.
func jsonResponder(r httpmock.Responder) httpmock.Responder {
	return httpmock.WithHeader(r, "Content-Type", "application/json")
}
