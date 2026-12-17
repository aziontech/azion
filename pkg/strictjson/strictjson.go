// Package strictjson decodes a request body a user wrote, such as the file
// given to --file, and refuses what the request would not send.
package strictjson

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
)

// ErrNotAnObject is returned for a body that is the JSON null.
var ErrNotAnObject = errors.New("the JSON must be an object, not null")

// DroppedFieldError names a field of the body that the request would not
// send. Field is its path, as in "attributes.addresses[0].address".
type DroppedFieldError struct {
	Field string
}

func (e *DroppedFieldError) Error() string {
	return fmt.Sprintf("the field %q cannot be sent in this request", e.Field)
}

// Decode decodes data into a T and refuses, with a *DroppedFieldError, a
// field that T would not send.
//
// The SDK models drop most unknown fields, at the top or nested, and leave
// most nulls out of the body. A misspelled or null setting would therefore be
// left out of the request and the command would report a setting it never
// sent. The check compares the fields given with the fields the decoded value
// marshals back.
func Decode[T any](data []byte) (*T, error) {
	value := new(T)
	if err := json.Unmarshal(data, value); err != nil {
		return nil, err
	}

	body, err := json.Marshal(value)
	if err != nil {
		return nil, err
	}
	var given, sent any
	if err := json.Unmarshal(data, &given); err != nil {
		return nil, err
	}
	if given == nil {
		return nil, ErrNotAnObject
	}
	if err := json.Unmarshal(body, &sent); err != nil {
		return nil, err
	}
	if field, dropped := droppedField(given, sent, ""); dropped {
		return nil, &DroppedFieldError{Field: field}
	}
	return value, nil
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
