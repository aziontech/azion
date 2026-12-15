package workload

import (
	"net/http"
	"testing"

	msg "github.com/aziontech/azion-cli/messages/describe/workloads"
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
		absent    []string
		expectErr bool
	}{
		{
			name:     "describe a workload",
			request:  httpmock.REST("GET", "workspace/workloads/1337"),
			response: httpmock.JSONFromFile("./fixtures/response.json"),
			args:     []string{"--workload-id", "1337"},
			contains: []string{"1337", "SUUPA_WORKLOAD", "a1b2c3d4e5.map.azionedge.net", "someone@azion.com", "Workload Domain Allow Access"},
		},
		{
			name:     "describe a workload as json carries the nested settings and the version",
			request:  httpmock.REST("GET", "workspace/workloads/1337"),
			response: httpmock.JSONFromFile("./fixtures/response.json"),
			args:     []string{"--workload-id", "1337"},
			format:   "json",
			contains: []string{
				`"version_id": "W7A2B9C1"`, `"version_state": "draft"`,
				`"environment_id": 7`, `"domain": "www.example.com"`, `"minimum_version": "tls_1_2"`,
			},
		},
		{
			name:      "not found",
			request:   httpmock.REST("GET", "workspace/workloads/1234"),
			response:  httpmock.StatusStringResponse(http.StatusNotFound, "Not Found"),
			args:      []string{"--workload-id", "1234"},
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
			for _, notWant := range tt.absent {
				assert.NotContains(t, out.String(), notWant)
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
		{name: "invalid id", answer: "abc", err: msg.ErrorConvertWorkloadId},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mock := &httpmock.Registry{}
			mock.Register(
				httpmock.REST("GET", "workspace/workloads/1337"),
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
