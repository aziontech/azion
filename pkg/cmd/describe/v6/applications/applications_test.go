package applications

import (
	"net/http"
	"testing"

	msg "github.com/aziontech/azion-cli/messages/describe/applications"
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
			name:     "describe an application",
			request:  httpmock.REST("GET", "workspace/applications/1694434702"),
			response: httpmock.JSONFromFile("./fixtures/response.json"),
			args:     []string{"--application-id", "1694434702"},
			contains: []string{"1694434702", "lulu", "someone@azion.com"},
		},
		{
			name:     "describe an application as json carries the version",
			request:  httpmock.REST("GET", "workspace/applications/1694434702"),
			response: httpmock.JSONFromFile("./fixtures/response.json"),
			args:     []string{"--application-id", "1694434702"},
			format:   "json",
			contains: []string{`"version_id": "A32XCE2E"`, `"version_state": "draft"`, `"modules"`},
		},
		{
			name:      "not found",
			request:   httpmock.REST("GET", "workspace/applications/1234"),
			response:  httpmock.StatusStringResponse(http.StatusNotFound, "Not Found"),
			args:      []string{"--application-id", "1234"},
			expectErr: true,
		},
		{
			name:      "no id sent",
			request:   httpmock.REST("GET", "workspace/applications/1234"),
			response:  httpmock.StatusStringResponse(http.StatusNotFound, "Not Found"),
			args:      []string{},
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
		{name: "valid id", answer: "1694434702"},
		{name: "invalid id", answer: "abc", err: msg.ErrorConvertIdApplication},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mock := &httpmock.Registry{}
			mock.Register(
				httpmock.REST("GET", "workspace/applications/1694434702"),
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
