package devicegroups

import (
	"testing"

	"github.com/aziontech/azion-cli/pkg/httpmock"
	"github.com/aziontech/azion-cli/pkg/logger"
	"github.com/aziontech/azion-cli/pkg/testutils"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap/zapcore"
)

func TestList(t *testing.T) {
	logger.New(zapcore.DebugLevel)

	t.Run("list device groups", func(t *testing.T) {
		mock := &httpmock.Registry{}
		mock.Register(
			httpmock.REST("GET", "workspace/applications/1234/device_groups"),
			httpmock.JSONFromFile("./fixtures/response.json"),
		)

		f, stdout, _ := testutils.NewFactory(mock)
		cmd := NewCmd(f)
		cmd.SetArgs([]string{"--application-id", "1234"})

		_, err := cmd.ExecuteC()
		require.NoError(t, err)
		assert.Contains(t, stdout.String(), "1111")
		assert.Contains(t, stdout.String(), "mobile")
		assert.Contains(t, stdout.String(), "(Mobile|Android)")
		assert.NotContains(t, stdout.String(), "CREATED AT")
	})

	t.Run("list with details", func(t *testing.T) {
		mock := &httpmock.Registry{}
		mock.Register(
			httpmock.REST("GET", "workspace/applications/1234/device_groups"),
			httpmock.JSONFromFile("./fixtures/response.json"),
		)

		f, stdout, _ := testutils.NewFactory(mock)
		cmd := NewCmd(f)
		cmd.SetArgs([]string{"--application-id", "1234", "--details"})

		_, err := cmd.ExecuteC()
		require.NoError(t, err)
		assert.Contains(t, stdout.String(), "CREATED AT")
		assert.Contains(t, stdout.String(), "2026-01-02 03:04:05")
	})
}
