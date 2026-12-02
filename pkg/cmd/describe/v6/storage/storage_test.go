package storage

import (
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
