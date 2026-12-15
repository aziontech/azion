package workload

import (
	"fmt"
	"net/http"
	"os"
	"testing"

	msg "github.com/aziontech/azion-cli/messages/create/workloads"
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

	success := fmt.Sprintf(msg.OutputSuccess, 1337) + fmt.Sprintf(msg.OutputVersion, "W7A2B9C1", "draft")

	tests := []struct {
		name     string
		args     []string
		mock     func() *httpmock.Registry
		answers  map[string]string
		payload  map[string]interface{}
		output   string
		err      error
		contains string
	}{
		{
			name: "Create workload with success",
			args: []string{"--name", "SUUPA_WORKLOAD", "--environment-id", "12", "--deployment-id", "34"},
			payload: map[string]interface{}{
				"name": "SUUPA_WORKLOAD",
				"bindings": []interface{}{map[string]interface{}{
					"environment_id": float64(12),
					"deployment_id":  float64(34),
				}},
			},
			output: success,
		},
		{
			name: "Create workload with every flag",
			args: []string{
				"--name", "SUUPA_WORKLOAD", "--environment-id", "12", "--deployment-id", "34",
				"--domains", "www.example.com, example.com", "--infrastructure", "2", "--workload-domain-allow-access", "true",
			},
			payload: map[string]interface{}{
				"name": "SUUPA_WORKLOAD",
				"bindings": []interface{}{map[string]interface{}{
					"environment_id": float64(12),
					"deployment_id":  float64(34),
					"domains": []interface{}{
						map[string]interface{}{"domain": "www.example.com"},
						map[string]interface{}{"domain": "example.com"},
					},
				}},
				"infrastructure":               float64(2),
				"workload_domain_allow_access": true,
			},
			output: success,
		},
		{
			name: "false is sent, not dropped",
			args: []string{"--name", "SUUPA_WORKLOAD", "--environment-id", "12", "--deployment-id", "34", "--workload-domain-allow-access", "false"},
			payload: map[string]interface{}{
				"name": "SUUPA_WORKLOAD",
				"bindings": []interface{}{map[string]interface{}{
					"environment_id": float64(12),
					"deployment_id":  float64(34),
				}},
				"workload_domain_allow_access": false,
			},
			output: success,
		},
		{
			name:    "Missing inputs are asked for",
			args:    []string{},
			answers: map[string]string{msg.AskInputName: "SUUPA_WORKLOAD", msg.AskInputEnvironmentID: "12", msg.AskInputDeploymentID: "34"},
			payload: map[string]interface{}{
				"name": "SUUPA_WORKLOAD",
				"bindings": []interface{}{map[string]interface{}{
					"environment_id": float64(12),
					"deployment_id":  float64(34),
				}},
			},
			output: success,
		},
		{
			name:    "Only the missing ID is asked for",
			args:    []string{"--name", "SUUPA_WORKLOAD", "--environment-id", "12"},
			answers: map[string]string{msg.AskInputDeploymentID: "34"},
			payload: map[string]interface{}{
				"name": "SUUPA_WORKLOAD",
				"bindings": []interface{}{map[string]interface{}{
					"environment_id": float64(12),
					"deployment_id":  float64(34),
				}},
			},
			output: success,
		},
		{
			name:    "Error empty Deployment ID typed",
			args:    []string{"--name", "SUUPA_WORKLOAD", "--environment-id", "12"},
			answers: map[string]string{msg.AskInputDeploymentID: ""},
			mock:    func() *httpmock.Registry { return &httpmock.Registry{} },
			err:     msg.ErrorMandatoryCreateFlags,
		},
		{
			name: "Error invalid Environment ID",
			args: []string{"--name", "SUUPA_WORKLOAD", "--environment-id", "abc", "--deployment-id", "34"},
			mock: func() *httpmock.Registry { return &httpmock.Registry{} },
			err:  msg.ErrorConvertEnvironmentID,
		},
		{
			name: "Error non-positive Deployment ID",
			args: []string{"--name", "SUUPA_WORKLOAD", "--environment-id", "12", "--deployment-id", "0"},
			mock: func() *httpmock.Registry { return &httpmock.Registry{} },
			err:  msg.ErrorConvertDeploymentID,
		},
		{
			name: "Create workload from file",
			args: []string{"--file", "./fixtures/create.json"},
			payload: map[string]interface{}{
				"name":           "SUUPA_WORKLOAD",
				"infrastructure": float64(2),
				"tls":            map[string]interface{}{"minimum_version": "tls_1_2"},
				"bindings": []interface{}{map[string]interface{}{
					"environment_id": float64(7),
					"deployment_id":  float64(9),
					"domains":        []interface{}{map[string]interface{}{"domain": "www.example.com"}},
				}},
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
			name: "Error invalid boolean",
			args: []string{"--name", "SUUPA_WORKLOAD", "--environment-id", "12", "--deployment-id", "34", "--workload-domain-allow-access", "yes please"},
			mock: func() *httpmock.Registry {
				return &httpmock.Registry{}
			},
			err: utils.ErrorConvertingStringToBool,
		},
		{
			name: "Error name in use",
			args: []string{"--name", "SUUPA_WORKLOAD", "--environment-id", "12", "--deployment-id", "34"},
			mock: func() *httpmock.Registry {
				mock := httpmock.Registry{}
				mock.Register(
					httpmock.REST("POST", "workspace/workloads"),
					httpmock.StatusStringResponse(http.StatusConflict, `{"errors":[{"detail":"A workload with this name already exists"}]}`),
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
						httpmock.REST("POST", "workspace/workloads"),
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
