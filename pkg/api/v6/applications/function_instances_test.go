package applications

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/aziontech/azion-cli/pkg/api/v6/v6test"
	"github.com/aziontech/azion-cli/pkg/contracts"
	"github.com/aziontech/azion-cli/pkg/strictjson"
	"github.com/aziontech/azion-cli/utils"
	sdk "github.com/aziontech/azionapi-v6-go-sdk/azion-api"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	appInstances  = "/workspace/applications/42/functions"
	appInstance77 = appInstances + "/77"
)

func functionInstance(id int64, name string) map[string]any {
	return map[string]any{
		"id": id, "name": name, "function": 4312,
		"args": map[string]any{"key": "value"},
	}
}

func TestListAppFunctionInstances(t *testing.T) {
	var query string
	api := &v6test.API{}
	api.On("GET", appInstances, v6test.JSON(v6test.Page(functionInstance(1, "a"), functionInstance(2, "b"))))
	rec := &http.Client{Transport: roundTripper(func(r *http.Request) (*http.Response, error) {
		query = r.URL.RawQuery
		return api.RoundTrip(r)
	})}

	res, err := NewClient(rec, v6test.URL, "token").ListAppFunctionInstances(context.Background(), 42,
		&contracts.ListOptions{Page: 2, PageSize: 10, OrderBy: "-name", Filter: "b"})

	require.NoError(t, err)
	require.Len(t, res.GetResults(), 2)
	assert.Equal(t, int64(2), res.GetResults()[1].GetId())
	assert.Equal(t, int64(4312), res.GetResults()[0].GetFunction())
	assert.Contains(t, query, "page=2")
	assert.Contains(t, query, "page_size=10")
	assert.Contains(t, query, "ordering=-name")
	assert.Contains(t, query, "name=b")
}

// Pagination the SDK would drop or wrap around is refused before any call.
func TestListAppFunctionInstancesRefusesInvalidPagination(t *testing.T) {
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
			_, err := client(api).ListAppFunctionInstances(context.Background(), 42, &tc.opts)
			assert.ErrorIs(t, err, tc.want)
			assert.Empty(t, api.Calls)
		})
	}
}

func TestGetAppFunctionInstance(t *testing.T) {
	api := &v6test.API{}
	api.On("GET", appInstance77, v6test.JSON(v6test.Data(functionInstance(77, "auth"))))

	instance, err := client(api).GetAppFunctionInstance(context.Background(), 42, 77)

	require.NoError(t, err)
	assert.Equal(t, int64(77), instance.GetId())
	assert.Equal(t, "auth", instance.GetName())
	assert.Equal(t, map[string]any{"key": "value"}, instance.GetArgs())
}

func TestGetAppFunctionInstanceNotFound(t *testing.T) {
	api := &v6test.API{}

	_, err := client(api).GetAppFunctionInstance(context.Background(), 42, 77)

	assert.ErrorIs(t, err, utils.ErrorNotFound404)
}

func TestCreateAppFunctionInstance(t *testing.T) {
	api := &v6test.API{}
	api.On("POST", appInstances, v6test.Status(http.StatusCreated, v6test.Data(functionInstance(77, "auth"))))

	instance, err := client(api).CreateAppFunctionInstance(context.Background(), 42, sdk.FunctionInstanceRequest{Name: "auth", Function: 4312})

	require.NoError(t, err)
	assert.Equal(t, int64(77), instance.GetId())
	assert.Equal(t, map[string]any{"name": "auth", "function": float64(4312)}, api.Bodies("POST", appInstances)[0])
}

func TestPatchAppFunctionInstanceSendsOnlyWhatIsSet(t *testing.T) {
	api := &v6test.API{}
	api.On("PATCH", appInstance77, v6test.JSON(v6test.Data(functionInstance(77, "renamed"))))

	req := sdk.PatchedFunctionInstanceRequest{}
	req.SetName("renamed")
	instance, err := client(api).PatchAppFunctionInstance(context.Background(), 42, 77, req)

	require.NoError(t, err)
	assert.Equal(t, "renamed", instance.GetName())
	assert.Equal(t, map[string]any{"name": "renamed"}, api.Bodies("PATCH", appInstance77)[0])
}

func TestDeleteAppFunctionInstance(t *testing.T) {
	api := &v6test.API{}
	api.On("DELETE", appInstance77, v6test.Status(http.StatusNoContent))

	require.NoError(t, client(api).DeleteAppFunctionInstance(context.Background(), 42, 77))
	assert.Equal(t, 1, api.Count("DELETE", appInstance77))
}

func TestDeleteAppFunctionInstanceFails(t *testing.T) {
	api := &v6test.API{}

	assert.ErrorIs(t, client(api).DeleteAppFunctionInstance(context.Background(), 42, 77), utils.ErrorNotFound404)
}

func TestParseFunctionInstanceCreate(t *testing.T) {
	for name, tc := range map[string]struct {
		data string
		// dropped is the field refused; err is set for any other refusal.
		dropped string
		err     bool
	}{
		"name and function":         {data: `{"name":"auth","function":4312}`},
		"with args and azion_form":  {data: `{"name":"auth","function":4312,"args":{"a":{"b":null}},"azion_form":{"arg":{"type":"object"}}}`},
		"empty args are sent":       {data: `{"name":"auth","function":4312,"args":{}}`},
		"no name":                   {data: `{"function":4312}`, err: true},
		"no function":               {data: `{"name":"auth"}`, err: true},
		"function is not a number":  {data: `{"name":"auth","function":"4312"}`, err: true},
		"second JSON value":         {data: `{"name":"auth","function":4312} {}`, err: true},
		"null":                      {data: `null`, err: true},
		"v4 active is not a field":  {data: `{"name":"auth","function":4312,"active":true}`, dropped: "active"},
		"null name":                 {data: `{"name":null,"function":4312}`, dropped: "name"},
		"null args":                 {data: `{"name":"auth","function":4312,"args":null}`, dropped: "args"},
		"unknown azion_form field":  {data: `{"name":"auth","function":4312,"azion_form":{"args":{}}}`, dropped: "azion_form.args"},
		"null azion_form":           {data: `{"name":"auth","function":4312,"azion_form":null}`, dropped: "azion_form"},
		"id belongs to the address": {data: `{"id":77,"name":"auth","function":4312}`, dropped: "id"},
	} {
		t.Run(name, func(t *testing.T) {
			req, err := ParseFunctionInstanceCreate([]byte(tc.data))

			switch {
			case tc.dropped != "":
				var dropped *strictjson.DroppedFieldError
				require.ErrorAs(t, err, &dropped)
				assert.Equal(t, tc.dropped, dropped.Field)
			case tc.err:
				require.Error(t, err)
			default:
				require.NoError(t, err)
				body, err := json.Marshal(req)
				require.NoError(t, err)
				assert.JSONEq(t, tc.data, string(body))
			}
		})
	}
}

func TestParseFunctionInstanceUpdate(t *testing.T) {
	for name, tc := range map[string]struct {
		data    string
		dropped string
		err     error
	}{
		"only the name":            {data: `{"name":"renamed"}`},
		"only the args":            {data: `{"args":{"a":1}}`},
		"empty args are sent":      {data: `{"args":{}}`},
		"every field":              {data: `{"name":"auth","function":4312,"args":{"a":1},"azion_form":{"arg":{}}}`},
		"no field":                 {data: `{}`, err: ErrNothingToUpdate},
		"null":                     {data: `null`, err: strictjson.ErrNotAnObject},
		"v4 active is not a field": {data: `{"active":false}`, dropped: "active"},
		"null function":            {data: `{"name":"auth","function":null}`, dropped: "function"},
		"null args":                {data: `{"args":null}`, dropped: "args"},
	} {
		t.Run(name, func(t *testing.T) {
			req, err := ParseFunctionInstanceUpdate([]byte(tc.data))

			switch {
			case tc.dropped != "":
				var dropped *strictjson.DroppedFieldError
				require.ErrorAs(t, err, &dropped)
				assert.Equal(t, tc.dropped, dropped.Field)
			case tc.err != nil:
				require.ErrorIs(t, err, tc.err)
			default:
				require.NoError(t, err)
				body, err := json.Marshal(req)
				require.NoError(t, err)
				assert.JSONEq(t, tc.data, string(body))
			}
		})
	}

	_, err := ParseFunctionInstanceUpdate([]byte(`{"name":"a"} {"name":"b"}`))
	assert.Error(t, err)
}

func TestParseFunctionInstanceArgs(t *testing.T) {
	args, err := ParseFunctionInstanceArgs([]byte(`{"a":{"b":[1,null]}}`))
	require.NoError(t, err)
	assert.Equal(t, map[string]any{"a": map[string]any{"b": []any{json.Number("1"), nil}}}, args)

	empty, err := ParseFunctionInstanceArgs([]byte(`{}`))
	require.NoError(t, err)
	assert.NotNil(t, empty)

	for _, data := range []string{`null`, `[]`, `"a"`, `7`, `{} {}`, ``} {
		_, err := ParseFunctionInstanceArgs([]byte(data))
		assert.Error(t, err, data)
	}
}

// Whatever the file holds, parsing it never panics, and a body that is
// accepted is sent with every field the file has and no other.
func FuzzParseFunctionInstance(f *testing.F) {
	for _, seed := range []string{
		`{"name":"auth","function":4312,"args":{"a":{"b":null}},"azion_form":{"arg":{}}}`,
		`{"name":"renamed"}`, `{"args":null}`, `{"active":true}`, `{"function":"1"}`,
		`{}`, `[]`, `null`, `{} {}`, ``,
	} {
		f.Add([]byte(seed))
	}

	f.Fuzz(func(t *testing.T, data []byte) {
		if req, err := ParseFunctionInstanceCreate(data); err == nil {
			assertSentAsGiven(t, data, req)
		}
		if req, err := ParseFunctionInstanceUpdate(data); err == nil {
			assertSentAsGiven(t, data, req)
		}
		if args, err := ParseFunctionInstanceArgs(data); err == nil {
			require.NotNil(t, args)
		}
	})
}

// assertSentAsGiven checks the top-level fields only: below them the
// arguments are free-form JSON, which the SDK sends as it reads.
func assertSentAsGiven(t *testing.T, data []byte, req json.Marshaler) {
	t.Helper()
	body, err := json.Marshal(req)
	require.NoError(t, err)

	var given, sent map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(data, &given))
	require.NoError(t, json.Unmarshal(body, &sent))
	require.Len(t, sent, len(given))
	for name := range given {
		require.Contains(t, sent, name)
	}
}

// bigID is an integer a float64 cannot hold: decoded as one, it would be sent
// as 9007199254740992.
const bigID = "9007199254740993"

// A number in the free-form arguments or form is sent with the digits the
// user wrote, not rounded through a float64.
func TestParseFunctionInstanceKeepsNumbersExact(t *testing.T) {
	create := `{"name":"auth","function":4312,"args":{"tenant":{"id":` + bigID + `}},"azion_form":{"arg":{"maximum":` + bigID + `}}}`
	req, err := ParseFunctionInstanceCreate([]byte(create))
	require.NoError(t, err)
	body, err := json.Marshal(req)
	require.NoError(t, err)
	assert.Equal(t, 2, strings.Count(string(body), bigID), string(body))

	update := `{"args":[` + bigID + `],"azion_form":{"arg":{"maximum":` + bigID + `}}}`
	patch, err := ParseFunctionInstanceUpdate([]byte(update))
	require.NoError(t, err)
	body, err = json.Marshal(patch)
	require.NoError(t, err)
	assert.Equal(t, 2, strings.Count(string(body), bigID), string(body))

	args, err := ParseFunctionInstanceArgs([]byte(`{"tenant":{"id":` + bigID + `}}`))
	require.NoError(t, err)
	body, err = json.Marshal(args)
	require.NoError(t, err)
	assert.Contains(t, string(body), bigID)
}
