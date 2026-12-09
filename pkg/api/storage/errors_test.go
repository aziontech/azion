package storage

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseBucketReferenced(t *testing.T) {
	t.Run("several references", func(t *testing.T) {
		body := `{"errors":[{"code":"17016","meta":{"references":"conn-a (id: 1), conn (b) (id: 22)"}}]}`
		e := parseBucketReferenced("bkt", body)
		require.NotNil(t, e)
		assert.Equal(t, []BucketReference{{Name: "conn-a", ID: 1}, {Name: "conn (b)", ID: 22}}, e.References)
	})

	t.Run("other 409 codes are not a reference error", func(t *testing.T) {
		assert.Nil(t, parseBucketReferenced("bkt", `{"errors":[{"code":"1","detail":"name already in use"}]}`))
		assert.Nil(t, parseBucketReferenced("bkt", `not json`))
	})

	t.Run("unparseable references keep the raw text", func(t *testing.T) {
		e := parseBucketReferenced("bkt", `{"errors":[{"code":"17016","meta":{"references":"something"}}]}`)
		require.NotNil(t, e)
		assert.Empty(t, e.References)
		assert.Contains(t, e.Error(), "something")
	})
}

func TestBucketReferenceString(t *testing.T) {
	assert.Equal(t, "conn (id: 1)", BucketReference{Name: "conn", ID: 1}.String())
	assert.Equal(t, "connector conn (id: 1)", BucketReference{Name: "conn", ID: 1, Kind: "connector"}.String())
}
