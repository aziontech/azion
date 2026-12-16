package cachesetting

import (
	"fmt"
	"net/http"
	"os"
	"testing"

	"github.com/aziontech/azion-cli/pkg/logger"
	"go.uber.org/zap/zapcore"

	msg "github.com/aziontech/azion-cli/messages/cache_setting"
	"github.com/aziontech/azion-cli/pkg/httpmock"
	"github.com/aziontech/azion-cli/pkg/testutils"
	"github.com/aziontech/azion-cli/utils"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCreate(t *testing.T) {
	logger.New(zapcore.DebugLevel)

	t.Run("create new cache_setting", func(t *testing.T) {
		mock := &httpmock.Registry{}

		mock.Register(
			httpmock.REST("GET", "workspace/applications/1673635841"),
			httpmock.JSONFromFile("./fixtures/app_result.json"),
		)

		mock.Register(
			httpmock.REST("POST", "workspace/applications/1673635841/cache_settings"),
			httpmock.JSONFromFile("./fixtures/result.json"),
		)

		f, stdout, _ := testutils.NewFactory(mock)
		cmd := NewCmd(f)
		cmd.SetArgs([]string{
			"--application-id", "1673635841",
			"--name", "BetterLesson",
			"--cache-by-cookies", "whitelist",
			"--cookie-names", "aa,123,987",
			"--cache-by-query-string", "whitelist",
			"--query-string-fields", "heyy,yoo",
			"--enable-caching-for-options", "true",
			"--enable-caching-for-post", "true",
		})

		err := cmd.Execute()
		require.NoError(t, err)
		require.Equal(t, fmt.Sprintf(msg.CreateOutputSuccess, 0), stdout.String())
	})

	t.Run("create with file", func(t *testing.T) {
		mock := &httpmock.Registry{}

		mock.Register(
			httpmock.REST("GET", "workspace/applications/1673635841"),
			httpmock.JSONFromFile("./fixtures/app_result.json"),
		)

		mock.Register(
			httpmock.REST("POST", "workspace/applications/1673635841/cache_settings"),
			httpmock.JSONFromFile("./fixtures/result.json"),
		)

		f, stdout, _ := testutils.NewFactory(mock)

		cmd := NewCmd(f)
		cmd.SetArgs([]string{
			"--application-id", "1673635841",
			"--file", "./fixtures/create.json",
		})

		err := cmd.Execute()
		require.NoError(t, err)
		require.Equal(t, fmt.Sprintf(msg.CreateOutputSuccess, 0), stdout.String())
	})

	t.Run("error unmarshall", func(t *testing.T) {
		mock := &httpmock.Registry{}

		mock.Register(
			httpmock.REST("GET", "workspace/applications/1673635841"),
			httpmock.JSONFromFile("./fixtures/app_result.json"),
		)

		mock.Register(
			httpmock.REST("POST", "workspace/applications/1673635841/cache_settings"),
			httpmock.JSONFromFile("./fixtures/result.json"),
		)

		f, _, _ := testutils.NewFactory(mock)

		cmd := NewCmd(f)
		cmd.SetArgs([]string{
			"--application-id", "1673635841",
			"--file", "./fixtures/error",
		})

		err := cmd.Execute()
		require.ErrorIs(t, err, utils.ErrorUnmarshalReader)
	})
}

// Each method flag enables its own method only, and only when it is true.
func TestCreateCachingMethodFlags(t *testing.T) {
	logger.New(zapcore.DebugLevel)

	result, err := os.ReadFile("./fixtures/result.json")
	require.NoError(t, err)

	tests := []struct {
		name    string
		args    []string
		methods []interface{}
		err     error
	}{
		{name: "post alone does not enable options", args: []string{"--enable-caching-for-post", "true"}, methods: []interface{}{"post"}},
		{name: "options alone does not enable post", args: []string{"--enable-caching-for-options", "true"}, methods: []interface{}{"options"}},
		{name: "false does not enable the method", args: []string{"--enable-caching-for-post", "false", "--enable-caching-for-options", "true"}, methods: []interface{}{"options"}},
		{name: "both", args: []string{"--enable-caching-for-post", "true", "--enable-caching-for-options", "true"}, methods: []interface{}{"options", "post"}},
		{name: "invalid boolean is refused", args: []string{"--enable-caching-for-post", "yes please"}, err: msg.ErrorCachingForPostFlag},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mock := &httpmock.Registry{}
			if tt.err == nil {
				mock.Register(
					httpmock.REST("POST", "workspace/applications/1673635841/cache_settings"),
					httpmock.WithHeader(httpmock.RESTPayload(http.StatusCreated, string(result), func(payload map[string]interface{}) {
						assert.Equal(t, map[string]interface{}{
							"name": "BetterLesson",
							"modules": map[string]interface{}{
								"application_accelerator": map[string]interface{}{"cache_vary_by_method": tt.methods},
							},
						}, payload)
					}), "Content-Type", "application/json"),
				)
			}

			f, _, _ := testutils.NewFactory(mock)
			cmd := NewCmd(f)
			cmd.SetArgs(append([]string{"--application-id", "1673635841", "--name", "BetterLesson"}, tt.args...))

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
