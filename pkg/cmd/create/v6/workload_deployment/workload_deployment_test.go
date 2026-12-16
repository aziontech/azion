package workloaddeployment

import (
	"fmt"
	"net/http"
	"os"
	"testing"

	msg "github.com/aziontech/azion-cli/messages/create/workload_deployment"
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

	success := fmt.Sprintf(msg.OutputSuccess, 5678)
	strategy := func(attributes map[string]interface{}) map[string]interface{} {
		return map[string]interface{}{"type": "default", "attributes": attributes}
	}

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
			name: "Create workload deployment with success",
			args: []string{"--workload-id", "1234", "--name", "SUUPA_DEPLOYMENT", "--application-id", "56"},
			payload: map[string]interface{}{
				"name":     "SUUPA_DEPLOYMENT",
				"strategy": strategy(map[string]interface{}{"application": float64(56)}),
			},
			output: success,
		},
		{
			name: "Create workload deployment with every flag",
			args: []string{
				"--workload-id", "1234", "--name", "SUUPA_DEPLOYMENT", "--application-id", "56",
				"--firewall-id", "78", "--custom-page", "90", "--active", "true", "--current", "true",
			},
			payload: map[string]interface{}{
				"name": "SUUPA_DEPLOYMENT",
				"strategy": strategy(map[string]interface{}{
					"application": float64(56), "firewall": float64(78), "custom_page": float64(90),
				}),
				"active":  true,
				"current": true,
			},
			output: success,
		},
		{
			name: "false is sent, not dropped",
			args: []string{"--workload-id", "1234", "--name", "SUUPA_DEPLOYMENT", "--application-id", "56", "--active", "false"},
			payload: map[string]interface{}{
				"name":     "SUUPA_DEPLOYMENT",
				"strategy": strategy(map[string]interface{}{"application": float64(56)}),
				"active":   false,
			},
			output: success,
		},
		{
			name: "Missing inputs are asked for",
			args: []string{},
			answers: map[string]string{
				msg.AskInputWorkloadID: "1234", msg.AskInputName: "SUUPA_DEPLOYMENT", msg.AskInputApplicationID: "56",
			},
			payload: map[string]interface{}{
				"name":     "SUUPA_DEPLOYMENT",
				"strategy": strategy(map[string]interface{}{"application": float64(56)}),
			},
			output: success,
		},
		{
			name: "Create workload deployment from file",
			args: []string{"--workload-id", "1234", "--file", "./fixtures/create.json"},
			payload: map[string]interface{}{
				"name":     "SUUPA_DEPLOYMENT",
				"current":  true,
				"strategy": strategy(map[string]interface{}{"application": float64(56), "firewall": float64(78)}),
			},
			output: success,
		},
		{
			name:    "The Workload ID is asked for with a file",
			args:    []string{"--file", "./fixtures/create.json"},
			answers: map[string]string{msg.AskInputWorkloadID: "1234"},
			payload: map[string]interface{}{
				"name":     "SUUPA_DEPLOYMENT",
				"current":  true,
				"strategy": strategy(map[string]interface{}{"application": float64(56), "firewall": float64(78)}),
			},
			output: success,
		},
		{
			name:    "Error empty Application ID typed",
			args:    []string{"--workload-id", "1234", "--name", "SUUPA_DEPLOYMENT"},
			answers: map[string]string{msg.AskInputApplicationID: ""},
			mock:    func() *httpmock.Registry { return &httpmock.Registry{} },
			err:     msg.ErrorMandatoryCreateFlags,
		},
		{
			name: "Error invalid Workload ID",
			args: []string{"--workload-id", "abc", "--name", "SUUPA_DEPLOYMENT", "--application-id", "56"},
			mock: func() *httpmock.Registry { return &httpmock.Registry{} },
			err:  msg.ErrorConvertWorkloadID,
		},
		{
			name: "Error non-positive Application ID",
			args: []string{"--workload-id", "1234", "--name", "SUUPA_DEPLOYMENT", "--application-id", "0"},
			mock: func() *httpmock.Registry { return &httpmock.Registry{} },
			err:  msg.ErrorConvertApplicationID,
		},
		{
			name: "Error file json does not exist",
			args: []string{"--workload-id", "1234", "--file", "./fixtures/no_exist.json"},
			mock: func() *httpmock.Registry { return &httpmock.Registry{} },
			err:  utils.ErrorUnmarshalReader,
		},
		{
			name: "Error invalid boolean",
			args: []string{"--workload-id", "1234", "--name", "SUUPA_DEPLOYMENT", "--application-id", "56", "--current", "yes please"},
			mock: func() *httpmock.Registry { return &httpmock.Registry{} },
			err:  utils.ErrorConvertingStringToBool,
		},
		{
			name: "Error name in use",
			args: []string{"--workload-id", "1234", "--name", "SUUPA_DEPLOYMENT", "--application-id", "56"},
			mock: func() *httpmock.Registry {
				mock := httpmock.Registry{}
				mock.Register(
					httpmock.REST("POST", "workspace/workloads/1234/deployments"),
					httpmock.StatusStringResponse(http.StatusConflict, `{"errors":[{"detail":"A deployment with this name already exists"}]}`),
				)
				return &mock
			},
			err: fmt.Errorf(msg.ErrorCreateWorkloadDeployment.Error(), utils.ErrorNameInUse),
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
						httpmock.REST("POST", "workspace/workloads/1234/deployments"),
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
