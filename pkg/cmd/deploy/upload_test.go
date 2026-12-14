package deploy

import (
	"os"
	"path/filepath"
	"sort"
	"testing"

	"github.com/stretchr/testify/require"
)

// writeTree creates each file (with any parent directories) under root.
func writeTree(t *testing.T, root string, files ...string) {
	t.Helper()
	for _, f := range files {
		p := filepath.Join(root, f)
		require.NoError(t, os.MkdirAll(filepath.Dir(p), 0o755))
		require.NoError(t, os.WriteFile(p, []byte("x"), 0o644))
	}
}

func TestCollectFileInfosSkipsGitMetadata(t *testing.T) {
	root := t.TempDir()
	writeTree(t, root,
		"index.js",
		".gitignore",
		".github/workflows/ci.yml",
		".git/config",
		".git/objects/ab/cdef",
		"sub/.git", // worktree/submodule pointer file
		"sub/main.js",
		"node_modules/dep/index.js",
	)

	cmd := &DeployCmd{FilepathWalk: filepath.Walk}
	infos, err := CollectFileInfos(root, cmd)
	require.NoError(t, err)

	var got []string
	for _, i := range infos {
		got = append(got, filepath.ToSlash(i.Path))
	}
	sort.Strings(got)

	require.Equal(t, []string{
		"/.github/workflows/ci.yml",
		"/.gitignore",
		"/index.js",
		"/sub/main.js",
	}, got)
}
