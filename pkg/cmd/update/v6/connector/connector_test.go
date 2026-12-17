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

const connectorPath = "workspace/connectors/4312"

func TestUpdate(t *testing.T) {
	logger.New(zapcore.DebugLevel)

	response, err := os.ReadFile("./fixtures/response.json")
	require.NoError(t, err)

	success := fmt.Sprintf(msg.UpdateOutputSuccess, 4312) + fmt.Sprintf(msg.OutputVersion, "C1", "draft")
	types := strings.Join(api.Types, ", ")

	tests := []struct {
		name    string
		args    []string
		answers map[string]string
		// payload is the PATCH body the API must receive; nil means no call.
		payload map[string]interface{}
		output  string
		err     string
	}{
		{
			name:    "only the name, with the type from the flag",
			args:    []string{"--connector-id", "4312", "--type", "http", "--file", "./fixtures/name.json"},
			payload: map[string]interface{}{"type": "http", "name": "renamed"},
			output:  success,
		},
		{
			name: "one attribute, with the type from the file",
			args: []string{"--connector-id", "4312", "--file", "./fixtures/storage.json"},
			payload: map[string]interface{}{
				"type": "storage", "attributes": map[string]interface{}{"prefix": "v2"},
			},
			output: success,
		},
		{
			name: "the file, the type and the ID are asked for",
			answers: map[string]string{
				msg.UpdateAskConnectorFile: "./fixtures/name.json",
				msg.UpdateAskConnectorType: "live_ingest",
				msg.UpdateAskConnectorID:   "4312",
			},
			payload: map[string]interface{}{"type": "live_ingest", "name": "renamed"},
			output:  success,
		},
		{
			name: "error flag and file name different types",
			args: []string{"--connector-id", "4312", "--type", "http", "--file", "./fixtures/storage.json"},
			err:  fmt.Sprintf(msg.ErrorTypeConflict.Error(), "http", "storage"),
		},
		{
			name: "error invalid type",
			args: []string{"--connector-id", "4312", "--type", "ftp", "--file", "./fixtures/name.json"},
			err:  fmt.Sprintf(msg.ErrorInvalidType.Error(), "ftp", types),
		},
		{
			// An empty --type is a type given, and an invalid one: no prompt.
			name: "error empty type in the flag is refused, not asked again",
			args: []string{"--connector-id", "4312", "--type", "", "--file", "./fixtures/name.json"},
			err:  fmt.Sprintf(msg.ErrorInvalidType.Error(), "", types),
		},
		{
			name: "error empty type in the file is refused, not asked again",
			args: []string{"--connector-id", "4312", "--file", "./fixtures/empty_type.json"},
			err:  fmt.Sprintf(msg.ErrorInvalidType.Error(), "", types),
		},
		{
			name: "error empty type in the file is not replaced by the flag",
			args: []string{"--connector-id", "4312", "--type", "http", "--file", "./fixtures/empty_type.json"},
			err:  fmt.Sprintf(msg.ErrorTypeConflict.Error(), "http", ""),
		},
		{
			name: "error file with nothing to update",
			args: []string{"--connector-id", "4312", "--file", "./fixtures/only_type.json"},
			err:  msg.ErrorNoFieldInformed.Error(),
		},
		{
			name:    "the ID comes from the file and is not sent in the body",
			args:    []string{"--file", "./fixtures/with_id.json"},
			payload: map[string]interface{}{"type": "http", "name": "renamed"},
			output:  success,
		},
		{
			// The file names Connector 9999; the PATCH must go to 4312.
			name:    "the ID flag takes precedence over the ID in the file",
			args:    []string{"--connector-id", "4312", "--file", "./fixtures/with_other_id.json"},
			payload: map[string]interface{}{"type": "http", "name": "renamed"},
			output:  success,
		},
		{
			name: "error file with only an ID and a type",
			args: []string{"--file", "./fixtures/id_only.json"},
			err:  msg.ErrorNoFieldInformed.Error(),
		},
		{
			name: "error non-positive ID in the file",
			args: []string{"--type", "http", "--file", "./fixtures/zero_id.json"},
			err:  msg.ErrorInvalidConnectorID.Error(),
		},
		{
			name: "error ID in the file that is not an integer",
			args: []string{"--type", "http", "--file", "./fixtures/text_id.json"},
			err:  msg.ErrorInvalidConnectorID.Error(),
		},
		{
			name: "error attributes of another type",
			args: []string{"--connector-id", "4312", "--type", "live_ingest", "--file", "./fixtures/storage_no_type.json"},
			err:  fmt.Sprintf(msg.ErrorParseConnectorFile.Error(), `json: unknown field "prefix"`, "live_ingest"),
		},
		{
			name: "error file that is not JSON",
			args: []string{"--connector-id", "4312", "--file", "./fixtures/not_json.txt"},
			err:  utils.ErrorUnmarshalReader.Error(),
		},
		{
			name: "error file does not exist",
			args: []string{"--connector-id", "4312", "--file", "./fixtures/no_exist.json"},
			err:  fmt.Sprintf("%s: ./fixtures/no_exist.json", utils.ErrorOpeningFile),
		},
		{
			name: "error non-positive Connector ID",
			args: []string{"--connector-id", "0", "--type", "http", "--file", "./fixtures/name.json"},
			err:  msg.ErrorInvalidConnectorID.Error(),
		},
		{
			name:    "error invalid Connector ID typed",
			args:    []string{"--type", "http", "--file", "./fixtures/name.json"},
			answers: map[string]string{msg.UpdateAskConnectorID: "abc"},
			err:     msg.ErrorInvalidConnectorID.Error(),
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
					httpmock.REST("PATCH", connectorPath),
					httpmock.WithHeader(httpmock.RESTPayload(http.StatusOK, string(response), func(payload map[string]interface{}) {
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
		httpmock.REST("PATCH", connectorPath),
		httpmock.StatusStringResponse(http.StatusNotFound, `{"errors":[{"detail":"Not found."}]}`),
	)
	f, out, _ := testutils.NewFactory(mock)

	cmd := NewCmd(f)
	cmd.SetArgs([]string{"--connector-id", "4312", "--type", "http", "--file", "./fixtures/name.json"})

	require.EqualError(t, cmd.Execute(), fmt.Sprintf(msg.ErrorUpdateConnector.Error(), utils.ErrorNotFound404))
	assert.Empty(t, out.String())
}
