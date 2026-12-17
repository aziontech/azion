package environment

import (
	"fmt"
	"net/http"
	"os"
	"testing"

	msg "github.com/aziontech/azion-cli/messages/update/environment"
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

	// patch registers a PATCH to the environment that checks the body sent.
	patch := func(t *testing.T, id string, want map[string]interface{}) *httpmock.Registry {
		mock := &httpmock.Registry{}
		mock.Register(
			httpmock.REST("PATCH", "environments/"+id),
			httpmock.WithHeader(httpmock.RESTPayload(http.StatusOK, string(response), func(payload map[string]interface{}) {
				assert.Equal(t, want, payload)
			}), "Content-Type", "application/json"),
		)
		return mock
	}

	t.Run("update environment", func(t *testing.T) {
		mock := patch(t, "1337", map[string]interface{}{"name": "renamed"})

		f, out, _ := testutils.NewFactory(mock)
		cmd := NewCmd(f)
		cmd.SetArgs([]string{"--environment-id", "1337", "--name", "renamed"})

		require.NoError(t, cmd.Execute())
		assert.Equal(t, fmt.Sprintf(msg.OutputSuccess, 1337)+fmt.Sprintf(msg.OutputVersion, "E7A2B9C1", "draft"), out.String())
		mock.Verify(t)
	})

	t.Run("update every setting", func(t *testing.T) {
		mock := patch(t, "1337", map[string]interface{}{
			"name":          "renamed",
			"description":   "Staging site",
			"log_verbosity": "verbose",
			"robots_policy": "noindex",
		})

		f, _, _ := testutils.NewFactory(mock)
		cmd := NewCmd(f)
		cmd.SetArgs([]string{
			"--environment-id", "1337", "--name", "renamed", "--description", "Staging site",
			"--log-verbosity", "verbose", "--robots-policy", "noindex",
		})

		require.NoError(t, cmd.Execute())
		mock.Verify(t)
	})

	t.Run("an empty description is sent, not dropped", func(t *testing.T) {
		mock := patch(t, "1337", map[string]interface{}{"description": ""})

		f, _, _ := testutils.NewFactory(mock)
		cmd := NewCmd(f)
		cmd.SetArgs([]string{"--environment-id", "1337", "--description", ""})

		require.NoError(t, cmd.Execute())
		mock.Verify(t)
	})

	t.Run("update with file", func(t *testing.T) {
		mock := patch(t, "1337", map[string]interface{}{
			"name":            "renamed",
			"branch_tracking": map[string]interface{}{"enabled": true, "mode": "branch_starts_with", "branch_match": "release/"},
		})

		f, _, _ := testutils.NewFactory(mock)
		cmd := NewCmd(f)
		cmd.SetArgs([]string{"--environment-id", "1337", "--file", "./fixtures/update.json"})

		require.NoError(t, cmd.Execute())
		mock.Verify(t)
	})

	t.Run("a missing id is asked for", func(t *testing.T) {
		askInput = func(prompt string) (string, error) {
			assert.Equal(t, msg.AskInputEnvironmentID, prompt)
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

		require.ErrorIs(t, cmd.Execute(), msg.ErrorInvalidEnvironmentID)
	})

	t.Run("a file with no field is not a field to update", func(t *testing.T) {
		f, _, _ := testutils.NewFactory(&httpmock.Registry{})
		cmd := NewCmd(f)
		cmd.SetArgs([]string{"--environment-id", "1337", "--file", "./fixtures/no_field.json"})

		require.ErrorIs(t, cmd.Execute(), msg.ErrorNoFieldInformed)
	})

	t.Run("a file with a setting flag", func(t *testing.T) {
		f, _, _ := testutils.NewFactory(&httpmock.Registry{})
		cmd := NewCmd(f)
		cmd.SetArgs([]string{"--environment-id", "1337", "--file", "./fixtures/update.json", "--name", "other"})

		require.EqualError(t, cmd.Execute(), fmt.Sprintf(msg.ErrorFileWithSettingFlag.Error(), "name"))
	})

	t.Run("the deployment policy has no flag", func(t *testing.T) {
		f, _, _ := testutils.NewFactory(&httpmock.Registry{})
		cmd := NewCmd(f)
		cmd.SetArgs([]string{"--environment-id", "1337", "--deployment-policy", "versioned_urls"})

		require.Error(t, cmd.Execute())
	})

	t.Run("bad request", func(t *testing.T) {
		mock := &httpmock.Registry{}
		mock.Register(
			httpmock.REST("PATCH", "environments/1337"),
			httpmock.StatusStringResponse(http.StatusBadRequest, `{"errors": [{"detail": "invalid field robots_policy"}]}`),
		)

		f, _, _ := testutils.NewFactory(mock)
		cmd := NewCmd(f)
		cmd.SetArgs([]string{"--environment-id", "1337", "--robots-policy", "nope"})

		require.Error(t, cmd.Execute())
	})

	t.Run("no field to update", func(t *testing.T) {
		f, _, _ := testutils.NewFactory(&httpmock.Registry{})
		cmd := NewCmd(f)
		cmd.SetArgs([]string{"--environment-id", "1337"})

		require.ErrorIs(t, cmd.Execute(), msg.ErrorNoFieldInformed)
	})

	t.Run("global flags are not a field to update", func(t *testing.T) {
		f, _, _ := testutils.NewFactory(&httpmock.Registry{})
		// The root command's --format is inherited into the command's flags.
		root := &cobra.Command{Use: "azion"}
		root.PersistentFlags().String("format", "", "")
		root.AddCommand(NewCmd(f))
		root.SetArgs([]string{"environment", "--environment-id", "42", "--format", "json"})

		require.ErrorIs(t, root.Execute(), msg.ErrorNoFieldInformed)
	})
}
