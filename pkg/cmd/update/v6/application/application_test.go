package application

import (
	"fmt"
	"net/http"
	"os"
	"testing"

	"github.com/aziontech/azion-cli/pkg/logger"
	"github.com/aziontech/azion-cli/utils"
	"go.uber.org/zap/zapcore"

	msg "github.com/aziontech/azion-cli/messages/update/application"
	"github.com/aziontech/azion-cli/pkg/httpmock"
	"github.com/aziontech/azion-cli/pkg/testutils"
	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUpdate(t *testing.T) {
	logger.New(zapcore.DebugLevel)

	response, err := os.ReadFile("./fixtures/response.json")
	require.NoError(t, err)

	t.Run("update Application", func(t *testing.T) {
		mock := &httpmock.Registry{}

		mock.Register(
			httpmock.REST("PATCH", "workspace/applications/1694434702"),
			httpmock.WithHeader(httpmock.RESTPayload(http.StatusOK, string(response), func(payload map[string]interface{}) {
				assert.Equal(t, map[string]interface{}{
					"name":    "ATUALIZANDO",
					"modules": map[string]interface{}{"application_accelerator": map[string]interface{}{"enabled": true}},
				}, payload)
			}), "Content-Type", "application/json"),
		)

		f, out, _ := testutils.NewFactory(mock)

		cmd := NewCmd(f)

		cmd.SetArgs([]string{"--application-id", "1694434702", "--name", "ATUALIZANDO", "--application-accelerator", "true"})

		err := cmd.Execute()

		require.NoError(t, err)
		assert.Equal(t, fmt.Sprintf(msg.OutputSuccess, 1694434702)+fmt.Sprintf(msg.OutputVersion, "A32XCE2E", "draft"), out.String())
	})

	t.Run("false is sent, not dropped", func(t *testing.T) {
		mock := &httpmock.Registry{}

		mock.Register(
			httpmock.REST("PATCH", "workspace/applications/1694434702"),
			httpmock.WithHeader(httpmock.RESTPayload(http.StatusOK, string(response), func(payload map[string]interface{}) {
				assert.Equal(t, map[string]interface{}{"debug": false}, payload)
			}), "Content-Type", "application/json"),
		)

		f, _, _ := testutils.NewFactory(mock)

		cmd := NewCmd(f)

		cmd.SetArgs([]string{"--application-id", "1694434702", "--debug-enabled", "false"})

		require.NoError(t, cmd.Execute())
	})

	t.Run("bad request", func(t *testing.T) {
		mock := &httpmock.Registry{}
		mock.Register(
			httpmock.REST("PATCH", "workspace/applications/1337"),
			httpmock.StatusStringResponse(http.StatusBadRequest, `{"errors": [{"detail": "invalid field name"}]}`),
		)

		f, _, _ := testutils.NewFactory(mock)

		cmd := NewCmd(f)

		cmd.SetArgs([]string{"--application-id", "1337", "--name", "<bad>"})

		err := cmd.Execute()

		require.Error(t, err)
	})

	t.Run("invalid boolean", func(t *testing.T) {
		mock := &httpmock.Registry{}

		f, _, _ := testutils.NewFactory(mock)

		cmd := NewCmd(f)

		cmd.SetArgs([]string{"--application-id", "1337", "--cache", "yes please"})

		require.ErrorIs(t, cmd.Execute(), utils.ErrorConvertingStringToBool)
	})

	t.Run("empty boolean is refused, not skipped", func(t *testing.T) {
		mock := &httpmock.Registry{}

		f, _, _ := testutils.NewFactory(mock)

		cmd := NewCmd(f)

		cmd.SetArgs([]string{"--application-id", "1337", "--name", "novo", "--functions", ""})

		require.ErrorIs(t, cmd.Execute(), utils.ErrorConvertingStringToBool)
	})

	t.Run("update with file", func(t *testing.T) {
		mock := &httpmock.Registry{}

		mock.Register(
			httpmock.REST("PATCH", "workspace/applications/1694434702"),
			httpmock.WithHeader(httpmock.RESTPayload(http.StatusOK, string(response), func(payload map[string]interface{}) {
				assert.Equal(t, map[string]interface{}{
					"name":    "vaivaivai",
					"modules": map[string]interface{}{"image_processor": map[string]interface{}{"enabled": true}},
				}, payload)
			}), "Content-Type", "application/json"),
		)

		f, _, _ := testutils.NewFactory(mock)

		cmd := NewCmd(f)

		cmd.SetArgs([]string{"--application-id", "1694434702", "--file", "./fixtures/update.json"})

		err := cmd.Execute()

		require.NoError(t, err)
	})

	t.Run("return some fields", func(t *testing.T) {
		mock := &httpmock.Registry{}

		f, _, _ := testutils.NewFactory(mock)

		cmd := NewCmd(f)
		cmd.SetArgs([]string{"--application-id", "1337"})
		err := cmd.Execute()
		require.ErrorContains(t, err, msg.ErrorNoFieldInformed.Error(), nil)
	})

	t.Run("global flags are not a field to update", func(t *testing.T) {
		mock := &httpmock.Registry{}

		f, _, _ := testutils.NewFactory(mock)

		// The root command's --format is inherited into the command's flags.
		root := &cobra.Command{Use: "azion"}
		root.PersistentFlags().String("format", "", "")
		root.AddCommand(NewCmd(f))
		root.SetArgs([]string{"application", "--application-id", "42", "--format", "json"})

		require.ErrorIs(t, root.Execute(), msg.ErrorNoFieldInformed)
	})
}
