package functioninstance

import "errors"

// Used by the v4 and v6 command trees.
var (
	ErrorGetAll               = "Error getting Function Instances: %s. Check your settings and try again. If the error persists, contact Azion support."
	ErrorConvertApplicationId = errors.New("Invalid --application-id flag provided. The value must be an integer. Run the command 'azion list function-instance --help' to display more information and try again")
)

// Used only by the v6 command tree.
var (
	ErrorInvalidApplicationID = errors.New("The Application ID you provided is invalid. The value must be a positive integer. You may run the 'azion list application' command to check your Application ID")
)
