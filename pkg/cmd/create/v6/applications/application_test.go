package applications

import (
	"fmt"
	"net/http"
	"os"
	"testing"

	msg "github.com/aziontech/azion-cli/messages/create/application"
	"github.com/aziontech/azion-cli/pkg/httpmock"
	"github.com/aziontech/azion-cli/pkg/logger"
	"github.com/aziontech/azion-cli/pkg/testutils"
	"github.com/aziontech/azion-cli/utils"
	"github.com/stretchr/testify/assert"
	"go.uber.org/zap/zapcore"
)

func TestNewCmd(t *testing.T) {
	logger.New(zapcore.DebugLevel)

	response, err := os.ReadFile("./fixtures/response.json")
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name    string
		args    []string
		mock    func() *httpmock.Registry
		payload map[string]interface{}
		output  string
		err     error
	}{
		{
			name: "Create application with success",
			args: []string{"--name", "lulu"},
			mock: func() *httpmock.Registry {
				mock := httpmock.Registry{}
				mock.Register(
					httpmock.REST("POST", "workspace/applications"),
					httpmock.JSONFromFile("./fixtures/response.json"),
				)
				return &mock
			},
			output: fmt.Sprintf(msg.OutputSuccess, 1694434702) + fmt.Sprintf(msg.OutputVersion, "A32XCE2E", "draft"),
		},
		{
			name: "Create application with modules and debug",
			args: []string{"--name", "lulu", "--cache", "true", "--function", "true", "--image-processor", "false", "--debug-enabled", "true"},
			payload: map[string]interface{}{
				"name":  "lulu",
				"debug": true,
				"modules": map[string]interface{}{
					"cache":           map[string]interface{}{"enabled": true},
					"functions":       map[string]interface{}{"enabled": true},
					"image_processor": map[string]interface{}{"enabled": false},
				},
			},
			output: fmt.Sprintf(msg.OutputSuccess, 1694434702) + fmt.Sprintf(msg.OutputVersion, "A32XCE2E", "draft"),
		},
		{
			name: "Create application from file",
			args: []string{"--file", "./fixtures/create.json"},
			payload: map[string]interface{}{
				"name":    "lulu",
				"debug":   false,
				"modules": map[string]interface{}{"functions": map[string]interface{}{"enabled": true}},
			},
			output: fmt.Sprintf(msg.OutputSuccess, 1694434702) + fmt.Sprintf(msg.OutputVersion, "A32XCE2E", "draft"),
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
			name: "Error invalid boolean",
			args: []string{"--name", "lulu", "--function", "maybe"},
			mock: func() *httpmock.Registry {
				return &httpmock.Registry{}
			},
			err: utils.ErrorConvertingStringToBool,
		},
		{
			name: "Error empty boolean is refused, not skipped",
			args: []string{"--name", "lulu", "--cache", ""},
			mock: func() *httpmock.Registry {
				return &httpmock.Registry{}
			},
			err: utils.ErrorConvertingStringToBool,
		},
		{
			name: "Error name in use",
			args: []string{"--name", "lulu"},
			mock: func() *httpmock.Registry {
				mock := httpmock.Registry{}
				mock.Register(
					httpmock.REST("POST", "workspace/applications"),
					httpmock.StatusStringResponse(http.StatusConflict, `{"errors":[{"detail":"An application with this name already exists"}]}`),
				)
				return &mock
			},
			err: fmt.Errorf(msg.ErrorCreate.Error(), utils.ErrorNameInUse),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mock := tt.mock
			if tt.payload != nil {
				mock = func() *httpmock.Registry {
					mock := httpmock.Registry{}
					mock.Register(
						httpmock.REST("POST", "workspace/applications"),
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

			if tt.err != nil {
				if err == nil {
					t.Errorf("Expected error but got none")
				} else if err.Error() != tt.err.Error() {
					t.Errorf("Executec() err = %v, \nexpected %v", err, tt.err)
				}
			} else if err != nil {
				t.Errorf("Unexpected error: %v", err)
			}

			assert.Equal(t, tt.output, out.String())
		})
	}
}
