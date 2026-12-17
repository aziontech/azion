package environment

import "errors"

// Used only by the v6 command tree.
var (
	ErrorCreate                  = errors.New("Failed to create the Environment: %s. Check your settings and try again. If the error persists, contact Azion support")
	ErrorMandatoryName           = errors.New("The Environment's name is missing. Provide the --name flag, or the --file flag followed by the filepath with the settings. Run the command 'azion create environment --help' to display more information and try again")
	ErrorInvalidDeploymentPolicy = errors.New("Invalid deployment policy provided. The value must be 'single_version' or 'versioned_urls'. Run the command 'azion create environment --help' to display more information and try again")
	ErrorFileWithSettingFlag     = errors.New("The --file flag cannot be used together with --%s: the settings come either from the file or from the flags. Remove one of them and try again")
)
