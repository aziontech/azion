package workloaddeployment

import (
	"fmt"
	"net/http"
	"os"
	"testing"

	msg "github.com/aziontech/azion-cli/messages/update/workload_deployment"
	"github.com/aziontech/azion-cli/pkg/httpmock"
	"github.com/aziontech/azion-cli/pkg/logger"
	"github.com/aziontech/azion-cli/pkg/testutils"
	"github.com/aziontech/azion-cli/utils"
	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap/zapcore"
)

const path = "workspace/workloads/1234/deployments/5678"

func TestUpdate(t *testing.T) {
	logger.New(zapcore.DebugLevel)

	response, err := os.ReadFile("./fixtures/response.json")
	require.NoError(t, err)

	// patch registers a PATCH to the Workload Deployment that checks the
	// body sent.
	patch := func(t *testing.T, mock *httpmock.Registry, want map[string]interface{}) *httpmock.Registry {
		mock.Register(
			httpmock.REST("PATCH", path),
			httpmock.WithHeader(httpmock.RESTPayload(http.StatusOK, string(response), func(payload map[string]interface{}) {
				assert.Equal(t, want, payload)
			}), "Content-Type", "application/json"),
		)
		return mock
	}
	// get registers the read of the current Workload Deployment.
	get := func() *httpmock.Registry {
		mock := &httpmock.Registry{}
		mock.Register(
			httpmock.REST("GET", path),
			httpmock.WithHeader(httpmock.StatusStringResponse(http.StatusOK, string(response)), "Content-Type", "application/json"),
		)
		return mock
	}
	ids := []string{"--workload-id", "1234", "--deployment-id", "5678"}

	t.Run("update workload deployment", func(t *testing.T) {
		mock := patch(t, &httpmock.Registry{}, map[string]interface{}{"name": "renamed"})

		f, out, _ := testutils.NewFactory(mock)
		cmd := NewCmd(f)
		cmd.SetArgs(append(ids, "--name", "renamed"))

		require.NoError(t, cmd.Execute())
		assert.Equal(t, fmt.Sprintf(msg.OutputSuccess, 5678), out.String())
		mock.Verify(t)
	})

	t.Run("false is sent, not dropped", func(t *testing.T) {
		mock := patch(t, &httpmock.Registry{}, map[string]interface{}{"active": false, "current": false})

		f, _, _ := testutils.NewFactory(mock)
		cmd := NewCmd(f)
		cmd.SetArgs(append(ids, "--active", "false", "--current", "false"))

		require.NoError(t, cmd.Execute())
		mock.Verify(t)
	})

	t.Run("a strategy flag keeps the settings not given", func(t *testing.T) {
		mock := patch(t, get(), map[string]interface{}{
			"strategy": map[string]interface{}{
				"type": "default",
				"attributes": map[string]interface{}{
					"application": float64(56), "firewall": float64(78), "custom_page": float64(90),
				},
			},
		})

		f, _, _ := testutils.NewFactory(mock)
		cmd := NewCmd(f)
		cmd.SetArgs(append(ids, "--custom-page", "90"))

		require.NoError(t, cmd.Execute())
		mock.Verify(t)
	})

	t.Run("every strategy flag", func(t *testing.T) {
		mock := patch(t, get(), map[string]interface{}{
			"name": "renamed",
			"strategy": map[string]interface{}{
				"type": "default",
				"attributes": map[string]interface{}{
					"application": float64(57), "firewall": float64(79), "custom_page": float64(91),
				},
			},
		})

		f, _, _ := testutils.NewFactory(mock)
		cmd := NewCmd(f)
		cmd.SetArgs(append(ids, "--name", "renamed", "--application-id", "57", "--firewall-id", "79", "--custom-page", "91"))

		require.NoError(t, cmd.Execute())
		mock.Verify(t)
	})

	t.Run("the current strategy cannot be read", func(t *testing.T) {
		mock := &httpmock.Registry{}
		mock.Register(
			httpmock.REST("GET", path),
			httpmock.StatusStringResponse(http.StatusNotFound, `{"errors":[{"detail":"Not found."}]}`),
		)

		f, _, _ := testutils.NewFactory(mock)
		cmd := NewCmd(f)
		cmd.SetArgs(append(ids, "--firewall-id", "79"))

		require.ErrorContains(t, cmd.Execute(), "Failed to update the Workload Deployment")
	})

	t.Run("update with file takes the deployment id from it", func(t *testing.T) {
		mock := patch(t, &httpmock.Registry{}, map[string]interface{}{
			"name": "renamed",
			"strategy": map[string]interface{}{
				"type":       "default",
				"attributes": map[string]interface{}{"application": float64(57)},
			},
		})

		f, _, _ := testutils.NewFactory(mock)
		cmd := NewCmd(f)
		cmd.SetArgs([]string{"--workload-id", "1234", "--file", "./fixtures/update.json"})

		require.NoError(t, cmd.Execute())
		mock.Verify(t)
	})

	t.Run("the id flag takes precedence over the file", func(t *testing.T) {
		mock := &httpmock.Registry{}
		mock.Register(
			httpmock.REST("PATCH", "workspace/workloads/1234/deployments/42"),
			httpmock.WithHeader(httpmock.StatusStringResponse(http.StatusOK, string(response)), "Content-Type", "application/json"),
		)

		f, _, _ := testutils.NewFactory(mock)
		cmd := NewCmd(f)
		cmd.SetArgs([]string{"--workload-id", "1234", "--deployment-id", "42", "--file", "./fixtures/update.json"})

		require.NoError(t, cmd.Execute())
		mock.Verify(t)
	})

	t.Run("missing ids are asked for", func(t *testing.T) {
		answers := map[string]string{msg.AskInputWorkloadID: "1234", msg.AskInputDeploymentID: "5678"}
		askInput = func(prompt string) (string, error) {
			answer, ok := answers[prompt]
			if !ok {
				t.Errorf("unexpected prompt %q", prompt)
			}
			return answer, nil
		}
		t.Cleanup(func() { askInput = utils.AskInput })

		mock := patch(t, &httpmock.Registry{}, map[string]interface{}{"name": "renamed"})
		f, _, _ := testutils.NewFactory(mock)
		cmd := NewCmd(f)
		cmd.SetArgs([]string{"--file", "./fixtures/update_no_id.json"})

		require.NoError(t, cmd.Execute())
		mock.Verify(t)
	})

	t.Run("invalid workload id typed", func(t *testing.T) {
		askInput = func(string) (string, error) { return "abc", nil }
		t.Cleanup(func() { askInput = utils.AskInput })

		f, _, _ := testutils.NewFactory(&httpmock.Registry{})
		cmd := NewCmd(f)
		cmd.SetArgs([]string{"--deployment-id", "5678", "--name", "renamed"})

		require.ErrorIs(t, cmd.Execute(), msg.ErrorConvertWorkloadId)
	})

	t.Run("a file with only an id is not a field to update", func(t *testing.T) {
		f, _, _ := testutils.NewFactory(&httpmock.Registry{})
		cmd := NewCmd(f)
		cmd.SetArgs([]string{"--workload-id", "1234", "--file", "./fixtures/id_only.json"})

		require.ErrorIs(t, cmd.Execute(), msg.ErrorNoFieldInformed)
	})

	t.Run("bad request", func(t *testing.T) {
		mock := &httpmock.Registry{}
		mock.Register(
			httpmock.REST("PATCH", path),
			httpmock.StatusStringResponse(http.StatusBadRequest, `{"errors": [{"detail": "invalid field name"}]}`),
		)

		f, _, _ := testutils.NewFactory(mock)
		cmd := NewCmd(f)
		cmd.SetArgs(append(ids, "--name", "<bad>"))

		require.Error(t, cmd.Execute())
	})

	t.Run("invalid boolean", func(t *testing.T) {
		f, _, _ := testutils.NewFactory(&httpmock.Registry{})
		cmd := NewCmd(f)
		cmd.SetArgs(append(ids, "--active", "yes please"))

		require.ErrorIs(t, cmd.Execute(), utils.ErrorConvertingStringToBool)
	})

	t.Run("no field to update", func(t *testing.T) {
		f, _, _ := testutils.NewFactory(&httpmock.Registry{})
		cmd := NewCmd(f)
		cmd.SetArgs(ids)

		require.ErrorIs(t, cmd.Execute(), msg.ErrorNoFieldInformed)
	})

	t.Run("global flags are not a field to update", func(t *testing.T) {
		f, _, _ := testutils.NewFactory(&httpmock.Registry{})
		// The root command's --format is inherited into the command's flags.
		root := &cobra.Command{Use: "azion"}
		root.PersistentFlags().String("format", "", "")
		root.AddCommand(NewCmd(f))
		root.SetArgs(append([]string{"workload-deployment", "--format", "json"}, ids...))

		require.ErrorIs(t, root.Execute(), msg.ErrorNoFieldInformed)
	})
}
