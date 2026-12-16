package deployment

import "errors"

// Used only by the v6 command tree.
var (
	ErrorUpdate               = errors.New("Failed to update the Deployment: %s. Check your settings and try again. If the error persists, contact Azion support")
	ErrorInvalidDeploymentID  = errors.New("The Deployment ID you provided is invalid. The value must be a positive integer. You may run the 'azion list deployment' command to check your Deployment ID")
	ErrorInvalidBindingPolicy = errors.New("Invalid --binding-policy flag provided. The value must be 'STRICT' or 'FLEXIBLE'. Run the command 'azion update deployment --help' to display more information and try again")
	ErrorNoFieldInformed      = errors.New("No setting to update was provided. Provide at least one setting flag, or the --file flag followed by the filepath with the settings. Run the command 'azion update deployment --help' to display more information and try again")
	ErrorFileWithSettingFlag  = errors.New("The --file flag cannot be used together with --%s: the settings come either from the file or from the flags. Remove one of them and try again")
)
