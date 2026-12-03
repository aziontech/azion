package storage

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/aziontech/azion-cli/pkg/api/v6/v6test"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDescribeBucket(t *testing.T) {
	fake := &v6test.API{}
	fake.On("GET", buckets+"/site", v6test.JSON(v6test.Data(bucket("site"))))
	f, out := factory(t, fake)

	cmd := NewBucketCmd(NewBucket(f))
	cmd.SetArgs([]string{"--name", "site"})

	require.NoError(t, cmd.Execute())
	for _, want := range []string{"Name:", "site", "Workloads Access:", "read_only", "State:", "executed", "Last Editor:", "someone"} {
		assert.Contains(t, out.String(), want)
	}
}

func TestDescribeBucketJSON(t *testing.T) {
	fake := &v6test.API{}
	fake.On("GET", buckets+"/site", v6test.JSON(v6test.Data(bucket("site"))))
	f, out := factory(t, fake)
	f.Format = "json"

	cmd := NewBucketCmd(NewBucket(f))
	cmd.SetArgs([]string{"--name", "site"})

	require.NoError(t, cmd.Execute())
	assert.Contains(t, out.String(), `"workloads_access": "read_only"`)
	assert.Contains(t, out.String(), `"state": "executed"`)
}

func TestDescribeBucketNotFound(t *testing.T) {
	fake := &v6test.API{}
	f, _ := factory(t, fake)

	cmd := NewBucketCmd(NewBucket(f))
	cmd.SetArgs([]string{"--name", "gone"})

	require.Error(t, cmd.Execute())
}

func TestDescribeObjectPrintsContent(t *testing.T) {
	fake := &v6test.API{}
	fake.On("GET", buckets+"/site/objects/index.html", v6test.Response{
		Status: 200, Body: "<h1>hi</h1>", Header: map[string]string{"Content-Type": "text/html"},
	})
	f, out := factory(t, fake)

	cmd := NewObjectCmd(NewObject(f))
	cmd.SetArgs([]string{"--bucket-name", "site", "--object-key", "index.html"})

	require.NoError(t, cmd.Execute())
	assert.Contains(t, out.String(), "<h1>hi</h1>")
}

func TestDescribeObjectWritesOut(t *testing.T) {
	fake := &v6test.API{}
	fake.On("GET", buckets+"/site/objects/index.html", v6test.Response{
		Status: 200, Body: "<h1>hi</h1>", Header: map[string]string{"Content-Type": "text/html"},
	})
	f, out := factory(t, fake)
	dir := t.TempDir()
	f.Out = filepath.Join(dir, "nested", "index.html")

	cmd := NewObjectCmd(NewObject(f))
	cmd.SetArgs([]string{"--bucket-name", "site", "--object-key", "index.html"})

	require.NoError(t, cmd.Execute())
	data, err := os.ReadFile(f.Out)
	require.NoError(t, err)
	assert.Equal(t, "<h1>hi</h1>", string(data))
	assert.Contains(t, out.String(), "File successfully written to: "+f.Out)
	assert.NotContains(t, out.String(), "<h1>hi</h1>", "with --out the content goes to the file only")
}

// A download that fails half-way must leave neither a partial file at --out
// nor the temporary one beside it.
func TestDescribeObjectFailedCopyLeavesNoFile(t *testing.T) {
	f, _ := factory(t, &v6test.API{})
	dir := t.TempDir()
	f.Out = filepath.Join(dir, "index.html")

	o := NewObject(f)
	o.Get = func(context.Context, string, string) (io.ReadCloser, error) {
		return io.NopCloser(io.MultiReader(strings.NewReader("<h1>"), failingReader{})), nil
	}
	cmd := NewObjectCmd(o)
	cmd.SetArgs([]string{"--bucket-name", "site", "--object-key", "index.html"})

	require.Error(t, cmd.Execute())
	entries, err := os.ReadDir(dir)
	require.NoError(t, err)
	assert.Empty(t, entries)
}

type failingReader struct{}

func (failingReader) Read([]byte) (int, error) { return 0, errors.New("connection reset") }

// A downloaded object is private (0600), also when it replaces a file with a
// wider mode: the replacement is a new inode, possibly in another group.
func TestDescribeObjectOutPermissions(t *testing.T) {
	for name, tc := range map[string]struct {
		existing os.FileMode // 0 for none
		want     os.FileMode
	}{
		"new file":             {0, 0o600},
		"replaces a 0600 file": {0o600, 0o600},
		"replaces a 0640 file": {0o640, 0o600},
		"replaces a 0644 file": {0o644, 0o600},
	} {
		t.Run(name, func(t *testing.T) {
			fake := &v6test.API{}
			fake.On("GET", buckets+"/site/objects/secret.txt", v6test.Response{
				Status: 200, Body: "private", Header: map[string]string{"Content-Type": "text/plain"},
			})
			f, _ := factory(t, fake)
			f.Out = filepath.Join(t.TempDir(), "secret.txt")
			if tc.existing != 0 {
				require.NoError(t, os.WriteFile(f.Out, []byte("old"), tc.existing))
				require.NoError(t, os.Chmod(f.Out, tc.existing))
			}

			cmd := NewObjectCmd(NewObject(f))
			cmd.SetArgs([]string{"--bucket-name", "site", "--object-key", "secret.txt"})

			require.NoError(t, cmd.Execute())
			info, err := os.Stat(f.Out)
			require.NoError(t, err)
			assert.Equal(t, tc.want, info.Mode().Perm())
			data, err := os.ReadFile(f.Out)
			require.NoError(t, err)
			assert.Equal(t, "private", string(data))
		})
	}
}
