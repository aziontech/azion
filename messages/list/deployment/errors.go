package deployment

import "errors"

// Used only by the v6 command tree.
var (
	ErrorGetDeployments = errors.New("Failed to list your Deployments: %s. Check your settings and try again. If the error persists, contact Azion support")
)
