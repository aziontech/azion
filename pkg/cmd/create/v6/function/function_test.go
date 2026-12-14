package function

import (
	"fmt"
	"net/http"
	"os"
	"testing"

	msg "github.com/aziontech/azion-cli/messages/function"
	"github.com/aziontech/azion-cli/pkg/httpmock"
	"github.com/aziontech/azion-cli/pkg/logger"
	"github.com/aziontech/azion-cli/pkg/testutils"
	"github.com/aziontech/azion-cli/utils"
	"github.com/stretchr/testify/assert"
	"go.uber.org/zap/zapcore"
)

const code = "async function handleRequest(request) {\n  return new Response(\"Hello World!\");\n}\n"

func TestNewCmd(t *testing.T) {
	logger.New(zapcore.DebugLevel)

	response, err := os.ReadFile("./fixtures/response.json")
	if err != nil {
		t.Fatal(err)
	}

	success := fmt.Sprintf(msg.CreateOutputSuccess, 1337) + fmt.Sprintf(msg.OutputVersion, "F7A2B9C1", "draft")

	tests := []struct {
		name     string
		args     []string
		mock     func() *httpmock.Registry
		payload  map[string]interface{}
		output   string
		err      error
		contains string
	}{
		{
			name: "Create function with success",
			args: []string{"--name", "SUUPA_FUNCTION", "--code", "./fixtures/code.js"},
			payload: map[string]interface{}{
				"name": "SUUPA_FUNCTION",
				"code": code,
			},
			output: success,
		},
		{
			name: "Create function with every flag",
			args: []string{
				"--name", "SUUPA_FUNCTION", "--code", "./fixtures/code.js", "--args", "./fixtures/args.json",
				"--execution-environment", "firewall", "--runtime", "azion_js",
			},
			payload: map[string]interface{}{
				"name":                  "SUUPA_FUNCTION",
				"code":                  code,
				"default_args":          map[string]interface{}{"key": "value"},
				"execution_environment": "firewall",
				"runtime":               "azion_js",
			},
			output: success,
		},
		{
			name: "Create function from file",
			args: []string{"--file", "./fixtures/create.json"},
			payload: map[string]interface{}{
				"name":                  "SUUPA_FUNCTION",
				"code":                  code,
				"default_args":          map[string]interface{}{"key": "value"},
				"execution_environment": "firewall",
			},
			output: success,
		},
		{
			name: "Error file json does not exist",
			args: []string{"--file", "./fixtures/no_exist.json"},
			mock: func() *httpmock.Registry {
				return &httpmock.Registry{}
			},
			err: utils.ErrorUnmarshalReader,
		},
		{
			name: "Error code file does not exist",
			args: []string{"--name", "SUUPA_FUNCTION", "--code", "./fixtures/no_exist.js"},
			mock: func() *httpmock.Registry {
				return &httpmock.Registry{}
			},
			contains: msg.ErrorCodeFlag.Error(),
		},
		{
			name: "Error args file is not valid JSON",
			args: []string{"--name", "SUUPA_FUNCTION", "--code", "./fixtures/code.js", "--args", "./fixtures/invalid_args.json"},
			mock: func() *httpmock.Registry {
				return &httpmock.Registry{}
			},
			contains: msg.ErrorParseArgs.Error(),
		},
		{
			name: "Error args file does not exist",
			args: []string{"--name", "SUUPA_FUNCTION", "--code", "./fixtures/code.js", "--args", "./fixtures/no_exist.json"},
			mock: func() *httpmock.Registry {
				return &httpmock.Registry{}
			},
			contains: msg.ErrorArgsFlag.Error(),
		},
		{
			name: "Error name in use",
			args: []string{"--name", "SUUPA_FUNCTION", "--code", "./fixtures/code.js"},
			mock: func() *httpmock.Registry {
				mock := httpmock.Registry{}
				mock.Register(
					httpmock.REST("POST", "workspace/functions"),
					httpmock.StatusStringResponse(http.StatusConflict, `{"errors":[{"detail":"A function with this name already exists"}]}`),
				)
				return &mock
			},
			err: fmt.Errorf(msg.ErrorCreateFunction.Error(), utils.ErrorNameInUse),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mock := tt.mock
			if tt.payload != nil {
				mock = func() *httpmock.Registry {
					mock := httpmock.Registry{}
					mock.Register(
						httpmock.REST("POST", "workspace/functions"),
						httpmock.WithHeader(httpmock.RESTPayload(http.StatusCreated, string(response), func(payload map[string]interface{}) {
							assert.Equal(t, tt.payload, payload)
						}), "Content-Type", "application/json"),
					)
					return &mock
				}
			}
			f, out, _ := testutils.NewFactory(mock())

			cmd := NewCmd(f)
			cmd.SetArgs(tt.args)
			_, err := cmd.ExecuteC()

			switch {
			case tt.err != nil:
				if err == nil {
					t.Errorf("Expected error but got none")
				} else if err.Error() != tt.err.Error() {
					t.Errorf("Executec() err = %v, \nexpected %v", err, tt.err)
				}
			case tt.contains != "":
				assert.ErrorContains(t, err, tt.contains)
			case err != nil:
				t.Errorf("Unexpected error: %v", err)
			}

			assert.Equal(t, tt.output, out.String())
		})
	}
}
