package environments

import (
	"context"
	"net/http"
	"os"
	"testing"

	"github.com/aziontech/azion-cli/pkg/api/v6/v6test"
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

const env42 = "/environments/42"

func client(api *v6test.API) *Client { return NewClient(api.Client(), v6test.URL, "token") }

func environment(id int64, name string) map[string]any {
	return map[string]any{
		"id":                id,
		"name":              name,
		"description":       "staging site",
		"deployment_policy": "versioned_urls",
		"log_verbosity":     "normal",
		"robots_policy":     "noindex",
		"branch_tracking":   map[string]any{"enabled": true, "mode": "branch_is", "branch_match": "main"},
		"version_id":        "E1",
		"version_state":     "ready",
		"last_editor":       "someone",
		"last_modified":     "2026-11-23T15:00:39Z",
		"product_version":   "1.0",
	}
}

func TestList(t *testing.T) {
	api := &v6test.API{}
	api.On("GET", "/environments", v6test.JSON(v6test.Page(environment(1, "a"), environment(2, "b"))))

	res, err := client(api).List(context.Background(), &contracts.ListOptions{Page: 2, PageSize: 10})

	require.NoError(t, err)
	require.Len(t, res.GetResults(), 2)
	assert.Equal(t, int64(2), res.GetResults()[1].GetId())
	assert.Equal(t, "versioned_urls", res.GetResults()[0].GetDeploymentPolicy())
}

// The query is checked through a transport that records the URL: the fake
// matches on the path only.
func TestListSendsTheOptions(t *testing.T) {
	var query string
	api := &v6test.API{}
	api.On("GET", "/environments", v6test.JSON(v6test.Page()))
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

func TestRetrieve(t *testing.T) {
	api := &v6test.API{}
	api.On("GET", env42, v6test.JSON(v6test.Data(environment(42, "staging"))))

	e, err := client(api).Retrieve(context.Background(), 42)

	require.NoError(t, err)
	assert.Equal(t, "staging", e.GetName())
	assert.Equal(t, "staging site", e.GetDescription())
	assert.Equal(t, "main", e.GetBranchTracking().BranchMatch)
}

func TestRetrieveNotFound(t *testing.T) {
	api := &v6test.API{}
	api.On("GET", env42, v6test.Status(404, map[string]any{"errors": []map[string]any{{"detail": "Not found."}}}))

	_, err := client(api).Retrieve(context.Background(), 42)

	assert.ErrorIs(t, err, utils.ErrorNotFound404)
}

func TestPartialUpdateSendsOnlyWhatIsSet(t *testing.T) {
	api := &v6test.API{}
	api.On("PATCH", env42, v6test.JSON(v6test.Data(environment(42, "renamed"))))
	name := "renamed"

	e, err := client(api).PartialUpdate(context.Background(), 42, sdk.PatchedEnvironmentRequest{Name: &name})

	require.NoError(t, err)
	assert.Equal(t, "renamed", e.GetName())
	assert.Equal(t, map[string]any{"name": "renamed"}, api.Bodies("PATCH", env42)[0])
	assert.Zero(t, api.Count("PUT", env42))
}

func TestPartialUpdateNameInUse(t *testing.T) {
	api := &v6test.API{}
	api.On("PATCH", env42, v6test.Status(409, map[string]any{"errors": []map[string]any{{"detail": "An environment with this name already exists"}}}))
	name := "taken"

	_, err := client(api).PartialUpdate(context.Background(), 42, sdk.PatchedEnvironmentRequest{Name: &name})

	assert.ErrorIs(t, err, utils.ErrorNameInUse)
}

func TestDelete(t *testing.T) {
	api := &v6test.API{}
	api.On("DELETE", env42, v6test.Status(204))

	require.NoError(t, client(api).Delete(context.Background(), 42))
	assert.Equal(t, 1, api.Count("DELETE", env42))
}

func TestDeleteFails(t *testing.T) {
	api := &v6test.API{}
	api.On("DELETE", env42, v6test.Status(403, map[string]any{"errors": []map[string]any{{"detail": "forbidden"}}}))

	require.Error(t, client(api).Delete(context.Background(), 42))
}
