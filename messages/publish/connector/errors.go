package connector

import "errors"

// Used only by the v6 command tree.
var (
	ErrorInvalidConnectorID = errors.New("The Connector ID you provided is invalid. The value must be a positive integer. You may run the 'azion list connector' command to check your Connector ID")
	ErrorFailToPublish      = errors.New("Failed to publish the Connector: %w")
)
