package applications

import (
	"context"
	"net/http"
	"os"
	"testing"

	"github.com/aziontech/azion-cli/pkg/api/v6/v6test"
	"github.com/aziontech/azion-cli/pkg/api/v6/version"
	"github.com/aziontech/azion-cli/pkg/contracts"
	"github.com/aziontech/azion-cli/pkg/logger"
	"github.com/aziontech/azion-cli/utils"
	sdk "github.com/aziontech/azionapi-v6-go-sdk/azion-api"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap/zapcore"
)

func TestMain(m *testing.M) {
	logger.New(zapcore.DebugLevel)
	os.Exit(m.Run())
}

const versions = "/workspace/applications/42/versions"

func client(api *v6test.API) *Client { return NewClient(api.Client(), v6test.URL, "token") }

func TestCreate(t *testing.T) {
	api := &v6test.API{}
	api.On("POST", "/workspace/applications", v6test.JSON(v6test.Data(v6test.Version(42, "site", "V1", "draft"))))

	app, err := client(api).Create(context.Background(), sdk.ApplicationRequest{Name: "site"})

	require.NoError(t, err)
	assert.Equal(t, int64(42), app.GetId())
	assert.Equal(t, "V1", app.GetVersionId())
	assert.Equal(t, "site", api.Bodies("POST", "/workspace/applications")[0]["name"])
}

// The list filter may return near matches; only the exact name counts.
func TestFindByNameIsExact(t *testing.T) {
	api := &v6test.API{}
	api.On("GET", "/workspace/applications", v6test.JSON(v6test.Page(v6test.Version(1, "site-old", "V", "ready"), v6test.Version(2, "site", "V", "ready"))))

	app, found, err := client(api).FindByName(context.Background(), "site")

	require.NoError(t, err)
	require.True(t, found)
	assert.Equal(t, int64(2), app.GetId())
}

func TestVersionOperations(t *testing.T) {
	api := &v6test.API{}
	api.On("POST", versions, v6test.JSON(v6test.Version(42, "site", "V2", "draft")))
	api.On("PUT", versions+"/V2", v6test.JSON(v6test.Version(42, "site", "V2", "draft")))
	api.On("POST", versions+"/V2/build", v6test.Status(202))
	api.On("POST", versions+"/V2/cancel", v6test.Status(202))
	api.On("GET", versions+"/V2", v6test.JSON(v6test.Version(42, "site", "V2", "building")))
	c := client(api)
	ctx := context.Background()

	vid, err := c.CreateVersion(ctx, 42, "", "azion-cli deploy")
	require.NoError(t, err)
	assert.Equal(t, "V2", vid)
	assert.Equal(t, map[string]any{"comment": "azion-cli deploy"}, api.Bodies("POST", versions)[0], "no source_version: the API clones the latest Ready")

	_, err = c.UpdateVersion(ctx, 42, "V2", sdk.ApplicationRequest{Name: "site"})
	require.NoError(t, err)
	require.NoError(t, c.Build(ctx, 42, "V2", "deploy"))
	require.NoError(t, c.CancelBuild(ctx, 42, "V2"))

	state, err := c.VersionState(ctx, 42, "V2")
	require.NoError(t, err)
	assert.Equal(t, version.Building, state)
}

// Errors go through the same handling as v4: the same messages and sentinels.
func TestErrorsAreTheV4Ones(t *testing.T) {
	api := &v6test.API{}
	api.On("POST", "/workspace/applications", v6test.Status(409, map[string]any{"detail": "name in use"}))
	api.On("GET", versions+"/GONE", v6test.Status(404, map[string]any{"detail": "not found"}))
	api.On("PUT", versions+"/V1", v6test.Status(400, map[string]any{"detail": "modules: invalid"}))
	c := client(api)
	ctx := context.Background()

	_, err := c.Create(ctx, sdk.ApplicationRequest{Name: "site"})
	assert.ErrorIs(t, err, utils.ErrorNameInUse)

	_, err = c.GetVersion(ctx, 42, "GONE")
	assert.ErrorIs(t, err, utils.ErrorNotFound404)

	_, err = c.UpdateVersion(ctx, 42, "V1", sdk.ApplicationRequest{Name: "site"})
	assert.ErrorContains(t, err, "modules: invalid", "the 400 body reaches the user, as in v4")
}

// The reads a wait polls also carry the status, so the wait can retry a 429
// after Retry-After and stop on a 404.
func TestPolledReadsCarryTheStatus(t *testing.T) {
	api := &v6test.API{}
	api.On("GET", versions+"/V1", v6test.Response{Status: 429, Body: map[string]any{"detail": "slow down"}, Header: map[string]string{"Retry-After": "2"}})
	api.On("GET", versions+"/GONE", v6test.Status(404, map[string]any{"detail": "not found"}))
	c := client(api)

	_, err := c.VersionState(context.Background(), 42, "V1")
	retry, after := version.Retryable(err)
	assert.True(t, retry)
	assert.Equal(t, "2s", after.String())

	_, err = c.VersionState(context.Background(), 42, "GONE")
	retry, _ = version.Retryable(err)
	assert.False(t, retry)
	assert.ErrorIs(t, err, utils.ErrorNotFound404)
}

func TestSubResources(t *testing.T) {
	api := &v6test.API{}
	api.On("GET", versions+"/V1/cache_settings", v6test.JSON(v6test.Page(map[string]any{"id": 5, "name": "static"})))
	api.On("POST", versions+"/V1/request_rules", v6test.JSON(v6test.Data(map[string]any{"id": 7, "name": "r"})))
	api.On("PUT", versions+"/V1/request_rules/order", v6test.JSON(v6test.Page()))
	api.On("DELETE", versions+"/V1/device_groups/3", v6test.Status(200, map[string]any{}))
	c := client(api)
	ctx := context.Background()

	list, err := c.ListCacheSettings(ctx, 42, "V1", &contracts.ListOptions{Page: 1, PageSize: 100})
	require.NoError(t, err)
	assert.Equal(t, "static", list.GetResults()[0].GetName())

	rule, err := c.CreateRequestRule(ctx, 42, "V1", sdk.RequestPhaseRuleRequest{Name: "r"})
	require.NoError(t, err)
	assert.Equal(t, int64(7), rule.GetId())

	require.NoError(t, c.OrderRequestRules(ctx, 42, "V1", []int64{7, 8}))
	assert.Equal(t, []any{float64(7), float64(8)}, api.Bodies("PUT", versions+"/V1/request_rules/order")[0]["order"])

	require.NoError(t, c.DeleteDeviceGroup(ctx, 42, "V1", 3))
}

const app42 = "/workspace/applications/42"

func application(id int64, name string) map[string]any {
	return map[string]any{
		"id": id, "name": name, "debug": true, "version_id": "V1", "version_state": "draft",
		"last_editor": "someone", "last_modified": "2026-11-23T15:00:39Z", "product_version": "1.0",
		"modules": map[string]any{
			"cache":                   map[string]any{"enabled": true},
			"functions":               map[string]any{"enabled": true},
			"application_accelerator": map[string]any{"enabled": false},
			"image_processor":         map[string]any{"enabled": false},
		},
	}
}

func TestList(t *testing.T) {
	api := &v6test.API{}
	api.On("GET", "/workspace/applications", v6test.JSON(v6test.Page(application(1, "a"), application(2, "b"))))

	res, err := client(api).List(context.Background(), &contracts.ListOptions{Page: 2, PageSize: 10, OrderBy: "-name", Filter: "b"})

	require.NoError(t, err)
	require.Len(t, res.GetResults(), 2)
	assert.Equal(t, int64(2), res.GetResults()[1].GetId())
	assert.Equal(t, "V1", res.GetResults()[0].GetVersionId())
}

// The query is checked through a transport that records the URL: the fake
// matches on the path only.
func TestListSendsTheOptions(t *testing.T) {
	var query string
	api := &v6test.API{}
	api.On("GET", "/workspace/applications", v6test.JSON(v6test.Page()))
	rec := &http.Client{Transport: roundTripper(func(r *http.Request) (*http.Response, error) {
		query = r.URL.RawQuery
		return api.RoundTrip(r)
	})}

	_, err := NewClient(rec, v6test.URL, "token").List(context.Background(), &contracts.ListOptions{Page: 2, PageSize: 10, OrderBy: "-name", Filter: "b"})

	require.NoError(t, err)
	assert.Contains(t, query, "page=2")
	assert.Contains(t, query, "page_size=10")
	assert.Contains(t, query, "ordering=-name")
	assert.Contains(t, query, "name=b")
}

type roundTripper func(*http.Request) (*http.Response, error)

func (f roundTripper) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

// Pagination the SDK would drop or wrap around is refused before any call.
func TestListRefusesInvalidPagination(t *testing.T) {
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
			_, err := client(api).List(context.Background(), &tc.opts)
			assert.ErrorIs(t, err, tc.want)
			assert.Empty(t, api.Calls)
		})
	}
}

func TestGet(t *testing.T) {
	api := &v6test.API{}
	api.On("GET", app42, v6test.JSON(v6test.Data(application(42, "site"))))

	app, err := client(api).Get(context.Background(), 42)

	require.NoError(t, err)
	assert.Equal(t, "site", app.GetName())
	assert.True(t, app.GetDebug())
	assert.True(t, app.GetModules().Functions.GetEnabled())
}

func TestGetNotFound(t *testing.T) {
	api := &v6test.API{}
	api.On("GET", app42, v6test.Status(404, map[string]any{"errors": []map[string]any{{"detail": "Not found."}}}))

	_, err := client(api).Get(context.Background(), 42)

	require.Error(t, err)
}

func TestUpdateSendsOnlyWhatIsSet(t *testing.T) {
	api := &v6test.API{}
	api.On("PATCH", app42, v6test.JSON(v6test.Data(application(42, "renamed"))))
	name := "renamed"

	app, err := client(api).Update(context.Background(), 42, sdk.PatchedApplicationRequest{Name: &name})

	require.NoError(t, err)
	assert.Equal(t, "renamed", app.GetName())
	assert.Equal(t, map[string]any{"name": "renamed"}, api.Bodies("PATCH", app42)[0])
}

func TestUpdateNameInUse(t *testing.T) {
	api := &v6test.API{}
	api.On("PATCH", app42, v6test.Status(409, map[string]any{"errors": []map[string]any{{"detail": "An application with this name already exists"}}}))
	name := "taken"

	_, err := client(api).Update(context.Background(), 42, sdk.PatchedApplicationRequest{Name: &name})

	assert.ErrorIs(t, err, utils.ErrorNameInUse)
}

func TestDelete(t *testing.T) {
	api := &v6test.API{}
	api.On("DELETE", app42, v6test.Status(204))

	require.NoError(t, client(api).Delete(context.Background(), 42))
	assert.Equal(t, 1, api.Count("DELETE", app42))
}

func TestDeleteFails(t *testing.T) {
	api := &v6test.API{}
	api.On("DELETE", app42, v6test.Status(403, map[string]any{"errors": []map[string]any{{"detail": "forbidden"}}}))

	require.Error(t, client(api).Delete(context.Background(), 42))
}
