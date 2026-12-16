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
	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap/zapcore"
)

const cachePath = "workspace/applications/42/cache_settings/107313"

// current is the Cache Setting as the API holds it before the update. Only
// the cached methods matter: update reads them to toggle one.
func current(methods string) string {
	return `{"data":{"id":107313,"name":"phototypesetting","modules":{"application_accelerator":{"cache_vary_by_method":` + methods + `}}}}`
}

func TestUpdate(t *testing.T) {
	logger.New(zapcore.DebugLevel)

	response, err := os.ReadFile("./fixtures/response.json")
	require.NoError(t, err)

	ids := []string{"--application-id", "42", "--cache-setting-id", "107313"}
	success := fmt.Sprintf(msg.UpdateOutputSuccess, 107313)

	tests := []struct {
		name    string
		args    []string
		answers map[string]string
		// current is the body of the GET the update must make first; empty
		// means it must not read the Cache Setting.
		current string
		// payload is the PATCH body the API must receive; nil means no PATCH.
		payload map[string]interface{}
		output  string
		err     error
	}{
		{
			name:    "only the name",
			args:    append([]string{"--name", "renamed"}, ids...),
			payload: map[string]interface{}{"name": "renamed"},
			output:  success,
		},
		{
			name: "every setting but the methods",
			args: append([]string{
				"--name", "renamed",
				"--browser-cache-behavior", "override", "--browser-cache-max-age", "3600",
				"--cache-by-query-string", "allowlist", "--query-string-fields", "lang,page", "--enable-caching-string-sort", "true",
				"--cache-by-cookies", "denylist", "--cookie-names", "session",
				"--tiered-caching-enabled", "true",
			}, ids...),
			payload: map[string]interface{}{
				"name":          "renamed",
				"browser_cache": map[string]interface{}{"behavior": "override", "max_age": float64(3600)},
				"modules": map[string]interface{}{
					"cache": map[string]interface{}{"tiered_cache": map[string]interface{}{"enabled": true}},
					"application_accelerator": map[string]interface{}{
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
			name: "false and zero are sent, not dropped",
			args: append([]string{"--browser-cache-max-age", "0", "--enable-caching-string-sort", "false"}, ids...),
			payload: map[string]interface{}{
				"browser_cache": map[string]interface{}{"max_age": float64(0)},
				"modules": map[string]interface{}{
					"application_accelerator": map[string]interface{}{
						"cache_vary_by_querystring": map[string]interface{}{"sort_enabled": false},
					},
				},
			},
			output: success,
		},
		{
			name: "tiered cache alone, disabled",
			args: append([]string{"--tiered-caching-enabled", "false"}, ids...),
			payload: map[string]interface{}{
				"modules": map[string]interface{}{
					"cache": map[string]interface{}{"tiered_cache": map[string]interface{}{"enabled": false}},
				},
			},
			output: success,
		},
		{
			name: "tiered cache from a file is sent",
			args: append([]string{"--file", "./fixtures/tiered_cache.json"}, ids...),
			payload: map[string]interface{}{
				"modules": map[string]interface{}{
					"cache": map[string]interface{}{"tiered_cache": map[string]interface{}{"enabled": true, "topology": "nearest-region"}},
				},
			},
			output: success,
		},
		{
			name: "error invalid tiered cache boolean",
			args: append([]string{"--tiered-caching-enabled", "yes please"}, ids...),
			err:  fmt.Errorf("%w: %q", msg.ErrorTieredCachingFlag, "yes please"),
		},
		{
			name:    "enabling POST keeps OPTIONS",
			args:    append([]string{"--enable-caching-for-post", "true"}, ids...),
			current: current(`["options"]`),
			payload: map[string]interface{}{
				"modules": map[string]interface{}{
					"application_accelerator": map[string]interface{}{"cache_vary_by_method": []interface{}{"options", "post"}},
				},
			},
			output: success,
		},
		{
			name:    "enabling a method already enabled does not repeat it",
			args:    append([]string{"--enable-caching-for-post", "true"}, ids...),
			current: current(`["post","options"]`),
			payload: map[string]interface{}{
				"modules": map[string]interface{}{
					"application_accelerator": map[string]interface{}{"cache_vary_by_method": []interface{}{"options", "post"}},
				},
			},
			output: success,
		},
		{
			name:    "disabling the last method sends an empty list",
			args:    append([]string{"--enable-caching-for-options", "false"}, ids...),
			current: current(`["options"]`),
			payload: map[string]interface{}{
				"modules": map[string]interface{}{
					"application_accelerator": map[string]interface{}{"cache_vary_by_method": []interface{}{}},
				},
			},
			output: success,
		},
		{
			name:    "both methods at once",
			args:    append([]string{"--enable-caching-for-post", "false", "--enable-caching-for-options", "true"}, ids...),
			current: current(`["post"]`),
			payload: map[string]interface{}{
				"modules": map[string]interface{}{
					"application_accelerator": map[string]interface{}{"cache_vary_by_method": []interface{}{"options"}},
				},
			},
			output: success,
		},
		{
			name: "update with file",
			args: append([]string{"--file", "./fixtures/update.json"}, ids...),
			payload: map[string]interface{}{
				"name": "from file",
				"modules": map[string]interface{}{
					"cache": map[string]interface{}{"behavior": "override", "max_age": float64(120)},
				},
			},
			output: success,
		},
		{
			name:    "missing IDs are asked for",
			args:    []string{"--name", "renamed"},
			answers: map[string]string{msg.ListAskInputApplicationID: "42", msg.UpdateAskInputCacheSettingID: "107313"},
			payload: map[string]interface{}{"name": "renamed"},
			output:  success,
		},
		{
			name: "error no setting given",
			args: ids,
			err:  msg.ErrorNoFieldInformed,
		},
		{
			name: "error file with no setting",
			args: append([]string{"--file", "./fixtures/empty.json"}, ids...),
			err:  msg.ErrorNoFieldInformed,
		},
		{
			name: "error --file with a setting flag is refused, not silently preferred",
			args: append([]string{"--file", "./fixtures/update.json", "--name", "images"}, ids...),
			err:  fmt.Errorf(msg.ErrorFileWithSettingFlag.Error(), "name"),
		},
		{
			name: "error file with a field the PATCH body does not have",
			args: append([]string{"--file", "./fixtures/unknown_field.json"}, ids...),
			err:  fmt.Errorf(msg.ErrorUpdateFileUnknownField.Error(), `"ttl"`),
		},
		{
			name: "error file with a second JSON value is refused whole",
			args: append([]string{"--file", "./fixtures/two_objects.json"}, ids...),
			err:  utils.ErrorUnmarshalReader,
		},
		{
			name: "error file with anything after the JSON value",
			args: append([]string{"--file", "./fixtures/trailing_brace.json"}, ids...),
			err:  utils.ErrorUnmarshalReader,
		},
		{
			name: "error file that is not JSON",
			args: append([]string{"--file", "./fixtures/not_json.txt"}, ids...),
			err:  utils.ErrorUnmarshalReader,
		},
		{
			name: "error file does not exist",
			args: append([]string{"--file", "./fixtures/no_exist.json"}, ids...),
			err:  utils.ErrorUnmarshalReader,
		},
		{
			name: "error invalid boolean is refused before any call",
			args: append([]string{"--enable-caching-for-options", "yes please"}, ids...),
			err:  fmt.Errorf("%w: %q", msg.ErrorCachingForOptionsFlag, "yes please"),
		},
		{
			name: "error non-positive Cache Setting ID",
			args: []string{"--application-id", "42", "--cache-setting-id", "0", "--name", "renamed"},
			err:  msg.ErrorInvalidCacheSettingID,
		},
		{
			name:    "error invalid Application ID typed",
			args:    []string{"--cache-setting-id", "107313", "--name", "renamed"},
			answers: map[string]string{msg.ListAskInputApplicationID: "abc"},
			err:     msg.ErrorInvalidApplicationID,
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
			if tt.current != "" {
				mock.Register(httpmock.REST("GET", cachePath), httpmock.JSONFromString(tt.current))
			}
			if tt.payload != nil {
				mock.Register(
					httpmock.REST("PATCH", cachePath),
					httpmock.WithHeader(httpmock.RESTPayload(http.StatusOK, string(response), func(payload map[string]interface{}) {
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

func TestAPIErrorsAreReported(t *testing.T) {
	logger.New(zapcore.DebugLevel)

	notFound := httpmock.StatusStringResponse(http.StatusNotFound, `{"errors":[{"detail":"Not found."}]}`)

	t.Run("the update fails", func(t *testing.T) {
		mock := &httpmock.Registry{}
		mock.Register(httpmock.REST("PATCH", cachePath), notFound)
		f, out, _ := testutils.NewFactory(mock)

		cmd := NewCmd(f)
		cmd.SetArgs([]string{"--application-id", "42", "--cache-setting-id", "107313", "--name", "renamed"})

		require.EqualError(t, cmd.Execute(), fmt.Sprintf(msg.ErrorUpdateCacheSettings.Error(), utils.ErrorNotFound404))
		assert.Empty(t, out.String())
	})

	t.Run("reading the methods fails and nothing is written", func(t *testing.T) {
		mock := &httpmock.Registry{}
		mock.Register(httpmock.REST("GET", cachePath), notFound)
		f, out, _ := testutils.NewFactory(mock)

		cmd := NewCmd(f)
		cmd.SetArgs([]string{"--application-id", "42", "--cache-setting-id", "107313", "--enable-caching-for-post", "true"})

		require.EqualError(t, cmd.Execute(), fmt.Sprintf(msg.ErrorGetCache.Error(), utils.ErrorNotFound404))
		assert.Empty(t, out.String())
		mock.Verify(t)
	})
}

func TestGlobalFlagsAreNotAFieldToUpdate(t *testing.T) {
	logger.New(zapcore.DebugLevel)

	f, _, _ := testutils.NewFactory(&httpmock.Registry{})

	// The root command's --format is inherited into the command's flags.
	root := &cobra.Command{Use: "azion"}
	root.PersistentFlags().String("format", "", "")
	root.AddCommand(NewCmd(f))
	root.SetArgs([]string{"cache-setting", "--application-id", "42", "--cache-setting-id", "107313", "--format", "json"})

	require.ErrorIs(t, root.Execute(), msg.ErrorNoFieldInformed)
}
