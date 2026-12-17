package functioninstance

import "errors"

// Used by the v4 and v6 command trees.
var (
	ErrorIsActiveFlag              = errors.New("Invalid --active flag provided. The value must be 'true' or 'false'. Run the command 'azion update function-instance --help' to display more information and try again")
	ErrorUpdate                    = errors.New("Failed to update the Function Instance: %s. Check your settings and try again. If the error persists, contact Azion support")
	ErrorArgsFlag                  = errors.New("Failed to read the args file. Verify if the file name and its path are correct and the file's content has a valid JSON format. Run the command again using the --help flag to display more information and try again")
	ErrorParseArgs                 = errors.New("Failed to parse JSON args. Verify if the file's content has a valid JSON format. Run the command again using the --help flag to display more information and try again")
	ErrorConvertApplicationId      = errors.New("Invalid --application-id flag provided. The value must be an integer. Run the command 'azion update function-instance --help' to display more information and try again")
	ErrorConvertFunctionInstanceId = errors.New("Invalid --instance-id flag provided. The value must be an integer. Run the command 'azion update function-instance --help' to display more information and try again")
)

// Used only by the v6 command tree.
var (
	ErrorInvalidApplicationID = errors.New("The Application ID you provided is invalid. The value must be a positive integer. You may run the 'azion list application' command to check your Application ID")
	ErrorInvalidInstanceID    = errors.New("The Function Instance ID you provided is invalid. The value must be a positive integer. You may run the 'azion list function-instance' command to check your Function Instance ID")
	ErrorInvalidFunctionID    = errors.New("The Function ID you provided is invalid. The value must be a positive integer. You may run the 'azion list function' command to check your Function ID")
	ErrorNoFieldInformed      = errors.New("No setting to update was provided. Provide at least one of --name, --function-id and --args, or the --file flag followed by the filepath with the settings. Run the command 'azion update function-instance --help' to display more information and try again")
	ErrorFileWithSettingFlag  = errors.New("The --file flag cannot be used together with --%s: the settings come either from the file or from the flags. Remove one of them and try again")
	ErrorFileDroppedField     = errors.New("The file has a field that a Function Instance update cannot send: %s. Remove it from the file and try again. Run the command 'azion update function-instance --help' to display more information")
	ErrorParseFile            = errors.New("Failed to read the Function Instance from the file: %s. The file must hold one JSON object. Run the command 'azion update function-instance --help' to display more information and try again")
)
