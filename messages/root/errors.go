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
	// ErrorInvalidProfileName takes the profile name read from the --config
	// folder.
	ErrorInvalidProfileName = "The --config folder names its active profile %q, which is not a valid profile name. A profile name must be a single folder name, without path separators or '..'"
	// ErrorUnsafeProfilePath takes the path inside the --config folder.
	ErrorUnsafeProfilePath = "The --config folder holds %s as a link or a special file. Profile folders and their settings must be real folders and files inside it"
	// ErrorInvalidLogLevel takes the value given to --log-level.
	ErrorInvalidLogLevel     = "Invalid --log-level %q. The value must be 'debug', 'info' or 'error'"
	ErrorAmbiguousGlobalFlag = "The --%[1]s flag could not be read unambiguously: it may be the value of another flag. Pass a value to every flag that needs one, or put --%[1]s before the command"
)
