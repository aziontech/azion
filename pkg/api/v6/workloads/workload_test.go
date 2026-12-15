package workloads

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

const wl42 = "/workspace/workloads/42"

func client(api *v6test.API) *Client { return NewClient(api.Client(), v6test.URL, "token") }

func workload(id int64, name string) map[string]any {
	return map[string]any{
		"id": id, "name": name, "infrastructure": 1,
		"workload_domain": "abc123.map.azionedge.net", "workload_domain_allow_access": true,
		"bindings": []map[string]any{{
			"environment_id": 7, "deployment_id": 9,
			"domains": []map[string]any{{"domain": "www.example.com"}},
		}},
		"version_id": "W1", "version_state": "ready",
		"last_editor": "someone", "last_modified": "2026-11-23T15:00:39Z", "product_version": "1.0",
	}
}

func TestCreate(t *testing.T) {
	api := &v6test.API{}
	api.On("POST", "/workspace/workloads", v6test.JSON(v6test.Data(workload(42, "wl"))))

	wl, err := client(api).Create(context.Background(), sdk.WorkloadRequest{Name: "wl"})

	require.NoError(t, err)
	assert.Equal(t, int64(42), wl.GetId())
	assert.Equal(t, "W1", wl.GetVersionId())
	assert.Equal(t, map[string]any{"name": "wl"}, api.Bodies("POST", "/workspace/workloads")[0])
}

func TestList(t *testing.T) {
	api := &v6test.API{}
	api.On("GET", "/workspace/workloads", v6test.JSON(v6test.Page(workload(1, "a"), workload(2, "b"))))

	res, err := client(api).List(context.Background(), &contracts.ListOptions{Page: 2, PageSize: 10})

	require.NoError(t, err)
	require.Len(t, res.GetResults(), 2)
	assert.Equal(t, int64(2), res.GetResults()[1].GetId())
	assert.Equal(t, "W1", res.GetResults()[0].GetVersionId())
	assert.Equal(t, "abc123.map.azionedge.net", res.GetResults()[0].GetWorkloadDomain())
}

// The query is checked through a transport that records the URL: the fake
// matches on the path only.
func TestListSendsTheOptions(t *testing.T) {
	var query string
	api := &v6test.API{}
	api.On("GET", "/workspace/workloads", v6test.JSON(v6test.Page()))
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
	api.On("GET", wl42, v6test.JSON(v6test.Data(workload(42, "wl"))))

	wl, err := client(api).Get(context.Background(), 42)

	require.NoError(t, err)
	assert.Equal(t, "wl", wl.GetName())
	require.Len(t, wl.GetBindings(), 1)
	assert.Equal(t, int64(9), wl.GetBindings()[0].DeploymentId)
}

func TestGetNotFound(t *testing.T) {
	api := &v6test.API{}
	api.On("GET", wl42, v6test.Status(404, map[string]any{"errors": []map[string]any{{"detail": "Not found."}}}))

	_, err := client(api).Get(context.Background(), 42)

	assert.ErrorIs(t, err, utils.ErrorNotFound404)
}

func TestPartialUpdateSendsOnlyWhatIsSet(t *testing.T) {
	api := &v6test.API{}
	api.On("PATCH", wl42, v6test.JSON(v6test.Data(workload(42, "renamed"))))
	name := "renamed"

	wl, err := client(api).PartialUpdate(context.Background(), 42, sdk.PatchedWorkloadRequest{Name: &name})

	require.NoError(t, err)
	assert.Equal(t, "renamed", wl.GetName())
	assert.Equal(t, map[string]any{"name": "renamed"}, api.Bodies("PATCH", wl42)[0])
	assert.Zero(t, api.Count("PUT", wl42))
}

func TestPartialUpdateNameInUse(t *testing.T) {
	api := &v6test.API{}
	api.On("PATCH", wl42, v6test.Status(409, map[string]any{"errors": []map[string]any{{"detail": "A workload with this name already exists"}}}))
	name := "taken"

	_, err := client(api).PartialUpdate(context.Background(), 42, sdk.PatchedWorkloadRequest{Name: &name})

	assert.ErrorIs(t, err, utils.ErrorNameInUse)
}

func TestDelete(t *testing.T) {
	api := &v6test.API{}
	api.On("DELETE", wl42, v6test.Status(204))

	require.NoError(t, client(api).Delete(context.Background(), 42))
	assert.Equal(t, 1, api.Count("DELETE", wl42))
}

func TestDeleteFails(t *testing.T) {
	api := &v6test.API{}
	api.On("DELETE", wl42, v6test.Status(403, map[string]any{"errors": []map[string]any{{"detail": "forbidden"}}}))

	require.Error(t, client(api).Delete(context.Background(), 42))
}
