package connector

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestTypeFromJSON(t *testing.T) {
	require.Equal(t, "http", TypeFromJSON([]byte(`{"type": "http", "name": "x"}`)))
	require.Equal(t, "", TypeFromJSON([]byte(`{"name": "x"}`)))
	require.Equal(t, "", TypeFromJSON([]byte(`not json`)))
}

func TestParseCreateRequest(t *testing.T) {
	t.Run("file without type", func(t *testing.T) {
		request, err := ParseCreateRequest([]byte(`{"name": "x", "attributes": {"addresses": [{"address": "example.com"}]}}`), "http")
		require.NoError(t, err)
		require.NotNil(t, request.ConnectorHTTPRequest)
		require.Equal(t, "http", request.ConnectorHTTPRequest.Type)
	})

	t.Run("type overrides the one in the file", func(t *testing.T) {
		request, err := ParseCreateRequest([]byte(`{"type": "http", "name": "x", "attributes": {"bucket": "b"}}`), "storage")
		require.NoError(t, err)
		require.NotNil(t, request.ConnectorStorageRequest)
		require.Nil(t, request.ConnectorHTTPRequest)
	})

	t.Run("live_ingest", func(t *testing.T) {
		request, err := ParseCreateRequest([]byte(`{"name": "x", "attributes": {"region": "us-east-1"}}`), "live_ingest")
		require.NoError(t, err)
		require.NotNil(t, request.ConnectorLiveIngestRequest)
	})

	t.Run("missing required field", func(t *testing.T) {
		_, err := ParseCreateRequest([]byte(`{"attributes": {"bucket": "b"}}`), "storage")
		require.ErrorContains(t, err, "name")
	})

	t.Run("unsupported type", func(t *testing.T) {
		_, err := ParseCreateRequest([]byte(`{"name": "x"}`), "ftp")
		require.Error(t, err)
	})

	t.Run("invalid json", func(t *testing.T) {
		_, err := ParseCreateRequest([]byte(`nope`), "http")
		require.Error(t, err)
	})
}

func TestParseUpdateRequest(t *testing.T) {
	for _, connectorType := range Types {
		t.Run("file without type: "+connectorType, func(t *testing.T) {
			request, err := ParseUpdateRequest([]byte(`{"name": "renamed"}`), connectorType)
			require.NoError(t, err)

			body, err := json.Marshal(request.PatchedConnectorRequest)
			require.NoError(t, err)
			require.JSONEq(t, `{"name": "renamed", "type": "`+connectorType+`"}`, string(body))
		})
	}

	t.Run("unsupported type", func(t *testing.T) {
		_, err := ParseUpdateRequest([]byte(`{"name": "x"}`), "ftp")
		require.Error(t, err)
	})
}
