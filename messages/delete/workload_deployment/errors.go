package workloaddeployment

import "errors"

// Used only by the v6 command tree.
var (
	ErrorConvertWorkloadId      = errors.New("The Workload ID you provided is invalid. The value must be an integer. You may run the 'azion list workload' command to check your Workload ID")
	ErrorConvertDeploymentId    = errors.New("The Workload Deployment ID you provided is invalid. The value must be an integer. You may run the 'azion list workload-deployment' command to check your Workload Deployment ID")
	ErrorFailToDeleteDeployment = errors.New("Failed to delete the Workload Deployment: %s. Check your settings and try again. If the error persists, contact Azion support")
)
