package environment

import "errors"

// Used only by the v6 command tree.
var (
	ErrorGetEnvironments = errors.New("Failed to list your Environments: %s. Check your settings and try again. If the error persists, contact Azion support")
)
