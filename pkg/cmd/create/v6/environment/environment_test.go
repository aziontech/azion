package environment

import (
	"fmt"
	"net/http"
	"os"
	"testing"

	msg "github.com/aziontech/azion-cli/messages/create/environment"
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

	success := fmt.Sprintf(msg.OutputSuccess, 1337) + fmt.Sprintf(msg.OutputVersion, "E7A2B9C1", "draft")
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
			name:    "Create environment with success",
			args:    []string{"--name", "staging", "--deployment-policy", "single_version"},
			payload: map[string]interface{}{"name": "staging", "deployment_policy": "single_version"},
			output:  success,
		},
		{
			name: "Create environment with every flag",
			args: []string{
				"--name", "staging", "--deployment-policy", "versioned_urls", "--description", "Staging site",
				"--log-verbosity", "verbose", "--robots-policy", "noindex",
			},
			payload: map[string]interface{}{
				"name":              "staging",
				"deployment_policy": "versioned_urls",
				"description":       "Staging site",
				"log_verbosity":     "verbose",
				"robots_policy":     "noindex",
			},
			output: success,
		},
		{
			name:    "The deployment policy is taken in any case",
			args:    []string{"--name", "staging", "--deployment-policy", "Single_Version"},
			payload: map[string]interface{}{"name": "staging", "deployment_policy": "single_version"},
			output:  success,
		},
		{
			name:    "Missing inputs are asked for",
			answers: map[string]string{msg.AskInputName: "staging", msg.AskInputDeploymentPolicy: "versioned_urls"},
			payload: map[string]interface{}{"name": "staging", "deployment_policy": "versioned_urls"},
			output:  success,
		},
		{
			name:    "Only the deployment policy is asked for",
			args:    []string{"--name", "staging"},
			answers: map[string]string{msg.AskInputDeploymentPolicy: "single_version"},
			payload: map[string]interface{}{"name": "staging", "deployment_policy": "single_version"},
			output:  success,
		},
		{
			name:    "Error empty name typed",
			answers: map[string]string{msg.AskInputName: ""},
			mock:    none,
			err:     msg.ErrorMandatoryName,
		},
		{
			name: "Error invalid deployment policy",
			args: []string{"--name", "staging", "--deployment-policy", "latest"},
			mock: none,
			err:  msg.ErrorInvalidDeploymentPolicy,
		},
		{
			name: "Create environment from file",
			args: []string{"--file", "./fixtures/create.json"},
			payload: map[string]interface{}{
				"name":              "staging",
				"deployment_policy": "versioned_urls",
				"robots_policy":     "noindex",
				"branch_tracking":   map[string]interface{}{"enabled": true, "mode": "branch_is", "branch_match": "main"},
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
			args: []string{"--name", "staging", "--deployment-policy", "single_version"},
			mock: func() *httpmock.Registry {
				mock := httpmock.Registry{}
				mock.Register(
					httpmock.REST("POST", "environments"),
					httpmock.StatusStringResponse(http.StatusConflict, `{"errors":[{"detail":"An environment with this name already exists"}]}`),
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
						httpmock.REST("POST", "environments"),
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
