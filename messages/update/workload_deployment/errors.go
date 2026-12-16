package workloaddeployment

import "errors"

// Used by the v3, v4 and v6 command trees.
var (
	ErrorConvertWorkloadId   = errors.New("The Workload ID you provided is invalid. The value must be an integer. You may run the 'azion list workload' command to check your Workload ID")
	ErrorConvertDeploymentId = errors.New("The Workload Deployment ID you provided is invalid. The value must be an integer. You may run the 'azion list workload-deployment' command to check your Workload Deployment ID")
)

// Used by the v3 and v4 command trees.
var (
	ErrorUpdateWorkloadDeployment = errors.New("Failed to update the Workload Deployment")
	ErrorIsActiveFlag             = errors.New("Invalid --active flag provided. The value must be 'true' or 'false'. Run the command 'azion update workload-deployment --help' to display more information and try again")
	ErrorConvertEdgeApplication   = errors.New("Invalid --edge-application flag provided. The value must be an integer. Run the command 'azion update workload-deployment --help' to display more information and try again")
	ErrorConvertEdgeFirewall      = errors.New("Invalid --edge-firewall flag provided. The value must be an integer. Run the command 'azion update workload-deployment --help' to display more information and try again")
	ErrorConvertCustomPage        = errors.New("Invalid --custom-page flag provided. The value must be an integer. Run the command 'azion update workload-deployment --help' to display more information and try again")
	ErrorConvertCurrent           = errors.New("Invalid --current flag provided. The value must be 'true' or 'false'. Run the command 'azion update workload-deployment --help' to display more information and try again")
)

// Used only by the v6 command tree: ErrorUpdate carries the cause, which the
// v3 and v4 error drops.
var (
	ErrorUpdate          = errors.New("Failed to update the Workload Deployment: %s. Check your settings and try again. If the error persists, contact Azion support")
	ErrorNoFieldInformed = errors.New("Inform at least one field to be updated. It's not possible to update a Workload Deployment without specifying the fields that will be updated. Run 'azion update workload-deployment --help' to display more information and try again. If the error persists, contact Azion support")
)
