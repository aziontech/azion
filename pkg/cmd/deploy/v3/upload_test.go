package deploy

import (
	"os"
	"path/filepath"
	"sort"
	"testing"

	"github.com/aziontech/azion-cli/pkg/logger"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap/zapcore"
)

func TestReadAllFilesSkipsGitMetadata(t *testing.T) {
	logger.New(zapcore.DebugLevel)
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

// A ".git" symlink to a directory must be skipped on its own: returning
// SkipDir for it would make filepath.Walk drop every sibling after it.
func TestReadAllFilesGitSymlinkKeepsSiblings(t *testing.T) {
	logger.New(zapcore.DebugLevel)
	gitDir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(gitDir, "config"), []byte("x"), 0o644))

	root := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(root, "sub"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(root, "index.js"), []byte("x"), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(root, "sub", "main.js"), []byte("x"), 0o644))
	require.NoError(t, os.Symlink(gitDir, filepath.Join(root, ".git")))

	cmd := &DeployCmd{FilepathWalk: filepath.Walk, Open: os.Open}
	files, err := ReadAllFiles(root, cmd)
	require.NoError(t, err)

	var got []string
	for _, f := range files {
		got = append(got, filepath.ToSlash(f.Path))
		f.FileContent.Close()
	}
	sort.Strings(got)

	require.Equal(t, []string{"/index.js", "/sub/main.js"}, got)
}

// A batch ZIP left in the temp directory by an earlier, larger run (or by
// another project) must not be uploaded with this run's batches.
func TestZipBatchesIgnoreStaleZips(t *testing.T) {
	logger.New(zapcore.DebugLevel)
	tmp := t.TempDir()
	t.Setenv("TMPDIR", tmp)
	stale := filepath.Join(tmp, "batch_2.zip")
	require.NoError(t, os.WriteFile(stale, []byte("old project"), 0o644))

	root := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(root, "index.js"), []byte("x"), 0o644))
	cmd := &DeployCmd{FilepathWalk: filepath.Walk, Open: os.Open}
	files, err := ReadAllFiles(root, cmd)
	require.NoError(t, err)

	zipPaths, err := CreateZipsInBatches(files)
	require.NoError(t, err)
	require.Equal(t, []string{filepath.Join(tmp, "batch_1.zip")}, zipPaths)

	listZip, err := ReadZip(zipPaths)
	require.NoError(t, err)
	require.Len(t, listZip, 1)
	require.Equal(t, "/batch_1.zip", filepath.ToSlash(listZip[0].Path))

	// Cleanup removes this run's ZIPs and leaves files it did not write.
	removeZips(listZip, zipPaths)
	require.NoFileExists(t, filepath.Join(tmp, "batch_1.zip"))
	require.FileExists(t, stale)
}
