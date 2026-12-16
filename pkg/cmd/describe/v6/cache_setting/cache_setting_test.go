package cachesetting

import (
	"fmt"
	"net/http"
	"testing"

	msg "github.com/aziontech/azion-cli/messages/cache_setting"
	"github.com/aziontech/azion-cli/pkg/httpmock"
	"github.com/aziontech/azion-cli/pkg/logger"
	"github.com/aziontech/azion-cli/pkg/testutils"
	"github.com/aziontech/azion-cli/utils"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap/zapcore"
)

const describePath = "workspace/applications/42/cache_settings/107313"

func TestDescribe(t *testing.T) {
	logger.New(zapcore.DebugLevel)

	tests := []struct {
		name     string
		response httpmock.Responder
		args     []string
		format   string
		contains []string
		err      string
	}{
		{
			name:     "describe a cache setting",
			response: httpmock.JSONFromFile("./fixtures/response.json"),
			args:     []string{"--application-id", "42", "--cache-setting-id", "107313"},
			contains: []string{"107313", "phototypesetting", "Browser Cache", "Modules", `"behavior":"honor"`, `"cache_vary_by_method":["post"]`},
		},
		{
			name:     "describe as json carries the nested settings",
			response: httpmock.JSONFromFile("./fixtures/response.json"),
			args:     []string{"--application-id", "42", "--cache-setting-id", "107313"},
			format:   "json",
			contains: []string{`"id": 107313`, `"topology": "nearest-region"`, `"sort_enabled": false`, `"offset": 1024`},
		},
		{
			name:     "not found",
			response: httpmock.StatusStringResponse(http.StatusNotFound, `{"errors":[{"detail":"Not found."}]}`),
			args:     []string{"--application-id", "42", "--cache-setting-id", "107313"},
			err:      fmt.Sprintf(msg.ErrorGetCache.Error(), utils.ErrorNotFound404),
		},
		{
			name: "non-positive Cache Setting ID is refused before calling the API",
			args: []string{"--application-id", "42", "--cache-setting-id", "0"},
			err:  msg.ErrorInvalidCacheSettingID.Error(),
		},
		{
			name: "non-positive Application ID is refused before calling the API",
			args: []string{"--application-id", "0", "--cache-setting-id", "107313"},
			err:  msg.ErrorInvalidApplicationID.Error(),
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
			cmd := NewCmd(f)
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

func TestDescribeWithAskInput(t *testing.T) {
	logger.New(zapcore.DebugLevel)

	tests := []struct {
		name    string
		answers map[string]string
		err     error
	}{
		{
			name:    "both ids are asked for",
			answers: map[string]string{msg.DescibeAskInputApplicationID: "42", msg.DescribeAskInputCacheID: "107313"},
		},
		{
			name:    "invalid Application ID",
			answers: map[string]string{msg.DescibeAskInputApplicationID: "abc"},
			err:     msg.ErrorInvalidApplicationID,
		},
		{
			name:    "invalid Cache Setting ID",
			answers: map[string]string{msg.DescibeAskInputApplicationID: "42", msg.DescribeAskInputCacheID: "abc"},
			err:     msg.ErrorInvalidCacheSettingID,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mock := &httpmock.Registry{}
			if tt.err == nil {
				mock.Register(httpmock.REST("GET", describePath), httpmock.JSONFromFile("./fixtures/response.json"))
			}

			f, _, _ := testutils.NewFactory(mock)
			describeCmd := NewDescribeCmd(f)
			describeCmd.AskInput = func(prompt string) (string, error) {
				answer, ok := tt.answers[prompt]
				if !ok {
					t.Errorf("unexpected prompt %q", prompt)
				}
				return answer, nil
			}
			cmd := NewCobraCmd(describeCmd, f)
			cmd.SetArgs([]string{})

			err := cmd.Execute()

			if tt.err != nil {
				require.ErrorIs(t, err, tt.err)
			} else {
				require.NoError(t, err)
			}
			mock.Verify(t)
		})
	}
}
