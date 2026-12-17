package application

import "errors"

// Used only by the v6 command tree.
var (
	ErrorInvalidApplicationID = errors.New("The Application ID you provided is invalid. The value must be a positive integer. You may run the 'azion list application' command to check your Application ID")
	ErrorFailToPublish        = errors.New("Failed to publish the Application: %w")
)
