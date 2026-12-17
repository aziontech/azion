package environment

import "errors"

// Used only by the v6 command tree.
var (
	ErrorUpdate               = errors.New("Failed to update the Environment: %s. Check your settings and try again. If the error persists, contact Azion support")
	ErrorInvalidEnvironmentID = errors.New("The Environment ID you provided is invalid. The value must be a positive integer. You may run the 'azion list environment' command to check your Environment ID")
	ErrorNoFieldInformed      = errors.New("No setting to update was provided. Provide at least one setting flag, or the --file flag followed by the filepath with the settings. Run the command 'azion update environment --help' to display more information and try again")
	ErrorFileWithSettingFlag  = errors.New("The --file flag cannot be used together with --%s: the settings come either from the file or from the flags. Remove one of them and try again")
)
