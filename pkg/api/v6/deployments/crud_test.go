package deployments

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

const dep42 = "/deployments/42"

func deployment(id int64, name string) map[string]any {
	return map[string]any{
		"id": id, "name": name, "description": "my deployment",
		"binding_policy": "FLEXIBLE", "deployment_policy": "single_version",
		"version_id": "D1", "version_state": "ready",
		"created_at": "2026-11-20T10:00:00Z", "last_modified": "2026-11-23T15:00:39Z", "last_editor": "someone",
	}
}

func client(api *v6test.API) *Client { return NewClient(api.Client(), v6test.URL, "token") }

type roundTripper func(*http.Request) (*http.Response, error)

func (f roundTripper) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestDescribe(t *testing.T) {
	api := &v6test.API{}
	api.On("GET", dep42, v6test.JSON(v6test.Data(deployment(42, "dep"))))

	d, err := client(api).Describe(context.Background(), 42)

	require.NoError(t, err)
	assert.Equal(t, "dep", d.GetName())
	assert.Equal(t, "my deployment", d.GetDescription())
	assert.Equal(t, "someone", d.GetLastEditor())
}

func TestDescribeNotFound(t *testing.T) {
	api := &v6test.API{}
	api.On("GET", dep42, v6test.Status(404, map[string]any{"errors": []map[string]any{{"detail": "Not found."}}}))

	_, err := client(api).Describe(context.Background(), 42)

	assert.ErrorIs(t, err, utils.ErrorNotFound404)
}

func TestList(t *testing.T) {
	api := &v6test.API{}
	api.On("GET", "/deployments", v6test.JSON(v6test.Page(deployment(1, "a"), deployment(2, "b"))))

	res, err := client(api).List(context.Background(), nil)

	require.NoError(t, err)
	require.Len(t, res.GetResults(), 2)
	assert.Equal(t, int64(2), res.GetResults()[1].GetId())
}

func TestListSendsTheOptions(t *testing.T) {
	var query string
	api := &v6test.API{}
	api.On("GET", "/deployments", v6test.JSON(v6test.Page()))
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

func TestPartialUpdateSendsOnlyWhatIsSet(t *testing.T) {
	api := &v6test.API{}
	api.On("PATCH", dep42, v6test.JSON(v6test.Data(deployment(42, "renamed"))))
	name := "renamed"

	d, err := client(api).PartialUpdate(context.Background(), 42, sdk.PatchedDeploymentRequest{Name: &name})

	require.NoError(t, err)
	assert.Equal(t, "renamed", d.GetName())
	assert.Equal(t, map[string]any{"name": "renamed"}, api.Bodies("PATCH", dep42)[0])
}

func TestDelete(t *testing.T) {
	api := &v6test.API{}
	api.On("DELETE", dep42, v6test.Status(204))

	require.NoError(t, client(api).Delete(context.Background(), 42))
	assert.Equal(t, 1, api.Count("DELETE", dep42))
}

func TestDeleteFails(t *testing.T) {
	api := &v6test.API{}
	api.On("DELETE", dep42, v6test.Status(409, map[string]any{"errors": []map[string]any{{"detail": "The deployment is bound to a workload"}}}))

	require.Error(t, client(api).Delete(context.Background(), 42))
}
