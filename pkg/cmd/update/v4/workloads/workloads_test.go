package workloads

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"github.com/aziontech/azion-cli/pkg/logger"
	"go.uber.org/zap/zapcore"

	msg "github.com/aziontech/azion-cli/messages/update/workloads"
	"github.com/aziontech/azion-cli/pkg/httpmock"
	"github.com/aziontech/azion-cli/pkg/testutils"
	"github.com/stretchr/testify/require"
)

var successResponse string = `
{
  "state": "executed",
  "data": {
    "id": 1337,
    "name": "Updated Workload",
    "active": true,
    "domains": ["www.testhere.com"]
  }
}
`

func writeFile(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "update.json")
	require.NoError(t, os.WriteFile(path, []byte(content), 0600))
	return path
}

func TestUpdate(t *testing.T) {
	logger.New(zapcore.DebugLevel)

	tests := []struct {
		name string
		url  string
		args func(t *testing.T) []string
	}{
		{
			name: "update with flags",
			url:  "workspace/workloads/1337",
			args: func(t *testing.T) []string {
				return []string{"--workload-id", "1337", "--name", "Updated Workload", "--active", "false"}
			},
		},
		{
			name: "update domains",
			url:  "workspace/workloads/1337",
			args: func(t *testing.T) []string {
				return []string{"--workload-id", "1337", "--domains", "www.testhere.com,www.pudim.com"}
			},
		},
		{
			name: "update with file reads id from file",
			url:  "workspace/workloads/4242",
			args: func(t *testing.T) []string {
				return []string{"--file", writeFile(t, `{"id": 4242, "name": "From File"}`)}
			},
		},
		{
			name: "id flag takes precedence over id from file",
			url:  "workspace/workloads/1337",
			args: func(t *testing.T) []string {
				return []string{"--workload-id", "1337", "--file", writeFile(t, `{"id": 4242, "name": "From File"}`)}
			},
		},
		{
			name: "update with file and id flag",
			url:  "workspace/workloads/1337",
			args: func(t *testing.T) []string {
				return []string{"--workload-id", "1337", "--file", writeFile(t, `{"name": "From File"}`)}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mock := &httpmock.Registry{}
			mock.Register(
				httpmock.REST("PATCH", tt.url),
				httpmock.JSONFromString(successResponse),
			)

			f, stdout, _ := testutils.NewFactory(mock)

			cmd := NewCmd(f)
			cmd.SetArgs(tt.args(t))

			err := cmd.Execute()

			require.NoError(t, err)
			require.Equal(t, fmt.Sprintf(msg.OutputSuccess, 1337), stdout.String())
		})
	}

	t.Run("bad request", func(t *testing.T) {
		mock := &httpmock.Registry{}
		mock.Register(
			httpmock.REST("PATCH", "workspace/workloads/1234"),
			httpmock.StatusStringResponse(http.StatusBadRequest, `{"details": "invalid field active"}`),
		)

		f, _, _ := testutils.NewFactory(mock)

		cmd := NewCmd(f)
		cmd.SetArgs([]string{"--workload-id", "1234", "--name", "x"})

		err := cmd.Execute()

		require.Error(t, err)
	})

	t.Run("invalid active flag", func(t *testing.T) {
		f, _, _ := testutils.NewFactory(&httpmock.Registry{})

		cmd := NewCmd(f)
		cmd.SetArgs([]string{"--workload-id", "1234", "--active", "unactive"})

		err := cmd.Execute()

		require.ErrorIs(t, err, msg.ErrorActiveFlag)
	})
}
