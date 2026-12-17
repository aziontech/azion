package connector

import "errors"

// Used by the v4 and v6 command trees, except ErrorConvertConnectorId, which
// only v4 uses.
var (
	ErrorGetConnector          = errors.New("Failed to get the Connector: %s. Check your settings and try again. If the error persists, contact Azion support")
	ErrorGetConnectors         = errors.New("Failed to list the Connectors: %s. Check your settings and try again. If the error persists, contact Azion support")
	ErrorFailToDeleteConnector = errors.New("Failed to delete the Connector: %s. Check your settings and try again. If the error persists, contact Azion support")
	ErrorCreateConnector       = errors.New("Failed to create Connector: %s. Check your settings and try again. If the error persists, contact Azion support")
	ErrorUpdateConnector       = errors.New("Failed to update the Connector: %s. Check your settings and try again. If the error persists, contact Azion support")
	ErrorConvertConnectorId    = errors.New("Invalid --connector-id flag provided. The value must be an integer. Run the command 'azion create function-instance --help' to display more information and try again")
	ErrorInvalidType           = errors.New("Invalid Connector type '%s'. The type must be one of: %s. Inform it through the --type flag or the \"type\" field of the JSON file")
	ErrorParseConnectorFile    = errors.New("Failed to read the Connector from the given JSON file: %s. Verify that the file is valid JSON and that its fields match the '%s' Connector type")
)

// Used only by the v6 command tree.
var (
	ErrorInvalidConnectorID = errors.New("The Connector ID you provided is invalid. The value must be a positive integer. You may run the 'azion list connector' command to check your Connector ID")
	ErrorTypeConflict       = errors.New("The --type flag ('%s') and the \"type\" field of the JSON file ('%s') differ. Make them match, or remove one of them, and try again")
	ErrorNoFieldInformed    = errors.New("The JSON file has no field to update. Inform the Connector's \"name\" or \"attributes\" in it. Run the command 'azion update connector --help' to display more information and try again")
)
