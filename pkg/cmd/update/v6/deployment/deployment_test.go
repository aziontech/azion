package deployment

import (
	"fmt"
	"net/http"
	"os"
	"testing"

	msg "github.com/aziontech/azion-cli/messages/update/deployment"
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

	// No prompt is expected unless a test sets one.
	askInput = func(prompt string) (string, error) {
		t.Errorf("unexpected prompt %q", prompt)
		return "", nil
	}
	t.Cleanup(func() { askInput = utils.AskInput })

	// patch registers a PATCH to the deployment that checks the body sent.
	patch := func(t *testing.T, id string, want map[string]interface{}) *httpmock.Registry {
		mock := &httpmock.Registry{}
		mock.Register(
			httpmock.REST("PATCH", "deployments/"+id),
			httpmock.WithHeader(httpmock.RESTPayload(http.StatusOK, string(response), func(payload map[string]interface{}) {
				assert.Equal(t, want, payload)
			}), "Content-Type", "application/json"),
		)
		return mock
	}

	t.Run("update deployment", func(t *testing.T) {
		mock := patch(t, "1337", map[string]interface{}{"name": "renamed"})

		f, out, _ := testutils.NewFactory(mock)
		cmd := NewCmd(f)
		cmd.SetArgs([]string{"--deployment-id", "1337", "--name", "renamed"})

		require.NoError(t, cmd.Execute())
		assert.Equal(t, fmt.Sprintf(msg.OutputSuccess, 1337)+fmt.Sprintf(msg.OutputVersion, "D7A2B9C1", "draft"), out.String())
		mock.Verify(t)
	})

	t.Run("update every setting", func(t *testing.T) {
		mock := patch(t, "1337", map[string]interface{}{
			"name":              "renamed",
			"description":       "Main site",
			"binding_policy":    "STRICT",
			"deployment_policy": "versioned_urls",
		})

		f, _, _ := testutils.NewFactory(mock)
		cmd := NewCmd(f)
		cmd.SetArgs([]string{
			"--deployment-id", "1337", "--name", "renamed", "--description", "Main site",
			"--binding-policy", "strict", "--deployment-policy", "versioned_urls",
		})

		require.NoError(t, cmd.Execute())
		mock.Verify(t)
	})

	t.Run("an empty description is sent, not dropped", func(t *testing.T) {
		mock := patch(t, "1337", map[string]interface{}{"description": ""})

		f, _, _ := testutils.NewFactory(mock)
		cmd := NewCmd(f)
		cmd.SetArgs([]string{"--deployment-id", "1337", "--description", ""})

		require.NoError(t, cmd.Execute())
		mock.Verify(t)
	})

	t.Run("update with file", func(t *testing.T) {
		mock := patch(t, "1337", map[string]interface{}{
			"name": "renamed",
			"strategy_defaults": map[string]interface{}{
				"skew_protection": map[string]interface{}{"enabled": true, "default_ttl_seconds": float64(300)},
			},
		})

		f, _, _ := testutils.NewFactory(mock)
		cmd := NewCmd(f)
		cmd.SetArgs([]string{"--deployment-id", "1337", "--file", "./fixtures/update.json"})

		require.NoError(t, cmd.Execute())
		mock.Verify(t)
	})

	t.Run("a missing id is asked for", func(t *testing.T) {
		askInput = func(prompt string) (string, error) {
			assert.Equal(t, msg.AskInputDeploymentID, prompt)
			return "1337", nil
		}
		mock := patch(t, "1337", map[string]interface{}{"name": "renamed"})

		f, _, _ := testutils.NewFactory(mock)
		cmd := NewCmd(f)
		cmd.SetArgs([]string{"--name", "renamed"})

		require.NoError(t, cmd.Execute())
		mock.Verify(t)
	})

	t.Run("an invalid id typed", func(t *testing.T) {
		askInput = func(string) (string, error) { return "abc", nil }

		f, _, _ := testutils.NewFactory(&httpmock.Registry{})
		cmd := NewCmd(f)
		cmd.SetArgs([]string{"--name", "renamed"})

		require.ErrorIs(t, cmd.Execute(), msg.ErrorInvalidDeploymentID)
	})

	t.Run("a file with no field is not a field to update", func(t *testing.T) {
		f, _, _ := testutils.NewFactory(&httpmock.Registry{})
		cmd := NewCmd(f)
		cmd.SetArgs([]string{"--deployment-id", "1337", "--file", "./fixtures/no_field.json"})

		require.ErrorIs(t, cmd.Execute(), msg.ErrorNoFieldInformed)
	})

	t.Run("a file with a setting flag", func(t *testing.T) {
		f, _, _ := testutils.NewFactory(&httpmock.Registry{})
		cmd := NewCmd(f)
		cmd.SetArgs([]string{"--deployment-id", "1337", "--file", "./fixtures/update.json", "--name", "other"})

		require.EqualError(t, cmd.Execute(), fmt.Sprintf(msg.ErrorFileWithSettingFlag.Error(), "name"))
	})

	t.Run("invalid binding policy", func(t *testing.T) {
		f, _, _ := testutils.NewFactory(&httpmock.Registry{})
		cmd := NewCmd(f)
		cmd.SetArgs([]string{"--deployment-id", "1337", "--binding-policy", "LOOSE"})

		require.ErrorIs(t, cmd.Execute(), msg.ErrorInvalidBindingPolicy)
	})

	t.Run("bad request", func(t *testing.T) {
		mock := &httpmock.Registry{}
		mock.Register(
			httpmock.REST("PATCH", "deployments/1337"),
			httpmock.StatusStringResponse(http.StatusBadRequest, `{"errors": [{"detail": "invalid field deployment_policy"}]}`),
		)

		f, _, _ := testutils.NewFactory(mock)
		cmd := NewCmd(f)
		cmd.SetArgs([]string{"--deployment-id", "1337", "--deployment-policy", "nope"})

		require.Error(t, cmd.Execute())
	})

	t.Run("no field to update", func(t *testing.T) {
		f, _, _ := testutils.NewFactory(&httpmock.Registry{})
		cmd := NewCmd(f)
		cmd.SetArgs([]string{"--deployment-id", "1337"})

		require.ErrorIs(t, cmd.Execute(), msg.ErrorNoFieldInformed)
	})

	t.Run("global flags are not a field to update", func(t *testing.T) {
		f, _, _ := testutils.NewFactory(&httpmock.Registry{})
		// The root command's --format is inherited into the command's flags.
		root := &cobra.Command{Use: "azion"}
		root.PersistentFlags().String("format", "", "")
		root.AddCommand(NewCmd(f))
		root.SetArgs([]string{"deployment", "--deployment-id", "42", "--format", "json"})

		require.ErrorIs(t, root.Execute(), msg.ErrorNoFieldInformed)
	})
}
