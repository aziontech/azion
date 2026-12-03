package storage

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/aziontech/azion-cli/pkg/api/v6/v6test"
	"github.com/aziontech/azion-cli/utils"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCreateBucketFromFlags(t *testing.T) {
	fake := &v6test.API{}
	fake.On("POST", buckets, v6test.Status(201, v6test.Data(bucket("site"))))
	f, out := factory(t, fake)

	cmd := NewBucketCmd(NewBucket(f))
	cmd.SetArgs([]string{"--name", "site", "--workloads-access", "read_write"})

	require.NoError(t, cmd.Execute())
	assert.Equal(t, map[string]any{"name": "site", "workloads_access": "read_write"}, fake.Bodies("POST", buckets)[0])
	assert.Contains(t, out.String(), "Bucket created successfully")
}

func TestCreateBucketAsksWhatIsMissing(t *testing.T) {
	fake := &v6test.API{}
	fake.On("POST", buckets, v6test.Status(201, v6test.Data(bucket("asked"))))
	f, _ := factory(t, fake)

	b := NewBucket(f)
	b.prompts.AskInput = func(string) (string, error) { return "asked", nil }
	b.prompts.Select = func(_ string, items []string) (string, error) { return items[2], nil }
	cmd := NewBucketCmd(b)
	cmd.SetArgs([]string{})

	require.NoError(t, cmd.Execute())
	assert.Equal(t, map[string]any{"name": "asked", "workloads_access": "restricted"}, fake.Bodies("POST", buckets)[0])
}

func TestCreateBucketFromFile(t *testing.T) {
	fake := &v6test.API{}
	fake.On("POST", buckets, v6test.Status(201, v6test.Data(bucket("site"))))
	f, _ := factory(t, fake)
	file := filepath.Join(t.TempDir(), "bucket.json")
	require.NoError(t, os.WriteFile(file, []byte(`{"name":"site","workloads_access":"read_only"}`), 0o600))

	cmd := NewBucketCmd(NewBucket(f))
	cmd.SetArgs([]string{"--file", file})

	require.NoError(t, cmd.Execute())
	assert.Equal(t, map[string]any{"name": "site", "workloads_access": "read_only"}, fake.Bodies("POST", buckets)[0])
}

func TestCreateBucketNameInUse(t *testing.T) {
	fake := &v6test.API{}
	fake.On("POST", buckets, v6test.Status(409, map[string]any{"errors": []map[string]any{{"detail": "bucket name is already in use"}}}))
	f, _ := factory(t, fake)

	cmd := NewBucketCmd(NewBucket(f))
	cmd.SetArgs([]string{"--name", "site", "--workloads-access", "read_only"})

	err := cmd.Execute()
	require.Error(t, err)
	assert.Contains(t, err.Error(), utils.ErrorNameInUse.Error())
}

func TestCreateObjectUploadsTheSource(t *testing.T) {
	const path = buckets + "/site/objects/data/a.json"
	fake := &v6test.API{}
	fake.On("POST", path, v6test.Status(201, v6test.Data(map[string]any{"object_key": "data/a.json"})))
	f, out := factory(t, fake)
	src := filepath.Join(t.TempDir(), "a.json")
	require.NoError(t, os.WriteFile(src, []byte(`{"a":1}`), 0o600))

	cmd := NewObjectCmd(NewObject(f))
	cmd.SetArgs([]string{"--bucket-name", "site", "--object-key", "data/a.json", "--source", src})

	require.NoError(t, cmd.Execute(), fake.Summary())
	assert.Equal(t, map[string]any{"a": float64(1)}, fake.Bodies("POST", path)[0])
	assert.Contains(t, out.String(), "Object created successfully")
}

func TestCreateObjectMissingSource(t *testing.T) {
	fake := &v6test.API{}
	f, _ := factory(t, fake)

	cmd := NewObjectCmd(NewObject(f))
	cmd.SetArgs([]string{"--bucket-name", "site", "--object-key", "a", "--source", filepath.Join(t.TempDir(), "nope")})

	require.Error(t, cmd.Execute())
	assert.Empty(t, fake.Calls, "nothing is sent when the file cannot be read")
}
