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

func TestUpdate(t *testing.T) {
	logger.New(zapcore.DebugLevel)

	tests := []struct {
		name     string
		file     string
		args     []string
		url      string
		response string
	}{
		{
			name:     "type from flag, file without type",
			file:     `{"name": "My Connector"}`,
			args:     []string{"--connector-id", "1337", "--type", "http"},
			url:      "workspace/connectors/1337",
			response: response("http", httpAttributes),
		},
		{
			name:     "type read from file",
			file:     `{"type": "storage", "name": "My Connector"}`,
			args:     []string{"--connector-id", "1337"},
			url:      "workspace/connectors/1337",
			response: response("storage", storageAttributes),
		},
		{
			name:     "id and type read from file",
			file:     `{"id": 4242, "type": "http", "name": "My Connector"}`,
			url:      "workspace/connectors/4242",
			response: response("http", httpAttributes),
		},
		{
			name:     "flags take precedence over file",
			file:     `{"id": 4242, "type": "http", "name": "My Connector"}`,
			args:     []string{"--connector-id", "1337", "--type", "storage"},
			url:      "workspace/connectors/1337",
			response: response("storage", storageAttributes),
		},
		{
			name:     "live_ingest",
			file:     `{"name": "My Connector"}`,
			args:     []string{"--connector-id", "1337", "--type", "live_ingest"},
			url:      "workspace/connectors/1337",
			response: response("live_ingest", liveIngestAttributes),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mock := &httpmock.Registry{}
			mock.Register(
				httpmock.REST(http.MethodPatch, tt.url),
				httpmock.JSONFromString(tt.response),
			)

			f, stdout, _ := testutils.NewFactory(mock)

			cmd := NewCmd(f)
			cmd.SetArgs(append([]string{"--file", writeFile(t, tt.file)}, tt.args...))

			err := cmd.Execute()

			require.NoError(t, err)
			require.Equal(t, fmt.Sprintf(msg.UpdateOutputSuccess, 1337), stdout.String())
		})
	}

	t.Run("invalid type sends no request", func(t *testing.T) {
		f, _, _ := testutils.NewFactory(&httpmock.Registry{})

		cmd := NewCmd(f)
		cmd.SetArgs([]string{"--connector-id", "1337", "--type", "ftp", "--file", writeFile(t, `{"name": "My Connector"}`)})

		err := cmd.Execute()

		require.ErrorContains(t, err, "Invalid Connector type 'ftp'")
		require.ErrorContains(t, err, "http, storage, live_ingest")
	})

	t.Run("bad request", func(t *testing.T) {
		mock := &httpmock.Registry{}
		mock.Register(
			httpmock.REST(http.MethodPatch, "workspace/connectors/1337"),
			httpmock.StatusStringResponse(http.StatusBadRequest, `{"details": "invalid"}`),
		)

		f, _, _ := testutils.NewFactory(mock)

		cmd := NewCmd(f)
		cmd.SetArgs([]string{"--connector-id", "1337", "--type", "http", "--file", writeFile(t, `{"name": "My Connector"}`)})

		require.Error(t, cmd.Execute())
	})
}
