package function

import (
	"fmt"
	"net/http"
	"testing"

	msg "github.com/aziontech/azion-cli/messages/function"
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
			name:     "describe a function",
			request:  httpmock.REST("GET", "workspace/functions/1337"),
			response: httpmock.JSONFromFile("./fixtures/response.json"),
			args:     []string{"--function-id", "1337"},
			contains: []string{"1337", "SUUPA_FUNCTION", "azion_js", "application", "someone@azion.com"},
			absent:   []string{"Hello World!"},
		},
		{
			name:     "describe a function with its code",
			request:  httpmock.REST("GET", "workspace/functions/1337"),
			response: httpmock.JSONFromFile("./fixtures/response.json"),
			args:     []string{"--function-id", "1337", "--with-code"},
			contains: []string{"SUUPA_FUNCTION", "Code:", "Hello World!"},
		},
		{
			name:     "a vendor's code is not shown",
			request:  httpmock.REST("GET", "workspace/functions/1337"),
			response: httpmock.JSONFromFile("./fixtures/vendor.json"),
			args:     []string{"--function-id", "1337", "--with-code"},
			contains: []string{fmt.Sprintf(msg.DescribeVendorCodeWarning, "Azion")},
			absent:   []string{"secret code"},
		},
		{
			name:     "describe a function as json carries the version",
			request:  httpmock.REST("GET", "workspace/functions/1337"),
			response: httpmock.JSONFromFile("./fixtures/response.json"),
			args:     []string{"--function-id", "1337"},
			format:   "json",
			contains: []string{`"version_id": "F7A2B9C1"`, `"version_state": "draft"`, `"execution_environment": "application"`},
			absent:   []string{`"code"`, "Hello World!"},
		},
		{
			name:     "json carries the code only with --with-code",
			request:  httpmock.REST("GET", "workspace/functions/1337"),
			response: httpmock.JSONFromFile("./fixtures/response.json"),
			args:     []string{"--function-id", "1337", "--with-code"},
			format:   "json",
			contains: []string{`"code"`, "Hello World!"},
		},
		{
			name:     "json never carries a vendor's code",
			request:  httpmock.REST("GET", "workspace/functions/1337"),
			response: httpmock.JSONFromFile("./fixtures/vendor.json"),
			args:     []string{"--function-id", "1337", "--with-code"},
			format:   "json",
			contains: []string{`"vendor": "Azion"`},
			absent:   []string{`"code"`, "secret code"},
		},
		{
			name:      "not found",
			request:   httpmock.REST("GET", "workspace/functions/1234"),
			response:  httpmock.StatusStringResponse(http.StatusNotFound, "Not Found"),
			args:      []string{"--function-id", "1234"},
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
		{name: "invalid id", answer: "abc", err: msg.ErrorConvertFunctionId},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mock := &httpmock.Registry{}
			mock.Register(
				httpmock.REST("GET", "workspace/functions/1337"),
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
