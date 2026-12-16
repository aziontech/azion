package applications

import (
	"context"
	"net/http"
	"testing"

	"github.com/aziontech/azion-cli/pkg/api/v6/v6test"
	"github.com/aziontech/azion-cli/pkg/contracts"
	"github.com/aziontech/azion-cli/utils"
	sdk "github.com/aziontech/azionapi-v6-go-sdk/azion-api"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	appCaches  = "/workspace/applications/42/cache_settings"
	appCache77 = appCaches + "/77"
)

func cacheSetting(id int64, name string) map[string]any {
	return map[string]any{
		"id": id, "name": name,
		"browser_cache": map[string]any{"behavior": "override", "max_age": 60},
		"modules": map[string]any{
			"cache": map[string]any{"behavior": "honor", "max_age": 120},
		},
	}
}

func TestListAppCacheSettings(t *testing.T) {
	var query string
	api := &v6test.API{}
	api.On("GET", appCaches, v6test.JSON(v6test.Page(cacheSetting(1, "a"), cacheSetting(2, "b"))))
	rec := &http.Client{Transport: roundTripper(func(r *http.Request) (*http.Response, error) {
		query = r.URL.RawQuery
		return api.RoundTrip(r)
	})}

	res, err := NewClient(rec, v6test.URL, "token").ListAppCacheSettings(context.Background(), 42,
		&contracts.ListOptions{Page: 2, PageSize: 10, OrderBy: "-name", Filter: "b"})

	require.NoError(t, err)
	require.Len(t, res.GetResults(), 2)
	assert.Equal(t, int64(2), res.GetResults()[1].GetId())
	assert.Equal(t, "override", res.GetResults()[0].BrowserCache.GetBehavior())
	assert.Contains(t, query, "page=2")
	assert.Contains(t, query, "page_size=10")
	assert.Contains(t, query, "ordering=-name")
	assert.Contains(t, query, "name=b")
}

// Pagination the SDK would drop or wrap around is refused before any call.
func TestListAppCacheSettingsRefusesInvalidPagination(t *testing.T) {
	for name, tc := range map[string]struct {
		opts contracts.ListOptions
		want error
	}{
		"negative page":       {contracts.ListOptions{Page: -1}, ErrInvalidPage},
		"negative page size":  {contracts.ListOptions{PageSize: -1}, ErrInvalidPageSize},
		"page size too large": {contracts.ListOptions{PageSize: 4294967297}, ErrInvalidPageSize},
	} {
		t.Run(name, func(t *testing.T) {
			api := &v6test.API{}
			_, err := client(api).ListAppCacheSettings(context.Background(), 42, &tc.opts)
			assert.ErrorIs(t, err, tc.want)
			assert.Empty(t, api.Calls)
		})
	}
}

func TestGetAppCacheSetting(t *testing.T) {
	api := &v6test.API{}
	api.On("GET", appCache77, v6test.JSON(v6test.Data(cacheSetting(77, "images"))))

	cs, err := client(api).GetAppCacheSetting(context.Background(), 42, 77)

	require.NoError(t, err)
	assert.Equal(t, int64(77), cs.GetId())
	assert.Equal(t, "images", cs.GetName())
	assert.Equal(t, int32(120), cs.Modules.Cache.GetMaxAge())
}

func TestGetAppCacheSettingNotFound(t *testing.T) {
	api := &v6test.API{}

	_, err := client(api).GetAppCacheSetting(context.Background(), 42, 77)

	assert.ErrorIs(t, err, utils.ErrorNotFound404)
}

func TestCreateAppCacheSetting(t *testing.T) {
	api := &v6test.API{}
	api.On("POST", appCaches, v6test.Status(http.StatusCreated, v6test.Data(cacheSetting(77, "images"))))

	cs, err := client(api).CreateAppCacheSetting(context.Background(), 42, sdk.CacheSettingRequest{Name: "images"})

	require.NoError(t, err)
	assert.Equal(t, int64(77), cs.GetId())
	assert.Equal(t, map[string]any{"name": "images"}, api.Bodies("POST", appCaches)[0])
}

func TestPatchAppCacheSettingSendsOnlyWhatIsSet(t *testing.T) {
	api := &v6test.API{}
	api.On("PATCH", appCache77, v6test.JSON(v6test.Data(cacheSetting(77, "renamed"))))

	req := sdk.PatchedCacheSettingRequest{}
	req.SetName("renamed")
	cs, err := client(api).PatchAppCacheSetting(context.Background(), 42, 77, req)

	require.NoError(t, err)
	assert.Equal(t, "renamed", cs.GetName())
	assert.Equal(t, map[string]any{"name": "renamed"}, api.Bodies("PATCH", appCache77)[0])
}

func TestDeleteAppCacheSetting(t *testing.T) {
	api := &v6test.API{}
	api.On("DELETE", appCache77, v6test.Status(http.StatusNoContent))

	require.NoError(t, client(api).DeleteAppCacheSetting(context.Background(), 42, 77))
	assert.Equal(t, 1, api.Count("DELETE", appCache77))
}

func TestDeleteAppCacheSettingFails(t *testing.T) {
	api := &v6test.API{}

	assert.ErrorIs(t, client(api).DeleteAppCacheSetting(context.Background(), 42, 77), utils.ErrorNotFound404)
}
