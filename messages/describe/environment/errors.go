package environment

import "errors"

// Used only by the v6 command tree.
var (
	ErrorGetEnvironment       = errors.New("Failed to describe the Environment: %s. Check your settings and try again. If the error persists, contact Azion support")
	ErrorInvalidEnvironmentID = errors.New("The Environment ID you provided is invalid. The value must be a positive integer. You may run the 'azion list environment' command to check your Environment ID")
)
