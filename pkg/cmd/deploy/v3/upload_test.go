package deploy

import (
	"os"
	"path/filepath"
	"sort"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestReadAllFilesSkipsGitMetadata(t *testing.T) {
	root := t.TempDir()
	for _, f := range []string{
		"index.js",
		".gitignore",
		".github/workflows/ci.yml",
		".git/config",
		".git/objects/ab/cdef",
		"sub/.git", // worktree/submodule pointer file
		"sub/main.js",
		"node_modules/dep/index.js",
	} {
		p := filepath.Join(root, f)
		require.NoError(t, os.MkdirAll(filepath.Dir(p), 0o755))
		require.NoError(t, os.WriteFile(p, []byte("x"), 0o644))
	}

	cmd := &DeployCmd{FilepathWalk: filepath.Walk, Open: os.Open}
	files, err := ReadAllFiles(root, cmd)
	require.NoError(t, err)

	var got []string
	for _, f := range files {
		got = append(got, filepath.ToSlash(f.Path))
		f.FileContent.Close()
	}
	sort.Strings(got)

	require.Equal(t, []string{
		"/.github/workflows/ci.yml",
		"/.gitignore",
		"/index.js",
		"/sub/main.js",
	}, got)
}
