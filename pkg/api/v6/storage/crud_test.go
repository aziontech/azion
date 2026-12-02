package storage

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"github.com/aziontech/azion-cli/pkg/api/v6/v6test"
	"github.com/aziontech/azion-cli/pkg/contracts"
	"github.com/aziontech/azion-cli/utils"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// notEmpty is the API's answer to deleting a bucket that holds objects, as
// captured from the v6 API: a 400 with code 17006.
func notEmpty() v6test.Response {
	return v6test.Status(http.StatusBadRequest, map[string]any{"errors": []map[string]any{{
		"code": "17006", "title": "Cannot Delete Non Empty Bucket", "status": "400",
		"detail": "Unable to delete a non-empty bucket. Additionally, objects deleted within the last 24 hours are also taken into consideration.",
	}}})
}

func object(key string, folder bool) map[string]any {
	return map[string]any{"key": key, "size": 3, "is_folder": folder, "last_modified": "2026-11-23T15:00:39Z"}
}

func TestListBuckets(t *testing.T) {
	api := &v6test.API{}
	api.On("GET", buckets, v6test.JSON(v6test.Page(bucket("a"), bucket("b"))))

	res, err := client(api).ListBuckets(context.Background(), &contracts.ListOptions{Page: 2, PageSize: 1000})

	require.NoError(t, err)
	require.Len(t, res.GetResults(), 2)
	assert.Equal(t, "b", res.GetResults()[1].GetName())
	assert.Equal(t, "executed", res.GetResults()[0].GetState())
}

// Pagination the SDK would drop or wrap around is refused before any call:
// int32(4294967297) is 1, so that page size would quietly list one bucket.
func TestListBucketsRefusesInvalidPagination(t *testing.T) {
	for name, tc := range map[string]struct {
		opts contracts.ListOptions
		want error
	}{
		"negative page":        {contracts.ListOptions{Page: -1}, ErrInvalidPage},
		"negative page size":   {contracts.ListOptions{PageSize: -5}, ErrInvalidPageSize},
		"page size over int32": {contracts.ListOptions{PageSize: 4294967297}, ErrInvalidPageSize},
	} {
		t.Run(name, func(t *testing.T) {
			api := &v6test.API{}

			_, err := client(api).ListBuckets(context.Background(), &tc.opts)

			require.ErrorIs(t, err, tc.want)
			assert.Empty(t, api.Calls)
		})
	}
}

func TestListBucketsZeroIsUnspecified(t *testing.T) {
	api := &v6test.API{}
	api.On("GET", buckets, v6test.JSON(v6test.Page(bucket("a"))))

	_, err := client(api).ListBuckets(context.Background(), &contracts.ListOptions{})

	require.NoError(t, err)
	assert.Equal(t, 1, api.Count("GET", buckets))
}

func TestGetBucketNotFound(t *testing.T) {
	api := &v6test.API{}
	api.On("GET", buckets+"/gone", v6test.Status(404, map[string]any{"errors": []map[string]any{{"detail": "Not found."}}}))

	_, err := client(api).GetBucket(context.Background(), "gone")

	require.ErrorIs(t, err, utils.ErrorNotFound404)
}

func TestUpdateBucketSendsOnlyTheAccess(t *testing.T) {
	api := &v6test.API{}
	api.On("PATCH", buckets+"/site", v6test.JSON(v6test.Data(bucket("site"))))

	require.NoError(t, client(api).UpdateBucket(context.Background(), "site", "restricted"))
	assert.Equal(t, []map[string]any{{"workloads_access": "restricted"}}, api.Bodies("PATCH", buckets+"/site"))
}

// The not-empty refusal must stay recognisable: the delete command empties
// the bucket, or schedules its deletion, on that error alone.
func TestDeleteBucketNotEmptyIsRecognised(t *testing.T) {
	api := &v6test.API{}
	api.On("DELETE", buckets+"/full", notEmpty())

	err := client(api).DeleteBucket(context.Background(), "full")

	require.ErrorIs(t, err, ErrBucketNotEmpty)
	assert.True(t, IsBucketNotEmpty(err))
	assert.Contains(t, err.Error(), "Unable to delete a non-empty bucket")
}

// Only the API's code identifies the refusal. A refusal for another reason
// whose text happens to say "non-empty" must not be mistaken for it: the
// command would delete the bucket's objects on it.
func TestDeleteBucketLookalikeIsNotRecognised(t *testing.T) {
	for name, res := range map[string]v6test.Response{
		"conflict naming a resource": v6test.Status(http.StatusConflict, map[string]any{"errors": []map[string]any{{
			"detail": "Cannot delete a bucket referenced by another resource. References: my-non-empty-site (id: 239486)",
		}}}),
		"400 with another code": v6test.Status(http.StatusBadRequest, map[string]any{"errors": []map[string]any{{
			"code": "10001", "detail": "bucket is not empty enough",
		}}}),
		"not-empty code on a 5xx": v6test.Status(http.StatusBadGateway, map[string]any{"errors": []map[string]any{{
			"code": "17006",
		}}}),
	} {
		t.Run(name, func(t *testing.T) {
			api := &v6test.API{}
			api.On("DELETE", buckets+"/site", res)

			err := client(api).DeleteBucket(context.Background(), "site")

			require.Error(t, err)
			assert.False(t, IsBucketNotEmpty(err), "got %v", err)
		})
	}
}

func TestIsBucketNotEmpty(t *testing.T) {
	assert.False(t, IsBucketNotEmpty(nil))
	assert.False(t, IsBucketNotEmpty(errors.New("bucket is not empty")), "text alone does not count")
	assert.True(t, IsBucketNotEmpty(fmt.Errorf("wrapped: %w", ErrBucketNotEmpty)))
}

func TestDeleteAllObjectsFollowsPagesAndSkipsFolders(t *testing.T) {
	const objects = buckets + "/site/objects"
	api := &v6test.API{}
	api.On("GET", objects,
		v6test.JSON(map[string]any{"continuation_token": "next", "results": []any{object("a.txt", false), object("dir/", true)}}),
		v6test.JSON(map[string]any{"continuation_token": nil, "results": []any{object("dir/b.txt", false)}}),
	)
	api.On("DELETE", objects+"/a.txt", v6test.Status(200, v6test.Data(map[string]any{"object_key": "a.txt"})))
	api.On("DELETE", objects+"/dir/b.txt", v6test.Status(200, v6test.Data(map[string]any{"object_key": "dir/b.txt"})))

	n, err := client(api).DeleteAllObjects(context.Background(), "site")

	require.NoError(t, err, api.Summary())
	assert.Equal(t, 2, n)
	assert.Equal(t, 2, api.Count("GET", objects))
	assert.Equal(t, 0, api.Count("DELETE", objects+"/dir/"), "folders are not deleted one by one")
}

// A token the API already gave means no progress: emptying stops with what
// it deleted so far instead of requesting the same page forever.
func TestDeleteAllObjectsStopsOnARepeatedToken(t *testing.T) {
	const objects = buckets + "/site/objects"
	api := &v6test.API{}
	api.On("GET", objects,
		v6test.JSON(map[string]any{"continuation_token": "t1", "results": []any{object("a.txt", false)}}),
		v6test.JSON(map[string]any{"continuation_token": "t2", "results": []any{object("dir/", true)}}),
		// From here on the API keeps answering t1 with no objects: the fake
		// repeats its last response, so without the guard this never ends.
		v6test.JSON(map[string]any{"continuation_token": "t1", "results": []any{}}),
	)
	api.On("DELETE", objects+"/a.txt", v6test.Status(200, v6test.Data(map[string]any{"object_key": "a.txt"})))

	n, err := client(api).DeleteAllObjects(context.Background(), "site")

	require.ErrorIs(t, err, ErrRepeatedToken)
	assert.Equal(t, 1, n, "the objects deleted before the repeat are counted")
	assert.Equal(t, 3, api.Count("GET", objects))
}

func TestDeleteAllObjectsStopsOnError(t *testing.T) {
	const objects = buckets + "/site/objects"
	api := &v6test.API{}
	api.On("GET", objects, v6test.JSON(map[string]any{"continuation_token": nil, "results": []any{object("a.txt", false), object("b.txt", false)}}))
	api.On("DELETE", objects+"/a.txt", v6test.Status(403))

	n, err := client(api).DeleteAllObjects(context.Background(), "site")

	require.ErrorIs(t, err, utils.ErrorForbidden403)
	assert.Equal(t, 0, n)
	assert.Equal(t, 0, api.Count("DELETE", objects+"/b.txt"))
}

// The content is read back from the SDK's temporary copy, which closing the
// reader removes.
func TestGetObjectStreamsAndRemovesTheTempFile(t *testing.T) {
	api := &v6test.API{}
	api.On("GET", buckets+"/site/objects/index.html", v6test.Response{
		Status: 200, Body: "<h1>hi</h1>", Header: map[string]string{"Content-Type": "text/html"},
	})

	content, err := client(api).GetObject(context.Background(), "site", "index.html")
	require.NoError(t, err)

	tmp, ok := content.(*tempFile)
	require.True(t, ok, "the content is read from the SDK's temporary file, not a copy in memory")
	name := tmp.Name()
	data, err := io.ReadAll(content)
	require.NoError(t, err)
	assert.Equal(t, "<h1>hi</h1>", string(data))
	_, err = os.Stat(name)
	require.NoError(t, err, "the file stays until the reader is closed")

	require.NoError(t, content.Close())
	_, err = os.Stat(name)
	assert.ErrorIs(t, err, os.ErrNotExist)
}

func TestGetObjectNotFound(t *testing.T) {
	api := &v6test.API{}
	api.On("GET", buckets+"/site/objects/gone", v6test.Status(404, map[string]any{"errors": []map[string]any{{"detail": "Not found."}}}))

	_, err := client(api).GetObject(context.Background(), "site", "gone")

	require.ErrorIs(t, err, utils.ErrorNotFound404)
}

func TestCreateObjectSendsContentType(t *testing.T) {
	src := filepath.Join(t.TempDir(), "a.json")
	require.NoError(t, os.WriteFile(src, []byte(`{"a":1}`), 0o600))
	file, err := os.Open(src)
	require.NoError(t, err)
	defer file.Close()

	var gotType string
	api := &v6test.API{}
	api.On("POST", buckets+"/site/objects/data/a.json", v6test.Status(201, v6test.Data(map[string]any{"object_key": "data/a.json"})))
	c := NewClient(&http.Client{Transport: roundTrip(func(r *http.Request) (*http.Response, error) {
		gotType = r.Header.Get("Content-Type")
		return api.RoundTrip(r)
	})}, v6test.URL, "token")

	require.NoError(t, c.CreateObject(context.Background(), "site", "data/a.json", "application/json", file))
	assert.Equal(t, "application/json", gotType)
	assert.Equal(t, map[string]any{"a": float64(1)}, api.Bodies("POST", buckets+"/site/objects/data/a.json")[0])
}

func TestObjectCallsRefuseAnEmptyKey(t *testing.T) {
	c := client(&v6test.API{})
	ctx := context.Background()

	require.ErrorIs(t, c.DeleteObject(ctx, "site", ""), errEmptyKey)
	require.ErrorIs(t, c.CreateObject(ctx, "site", "", "", nil), errEmptyKey)
	require.ErrorIs(t, c.UpdateObject(ctx, "site", "", "", nil), errEmptyKey)
	_, err := c.GetObject(ctx, "site", "")
	require.ErrorIs(t, err, errEmptyKey)
}

type roundTrip func(*http.Request) (*http.Response, error)

func (f roundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

// A negative page size is refused before any call, not sent as the default.
func TestListObjectsRefusesNegativePageSize(t *testing.T) {
	api := &v6test.API{}

	_, err := client(api).ListObjects(context.Background(), "site", ObjectListOptions{PageSize: -1})

	require.ErrorIs(t, err, ErrInvalidObjectPageSize)
	assert.Empty(t, api.Calls)
}
