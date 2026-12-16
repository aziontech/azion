package ruleengine

import "errors"

// Used by the v3, v4 and v6 command trees.
var (
	ErrorGetRulesEngines      = errors.New("Failed to list your rules in Rules Engine: %s. Check your settings and try again. If the error persists, contact Azion support.")
	ErrorConvertIdApplication = errors.New("The application ID you provided is invalid. The value must be an integer. You may run the 'azion list application' command to check your application ID")
)

// Used by the v4 and v6 command trees.
var (
	ErrorInvalidPhase = errors.New("Invalid phase. Accepted values are 'request' or 'response'")
)
