package storage

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/aziontech/azion-cli/pkg/api/v6/v6test"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUpdateBucket(t *testing.T) {
	fake := &v6test.API{}
	fake.On("PATCH", buckets+"/site", v6test.JSON(v6test.Data(bucket("site"))))
	f, out := factory(t, fake)

	cmd := NewBucketCmd(NewBucket(f))
	cmd.SetArgs([]string{"--name", "site", "--workloads-access", "restricted"})

	require.NoError(t, cmd.Execute())
	assert.Equal(t, []map[string]any{{"workloads_access": "restricted"}}, fake.Bodies("PATCH", buckets+"/site"))
	assert.Contains(t, out.String(), "Bucket updated successfully")
}

func TestUpdateObject(t *testing.T) {
	const path = buckets + "/site/objects/a.json"
	fake := &v6test.API{}
	fake.On("PUT", path, v6test.JSON(v6test.Data(map[string]any{"object_key": "a.json"})))
	f, out := factory(t, fake)
	src := filepath.Join(t.TempDir(), "a.json")
	require.NoError(t, os.WriteFile(src, []byte(`{"v":2}`), 0o600))

	cmd := NewObjectCmd(NewObject(f))
	cmd.SetArgs([]string{"--bucket-name", "site", "--object-key", "a.json", "--source", src})

	require.NoError(t, cmd.Execute(), fake.Summary())
	assert.Equal(t, map[string]any{"v": float64(2)}, fake.Bodies("PUT", path)[0])
	assert.Contains(t, out.String(), "Object updated successfully")
}
