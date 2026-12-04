package wafexceptions

import (
	"encoding/json"
	"fmt"

	sdk "github.com/aziontech/azionapi-v4-go-sdk-dev/azion-api"
)

// ParseConditions parses a JSON array of WAF Exception conditions, as given to
// the --conditions flag. It rejects conditions whose "match" value the SDK does
// not recognize, since those would otherwise be silently dropped on serialization.
func ParseConditions(raw string) ([]sdk.WAFExceptionConditionRequest, error) {
	var conditions []sdk.WAFExceptionConditionRequest
	if err := json.Unmarshal([]byte(raw), &conditions); err != nil {
		return nil, err
	}

	for i := range conditions {
		if conditions[i].GetActualInstance() == nil {
			return nil, fmt.Errorf("condition at index %d has a missing or unsupported 'match' value", i)
		}
	}

	return conditions, nil
}
