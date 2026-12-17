package connector

import (
	"fmt"
	"net/http"
	"os"
	"strings"
	"testing"

	msg "github.com/aziontech/azion-cli/messages/connector"
	api "github.com/aziontech/azion-cli/pkg/api/v6/connectors"
	"github.com/aziontech/azion-cli/pkg/httpmock"
	"github.com/aziontech/azion-cli/pkg/logger"
	"github.com/aziontech/azion-cli/pkg/testutils"
	"github.com/aziontech/azion-cli/utils"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap/zapcore"
)

func TestCreate(t *testing.T) {
	logger.New(zapcore.DebugLevel)

	response, err := os.ReadFile("./fixtures/response.json")
	require.NoError(t, err)

	success := fmt.Sprintf(msg.CreateOutputSuccess, 4312) + fmt.Sprintf(msg.OutputVersion, "C1", "draft")
	httpPayload := map[string]interface{}{
		"name": "origin", "type": "http",
		"attributes": map[string]interface{}{
			"addresses": []interface{}{map[string]interface{}{"address": "example.com", "https_port": float64(8443)}},
		},
	}
	storagePayload := map[string]interface{}{
		"name": "assets", "type": "storage",
		"attributes": map[string]interface{}{"bucket": "assets", "prefix": "v1"},
	}
	types := strings.Join(api.Types, ", ")

	tests := []struct {
		name    string
		args    []string
		answers map[string]string
		// payload is the body the API must receive; nil means no call at all.
		payload map[string]interface{}
		output  string
		err     string
	}{
		{
			name:    "the type comes from the file",
			args:    []string{"--file", "./fixtures/http.json"},
			payload: httpPayload,
			output:  success,
		},
		{
			name:    "the type comes from the flag",
			args:    []string{"--file", "./fixtures/storage_no_type.json", "--type", "storage"},
			payload: storagePayload,
			output:  success,
		},
		{
			name:    "flag and file name the same type",
			args:    []string{"--file", "./fixtures/http.json", "--type", "http"},
			payload: httpPayload,
			output:  success,
		},
		{
			name:    "the file and the type are asked for",
			answers: map[string]string{msg.CreateAskConnectorFile: "./fixtures/storage_no_type.json", msg.CreateAskConnectorType: "storage"},
			payload: storagePayload,
			output:  success,
		},
		{
			name: "error flag and file name different types",
			args: []string{"--file", "./fixtures/http.json", "--type", "storage"},
			err:  fmt.Sprintf(msg.ErrorTypeConflict.Error(), "storage", "http"),
		},
		{
			name: "error invalid type in the flag",
			args: []string{"--file", "./fixtures/storage_no_type.json", "--type", "ftp"},
			err:  fmt.Sprintf(msg.ErrorInvalidType.Error(), "ftp", types),
		},
		{
			name: "error invalid type in the file",
			args: []string{"--file", "./fixtures/invalid_type.json"},
			err:  fmt.Sprintf(msg.ErrorInvalidType.Error(), "ftp", types),
		},
		{
			name:    "error invalid type typed",
			args:    []string{"--file", "./fixtures/storage_no_type.json"},
			answers: map[string]string{msg.CreateAskConnectorType: ""},
			err:     fmt.Sprintf(msg.ErrorInvalidType.Error(), "", types),
		},
		{
			// An empty --type is a type given, and an invalid one: no prompt.
			name: "error empty type in the flag is refused, not asked again",
			args: []string{"--file", "./fixtures/storage_no_type.json", "--type", ""},
			err:  fmt.Sprintf(msg.ErrorInvalidType.Error(), "", types),
		},
		{
			// An empty "type" is a type given, and an invalid one: it is
			// neither asked again nor replaced by the flag.
			name: "error empty type in the file is refused, not asked again",
			args: []string{"--file", "./fixtures/empty_type.json"},
			err:  fmt.Sprintf(msg.ErrorInvalidType.Error(), "", types),
		},
		{
			name: "error empty type in the file is not replaced by the flag",
			args: []string{"--file", "./fixtures/empty_type.json", "--type", "storage"},
			err:  fmt.Sprintf(msg.ErrorTypeConflict.Error(), "storage", ""),
		},
		{
			name: "error attributes of another type",
			args: []string{"--file", "./fixtures/storage_no_type.json", "--type", "http"},
			err:  fmt.Sprintf(msg.ErrorParseConnectorFile.Error(), "no value given for required property addresses", "http"),
		},
		{
			name: "error missing name",
			args: []string{"--file", "./fixtures/no_name.json"},
			err:  fmt.Sprintf(msg.ErrorParseConnectorFile.Error(), "no value given for required property name", "storage"),
		},
		{
			name: "error a field the request does not have is refused, not dropped",
			args: []string{"--file", "./fixtures/unknown_nested_field.json"},
			err:  fmt.Sprintf(msg.ErrorParseConnectorFile.Error(), `the field "attributes.region" cannot be sent in a "storage" Connector request`, "storage"),
		},
		{
			name: "error file with a second JSON value is refused whole",
			args: []string{"--file", "./fixtures/two_objects.json"},
			err:  utils.ErrorUnmarshalReader.Error(),
		},
		{
			name: "error file that is not JSON",
			args: []string{"--file", "./fixtures/not_json.txt"},
			err:  utils.ErrorUnmarshalReader.Error(),
		},
		{
			name: "error file does not exist",
			args: []string{"--file", "./fixtures/no_exist.json"},
			err:  fmt.Sprintf("%s: ./fixtures/no_exist.json", utils.ErrorOpeningFile),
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

			mock := &httpmock.Registry{}
			if tt.payload != nil {
				mock.Register(
					httpmock.REST("POST", "workspace/connectors"),
					httpmock.WithHeader(httpmock.RESTPayload(http.StatusCreated, string(response), func(payload map[string]interface{}) {
						assert.Equal(t, tt.payload, payload)
					}), "Content-Type", "application/json"),
				)
			}

			f, out, _ := testutils.NewFactory(mock)
			cmd := NewCmd(f)
			cmd.SetArgs(tt.args)

			err := cmd.Execute()

			if tt.err != "" {
				require.EqualError(t, err, tt.err)
			} else {
				require.NoError(t, err)
			}
			assert.Equal(t, tt.output, out.String())
			mock.Verify(t)
		})
	}
}

func TestAPIErrorIsReported(t *testing.T) {
	logger.New(zapcore.DebugLevel)

	mock := &httpmock.Registry{}
	mock.Register(
		httpmock.REST("POST", "workspace/connectors"),
		httpmock.StatusStringResponse(http.StatusNotFound, `{"errors":[{"detail":"Not found."}]}`),
	)
	f, out, _ := testutils.NewFactory(mock)

	cmd := NewCmd(f)
	cmd.SetArgs([]string{"--file", "./fixtures/http.json"})

	require.EqualError(t, cmd.Execute(), fmt.Sprintf(msg.ErrorCreateConnector.Error(), utils.ErrorNotFound404))
	assert.Empty(t, out.String())
}
