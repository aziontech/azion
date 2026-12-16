package deployment

import (
	"fmt"
	"net/http"
	"os"
	"testing"

	msg "github.com/aziontech/azion-cli/messages/create/deployment"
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

	success := fmt.Sprintf(msg.OutputSuccess, 1337) + fmt.Sprintf(msg.OutputVersion, "D7A2B9C1", "draft")
	none := func() *httpmock.Registry { return &httpmock.Registry{} }

	tests := []struct {
		name    string
		args    []string
		mock    func() *httpmock.Registry
		answers map[string]string
		payload map[string]interface{}
		output  string
		err     error
	}{
		{
			name:    "Create deployment with success",
			args:    []string{"--name", "SUUPA_DEPLOYMENT", "--binding-policy", "FLEXIBLE"},
			payload: map[string]interface{}{"name": "SUUPA_DEPLOYMENT", "binding_policy": "FLEXIBLE"},
			output:  success,
		},
		{
			name: "Create deployment with every flag",
			args: []string{
				"--name", "SUUPA_DEPLOYMENT", "--binding-policy", "STRICT",
				"--deployment-policy", "versioned_urls", "--description", "Main site",
			},
			payload: map[string]interface{}{
				"name":              "SUUPA_DEPLOYMENT",
				"binding_policy":    "STRICT",
				"deployment_policy": "versioned_urls",
				"description":       "Main site",
			},
			output: success,
		},
		{
			name:    "The binding policy is taken in any case",
			args:    []string{"--name", "SUUPA_DEPLOYMENT", "--binding-policy", "flexible"},
			payload: map[string]interface{}{"name": "SUUPA_DEPLOYMENT", "binding_policy": "FLEXIBLE"},
			output:  success,
		},
		{
			name:    "Missing inputs are asked for",
			answers: map[string]string{msg.AskInputName: "SUUPA_DEPLOYMENT", msg.AskInputBindingPolicy: "STRICT"},
			payload: map[string]interface{}{"name": "SUUPA_DEPLOYMENT", "binding_policy": "STRICT"},
			output:  success,
		},
		{
			name:    "Only the binding policy is asked for",
			args:    []string{"--name", "SUUPA_DEPLOYMENT"},
			answers: map[string]string{msg.AskInputBindingPolicy: "FLEXIBLE"},
			payload: map[string]interface{}{"name": "SUUPA_DEPLOYMENT", "binding_policy": "FLEXIBLE"},
			output:  success,
		},
		{
			name:    "Error empty name typed",
			answers: map[string]string{msg.AskInputName: ""},
			mock:    none,
			err:     msg.ErrorMandatoryName,
		},
		{
			name: "Error invalid binding policy",
			args: []string{"--name", "SUUPA_DEPLOYMENT", "--binding-policy", "LOOSE"},
			mock: none,
			err:  msg.ErrorInvalidBindingPolicy,
		},
		{
			name: "Create deployment from file",
			args: []string{"--file", "./fixtures/create.json"},
			payload: map[string]interface{}{
				"name":              "SUUPA_DEPLOYMENT",
				"binding_policy":    "STRICT",
				"deployment_policy": "versioned_urls",
				"strategy_defaults": map[string]interface{}{
					"skew_protection": map[string]interface{}{"enabled": true, "default_ttl_seconds": float64(300)},
				},
			},
			output: success,
		},
		{
			name: "Error file with a setting flag",
			args: []string{"--file", "./fixtures/create.json", "--name", "other"},
			mock: none,
			err:  fmt.Errorf(msg.ErrorFileWithSettingFlag.Error(), "name"),
		},
		{
			name: "Error file without a required field",
			args: []string{"--file", "./fixtures/no_name.json"},
			mock: none,
			err:  utils.ErrorUnmarshalReader,
		},
		{
			name: "Error file json does not exist",
			args: []string{"--file", "./fixtures/no_exist.json"},
			mock: none,
			err:  utils.ErrorUnmarshalReader,
		},
		{
			name: "Error name in use",
			args: []string{"--name", "SUUPA_DEPLOYMENT", "--binding-policy", "FLEXIBLE"},
			mock: func() *httpmock.Registry {
				mock := httpmock.Registry{}
				mock.Register(
					httpmock.REST("POST", "deployments"),
					httpmock.StatusStringResponse(http.StatusConflict, `{"errors":[{"detail":"A deployment with this name already exists"}]}`),
				)
				return &mock
			},
			err: fmt.Errorf(msg.ErrorCreate.Error(), utils.ErrorNameInUse),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Every prompt must have an answer: an unexpected one fails.
			askInput = func(prompt string) (string, error) {
				answer, ok := tt.answers[prompt]
				if !ok {
					t.Errorf("unexpected prompt %q", prompt)
				}
				return answer, nil
			}
			t.Cleanup(func() { askInput = utils.AskInput })

			mock := tt.mock
			if tt.payload != nil {
				mock = func() *httpmock.Registry {
					mock := httpmock.Registry{}
					mock.Register(
						httpmock.REST("POST", "deployments"),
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
			case err != nil:
				t.Errorf("Unexpected error: %v", err)
			}

			assert.Equal(t, tt.output, out.String())
		})
	}
}
