package workload

import (
	"fmt"
	"net/http"
	"os"
	"testing"

	msg "github.com/aziontech/azion-cli/messages/update/workloads"
	"github.com/aziontech/azion-cli/pkg/httpmock"
	"github.com/aziontech/azion-cli/pkg/logger"
	"github.com/aziontech/azion-cli/pkg/testutils"
	"github.com/aziontech/azion-cli/utils"
	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap/zapcore"
)

func TestUpdate(t *testing.T) {
	logger.New(zapcore.DebugLevel)

	response, err := os.ReadFile("./fixtures/response.json")
	require.NoError(t, err)

	// patch registers a PATCH to the workload that checks the body sent.
	patch := func(t *testing.T, id string, want map[string]interface{}) *httpmock.Registry {
		mock := &httpmock.Registry{}
		mock.Register(
			httpmock.REST("PATCH", "workspace/workloads/"+id),
			httpmock.WithHeader(httpmock.RESTPayload(http.StatusOK, string(response), func(payload map[string]interface{}) {
				assert.Equal(t, want, payload)
			}), "Content-Type", "application/json"),
		)
		return mock
	}

	t.Run("update workload", func(t *testing.T) {
		mock := patch(t, "1337", map[string]interface{}{"name": "renamed"})

		f, out, _ := testutils.NewFactory(mock)
		cmd := NewCmd(f)
		cmd.SetArgs([]string{"--workload-id", "1337", "--name", "renamed"})

		require.NoError(t, cmd.Execute())
		assert.Equal(t, fmt.Sprintf(msg.OutputSuccess, 1337)+fmt.Sprintf(msg.OutputVersion, "W7A2B9C1", "draft"), out.String())
		mock.Verify(t)
	})

	t.Run("update every setting", func(t *testing.T) {
		mock := patch(t, "1337", map[string]interface{}{
			"name":                         "renamed",
			"infrastructure":               float64(2),
			"workload_domain_allow_access": true,
		})

		f, _, _ := testutils.NewFactory(mock)
		cmd := NewCmd(f)
		cmd.SetArgs([]string{
			"--workload-id", "1337", "--name", "renamed", "--infrastructure", "2",
			"--workload-domain-allow-access", "true",
		})

		require.NoError(t, cmd.Execute())
		mock.Verify(t)
	})

	t.Run("false is sent, not dropped", func(t *testing.T) {
		mock := patch(t, "1337", map[string]interface{}{"workload_domain_allow_access": false})

		f, _, _ := testutils.NewFactory(mock)
		cmd := NewCmd(f)
		cmd.SetArgs([]string{"--workload-id", "1337", "--workload-domain-allow-access", "false"})

		require.NoError(t, cmd.Execute())
		mock.Verify(t)
	})

	t.Run("update with file takes the id from it", func(t *testing.T) {
		mock := patch(t, "1337", map[string]interface{}{
			"name": "renamed",
			"bindings": []interface{}{map[string]interface{}{
				"environment_id": float64(7),
				"deployment_id":  float64(9),
				"domains":        []interface{}{map[string]interface{}{"domain": "www.example.com"}},
			}},
		})

		f, _, _ := testutils.NewFactory(mock)
		cmd := NewCmd(f)
		cmd.SetArgs([]string{"--file", "./fixtures/update.json"})

		require.NoError(t, cmd.Execute())
		mock.Verify(t)
	})

	t.Run("the id flag takes precedence over the file", func(t *testing.T) {
		mock := &httpmock.Registry{}
		mock.Register(
			httpmock.REST("PATCH", "workspace/workloads/42"),
			httpmock.WithHeader(httpmock.StatusStringResponse(http.StatusOK, string(response)), "Content-Type", "application/json"),
		)

		f, _, _ := testutils.NewFactory(mock)
		cmd := NewCmd(f)
		cmd.SetArgs([]string{"--workload-id", "42", "--file", "./fixtures/update.json"})

		require.NoError(t, cmd.Execute())
		mock.Verify(t)
	})

	t.Run("a file without an id and no flag fails on the typed id", func(t *testing.T) {
		mock := &httpmock.Registry{}
		f, _, _ := testutils.NewFactory(mock)
		cmd := NewCmd(f)
		// No terminal in tests: the prompt fails before any call.
		cmd.SetArgs([]string{"--file", "./fixtures/update_no_id.json"})

		require.Error(t, cmd.Execute())
	})

	t.Run("a file with only an id is not a field to update", func(t *testing.T) {
		mock := &httpmock.Registry{}
		f, _, _ := testutils.NewFactory(mock)
		cmd := NewCmd(f)
		cmd.SetArgs([]string{"--file", "./fixtures/id_only.json"})

		require.ErrorIs(t, cmd.Execute(), msg.ErrorNoFieldInformed)
	})

	t.Run("bad request", func(t *testing.T) {
		mock := &httpmock.Registry{}
		mock.Register(
			httpmock.REST("PATCH", "workspace/workloads/1337"),
			httpmock.StatusStringResponse(http.StatusBadRequest, `{"errors": [{"detail": "invalid field name"}]}`),
		)

		f, _, _ := testutils.NewFactory(mock)
		cmd := NewCmd(f)
		cmd.SetArgs([]string{"--workload-id", "1337", "--name", "<bad>"})

		require.Error(t, cmd.Execute())
	})

	t.Run("invalid boolean", func(t *testing.T) {
		mock := &httpmock.Registry{}
		f, _, _ := testutils.NewFactory(mock)
		cmd := NewCmd(f)
		cmd.SetArgs([]string{"--workload-id", "1337", "--workload-domain-allow-access", "yes please"})

		require.ErrorIs(t, cmd.Execute(), utils.ErrorConvertingStringToBool)
	})

	t.Run("no field to update", func(t *testing.T) {
		mock := &httpmock.Registry{}
		f, _, _ := testutils.NewFactory(mock)
		cmd := NewCmd(f)
		cmd.SetArgs([]string{"--workload-id", "1337"})

		require.ErrorIs(t, cmd.Execute(), msg.ErrorNoFieldInformed)
	})

	t.Run("global flags are not a field to update", func(t *testing.T) {
		mock := &httpmock.Registry{}
		f, _, _ := testutils.NewFactory(mock)
		// The root command's --format is inherited into the command's flags.
		root := &cobra.Command{Use: "azion"}
		root.PersistentFlags().String("format", "", "")
		root.AddCommand(NewCmd(f))
		root.SetArgs([]string{"workload", "--workload-id", "42", "--format", "json"})

		require.ErrorIs(t, root.Execute(), msg.ErrorNoFieldInformed)
	})
}
