package workloaddeployment

import (
	"net/http"
	"testing"

	msg "github.com/aziontech/azion-cli/messages/describe/workload_deployment"
	"github.com/aziontech/azion-cli/pkg/httpmock"
	"github.com/aziontech/azion-cli/pkg/logger"
	"github.com/aziontech/azion-cli/pkg/testutils"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap/zapcore"
)

const path = "workspace/workloads/1234/deployments/5678"

func TestDescribe(t *testing.T) {
	logger.New(zapcore.DebugLevel)

	tests := []struct {
		name      string
		response  httpmock.Responder
		format    string
		contains  []string
		expectErr bool
	}{
		{
			name:     "describe a workload deployment",
			response: httpmock.JSONFromFile("./fixtures/response.json"),
			contains: []string{"5678", "SUUPA_DEPLOYMENT", "Current", "Active", "someone@azion.com"},
		},
		{
			name:     "describe a workload deployment as json carries the strategy",
			response: httpmock.JSONFromFile("./fixtures/response.json"),
			format:   "json",
			contains: []string{`"type": "default"`, `"application": 56`, `"firewall": 78`},
		},
		{
			name:      "not found",
			response:  httpmock.StatusStringResponse(http.StatusNotFound, "Not Found"),
			expectErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mock := &httpmock.Registry{}
			mock.Register(httpmock.REST("GET", path), tt.response)

			f, out, _ := testutils.NewFactory(mock)
			f.Flags.Format = tt.format
			cmd := NewCmd(f)
			cmd.SetArgs([]string{"--workload-id", "1234", "--deployment-id", "5678"})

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
		name    string
		answers map[string]string
		err     error
	}{
		{name: "valid ids", answers: map[string]string{msg.AskInputWorkloadID: "1234", msg.AskInputDeploymentID: "5678"}},
		{name: "invalid workload id", answers: map[string]string{msg.AskInputWorkloadID: "abc"}, err: msg.ErrorConvertWorkloadId},
		{name: "invalid deployment id", answers: map[string]string{msg.AskInputWorkloadID: "1234", msg.AskInputDeploymentID: "abc"}, err: msg.ErrorConvertDeploymentId},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mock := &httpmock.Registry{}
			mock.Register(httpmock.REST("GET", path), httpmock.JSONFromFile("./fixtures/response.json"))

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
		})
	}
}
