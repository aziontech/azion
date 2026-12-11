package connector

import (
	"encoding/json"
	"fmt"
	"slices"

	sdk "github.com/aziontech/azionapi-v4-go-sdk-dev/azion-api"
)

type CreateRequest struct {
	sdk.ConnectorRequest
}

func NewCreateRequest() *CreateRequest {
	return &CreateRequest{}
}

type UpdateRequest struct {
	sdk.PatchedConnectorRequest
}

func NewUpdateRequest() *UpdateRequest {
	return &UpdateRequest{}
}

// Types lists the Connector types accepted by the API.
var Types = []string{"http", "storage", "live_ingest"}

func IsValidType(connectorType string) bool {
	return slices.Contains(Types, connectorType)
}

// TypeFromJSON returns the "type" field of a Connector JSON payload, or an
// empty string when the payload does not inform it.
func TypeFromJSON(data []byte) string {
	payload := struct {
		Type string `json:"type"`
	}{}
	if err := json.Unmarshal(data, &payload); err != nil {
		return ""
	}
	return payload.Type
}

// setTypeInJSON returns the Connector JSON payload with its "type" field set
// to connectorType and without the fields in drop. The SDK picks the request
// model from "type" and rejects fields the model does not know.
func setTypeInJSON(data []byte, connectorType string, drop ...string) ([]byte, error) {
	payload := map[string]json.RawMessage{}
	if err := json.Unmarshal(data, &payload); err != nil {
		return nil, err
	}

	rawType, err := json.Marshal(connectorType)
	if err != nil {
		return nil, err
	}
	payload["type"] = rawType

	for _, field := range drop {
		delete(payload, field)
	}

	return json.Marshal(payload)
}

// ParseCreateRequest builds the create request for connectorType from a JSON
// payload, whether or not the payload informs "type".
func ParseCreateRequest(data []byte, connectorType string) (*CreateRequest, error) {
	data, err := setTypeInJSON(data, connectorType)
	if err != nil {
		return nil, err
	}

	request := NewCreateRequest()
	if err := json.Unmarshal(data, &request.ConnectorRequest); err != nil {
		return nil, err
	}
	if request.GetActualInstance() == nil {
		return nil, fmt.Errorf("unsupported connector type %q", connectorType)
	}
	return request, nil
}

// ParseUpdateRequest builds the update request for connectorType from a JSON
// payload, whether or not the payload informs "type". The "id" field is left
// out of the request body: it identifies the Connector in the URL.
func ParseUpdateRequest(data []byte, connectorType string) (*UpdateRequest, error) {
	data, err := setTypeInJSON(data, connectorType, "id")
	if err != nil {
		return nil, err
	}

	request := NewUpdateRequest()
	if err := json.Unmarshal(data, &request.PatchedConnectorRequest); err != nil {
		return nil, err
	}
	if request.GetActualInstance() == nil {
		return nil, fmt.Errorf("unsupported connector type %q", connectorType)
	}
	return request, nil
}

// ID returns the ID of a Connector response, whatever its type.
func ID(connector sdk.Connector) int64 {
	if instance, ok := connector.GetActualInstance().(interface{ GetId() int64 }); ok {
		return instance.GetId()
	}
	return 0
}
