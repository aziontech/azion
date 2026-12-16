package cachesetting

import (
	"fmt"
	"net/http"
	"os"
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

func TestNewCmd(t *testing.T) {
	logger.New(zapcore.DebugLevel)

	response, err := os.ReadFile("./fixtures/response.json")
	require.NoError(t, err)

	success := fmt.Sprintf(msg.CreateOutputSuccess, 107313)

	tests := []struct {
		name    string
		args    []string
		answers map[string]string
		// payload is the body the API must receive; nil means no call at all.
		payload map[string]interface{}
		output  string
		err     error
	}{
		{
			name:    "only the name is sent when no setting flag is given",
			args:    []string{"--application-id", "42", "--name", "phototypesetting"},
			payload: map[string]interface{}{"name": "phototypesetting"},
			output:  success,
		},
		{
			name: "every flag",
			args: []string{
				"--application-id", "42", "--name", "phototypesetting",
				"--browser-cache-behavior", "override", "--browser-cache-max-age", "3600",
				"--cache-by-query-string", "allowlist", "--query-string-fields", "lang,page", "--enable-caching-string-sort", "true",
				"--cache-by-cookies", "denylist", "--cookie-names", "session",
				"--enable-caching-for-post", "true", "--enable-caching-for-options", "true",
				"--tiered-caching-enabled", "true",
			},
			payload: map[string]interface{}{
				"name":          "phototypesetting",
				"browser_cache": map[string]interface{}{"behavior": "override", "max_age": float64(3600)},
				"modules": map[string]interface{}{
					"cache": map[string]interface{}{"tiered_cache": map[string]interface{}{"enabled": true}},
					"application_accelerator": map[string]interface{}{
						"cache_vary_by_method": []interface{}{"post", "options"},
						"cache_vary_by_querystring": map[string]interface{}{
							"behavior": "allowlist", "fields": []interface{}{"lang", "page"}, "sort_enabled": true,
						},
						"cache_vary_by_cookies": map[string]interface{}{
							"behavior": "denylist", "cookie_names": []interface{}{"session"},
						},
					},
				},
			},
			output: success,
		},
		{
			name: "false is sent, not dropped",
			args: []string{
				"--application-id", "42", "--name", "phototypesetting",
				"--enable-caching-for-post", "false", "--enable-caching-string-sort", "false", "--tiered-caching-enabled", "false",
			},
			payload: map[string]interface{}{
				"name": "phototypesetting",
				"modules": map[string]interface{}{
					"cache": map[string]interface{}{"tiered_cache": map[string]interface{}{"enabled": false}},
					"application_accelerator": map[string]interface{}{
						"cache_vary_by_method":      []interface{}{},
						"cache_vary_by_querystring": map[string]interface{}{"sort_enabled": false},
					},
				},
			},
			output: success,
		},
		{
			name: "one flag of a pair is sent alone",
			args: []string{"--application-id", "42", "--name", "phototypesetting", "--browser-cache-max-age", "0", "--cache-by-cookies", "all"},
			payload: map[string]interface{}{
				"name":          "phototypesetting",
				"browser_cache": map[string]interface{}{"max_age": float64(0)},
				"modules": map[string]interface{}{
					"application_accelerator": map[string]interface{}{
						"cache_vary_by_cookies": map[string]interface{}{"behavior": "all"},
					},
				},
			},
			output: success,
		},
		{
			name:    "missing inputs are asked for",
			args:    []string{},
			answers: map[string]string{msg.CreateAskInputApplicationID: "42", msg.CreateAskInputName: "phototypesetting"},
			payload: map[string]interface{}{"name": "phototypesetting"},
			output:  success,
		},
		{
			name: "create from file",
			args: []string{"--application-id", "42", "--file", "./fixtures/create.json"},
			payload: map[string]interface{}{
				"name":          "from file",
				"browser_cache": map[string]interface{}{"behavior": "no-cache"},
				"modules": map[string]interface{}{
					"cache": map[string]interface{}{
						"behavior": "override", "max_age": float64(120),
						"stale_cache": map[string]interface{}{"enabled": true},
					},
				},
			},
			output: success,
		},
		{
			name:    "error empty name typed",
			args:    []string{"--application-id", "42"},
			answers: map[string]string{msg.CreateAskInputName: ""},
			err:     msg.ErrorMandatoryName,
		},
		{
			name: "error empty name flag",
			args: []string{"--application-id", "42", "--name", ""},
			err:  msg.ErrorMandatoryName,
		},
		{
			name:    "error invalid Application ID typed",
			args:    []string{"--name", "phototypesetting"},
			answers: map[string]string{msg.CreateAskInputApplicationID: "abc"},
			err:     msg.ErrorInvalidApplicationID,
		},
		{
			name: "error non-positive Application ID",
			args: []string{"--application-id", "0", "--name", "phototypesetting"},
			err:  msg.ErrorInvalidApplicationID,
		},
		{
			name: "error invalid boolean",
			args: []string{"--application-id", "42", "--name", "phototypesetting", "--enable-caching-for-post", "yes please"},
			err:  fmt.Errorf("%w: %q", msg.ErrorCachingForPostFlag, "yes please"),
		},
		{
			name: "error empty boolean is refused, not skipped",
			args: []string{"--application-id", "42", "--name", "phototypesetting", "--tiered-caching-enabled", ""},
			err:  fmt.Errorf("%w: %q", msg.ErrorTieredCachingFlag, ""),
		},
		{
			name: "error --file with a setting flag is refused, not silently preferred",
			args: []string{"--application-id", "42", "--file", "./fixtures/create.json", "--name", "images"},
			err:  fmt.Errorf(msg.ErrorFileWithSettingFlag.Error(), "name"),
		},
		{
			name: "error --file with a setting flag the flags branch would have validated",
			args: []string{"--application-id", "42", "--file", "./fixtures/create.json", "--tiered-caching-enabled", "yes please"},
			err:  fmt.Errorf(msg.ErrorFileWithSettingFlag.Error(), "tiered-caching-enabled"),
		},
		{
			name: "error file does not exist",
			args: []string{"--application-id", "42", "--file", "./fixtures/no_exist.json"},
			err:  utils.ErrorUnmarshalReader,
		},
		{
			name: "error file without the required name",
			args: []string{"--application-id", "42", "--file", "./fixtures/no_name.json"},
			err:  utils.ErrorUnmarshalReader,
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
					httpmock.REST("POST", "workspace/applications/42/cache_settings"),
					httpmock.WithHeader(httpmock.RESTPayload(http.StatusCreated, string(response), func(payload map[string]interface{}) {
						assert.Equal(t, tt.payload, payload)
					}), "Content-Type", "application/json"),
				)
			}
			f, out, _ := testutils.NewFactory(mock)

			cmd := NewCmd(f)
			cmd.SetArgs(tt.args)
			err := cmd.Execute()

			if tt.err != nil {
				require.EqualError(t, err, tt.err.Error())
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
		httpmock.REST("POST", "workspace/applications/42/cache_settings"),
		httpmock.StatusStringResponse(http.StatusConflict, `{"errors":[{"detail":"A cache setting with this name already exists"}]}`),
	)
	f, out, _ := testutils.NewFactory(mock)

	cmd := NewCmd(f)
	cmd.SetArgs([]string{"--application-id", "42", "--name", "phototypesetting"})

	require.EqualError(t, cmd.Execute(), fmt.Errorf(msg.ErrorCreateCacheSettings.Error(), utils.ErrorNameInUse).Error())
	assert.Empty(t, out.String())
}
