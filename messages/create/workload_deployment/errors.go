package workloaddeployment

import "errors"

// Used by the v4 and v6 command trees.
var (
	ErrorCreateWorkloadDeployment = errors.New("Failed to create the Workload Deployment: %s. Check your settings and try again. If the error persists, contact Azion support.")
)

// Used only by the v4 command tree.
var (
	ErrorIsActiveFlag      = errors.New("Invalid --active flag provided. The value must be 'true' or 'false'. Run the command 'azion create workload-deployment --help' to display more information and try again")
	ErrorConvertCustomPage = errors.New("Invalid --custom-page flag provided. The value must be an integer. Run the command 'azion create workload-deployment --help' to display more information and try again")
)

// Used only by the v6 command tree.
var (
	ErrorMandatoryCreateFlags = errors.New("Required inputs are missing. You must provide a Workload ID, a name and an Application ID, or the --workload-id flag and the --file flag followed by the filepath with the settings. Run the command 'azion create workload-deployment --help' to display more information and try again")
	ErrorConvertWorkloadID    = errors.New("The Workload ID you provided is invalid. The value must be a positive integer. You may run the 'azion list workload' command to check your Workload ID")
	ErrorConvertApplicationID = errors.New("The Application ID you provided is invalid. The value must be a positive integer. You may run the 'azion list application' command to check your Application ID")
)
