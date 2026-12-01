package rules_engine

import (
	"errors"
	"fmt"
)

// ErrorBehaviorType is returned for a behavior whose type is missing or does
// not belong to the rule's phase.
var ErrorBehaviorType = errors.New("behavior without a type valid for this phase")

// ValidateBehaviors checks that every behavior was read as one of the phase's
// types. The SDK picks the type from the "type" field and, for a value it does
// not know (or none), leaves the behavior empty without an error; that empty
// behavior would then fail when the request is encoded.
func ValidateBehaviors[T interface{ GetActualInstanceValue() interface{} }](behaviors []T) error {
	for i, b := range behaviors {
		if b.GetActualInstanceValue() == nil {
			return fmt.Errorf("behaviors[%d]: %w", i, ErrorBehaviorType)
		}
	}
	return nil
}
