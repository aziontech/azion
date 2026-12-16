package connector

import (
	"fmt"
	"net/http"
	"testing"

	msg "github.com/aziontech/azion-cli/messages/connector"
	"github.com/aziontech/azion-cli/pkg/httpmock"
	"github.com/aziontech/azion-cli/pkg/logger"
	"github.com/aziontech/azion-cli/pkg/testutils"
	"github.com/aziontech/azion-cli/utils"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap/zapcore"
)

const describePath = "workspace/connectors/4312"

func TestDescribe(t *testing.T) {
	logger.New(zapcore.DebugLevel)

	tests := []struct {
		name     string
		response httpmock.Responder
		args     []string
		answers  map[string]string
		format   string
		contains []string
		err      string
	}{
		{
			name:     "describe a storage connector",
			response: httpmock.JSONFromFile("./fixtures/response.json"),
			args:     []string{"--connector-id", "4312"},
			contains: []string{"4312", "assets", "Type", "storage", "Attributes", `"bucket":"assets"`, `"prefix":"v1"`, "dev@example.com", "Product Version"},
		},
		{
			name:     "describe as json carries the attributes and the version",
			response: httpmock.JSONFromFile("./fixtures/response.json"),
			args:     []string{"--connector-id", "4312"},
			format:   "json",
			contains: []string{`"id": 4312`, `"type": "storage"`, `"bucket": "assets"`, `"version_state": "draft"`},
		},
		{
			name:     "the ID is asked for",
			response: httpmock.JSONFromFile("./fixtures/response.json"),
			answers:  map[string]string{msg.AskConnectorID: "4312"},
			contains: []string{"4312", "assets"},
		},
		{
			name:    "invalid ID typed",
			answers: map[string]string{msg.AskConnectorID: "abc"},
			err:     msg.ErrorInvalidConnectorID.Error(),
		},
		{
			name: "non-positive ID is refused before calling the API",
			args: []string{"--connector-id", "0"},
			err:  msg.ErrorInvalidConnectorID.Error(),
		},
		{
			name:     "not found",
			response: httpmock.StatusStringResponse(http.StatusNotFound, `{"errors":[{"detail":"Not found."}]}`),
			args:     []string{"--connector-id", "4312"},
			err:      fmt.Sprintf(msg.ErrorGetConnector.Error(), utils.ErrorNotFound404),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mock := &httpmock.Registry{}
			if tt.response != nil {
				mock.Register(httpmock.REST("GET", describePath), tt.response)
			}

			f, out, _ := testutils.NewFactory(mock)
			f.Flags.Format = tt.format
			describeCmd := NewDescribeCmd(f)
			describeCmd.AskInput = func(prompt string) (string, error) {
				answer, ok := tt.answers[prompt]
				if !ok {
					t.Errorf("unexpected prompt %q", prompt)
				}
				return answer, nil
			}
			cmd := NewCobraCmd(describeCmd, f)
			cmd.SetArgs(tt.args)

			err := cmd.Execute()

			if tt.err != "" {
				require.EqualError(t, err, tt.err)
			} else {
				require.NoError(t, err)
			}
			for _, want := range tt.contains {
				assert.Contains(t, out.String(), want)
			}
			mock.Verify(t)
		})
	}
}
