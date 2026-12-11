package function

import (
	"fmt"
	"net/http"
	"os"
	"testing"

	msg "github.com/aziontech/azion-cli/messages/function"
	"github.com/aziontech/azion-cli/pkg/httpmock"
	"github.com/aziontech/azion-cli/pkg/logger"
	"github.com/aziontech/azion-cli/pkg/testutils"
	"github.com/aziontech/azion-cli/utils"
	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap/zapcore"
)

const code = "async function handleRequest(request) {\n  return new Response(\"Hello World!\");\n}\n"

func TestUpdate(t *testing.T) {
	logger.New(zapcore.DebugLevel)

	response, err := os.ReadFile("./fixtures/response.json")
	require.NoError(t, err)

	// patch registers a PATCH to the function that checks the body sent.
	patch := func(t *testing.T, id string, want map[string]interface{}) *httpmock.Registry {
		mock := &httpmock.Registry{}
		mock.Register(
			httpmock.REST("PATCH", "workspace/functions/"+id),
			httpmock.WithHeader(httpmock.RESTPayload(http.StatusOK, string(response), func(payload map[string]interface{}) {
				assert.Equal(t, want, payload)
			}), "Content-Type", "application/json"),
		)
		return mock
	}

	t.Run("update function", func(t *testing.T) {
		mock := patch(t, "1337", map[string]interface{}{"name": "renamed"})

		f, out, _ := testutils.NewFactory(mock)
		cmd := NewCmd(f)
		cmd.SetArgs([]string{"--function-id", "1337", "--name", "renamed"})

		require.NoError(t, cmd.Execute())
		assert.Equal(t, fmt.Sprintf(msg.UpdateOutputSuccess, 1337)+fmt.Sprintf(msg.OutputVersion, "F7A2B9C1", "draft"), out.String())
		mock.Verify(t)
	})

	t.Run("update every setting", func(t *testing.T) {
		mock := patch(t, "1337", map[string]interface{}{
			"code":                  code,
			"default_args":          map[string]interface{}{"key": "value"},
			"execution_environment": "firewall",
			"runtime":               "azion_js",
		})

		f, _, _ := testutils.NewFactory(mock)
		cmd := NewCmd(f)
		cmd.SetArgs([]string{
			"--function-id", "1337", "--code", "./fixtures/code.js", "--args", "./fixtures/args.json",
			"--execution-environment", "firewall", "--runtime", "azion_js",
		})

		require.NoError(t, cmd.Execute())
		mock.Verify(t)
	})

	t.Run("update with file takes the id from it", func(t *testing.T) {
		mock := patch(t, "1337", map[string]interface{}{
			"name":         "renamed",
			"default_args": map[string]interface{}{"key": "value"},
		})

		f, _, _ := testutils.NewFactory(mock)
		cmd := NewCmd(f)
		cmd.SetArgs([]string{"--file", "./fixtures/update.json"})

		require.NoError(t, cmd.Execute())
		mock.Verify(t)
	})

	t.Run("the id flag wins over the id in the file", func(t *testing.T) {
		mock := patch(t, "42", map[string]interface{}{
			"name":         "renamed",
			"default_args": map[string]interface{}{"key": "value"},
		})

		f, _, _ := testutils.NewFactory(mock)
		cmd := NewCmd(f)
		cmd.SetArgs([]string{"--function-id", "42", "--file", "./fixtures/update.json"})

		require.NoError(t, cmd.Execute())
		mock.Verify(t)
	})

	t.Run("bad request", func(t *testing.T) {
		mock := &httpmock.Registry{}
		mock.Register(
			httpmock.REST("PATCH", "workspace/functions/1337"),
			httpmock.StatusStringResponse(http.StatusBadRequest, `{"errors": [{"detail": "invalid field name"}]}`),
		)

		f, _, _ := testutils.NewFactory(mock)
		cmd := NewCmd(f)
		cmd.SetArgs([]string{"--function-id", "1337", "--name", "<bad>"})

		require.ErrorContains(t, cmd.Execute(), "invalid field name")
	})

	t.Run("not found", func(t *testing.T) {
		mock := &httpmock.Registry{}
		mock.Register(
			httpmock.REST("PATCH", "workspace/functions/1337"),
			httpmock.StatusStringResponse(http.StatusNotFound, `{"errors": [{"detail": "Not found."}]}`),
		)

		f, _, _ := testutils.NewFactory(mock)
		cmd := NewCmd(f)
		cmd.SetArgs([]string{"--function-id", "1337", "--name", "renamed"})

		// The message templates format the cause with %s, so only its text
		// reaches the error.
		require.ErrorContains(t, cmd.Execute(), utils.ErrorNotFound404.Error())
	})

	t.Run("code file does not exist", func(t *testing.T) {
		f, _, _ := testutils.NewFactory(&httpmock.Registry{})
		cmd := NewCmd(f)
		cmd.SetArgs([]string{"--function-id", "1337", "--code", "./fixtures/no_exist.js"})

		require.ErrorContains(t, cmd.Execute(), msg.ErrorCodeFlag.Error())
	})

	t.Run("args file does not exist", func(t *testing.T) {
		f, _, _ := testutils.NewFactory(&httpmock.Registry{})
		cmd := NewCmd(f)
		cmd.SetArgs([]string{"--function-id", "1337", "--args", "./fixtures/no_exist.json"})

		require.ErrorContains(t, cmd.Execute(), msg.ErrorArgsFlag.Error())
	})

	t.Run("file does not exist", func(t *testing.T) {
		f, _, _ := testutils.NewFactory(&httpmock.Registry{})
		cmd := NewCmd(f)
		cmd.SetArgs([]string{"--function-id", "1337", "--file", "./fixtures/no_exist.json"})

		require.ErrorIs(t, cmd.Execute(), utils.ErrorUnmarshalReader)
	})

	t.Run("no field to update", func(t *testing.T) {
		f, _, _ := testutils.NewFactory(&httpmock.Registry{})
		cmd := NewCmd(f)
		cmd.SetArgs([]string{"--function-id", "1337"})

		require.ErrorIs(t, cmd.Execute(), msg.ErrorNoFieldInformed)
	})

	t.Run("a file with only the id is not a field to update", func(t *testing.T) {
		mock := &httpmock.Registry{}
		f, _, _ := testutils.NewFactory(mock)
		cmd := NewCmd(f)
		cmd.SetArgs([]string{"--file", "./fixtures/id_only.json"})

		require.ErrorIs(t, cmd.Execute(), msg.ErrorNoFieldInformed)
		mock.Verify(t)
	})

	t.Run("global flags are not a field to update", func(t *testing.T) {
		f, _, _ := testutils.NewFactory(&httpmock.Registry{})

		// The root command's --format is inherited into the command's flags.
		root := &cobra.Command{Use: "azion"}
		root.PersistentFlags().String("format", "", "")
		root.AddCommand(NewCmd(f))
		root.SetArgs([]string{"function", "--function-id", "42", "--format", "json"})

		require.ErrorIs(t, root.Execute(), msg.ErrorNoFieldInformed)
	})
}
