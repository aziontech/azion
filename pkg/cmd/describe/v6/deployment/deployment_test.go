package deployment

import (
	"net/http"
	"testing"

	msg "github.com/aziontech/azion-cli/messages/describe/deployment"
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
		name      string
		request   httpmock.Matcher
		response  httpmock.Responder
		args      []string
		format    string
		contains  []string
		expectErr bool
	}{
		{
			name:     "describe a deployment",
			request:  httpmock.REST("GET", "deployments/1337"),
			response: httpmock.JSONFromFile("./fixtures/response.json"),
			args:     []string{"--deployment-id", "1337"},
			contains: []string{
				"1337", "SUUPA_DEPLOYMENT", "Main site", "FLEXIBLE", "single_version",
				"D7A2B9C1", "draft", "someone@azion.com", `"default_ttl_seconds":300`,
			},
		},
		{
			name:     "describe a deployment as json carries the nested settings",
			request:  httpmock.REST("GET", "deployments/1337"),
			response: httpmock.JSONFromFile("./fixtures/response.json"),
			args:     []string{"--deployment-id", "1337"},
			format:   "json",
			contains: []string{`"binding_policy": "FLEXIBLE"`, `"version_id": "D7A2B9C1"`, `"default_ttl_seconds": 300`},
		},
		{
			name:      "not found",
			request:   httpmock.REST("GET", "deployments/1234"),
			response:  httpmock.StatusStringResponse(http.StatusNotFound, "Not Found"),
			args:      []string{"--deployment-id", "1234"},
			expectErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mock := &httpmock.Registry{}
			mock.Register(tt.request, tt.response)

			f, out, _ := testutils.NewFactory(mock)
			f.Flags.Format = tt.format
			cmd := NewCmd(f)
			cmd.SetArgs(tt.args)

			err := cmd.Execute()

			if tt.expectErr {
				require.Error(t, err)
			} else {
				require.NoError(t, err)
			}
			for _, want := range tt.contains {
				assert.Contains(t, out.String(), want)
			}
		})
	}
}

func TestDescribeWithAskInput(t *testing.T) {
	logger.New(zapcore.DebugLevel)

	tests := []struct {
		name   string
		answer string
		err    error
	}{
		{name: "valid id", answer: "1337"},
		{name: "invalid id", answer: "abc", err: msg.ErrorInvalidDeploymentID},
		{name: "non-positive id", answer: "0", err: msg.ErrorInvalidDeploymentID},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mock := &httpmock.Registry{}
			mock.Register(
				httpmock.REST("GET", "deployments/1337"),
				httpmock.JSONFromFile("./fixtures/response.json"),
			)

			f, _, _ := testutils.NewFactory(mock)
			describeCmd := NewDescribeCmd(f)
			describeCmd.AskInput = func(string) (string, error) { return tt.answer, nil }
			cmd := NewCobraCmd(describeCmd, f)
			cmd.SetArgs([]string{})

			err := cmd.Execute()

			if tt.err != nil {
				require.ErrorIs(t, err, tt.err)
			} else {
				require.NoError(t, err)
			}
		})
	}
}
