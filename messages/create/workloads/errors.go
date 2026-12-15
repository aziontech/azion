package workloads

import "errors"

// Used by the v4 and v6 command trees.
var (
	ErrorCreate = errors.New("Failed to create the Workload: %s. Check your settings and try again. If the error persists, contact Azion support")
)

// Used only by the v4 command tree.
var (
	ErrorIsActiveFlag = errors.New("Invalid --active flag provided. The value must be 'true' or 'false'. Run the command 'azion create workload --help' to display more information and try again")
)

// Used only by the v6 command tree.
var (
	ErrorMandatoryCreateFlags = errors.New("Required inputs are missing. You must provide a name, an Environment ID and a Deployment ID, or the --file flag followed by the filepath with the settings. Run the command 'azion create workload --help' to display more information and try again")
	ErrorConvertEnvironmentID = errors.New("The Environment ID you provided is invalid. The value must be a positive integer. Run the command 'azion create workload --help' to display more information and try again")
	ErrorConvertDeploymentID  = errors.New("The Deployment ID you provided is invalid. The value must be a positive integer. Run the command 'azion create workload --help' to display more information and try again")
)
