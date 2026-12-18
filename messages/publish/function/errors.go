package function

import "errors"

// Used only by the v6 command tree.
var (
	ErrorInvalidFunctionID = errors.New("The Function ID you provided is invalid. The value must be a positive integer. You may run the 'azion list function' command to check your Function ID")
	ErrorFailToPublish     = errors.New("Failed to publish the Function: %w")
)
