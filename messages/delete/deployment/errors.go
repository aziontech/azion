package deployment

import "errors"

// Used only by the v6 command tree.
var (
	ErrorInvalidDeploymentID = errors.New("The Deployment ID you provided is invalid. The value must be a positive integer. You may run the 'azion list deployment' command to check your Deployment ID")
	ErrorFailToDelete        = errors.New("Failed to delete the Deployment: %s. Check your settings and try again. If the error persists, contact Azion support")
)
