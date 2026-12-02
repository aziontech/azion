package root

import "errors"

// Used by both the v3 and the v4 command trees.
var (
	ErrorCurrentUser          = errors.New("Failed to get current user's information.")
	ErrorMarshalUserInfo      = errors.New("Failed to marshal current user information.")
	ErrorUnmarshalUserInfo    = errors.New("Failed to unmarshal current user information.")
	ErrorReadFileSettingsToml = errors.New("Provide the correct path of the configuration file. Make sure the file is in .toml format, access the document for more information https://www.azion.com/en/documentation/devtools/cli/globals/#config")
	ErrorPrefix               = errors.New("A configuration path is expected for your location, not a flag")
	// ErrorAmbiguousGlobalFlag takes the flag's name. The command line was read
	// two ways: once for the global flags, before the command was known, and
	// once by the command itself.
	ErrorAmbiguousGlobalFlag = "The --%[1]s flag could not be read unambiguously: it may be the value of another flag. Pass a value to every flag that needs one, or put --%[1]s before the command"
)
