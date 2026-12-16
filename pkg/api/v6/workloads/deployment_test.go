package workloads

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
	wl42Deployments = "/workspace/workloads/42/deployments"
	wl42Deploy7     = "/workspace/workloads/42/deployments/7"
)

func workloadDeployment(id int64, name string) map[string]any {
	return map[string]any{
		"id": id, "name": name, "current": true, "active": true,
		"strategy": map[string]any{
			"type":       "default",
			"attributes": map[string]any{"application": 11, "firewall": 12, "custom_page": nil},
		},
		"last_editor": "someone", "last_modified": "2026-11-23T15:00:39Z", "created_at": "2026-11-20T10:00:00Z",
	}
}

func TestCreateDeployment(t *testing.T) {
	api := &v6test.API{}
	api.On("POST", wl42Deployments, v6test.JSON(v6test.Data(workloadDeployment(7, "wd"))))

	req := sdk.WorkloadDeploymentRequest{
		Name:     "wd",
		Strategy: sdk.DeploymentStrategyDefaultDeploymentStrategyRequest{Type: "default", Attributes: sdk.DefaultDeploymentStrategyAttrsRequest{Application: 11}},
	}
	wd, err := client(api).CreateDeployment(context.Background(), 42, req)

	require.NoError(t, err)
	assert.Equal(t, int64(7), wd.GetId())
	strategy := wd.GetStrategy()
	assert.Equal(t, int64(11), strategy.Attributes.GetApplication())
	assert.Equal(t, map[string]any{
		"name":     "wd",
		"strategy": map[string]any{"type": "default", "attributes": map[string]any{"application": float64(11)}},
	}, api.Bodies("POST", wl42Deployments)[0])
}

func TestGetDeployment(t *testing.T) {
	api := &v6test.API{}
	api.On("GET", wl42Deploy7, v6test.JSON(v6test.Data(workloadDeployment(7, "wd"))))

	wd, err := client(api).GetDeployment(context.Background(), 42, 7)

	require.NoError(t, err)
	assert.Equal(t, "wd", wd.GetName())
	assert.True(t, wd.GetCurrent())
}

func TestGetDeploymentNotFound(t *testing.T) {
	api := &v6test.API{}
	api.On("GET", wl42Deploy7, v6test.Status(404, map[string]any{"errors": []map[string]any{{"detail": "Not found."}}}))

	_, err := client(api).GetDeployment(context.Background(), 42, 7)

	assert.ErrorIs(t, err, utils.ErrorNotFound404)
}

func TestListDeployments(t *testing.T) {
	api := &v6test.API{}
	api.On("GET", wl42Deployments, v6test.JSON(v6test.Page(workloadDeployment(1, "a"), workloadDeployment(2, "b"))))

	res, err := client(api).ListDeployments(context.Background(), 42, nil)

	require.NoError(t, err)
	require.Len(t, res.GetResults(), 2)
	assert.Equal(t, int64(2), res.GetResults()[1].GetId())
}

func TestListDeploymentsSendsTheOptions(t *testing.T) {
	var query string
	api := &v6test.API{}
	api.On("GET", wl42Deployments, v6test.JSON(v6test.Page()))
	rec := &http.Client{Transport: roundTripper(func(r *http.Request) (*http.Response, error) {
		query = r.URL.RawQuery
		return api.RoundTrip(r)
	})}

	_, err := NewClient(rec, v6test.URL, "token").ListDeployments(context.Background(), 42, &contracts.ListOptions{Page: 2, PageSize: 10, OrderBy: "-name", Filter: "b"})

	require.NoError(t, err)
	assert.Contains(t, query, "page=2")
	assert.Contains(t, query, "page_size=10")
	assert.Contains(t, query, "ordering=-name")
	assert.Contains(t, query, "search=b")
}

func TestListDeploymentsRefusesInvalidPagination(t *testing.T) {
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
			_, err := client(api).ListDeployments(context.Background(), 42, &tc.opts)
			assert.ErrorIs(t, err, tc.want)
			assert.Empty(t, api.Calls)
		})
	}
}

func TestPartialUpdateDeploymentSendsOnlyWhatIsSet(t *testing.T) {
	api := &v6test.API{}
	api.On("PATCH", wl42Deploy7, v6test.JSON(v6test.Data(workloadDeployment(7, "renamed"))))
	name := "renamed"

	wd, err := client(api).PartialUpdateDeployment(context.Background(), 42, 7, sdk.PatchedWorkloadDeploymentRequest{Name: &name})

	require.NoError(t, err)
	assert.Equal(t, "renamed", wd.GetName())
	assert.Equal(t, map[string]any{"name": "renamed"}, api.Bodies("PATCH", wl42Deploy7)[0])
	assert.Zero(t, api.Count("PUT", wl42Deploy7))
}

func TestDeleteDeployment(t *testing.T) {
	api := &v6test.API{}
	api.On("DELETE", wl42Deploy7, v6test.Status(202, map[string]any{"state": "pending"}))

	require.NoError(t, client(api).DeleteDeployment(context.Background(), 42, 7))
	assert.Equal(t, 1, api.Count("DELETE", wl42Deploy7))
}

func TestDeleteDeploymentFails(t *testing.T) {
	api := &v6test.API{}
	api.On("DELETE", wl42Deploy7, v6test.Status(403, map[string]any{"errors": []map[string]any{{"detail": "forbidden"}}}))

	require.Error(t, client(api).DeleteDeployment(context.Background(), 42, 7))
}
