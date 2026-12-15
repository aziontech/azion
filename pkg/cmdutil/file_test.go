package cmdutil

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// An export is readable by its owner only, whatever the umask.
func TestWriteDetailsToFileIsPrivate(t *testing.T) {
	out := filepath.Join(t.TempDir(), "nested", "describe.json")

	require.NoError(t, WriteDetailsToFile([]byte(`{"id":1}`), out))

	info, err := os.Stat(out)
	require.NoError(t, err)
	assert.Equal(t, os.FileMode(0o600), info.Mode().Perm())
	data, err := os.ReadFile(out)
	require.NoError(t, err)
	assert.Equal(t, `{"id":1}`, string(data))
}
