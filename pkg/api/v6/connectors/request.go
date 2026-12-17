package connectors

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"time"

	sdk "github.com/aziontech/azionapi-v6-go-sdk/azion-api"
)

// Types lists the Connector types the API accepts.
var Types = []string{"http", "storage", "live_ingest"}

func IsValidType(connectorType string) bool {
	return slices.Contains(Types, connectorType)
}

// ErrNothingToUpdate is what ParseUpdate returns for a body that names the
// type and nothing else: sending it would report an update that changed
// nothing.
var ErrNothingToUpdate = errors.New("the Connector JSON has no field to update")

// FileType returns the "type" field of a Connector JSON body and whether the
// body has one. An empty "type" is a type given, so that the caller refuses
// it as invalid and neither asks for another nor replaces it. A body that is
// not a JSON object, or whose "type" is not a string, is an error.
func FileType(data []byte) (connectorType string, given bool, err error) {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return "", false, err
	}
	if fields == nil {
		return "", false, errors.New("the Connector JSON must be an object, not null")
	}

	raw, ok := fields["type"]
	if !ok {
		return "", false, nil
	}
	// A pointer, so that a null is told from a string: decoded into a plain
	// string it would read as no type at all, and --type would replace it.
	var value *string
	if err := json.Unmarshal(raw, &value); err != nil {
		return "", false, fmt.Errorf(`the "type" field must be a string: %w`, err)
	}
	if value == nil {
		return "", false, errors.New(`the "type" field must be a string, not null`)
	}
	return *value, true, nil
}

// ParseCreate builds the create body for connectorType from a JSON body that
// either has no "type" or has this same one.
//
// The SDK's own decoding of sdk.ConnectorRequest is not used: it ignores
// "type" and tries every variant, so a body can match none or several of them
// for reasons its error does not name. Here "type" picks the variant, which
// refuses a missing required field and anything after the JSON value, and
// decodeVariant refuses a field the variant cannot send.
func ParseCreate(data []byte, connectorType string) (sdk.ConnectorRequest, error) {
	data, err := withType(data, connectorType)
	if err != nil {
		return sdk.ConnectorRequest{}, err
	}

	switch connectorType {
	case "http":
		variant, err := decodeVariant[sdk.ConnectorHTTPRequest](data, connectorType)
		if err != nil {
			return sdk.ConnectorRequest{}, err
		}
		return sdk.ConnectorHTTPRequestAsConnectorRequest(variant), nil
	case "storage":
		variant, err := decodeVariant[sdk.ConnectorStorageRequest](data, connectorType)
		if err != nil {
			return sdk.ConnectorRequest{}, err
		}
		return sdk.ConnectorStorageRequestAsConnectorRequest(variant), nil
	case "live_ingest":
		variant, err := decodeVariant[sdk.ConnectorLiveIngestRequest](data, connectorType)
		if err != nil {
			return sdk.ConnectorRequest{}, err
		}
		return sdk.ConnectorLiveIngestRequestAsConnectorRequest(variant), nil
	default:
		return sdk.ConnectorRequest{}, fmt.Errorf("unsupported Connector type %q", connectorType)
	}
}

// ParseUpdate builds the PATCH body for connectorType the way ParseCreate
// builds the create body. Every field but "type" is optional, and a body with
// none of them is refused with ErrNothingToUpdate. An "id" in data is left
// out of the body: it names the Connector in the URL, which is the caller's
// to read.
func ParseUpdate(data []byte, connectorType string) (sdk.PatchedConnectorRequest, error) {
	data, err := withType(data, connectorType, "id")
	if err != nil {
		return sdk.PatchedConnectorRequest{}, err
	}

	var request sdk.PatchedConnectorRequest
	switch connectorType {
	case "http":
		variant, err := decodeVariant[sdk.PatchedConnectorHTTPRequest](data, connectorType)
		if err != nil {
			return sdk.PatchedConnectorRequest{}, err
		}
		request = sdk.PatchedConnectorHTTPRequestAsPatchedConnectorRequest(variant)
	case "storage":
		variant, err := decodeVariant[sdk.PatchedConnectorStorageRequest](data, connectorType)
		if err != nil {
			return sdk.PatchedConnectorRequest{}, err
		}
		request = sdk.PatchedConnectorStorageRequestAsPatchedConnectorRequest(variant)
	case "live_ingest":
		variant, err := decodeVariant[sdk.PatchedConnectorLiveIngestRequest](data, connectorType)
		if err != nil {
			return sdk.PatchedConnectorRequest{}, err
		}
		request = sdk.PatchedConnectorLiveIngestRequestAsPatchedConnectorRequest(variant)
	default:
		return sdk.PatchedConnectorRequest{}, fmt.Errorf("unsupported Connector type %q", connectorType)
	}

	body, err := json.Marshal(request)
	if err != nil {
		return sdk.PatchedConnectorRequest{}, err
	}
	sent := map[string]json.RawMessage{}
	if err := json.Unmarshal(body, &sent); err != nil {
		return sdk.PatchedConnectorRequest{}, err
	}
	delete(sent, "type")
	if len(sent) == 0 {
		return sdk.PatchedConnectorRequest{}, ErrNothingToUpdate
	}
	return request, nil
}

// decodeVariant decodes data into one variant of the request and refuses a
// field the variant would not send.
//
// The SDK refuses unknown fields only at the top of a variant. Most of its
// nested models drop them, so a misspelled attribute would be left out of the
// request and the command would report a setting it never sent. The check
// therefore compares the fields given with the fields the decoded variant
// marshals back.
func decodeVariant[T any](data []byte, connectorType string) (*T, error) {
	variant := new(T)
	if err := json.Unmarshal(data, variant); err != nil {
		return nil, err
	}

	body, err := json.Marshal(variant)
	if err != nil {
		return nil, err
	}
	var given, sent any
	if err := json.Unmarshal(data, &given); err != nil {
		return nil, err
	}
	if err := json.Unmarshal(body, &sent); err != nil {
		return nil, err
	}
	if field, dropped := droppedField(given, sent, ""); dropped {
		return nil, fmt.Errorf("the field %q cannot be sent in a %q Connector request", field, connectorType)
	}
	return variant, nil
}

// droppedField returns the path of the first field of given that sent does
// not have. A null is a field given like any other: the SDK leaves most of
// them out of the body, and those are reported; the few it sends as null
// pass.
func droppedField(given, sent any, path string) (string, bool) {
	switch given := given.(type) {
	case nil:
		return path, sent != nil
	case map[string]any:
		sentFields, _ := sent.(map[string]any)
		for _, name := range slices.Sorted(maps.Keys(given)) {
			value := given[name]
			fieldPath := name
			if path != "" {
				fieldPath = path + "." + name
			}
			sentValue, ok := sentFields[name]
			if !ok {
				return fieldPath, true
			}
			if field, dropped := droppedField(value, sentValue, fieldPath); dropped {
				return field, true
			}
		}
	case []any:
		sentItems, _ := sent.([]any)
		if len(sentItems) != len(given) {
			return path, true
		}
		for i := range given {
			if field, dropped := droppedField(given[i], sentItems[i], fmt.Sprintf("%s[%d]", path, i)); dropped {
				return field, true
			}
		}
	}
	return "", false
}

// withType returns the JSON object in data with "type" set to connectorType
// and without the fields in drop. A "type" already there must be the same:
// the caller settles a disagreement between the file and the --type flag
// before parsing.
func withType(data []byte, connectorType string, drop ...string) ([]byte, error) {
	fileType, given, err := FileType(data)
	if err != nil {
		return nil, err
	}
	if given && fileType != connectorType {
		return nil, fmt.Errorf("the body is of type %q, not %q", fileType, connectorType)
	}

	fields := map[string]json.RawMessage{}
	if err := json.Unmarshal(data, &fields); err != nil {
		return nil, err
	}
	rawType, err := json.Marshal(connectorType)
	if err != nil {
		return nil, err
	}
	fields["type"] = rawType
	for _, name := range drop {
		delete(fields, name)
	}
	return json.Marshal(fields)
}

// Summary is what every Connector variant (HTTP, storage, live ingest) has,
// whatever its attributes.
type Summary interface {
	GetId() int64
	GetName() string
	GetType() string
	GetVersionId() string
	GetVersionState() string
	GetLastEditor() string
	GetLastModified() time.Time
}

// SummaryOf returns the variant a Connector holds. It reports false for a
// Connector that holds none, which the SDK never decodes from an API answer.
func SummaryOf(c *sdk.Connector) (Summary, bool) {
	if c == nil {
		return nil, false
	}
	summary, ok := c.GetActualInstance().(Summary)
	return summary, ok
}
