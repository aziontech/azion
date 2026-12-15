package purge

import (
	"context"
	"io"
	"os"
	"testing"

	"github.com/aziontech/azion-cli/pkg/api/v6/v6test"
	"github.com/aziontech/azion-cli/pkg/logger"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap/zapcore"
)

func TestMain(m *testing.M) {
	logger.New(zapcore.DebugLevel)
	os.Exit(m.Run())
}

func client(api *v6test.API) *Client { return NewClient(api.Client(), v6test.URL, "token") }

func accepted() v6test.Response {
	return v6test.Status(201, map[string]any{"data": map[string]any{"items": []string{"www.example.com"}, "layer": "cache"}})
}

func TestPurgeCache(t *testing.T) {
	for _, purgeType := range []string{TypeURL, TypeWildcard, TypeCacheKey} {
		t.Run(purgeType, func(t *testing.T) {
			path := "/workspace/purge/" + purgeType
			api := &v6test.API{}
			api.On("POST", path, accepted())

			err := client(api).PurgeCache(context.Background(), []string{"www.example.com", "www.pudim.com"}, purgeType, "cache")

			require.NoError(t, err)
			require.Equal(t, 1, api.Count("POST", path))
			assert.Equal(t, map[string]any{
				"items": []any{"www.example.com", "www.pudim.com"},
				"layer": "cache",
			}, api.Bodies("POST", path)[0])
		})
	}
}

func TestPurgeCacheLeavesAnEmptyLayerOut(t *testing.T) {
	path := "/workspace/purge/" + TypeURL
	api := &v6test.API{}
	api.On("POST", path, accepted())

	require.NoError(t, client(api).PurgeCache(context.Background(), []string{"www.example.com"}, TypeURL, ""))
	assert.Equal(t, map[string]any{"items": []any{"www.example.com"}}, api.Bodies("POST", path)[0])
}

func TestPurgeCacheFails(t *testing.T) {
	api := &v6test.API{}
	api.On("POST", "/workspace/purge/"+TypeURL, v6test.Status(400, map[string]any{"errors": []map[string]any{{"detail": "invalid url"}}}))

	require.Error(t, client(api).PurgeCache(context.Background(), []string{"invalid"}, TypeURL, "cache"))
}

// A cache key can carry a cookie value, so the debug log names how many items
// are purged and never the items.
func TestPurgeCacheKeepsTheItemsOutOfTheLog(t *testing.T) {
	path := "/workspace/purge/" + TypeCacheKey
	api := &v6test.API{}
	api.On("POST", path, accepted())

	// The logger writes to stdout.
	stdout := os.Stdout
	r, w, err := os.Pipe()
	require.NoError(t, err)
	os.Stdout = w
	logger.New(zapcore.DebugLevel)
	t.Cleanup(func() {
		os.Stdout = stdout
		logger.New(zapcore.DebugLevel)
	})

	purgeErr := client(api).PurgeCache(context.Background(), []string{"www.domain.com/@@session=s3cr3t"}, TypeCacheKey, "cache")
	require.NoError(t, w.Close())
	logged, err := io.ReadAll(r)
	require.NoError(t, err)

	require.NoError(t, purgeErr)
	assert.Contains(t, string(logged), "Purge cache")
	assert.NotContains(t, string(logged), "s3cr3t")
}
