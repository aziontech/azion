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

func rule(id int64, name string) map[string]any {
	return map[string]any{
		"id": id, "name": name, "order": 1,
		"criteria":  []any{[]any{map[string]any{"conditional": "if", "variable": "${uri}", "operator": "starts_with", "argument": "/"}}},
		"behaviors": []any{map[string]any{"type": "deny"}},
	}
}

// The application-level calls go to the Application's rules, not a version's.
func TestApplicationRules(t *testing.T) {
	for _, phase := range []string{"request", "response"} {
		t.Run(phase, func(t *testing.T) {
			path := app42 + "/" + phase + "_rules"
			api := &v6test.API{}
			api.On("GET", path, v6test.JSON(v6test.Page(rule(7, "a"), rule(8, "b"))))
			api.On("GET", path+"/7", v6test.JSON(v6test.Data(rule(7, "a"))))
			api.On("POST", path, v6test.JSON(v6test.Data(rule(9, "new"))))
			api.On("PATCH", path+"/7", v6test.JSON(v6test.Data(rule(7, "renamed"))))
			api.On("DELETE", path+"/7", v6test.Status(http.StatusNoContent))
			c := client(api)
			ctx := context.Background()
			criteria := [][]sdk.ApplicationCriterionFieldRequest{{{Conditional: "if", Variable: "${uri}", Operator: "exists"}}}
			name := "renamed"

			var ids []int64
			var got, created, updated interface{ GetName() string }
			var err error
			if phase == "request" {
				var list *sdk.PaginatedRequestPhaseRuleList
				list, err = c.ListApplicationRequestRules(ctx, 42, nil)
				require.NoError(t, err)
				for _, r := range list.GetResults() {
					ids = append(ids, r.GetId())
				}
				got, err = c.GetApplicationRequestRule(ctx, 42, 7)
				require.NoError(t, err)
				created, err = c.CreateApplicationRequestRule(ctx, 42, sdk.RequestPhaseRuleRequest{Name: "new", Criteria: criteria})
				require.NoError(t, err)
				updated, err = c.PartialUpdateApplicationRequestRule(ctx, 42, 7, sdk.PatchedRequestPhaseRuleRequest{Name: &name})
				require.NoError(t, err)
				require.NoError(t, c.DeleteApplicationRequestRule(ctx, 42, 7))
			} else {
				var list *sdk.PaginatedResponsePhaseRuleList
				list, err = c.ListApplicationResponseRules(ctx, 42, nil)
				require.NoError(t, err)
				for _, r := range list.GetResults() {
					ids = append(ids, r.GetId())
				}
				got, err = c.GetApplicationResponseRule(ctx, 42, 7)
				require.NoError(t, err)
				created, err = c.CreateApplicationResponseRule(ctx, 42, sdk.ResponsePhaseRuleRequest{Name: "new", Criteria: criteria})
				require.NoError(t, err)
				updated, err = c.PartialUpdateApplicationResponseRule(ctx, 42, 7, sdk.PatchedResponsePhaseRuleRequest{Name: &name})
				require.NoError(t, err)
				require.NoError(t, c.DeleteApplicationResponseRule(ctx, 42, 7))
			}

			assert.Equal(t, []int64{7, 8}, ids)
			assert.Equal(t, "a", got.GetName())
			assert.Equal(t, "new", created.GetName())
			assert.Equal(t, "new", api.Bodies("POST", path)[0]["name"])
			assert.Equal(t, "renamed", updated.GetName())
			assert.Equal(t, map[string]any{"name": "renamed"}, api.Bodies("PATCH", path+"/7")[0], "a PATCH sends only what is set")
			assert.Equal(t, 1, api.Count("DELETE", path+"/7"))
		})
	}
}

func TestListApplicationRulesSendsTheOptions(t *testing.T) {
	var query string
	api := &v6test.API{}
	api.On("GET", app42+"/response_rules", v6test.JSON(v6test.Page()))
	rec := &http.Client{Transport: roundTripper(func(r *http.Request) (*http.Response, error) {
		query = r.URL.RawQuery
		return api.RoundTrip(r)
	})}

	_, err := NewClient(rec, v6test.URL, "token").ListApplicationResponseRules(context.Background(), 42,
		&contracts.ListOptions{Page: 2, PageSize: 10, OrderBy: "-name", Filter: "b"})

	require.NoError(t, err)
	assert.Contains(t, query, "page=2")
	assert.Contains(t, query, "page_size=10")
	assert.Contains(t, query, "ordering=-name")
	assert.Contains(t, query, "name=b")
}

func TestListApplicationRulesRefusesInvalidPagination(t *testing.T) {
	api := &v6test.API{}
	c := client(api)
	ctx := context.Background()

	_, err := c.ListApplicationRequestRules(ctx, 42, &contracts.ListOptions{Page: -1})
	assert.ErrorIs(t, err, ErrInvalidPage)
	_, err = c.ListApplicationResponseRules(ctx, 42, &contracts.ListOptions{PageSize: 4294967297})
	assert.ErrorIs(t, err, ErrInvalidPageSize)
	assert.Equal(t, 0, api.Count("GET", app42+"/request_rules")+api.Count("GET", app42+"/response_rules"), "no call is made")
}

func TestApplicationRulesErrors(t *testing.T) {
	api := &v6test.API{}
	api.On("GET", app42+"/request_rules/404", v6test.Status(404, map[string]any{"detail": "not found"}))
	api.On("POST", app42+"/response_rules", v6test.Status(400, map[string]any{"detail": "behaviors: invalid"}))
	c := client(api)
	ctx := context.Background()

	_, err := c.GetApplicationRequestRule(ctx, 42, 404)
	assert.ErrorIs(t, err, utils.ErrorNotFound404)

	_, err = c.CreateApplicationResponseRule(ctx, 42, sdk.ResponsePhaseRuleRequest{Name: "r"})
	assert.ErrorContains(t, err, "behaviors: invalid", "the 400 body reaches the user")
}
