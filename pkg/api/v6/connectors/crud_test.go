package connectors

import (
	"context"
	"encoding/json"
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
	connectorsPath = "/workspace/connectors"
	connector11    = connectorsPath + "/11"
)

func httpConnector(id int64, name string) map[string]any {
	return map[string]any{
		"id": id, "name": name, "type": "http", "last_editor": "dev@example.com",
		"attributes": map[string]any{"addresses": []any{map[string]any{"address": "example.com"}}},
	}
}

func storageConnector(id int64, name string) map[string]any {
	return map[string]any{
		"id": id, "name": name, "type": "storage",
		"attributes": map[string]any{"bucket": "assets", "prefix": "v1"},
	}
}

type roundTripper func(*http.Request) (*http.Response, error)

func (f roundTripper) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestList(t *testing.T) {
	var query string
	api := &v6test.API{}
	api.On("GET", connectorsPath, v6test.JSON(v6test.Page(httpConnector(1, "origin"), storageConnector(2, "assets"))))
	rec := &http.Client{Transport: roundTripper(func(r *http.Request) (*http.Response, error) {
		query = r.URL.RawQuery
		return api.RoundTrip(r)
	})}

	res, err := NewClient(rec, v6test.URL, "t").List(context.Background(),
		&contracts.ListOptions{Page: 2, PageSize: 10, OrderBy: "-name", Filter: "a"})

	require.NoError(t, err)
	require.Len(t, res.GetResults(), 2)

	first, ok := SummaryOf(&res.Results[0])
	require.True(t, ok)
	assert.Equal(t, int64(1), first.GetId())
	assert.Equal(t, "http", first.GetType())
	assert.Equal(t, "dev@example.com", first.GetLastEditor())

	second, ok := SummaryOf(&res.Results[1])
	require.True(t, ok)
	assert.Equal(t, "assets", second.GetName())
	assert.Equal(t, "storage", second.GetType())

	assert.Contains(t, query, "page=2")
	assert.Contains(t, query, "page_size=10")
	assert.Contains(t, query, "ordering=-name")
	assert.Contains(t, query, "name=a")
}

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
			_, err := NewClient(api.Client(), v6test.URL, "t").List(context.Background(), &tc.opts)
			assert.ErrorIs(t, err, tc.want)
			assert.Empty(t, api.Calls)
		})
	}
}

func TestGet(t *testing.T) {
	api := &v6test.API{}
	api.On("GET", connector11, v6test.JSON(v6test.Data(storageConnector(11, "assets"))))

	conn, err := NewClient(api.Client(), v6test.URL, "t").Get(context.Background(), 11)

	require.NoError(t, err)
	storage, ok := conn.GetActualInstance().(*sdk.ConnectorStorage)
	require.True(t, ok, "the storage variant is the one returned")
	assert.Equal(t, int64(11), storage.GetId())
	assert.Equal(t, "assets", storage.Attributes.GetBucket())
}

func TestUpdateSendsOnlyTheGivenFields(t *testing.T) {
	api := &v6test.API{}
	updated := httpConnector(11, "renamed")
	updated["version_id"], updated["version_state"] = "C2", "draft"
	api.On("PATCH", connector11, v6test.JSON(v6test.Data(updated)))

	req, err := ParseUpdate([]byte(`{"name":"renamed"}`), "http")
	require.NoError(t, err)
	conn, err := NewClient(api.Client(), v6test.URL, "t").Update(context.Background(), 11, req)

	require.NoError(t, err)
	assert.Equal(t, int64(11), conn.GetId())
	assert.Equal(t, "renamed", conn.GetName())
	assert.Equal(t, "C2", conn.GetVersionId())
	assert.Equal(t, "draft", conn.GetVersionState())
	assert.Equal(t, []map[string]any{{"type": "http", "name": "renamed"}}, api.Bodies("PATCH", connector11))
}

func TestDelete(t *testing.T) {
	api := &v6test.API{}
	api.On("DELETE", connector11, v6test.Status(http.StatusNoContent))

	require.NoError(t, NewClient(api.Client(), v6test.URL, "t").Delete(context.Background(), 11))
	assert.Equal(t, 1, api.Count("DELETE", connector11))
}

func TestNotFoundIsReported(t *testing.T) {
	notFound := v6test.Status(http.StatusNotFound, map[string]any{"errors": []any{map[string]any{"detail": "Not found."}}})
	api := &v6test.API{}
	api.On("GET", connector11, notFound)
	api.On("PATCH", connector11, notFound)
	api.On("DELETE", connector11, notFound)
	c := NewClient(api.Client(), v6test.URL, "t")

	_, err := c.Get(context.Background(), 11)
	assert.ErrorIs(t, err, utils.ErrorNotFound404)

	req, parseErr := ParseUpdate([]byte(`{"name":"renamed"}`), "http")
	require.NoError(t, parseErr)
	_, err = c.Update(context.Background(), 11, req)
	assert.ErrorIs(t, err, utils.ErrorNotFound404)

	assert.ErrorIs(t, c.Delete(context.Background(), 11), utils.ErrorNotFound404)
}

func TestFileType(t *testing.T) {
	for name, tc := range map[string]struct {
		data  string
		want  string
		given bool
		fail  bool
	}{
		"type present":         {data: `{"type":"storage","name":"a"}`, want: "storage", given: true},
		"type absent":          {data: `{"name":"a"}`},
		"type is empty":        {data: `{"type":"","name":"a"}`, given: true},
		"type is not a string": {data: `{"type":7}`, fail: true},
		"type is null":         {data: `{"type":null}`, fail: true},
		"not an object":        {data: `["http"]`, fail: true},
		"null":                 {data: `null`, fail: true},
		"not JSON":             {data: `name: a`, fail: true},
		"two objects":          {data: `{"type":"http"} {"type":"storage"}`, fail: true},
	} {
		t.Run(name, func(t *testing.T) {
			got, given, err := FileType([]byte(tc.data))
			if tc.fail {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
			assert.Equal(t, tc.given, given)
		})
	}
}

func TestParseCreate(t *testing.T) {
	tests := []struct {
		name string
		data string
		typ  string
		// want is the body sent to the API; empty means the parse must fail
		// with an error that contains fail.
		want string
		fail string
	}{
		{
			name: "http with its type in the file",
			data: `{"name":"origin","type":"http","attributes":{"addresses":[{"address":"example.com"}]}}`,
			typ:  "http",
			want: `{"name":"origin","type":"http","attributes":{"addresses":[{"address":"example.com"}]}}`,
		},
		{
			name: "storage without a type in the file",
			data: `{"name":"assets","attributes":{"bucket":"assets","prefix":"v1"}}`,
			typ:  "storage",
			want: `{"name":"assets","type":"storage","attributes":{"bucket":"assets","prefix":"v1"}}`,
		},
		{
			name: "live ingest",
			data: `{"name":"live","attributes":{"region":"br-east-1"}}`,
			typ:  "live_ingest",
			want: `{"name":"live","type":"live_ingest","attributes":{"region":"br-east-1"}}`,
		},
		{
			// The SDK's oneOf decoding would try this as every variant.
			name: "attributes of another type are refused",
			data: `{"name":"assets","attributes":{"bucket":"assets"}}`,
			typ:  "http",
			fail: "addresses",
		},
		{
			name: "missing name",
			data: `{"attributes":{"bucket":"assets"}}`,
			typ:  "storage",
			fail: "no value given for required property name",
		},
		{
			name: "unknown field",
			data: `{"name":"assets","active":true,"attributes":{"bucket":"assets"}}`,
			typ:  "storage",
			fail: `unknown field "active"`,
		},
		{
			name: "unknown nested field",
			data: `{"name":"assets","attributes":{"bucket":"assets","region":"x"}}`,
			typ:  "storage",
			fail: `the field "attributes.region" cannot be sent in a "storage" Connector request`,
		},
		{
			name: "unknown field inside a list",
			data: `{"name":"origin","attributes":{"addresses":[{"address":"a.example.com"},{"address":"b.example.com","port":8080}]}}`,
			typ:  "http",
			fail: `the field "attributes.addresses[1].port" cannot be sent in a "http" Connector request`,
		},
		{
			// A null is a field given: one the request leaves out is refused
			// like any other field it would not send.
			name: "null in a field of another type",
			data: `{"name":"assets","attributes":{"bucket":"assets","region":null}}`,
			typ:  "storage",
			fail: `the field "attributes.region" cannot be sent in a "storage" Connector request`,
		},
		{
			name: "null in a field the request cannot send as null",
			data: `{"name":"assets","attributes":{"bucket":"assets","prefix":null}}`,
			typ:  "storage",
			fail: `the field "attributes.prefix" cannot be sent in a "storage" Connector request`,
		},
		{
			name: "null in a field the request sends as null",
			data: `{"name":"origin","attributes":{"addresses":[{"address":"example.com","modules":null}]}}`,
			typ:  "http",
			want: `{"name":"origin","type":"http","attributes":{"addresses":[{"address":"example.com","modules":null}]}}`,
		},
		{
			name: "null instead of an object",
			data: `null`,
			typ:  "http",
			fail: "must be an object, not null",
		},
		{
			name: "a type other than the one asked for",
			data: `{"name":"assets","type":"http","attributes":{"bucket":"assets"}}`,
			typ:  "storage",
			fail: `the body is of type "http", not "storage"`,
		},
		{
			name: "an empty type is not replaced by the one asked for",
			data: `{"name":"assets","type":"","attributes":{"bucket":"assets"}}`,
			typ:  "storage",
			fail: `the body is of type "", not "storage"`,
		},
		{
			name: "content after the JSON value",
			data: `{"name":"assets","attributes":{"bucket":"assets"}} {}`,
			typ:  "storage",
			fail: "invalid character",
		},
		{
			name: "unsupported type",
			data: `{"name":"assets"}`,
			typ:  "ftp",
			fail: `unsupported Connector type "ftp"`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req, err := ParseCreate([]byte(tt.data), tt.typ)
			if tt.fail != "" {
				require.ErrorContains(t, err, tt.fail)
				assert.Nil(t, req.GetActualInstance())
				return
			}
			require.NoError(t, err)
			body, err := json.Marshal(req)
			require.NoError(t, err)
			assert.JSONEq(t, tt.want, string(body))
		})
	}
}

func TestParseUpdate(t *testing.T) {
	tests := []struct {
		name string
		data string
		typ  string
		want string
		fail string
	}{
		{
			// With only a name the SDK's oneOf decoding matches all three
			// variants and fails; the type settles it.
			name: "only the name",
			data: `{"name":"renamed"}`,
			typ:  "live_ingest",
			want: `{"name":"renamed","type":"live_ingest"}`,
		},
		{
			name: "one attribute",
			data: `{"type":"storage","attributes":{"prefix":"v2"}}`,
			typ:  "storage",
			want: `{"type":"storage","attributes":{"prefix":"v2"}}`,
		},
		{
			name: "http addresses",
			data: `{"attributes":{"addresses":[{"address":"example.org","https_port":8443}]}}`,
			typ:  "http",
			want: `{"type":"http","attributes":{"addresses":[{"address":"example.org","https_port":8443}]}}`,
		},
		{
			name: "the id is left out of the body",
			data: `{"id":11,"name":"renamed"}`,
			typ:  "http",
			want: `{"name":"renamed","type":"http"}`,
		},
		{
			name: "nothing but the id and the type",
			data: `{"id":11,"type":"http"}`,
			typ:  "http",
			fail: ErrNothingToUpdate.Error(),
		},
		{
			name: "attributes of another type",
			data: `{"attributes":{"bucket":"assets"}}`,
			typ:  "http",
			fail: `unknown field "bucket"`,
		},
		{
			name: "unknown field inside a list",
			data: `{"attributes":{"addresses":[{"address":"example.org","port":8080}]}}`,
			typ:  "http",
			fail: `unknown field "port"`,
		},
		{
			name: "an empty list is sent as one",
			data: `{"attributes":{"addresses":[]}}`,
			typ:  "http",
			want: `{"type":"http","attributes":{"addresses":[]}}`,
		},
		{
			name: "nothing but the type",
			data: `{"type":"http"}`,
			typ:  "http",
			fail: ErrNothingToUpdate.Error(),
		},
		{
			name: "an empty object",
			data: `{}`,
			typ:  "storage",
			fail: ErrNothingToUpdate.Error(),
		},
		{
			name: "a null name cannot be sent",
			data: `{"name":null}`,
			typ:  "storage",
			fail: `the field "name" cannot be sent in a "storage" Connector request`,
		},
		{
			// Sending the prefix alone would report the whole file as applied.
			name: "a null name next to a field that can be sent",
			data: `{"name":null,"attributes":{"prefix":"v2"}}`,
			typ:  "storage",
			fail: `the field "name" cannot be sent in a "storage" Connector request`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req, err := ParseUpdate([]byte(tt.data), tt.typ)
			if tt.fail != "" {
				require.ErrorContains(t, err, tt.fail)
				assert.Nil(t, req.GetActualInstance())
				return
			}
			require.NoError(t, err)
			body, err := json.Marshal(req)
			require.NoError(t, err)
			assert.JSONEq(t, tt.want, string(body))
		})
	}
}

// Whatever the file holds, parsing it never panics, and a body that is
// accepted is sent as the type that was asked for.
func FuzzParse(f *testing.F) {
	for _, seed := range []string{
		`{"name":"origin","type":"http","attributes":{"addresses":[{"address":"example.com"}]}}`,
		`{"name":"assets","attributes":{"bucket":"assets","prefix":"v1"}}`,
		`{"name":"live","attributes":{"region":"br-east-1"}}`,
		`{"type":7}`, `{"type":null,"name":"a"}`, `[]`, `null`, `{"attributes":null}`, `{} {}`, ``,
	} {
		for i := range Types {
			f.Add([]byte(seed), i)
		}
	}

	f.Fuzz(func(t *testing.T, data []byte, i int) {
		if i < 0 || i >= len(Types) {
			t.Skip()
		}
		connectorType := Types[i]

		if req, err := ParseCreate(data, connectorType); err == nil {
			assertSentAs(t, req, connectorType)
		}
		if req, err := ParseUpdate(data, connectorType); err == nil {
			assertSentAs(t, req, connectorType)
		}
	})
}

func assertSentAs(t *testing.T, req json.Marshaler, connectorType string) {
	t.Helper()
	body, err := json.Marshal(req)
	require.NoError(t, err)
	sent, _, err := FileType(body)
	require.NoError(t, err)
	require.Equal(t, connectorType, sent)
}
