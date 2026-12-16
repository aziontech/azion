package workloaddeployments

import "errors"

// Used by the v4 and v6 command trees.
var (
	ErrorConvertId = errors.New("The Workload ID you provided is invalid. The value must be an integer. You may run the 'azion list workload' command to check your Workload ID")
)

// Used only by the v4 command tree.
var (
	ErrorGetWorkloadDeployments = errors.New("Failed to list your workload deployments. Check your settings and try again. If the error persists, contact Azion support.")
)

// Used only by the v6 command tree: it carries the cause, which the v4
// error drops.
var (
	ErrorListWorkloadDeployments = errors.New("Failed to list your Workload Deployments: %s. Check your settings and try again. If the error persists, contact Azion support")
)
