package storage

import (
	"context"
	"testing"

	api "github.com/aziontech/azion-cli/pkg/api/v6/storage"
	sdk "github.com/aziontech/azionapi-v6-go-sdk/azion-api"

	"github.com/aziontech/azion-cli/pkg/api/v6/v6test"
	"github.com/aziontech/azion-cli/pkg/token"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestListBuckets(t *testing.T) {
	fake := &v6test.API{}
	fake.On("GET", buckets, v6test.JSON(v6test.Page(bucket("alpha"), bucket("beta"))))
	f, out := factory(t, fake)

	cmd := NewBucketCmd(NewBucket(f))
	cmd.SetArgs([]string{"--page-size", "1000", "--details"})

	require.NoError(t, cmd.Execute())
	for _, want := range []string{"NAME", "WORKLOADS ACCESS", "STATE", "alpha", "beta", "read_only", "executed"} {
		assert.Contains(t, out.String(), want)
	}
}

func TestListBucketsError(t *testing.T) {
	fake := &v6test.API{}
	fake.On("GET", buckets, v6test.Status(401))
	f, _ := factory(t, fake)

	cmd := NewBucketCmd(NewBucket(f))
	cmd.SetArgs([]string{})

	require.Error(t, cmd.Execute())
}

// --next-page resumes from the token the previous page saved, as on v4.
func TestListObjectsNextPage(t *testing.T) {
	const objects = buckets + "/site/objects"
	fake := &v6test.API{}
	fake.On("GET", objects, v6test.JSON(map[string]any{"continuation_token": "page-3", "results": []any{
		map[string]any{"key": "a.txt", "size": 7, "is_folder": false},
	}}))
	f, out := factory(t, fake)

	saved := token.Settings{ContinuationToken: "page-2"}
	var sent api.ObjectListOptions
	o := NewObject(f)
	o.ReadSettings = func(string) (token.Settings, error) { return saved, nil }
	o.WriteSettings = func(s token.Settings, _ string) error { saved = s; return nil }
	list := o.List
	o.List = func(ctx context.Context, bucket string, opts api.ObjectListOptions) (*sdk.ResponseBucketObject, error) {
		sent = opts
		return list(ctx, bucket, opts)
	}
	cmd := NewObjectCmd(o)
	cmd.SetArgs([]string{"--bucket-name", "site", "--next-page", "--details"})

	require.NoError(t, cmd.Execute())
	assert.Equal(t, "page-2", sent.ContinuationToken)
	assert.Nil(t, sent.AllLevels, "the whole tree is the API default")
	assert.Equal(t, "page-3", saved.ContinuationToken)
	assert.Contains(t, out.String(), "a.txt")
}

func TestListObjectsFirstLevelAndPrefix(t *testing.T) {
	fake := &v6test.API{}
	fake.On("GET", buckets+"/site/objects", v6test.JSON(map[string]any{"continuation_token": nil, "results": []any{}}))
	f, _ := factory(t, fake)

	var sent api.ObjectListOptions
	o := NewObject(f)
	o.ReadSettings = func(string) (token.Settings, error) { return token.Settings{ContinuationToken: "stale"}, nil }
	o.WriteSettings = func(token.Settings, string) error { return nil }
	list := o.List
	o.List = func(ctx context.Context, bucket string, opts api.ObjectListOptions) (*sdk.ResponseBucketObject, error) {
		sent = opts
		return list(ctx, bucket, opts)
	}
	cmd := NewObjectCmd(o)
	cmd.SetArgs([]string{"--bucket-name", "site", "--prefix", "assets/", "--first-level"})

	require.NoError(t, cmd.Execute())
	assert.Equal(t, "assets/", sent.Prefix)
	require.NotNil(t, sent.AllLevels)
	assert.False(t, *sent.AllLevels)
	assert.Empty(t, sent.ContinuationToken, "without --next-page the listing starts over")
}

// A page that could not be delivered must not move the cursor: --out to a
// directory fails to write, and a retry with --next-page must get the same
// page again.
func TestListObjectsFailedOutputKeepsTheCursor(t *testing.T) {
	fake := &v6test.API{}
	fake.On("GET", buckets+"/site/objects", v6test.JSON(map[string]any{"continuation_token": "page-3", "results": []any{
		map[string]any{"key": "a.txt"},
	}}))
	f, _ := factory(t, fake)
	f.Out = t.TempDir()

	saved := token.Settings{ContinuationToken: "page-2"}
	writes := 0
	o := NewObject(f)
	o.ReadSettings = func(string) (token.Settings, error) { return saved, nil }
	o.WriteSettings = func(s token.Settings, _ string) error { writes++; saved = s; return nil }
	cmd := NewObjectCmd(o)
	cmd.SetArgs([]string{"--bucket-name", "site", "--next-page"})

	require.Error(t, cmd.Execute())
	assert.Equal(t, 0, writes)
	assert.Equal(t, "page-2", saved.ContinuationToken)
}
