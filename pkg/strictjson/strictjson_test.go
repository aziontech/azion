package strictjson

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type nested struct {
	Kept *string `json:"kept,omitempty"`
}

type body struct {
	Name   *string        `json:"name,omitempty"`
	Nested *nested        `json:"nested,omitempty"`
	Items  []nested       `json:"items,omitempty"`
	Free   map[string]any `json:"free,omitempty"`
}

func TestDecode(t *testing.T) {
	for name, tc := range map[string]struct {
		data string
		// dropped is the field the decoding must refuse; empty means accepted.
		dropped string
	}{
		"every field known":        {data: `{"name":"a","nested":{"kept":"b"},"items":[{"kept":"c"}]}`},
		"empty object":             {data: `{}`},
		"free-form value kept":     {data: `{"free":{"any":{"depth":[1,null]}}}`},
		"unknown field at the top": {data: `{"name":"a","nmae":"b"}`, dropped: "nmae"},
		"unknown nested field":     {data: `{"nested":{"kept":"a","lost":1}}`, dropped: "nested.lost"},
		"unknown field in a list":  {data: `{"items":[{"kept":"a"},{"lost":1}]}`, dropped: "items[1].lost"},
		"null field":               {data: `{"name":null}`, dropped: "name"},
		"null nested field":        {data: `{"nested":{"kept":null}}`, dropped: "nested.kept"},
	} {
		t.Run(name, func(t *testing.T) {
			got, err := Decode[body]([]byte(tc.data))

			if tc.dropped == "" {
				require.NoError(t, err)
				sent, err := json.Marshal(got)
				require.NoError(t, err)
				assert.JSONEq(t, tc.data, string(sent))
				return
			}
			var dropped *DroppedFieldError
			require.ErrorAs(t, err, &dropped)
			assert.Equal(t, tc.dropped, dropped.Field)
		})
	}
}

func TestDecodeRefusesWhatIsNotOneObject(t *testing.T) {
	_, err := Decode[body]([]byte(`null`))
	assert.ErrorIs(t, err, ErrNotAnObject)

	for _, data := range []string{``, `[]`, `"name"`, `{} {}`, `{}}`, `{"name":7}`} {
		_, err := Decode[body]([]byte(data))
		assert.Error(t, err, data)
	}
}

// Whatever the body holds, decoding never panics, and a body that is accepted
// is sent back with every field it was given.
func FuzzDecode(f *testing.F) {
	for _, seed := range []string{
		`{"name":"a","nested":{"kept":"b"},"items":[{"kept":"c"}]}`,
		`{"free":{"a":[1,null,{"b":null}]}}`,
		`{"name":null}`, `{"nested":{"lost":1}}`, `null`, `[]`, `{} {}`, ``,
	} {
		f.Add([]byte(seed))
	}

	f.Fuzz(func(t *testing.T, data []byte) {
		got, err := Decode[body](data)
		if err != nil {
			return
		}

		sent, err := json.Marshal(got)
		require.NoError(t, err)
		var given, back any
		require.NoError(t, json.Unmarshal(data, &given))
		require.NoError(t, json.Unmarshal(sent, &back))
		if field, dropped := droppedField(given, back, ""); dropped {
			t.Fatalf("accepted a body whose field %q is not sent", field)
		}
	})
}
