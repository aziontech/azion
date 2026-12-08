package origin

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"github.com/aziontech/azion-cli/pkg/logger"
	"go.uber.org/zap/zapcore"

	msg "github.com/aziontech/azion-cli/messages/origin"
	"github.com/aziontech/azion-cli/pkg/httpmock"
	"github.com/aziontech/azion-cli/pkg/testutils"
	"github.com/stretchr/testify/require"
)

func TestUpdate(t *testing.T) {
	logger.New(zapcore.DebugLevel)
	t.Run("update origin", func(t *testing.T) {
		mock := &httpmock.Registry{}

		mock.Register(
			httpmock.REST(http.MethodPatch, "edge_applications/1673635839/origins/03a6e7bf-8e26-49c7-a66e-ab8eaa425086"),
			httpmock.JSONFromFile("./fixtures/response.json"),
		)

		f, stdout, _ := testutils.NewFactory(mock)
		cmd := NewCmd(f)

		cmd.SetArgs([]string{
			"--application-id", "1673635839",
			"--origin-key", "03a6e7bf-8e26-49c7-a66e-ab8eaa425086",
			"--name", "onepiece",
			"--addresses", "asdfsd.cvdf",
			"--host-header", "asdfsdfsd.cvdf",
		})

		err := cmd.Execute()
		require.NoError(t, err)

		require.Equal(t, fmt.Sprintf(msg.UpdateOutputSuccess, "03a6e7bf-8e26-49c7-a66e-ab8eaa425086"), stdout.String())
	})

	t.Run("bad request", func(t *testing.T) {
		mock := &httpmock.Registry{}
		mock.Register(
			httpmock.REST(http.MethodPatch, "edge_applications/1673635839/origins/03a6e7bf-8e26-49c7-a66e-ab8eaa425086"),
			httpmock.StatusStringResponse(http.StatusBadRequest, `{"details": "invalid field active"}`),
		)

		f, _, _ := testutils.NewFactory(mock)

		cmd := NewCmd(f)

		cmd.SetArgs([]string{
			"--application-id", "1673635839",
			"--origin-key", "03a6e7bf-8e26-49c7-a66e-ab8eaa425086",
			"--name", "onepiece",
			"--addresses", "asdfsd.cvdf",
			"--host-header", "asdfsdfsd.cvdf",
		})

		err := cmd.Execute()

		require.Error(t, err)
	})

	t.Run("update with file", func(t *testing.T) {
		mock := &httpmock.Registry{}

		mock.Register(
			httpmock.REST(http.MethodPatch, "edge_applications/1673635839/origins/03a6e7bf-8e26-49c7-a66e-ab8eaa425086"),
			httpmock.JSONFromFile("./fixtures/response.json"),
		)

		f, stdout, _ := testutils.NewFactory(mock)

		cmd := NewCmd(f)

		cmd.SetArgs([]string{
			"--application-id", "1673635839",
			"--origin-key", "03a6e7bf-8e26-49c7-a66e-ab8eaa425086",
			"--file", "./fixtures/update.json",
		})

		err := cmd.Execute()

		require.NoError(t, err)
		require.Equal(t, fmt.Sprintf(msg.UpdateOutputSuccess, "03a6e7bf-8e26-49c7-a66e-ab8eaa425086"), stdout.String())
	})

	t.Run("update with file reads origin_key from file", func(t *testing.T) {
		mock := &httpmock.Registry{}

		mock.Register(
			httpmock.REST(http.MethodPatch, "edge_applications/1673635839/origins/11111111-2222-3333-4444-555555555555"),
			httpmock.JSONFromFile("./fixtures/response.json"),
		)

		f, stdout, _ := testutils.NewFactory(mock)

		cmd := NewCmd(f)

		path := filepath.Join(t.TempDir(), "update.json")
		require.NoError(t, os.WriteFile(path, []byte(`{"origin_key": "11111111-2222-3333-4444-555555555555", "name": "onepiece"}`), 0600))

		cmd.SetArgs([]string{
			"--application-id", "1673635839",
			"--file", path,
		})

		err := cmd.Execute()

		require.NoError(t, err)
		require.Equal(t, fmt.Sprintf(msg.UpdateOutputSuccess, "03a6e7bf-8e26-49c7-a66e-ab8eaa425086"), stdout.String())
	})

	t.Run("origin-key flag takes precedence over origin_key from file", func(t *testing.T) {
		mock := &httpmock.Registry{}

		mock.Register(
			httpmock.REST(http.MethodPatch, "edge_applications/1673635839/origins/03a6e7bf-8e26-49c7-a66e-ab8eaa425086"),
			httpmock.JSONFromFile("./fixtures/response.json"),
		)

		f, stdout, _ := testutils.NewFactory(mock)

		cmd := NewCmd(f)

		path := filepath.Join(t.TempDir(), "update.json")
		require.NoError(t, os.WriteFile(path, []byte(`{"origin_key": "11111111-2222-3333-4444-555555555555", "name": "onepiece"}`), 0600))

		cmd.SetArgs([]string{
			"--application-id", "1673635839",
			"--origin-key", "03a6e7bf-8e26-49c7-a66e-ab8eaa425086",
			"--file", path,
		})

		err := cmd.Execute()

		require.NoError(t, err)
		require.Equal(t, fmt.Sprintf(msg.UpdateOutputSuccess, "03a6e7bf-8e26-49c7-a66e-ab8eaa425086"), stdout.String())
	})
}
