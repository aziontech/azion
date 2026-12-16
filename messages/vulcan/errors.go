package vulcan

import "errors"

// Used by both the v3 and the v4 command trees.
var (
	ErrConfigFileNotFound = errors.New("The azion.config file informed in --config-file was not found. Verify the path and try again")
	ErrInvalidPreset      = errors.New("The preset is invalid. A preset name starts with a letter or a number and has only letters, numbers, '.', '_' and '-'. Verify the --preset flag and the preset in your azion.json file and try again")
	ErrUnsafeReplacements = errors.New("Failed to encode the replacements sent to the Bundler")
)
