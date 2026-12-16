package deployment

import "errors"

// Used only by the v6 command tree.
var (
	ErrorGetDeployment       = errors.New("Failed to describe the Deployment: %s. Check your settings and try again. If the error persists, contact Azion support")
	ErrorConvertDeploymentId = errors.New("The Deployment ID you provided is invalid. The value must be an integer. You may run the 'azion list deployment' command to check your Deployment ID")
)
