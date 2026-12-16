package deployment

import "errors"

// Used only by the v6 command tree.
var (
	ErrorUpdate              = errors.New("Failed to update the Deployment: %s. Check your settings and try again. If the error persists, contact Azion support")
	ErrorConvertDeploymentId = errors.New("The Deployment ID you provided is invalid. The value must be an integer. You may run the 'azion list deployment' command to check your Deployment ID")
	ErrorNoFieldInformed     = errors.New("Inform at least one field to be updated. It's not possible to update a Deployment without specifying the fields that will be updated. Run 'azion update deployment --help' to display more information and try again. If the error persists, contact Azion support")
)
