package workloads

import "errors"

// Used by the v4 and v6 command trees.
var (
	ErrorUpdateDomain      = errors.New("Failed to update the Workload: %s. Check your settings and try again. If the error persists, contact Azion support.")
	ErrorConvertWorkloadID = errors.New("The workload ID you provided is invalid. The value must be an integer. You may run the 'azion list workload' command to check your workload ID")
)

// Used only by the v4 command tree.
var (
	ErrorActiveFlag = errors.New("Invalid --active flag provided. The flag must have  'true' or 'false' values. Run the command 'azion update workload --help' to display more information and try again.")
)

// Used only by the v6 command tree.
var (
	ErrorNoFieldInformed = errors.New("Inform at least one field to be updated. It's not possible to update a Workload without specifying the fields that will be updated. Run 'azion update workload --help' to display more information and try again. If the error persists, contact Azion support")
)
