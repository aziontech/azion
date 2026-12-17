package functioninstance

import "errors"

// Used by the v4 and v6 command trees.
var (
	ErrorIsActiveFlag         = errors.New("Invalid --active flag provided. The value must be 'true' or 'false'. Run the command 'azion create function-instance --help' to display more information and try again")
	ErrorCreate               = errors.New("Failed to create the Function Instance: %s. Check your settings and try again. If the error persists, contact Azion support")
	ErrorArgsFlag             = errors.New("Failed to read the args file. Verify if the file name and its path are correct and the file's content has a valid JSON format. Run the command again using the --help flag to display more information and try again")
	ErrorParseArgs            = errors.New("Failed to parse JSON args. Verify if the file's content has a valid JSON format. Run the command again using the --help flag to display more information and try again")
	ErrorConvertFunctionID    = errors.New("Invalid --function-id flag provided. The value must be an integer. Run the command 'azion create function-instance --help' to display more information and try again")
	ErrorConvertApplicationId = errors.New("Invalid --application-id flag provided. The value must be an integer. Run the command 'azion create function-instance --help' to display more information and try again")
)

// Used only by the v6 command tree.
var (
	ErrorInvalidApplicationID = errors.New("The Application ID you provided is invalid. The value must be a positive integer. You may run the 'azion list application' command to check your Application ID")
	ErrorInvalidFunctionID    = errors.New("The Function ID you provided is invalid. The value must be a positive integer. You may run the 'azion list function' command to check your Function ID")
	ErrorMandatoryName        = errors.New("The Function Instance's name is missing. Provide the --name flag, or the --file flag followed by the filepath with the settings. Run the command 'azion create function-instance --help' to display more information and try again")
	ErrorFileWithSettingFlag  = errors.New("The --file flag cannot be used together with --%s: the settings come either from the file or from the flags. Remove one of them and try again")
	ErrorFileDroppedField     = errors.New("The file has a field that a Function Instance creation cannot send: %q. Remove it from the file and try again. Run the command 'azion create function-instance --help' to display more information")
	ErrorParseFile            = errors.New("Failed to read the Function Instance from the file: %s. The file must hold one JSON object with \"name\" and \"function\". Run the command 'azion create function-instance --help' to display more information and try again")
)
