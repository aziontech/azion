package connector

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"github.com/aziontech/azion-cli/pkg/logger"
	"go.uber.org/zap/zapcore"

	msg "github.com/aziontech/azion-cli/messages/connector"
	"github.com/aziontech/azion-cli/pkg/httpmock"
	"github.com/aziontech/azion-cli/pkg/testutils"
	"github.com/stretchr/testify/require"
)

const (
	httpAttributes       = `{"addresses": [{"address": "example.com"}]}`
	storageAttributes    = `{"bucket": "my-bucket"}`
	liveIngestAttributes = `{"region": "us-east-1"}`
)

func response(connectorType, attributes string) string {
	return fmt.Sprintf(`{"state": "executed", "data": {"id": 1337, "name": "My Connector", "active": true, "type": %q, "attributes": %s}}`, connectorType, attributes)
}

func writeFile(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "connector.json")
	require.NoError(t, os.WriteFile(path, []byte(content), 0600))
	return path
}

func TestCreate(t *testing.T) {
	logger.New(zapcore.DebugLevel)

	tests := []struct {
		name     string
		file     string
		args     []string
		response string
	}{
		{
			name:     "type read from file",
			file:     `{"type": "http", "name": "My Connector", "attributes": ` + httpAttributes + `}`,
			response: response("http", httpAttributes),
		},
		{
			name:     "type from flag, file without type",
			file:     `{"name": "My Connector", "attributes": ` + httpAttributes + `}`,
			args:     []string{"--type", "http"},
			response: response("http", httpAttributes),
		},
		{
			name:     "storage",
			file:     `{"type": "storage", "name": "My Connector", "attributes": ` + storageAttributes + `}`,
			response: response("storage", storageAttributes),
		},
		{
			name:     "type flag takes precedence over type from file",
			file:     `{"type": "http", "name": "My Connector", "attributes": ` + storageAttributes + `}`,
			args:     []string{"--type", "storage"},
			response: response("storage", storageAttributes),
		},
		{
			name:     "live_ingest",
			file:     `{"name": "My Connector", "attributes": ` + liveIngestAttributes + `}`,
			args:     []string{"--type", "live_ingest"},
			response: response("live_ingest", liveIngestAttributes),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mock := &httpmock.Registry{}
			mock.Register(
				httpmock.REST(http.MethodPost, "workspace/connectors"),
				httpmock.JSONFromString(tt.response),
			)

			f, stdout, _ := testutils.NewFactory(mock)

			cmd := NewCmd(f)
			cmd.SetArgs(append([]string{"--file", writeFile(t, tt.file)}, tt.args...))

			err := cmd.Execute()

			require.NoError(t, err)
			require.Equal(t, fmt.Sprintf(msg.CreateOutputSuccess, 1337), stdout.String())
		})
	}

	t.Run("invalid type sends no request", func(t *testing.T) {
		f, _, _ := testutils.NewFactory(&httpmock.Registry{})

		cmd := NewCmd(f)
		cmd.SetArgs([]string{"--type", "ftp", "--file", writeFile(t, `{"name": "My Connector"}`)})

		err := cmd.Execute()

		require.ErrorContains(t, err, "Invalid Connector type 'ftp'")
		require.ErrorContains(t, err, "http, storage, live_ingest")
	})

	t.Run("file missing required field", func(t *testing.T) {
		f, _, _ := testutils.NewFactory(&httpmock.Registry{})

		cmd := NewCmd(f)
		cmd.SetArgs([]string{"--type", "storage", "--file", writeFile(t, `{"attributes": `+storageAttributes+`}`)})

		err := cmd.Execute()

		require.ErrorContains(t, err, "name")
	})

	t.Run("file not found", func(t *testing.T) {
		f, _, _ := testutils.NewFactory(&httpmock.Registry{})

		cmd := NewCmd(f)
		cmd.SetArgs([]string{"--type", "http", "--file", filepath.Join(t.TempDir(), "missing.json")})

		require.Error(t, cmd.Execute())
	})

	t.Run("bad request", func(t *testing.T) {
		mock := &httpmock.Registry{}
		mock.Register(
			httpmock.REST(http.MethodPost, "workspace/connectors"),
			httpmock.StatusStringResponse(http.StatusBadRequest, `{"details": "invalid"}`),
		)

		f, _, _ := testutils.NewFactory(mock)

		cmd := NewCmd(f)
		cmd.SetArgs([]string{"--file", writeFile(t, `{"type": "storage", "name": "My Connector", "attributes": `+storageAttributes+`}`)})

		require.Error(t, cmd.Execute())
	})
}
