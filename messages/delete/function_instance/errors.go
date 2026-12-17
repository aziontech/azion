package functioninstance

import "errors"

// Used by the v4 and v6 command trees.
var (
	ErrorFailToDeletInstance       = errors.New("Failed to delete Function Instance: %s")
	ErrorConvertApplicationId      = errors.New("Invalid --application-id flag provided. The value must be an integer. Run the command 'azion delete function-instance --help' to display more information and try again")
	ErrorConvertFunctionInstanceId = errors.New("Invalid --instance-id flag provided. The value must be an integer. Run the command 'azion delete function-instance --help' to display more information and try again")
)

// Used only by the v6 command tree.
var (
	ErrorInvalidApplicationID = errors.New("The Application ID you provided is invalid. The value must be a positive integer. You may run the 'azion list application' command to check your Application ID")
	ErrorInvalidInstanceID    = errors.New("The Function Instance ID you provided is invalid. The value must be a positive integer. You may run the 'azion list function-instance' command to check your Function Instance ID")
)
