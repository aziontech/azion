package cachesetting

import (
	"errors"
)

// Used by the v3 and v4 command trees; the v6 tree uses most of them too.
var (
	ErrorGetCaches                = errors.New("Failed to list your Cache Settings configurations. Check your settings and try again. If the error persists, contact Azion support.")
	ErrorGetCache                 = errors.New("Failed to get Cache Settings configuration: %s. Check your settings and try again. If the error persists, contact Azion support.")
	ErrorCachingForOptionsFlag    = errors.New("Invalid --enable-caching-for-options flag provided. The value must be either 'true' or 'false'. Run the command 'azion <command> <subcommand> --help' to display more information and try again.")
	ErrorCachingForPostFlag       = errors.New("Invalid --enable-caching-for-post flag provided. The value must be either 'true' or 'false'. Run the command 'azion <command> <subcommand> --help' to display more information and try again.")
	ErrorCachingStringSortFlag    = errors.New("Invalid --enable-caching-string-sort flag provided. The value must be either 'true' or 'false'. Run the command 'azion <command> <subcommand> --help' to display more information and try again.")
	ErrorCreateCacheSettings      = errors.New("Failed to create the Cache Settings configuration: %s. Check your settings and try again. If the error persists, contact Azion support.")
	ErrorBrowserMaximumTtlNotSent = errors.New("When browser Cache Settings is 'override' you must inform the --browser-cache-max-age flag.")
	ErrorFailToDelete             = errors.New("Failed to delete the Cache Settings configuration: %s. Check your settings and try again. If the error persists, contact Azion support.")
	ErrorConvertIdApplication     = errors.New("The application ID you provided is invalid. The value must be an integer. You may run the 'azion list application' command to check your application ID")
)

// Used by the v4 and v6 command trees.
var (
	ErrorTieredCachingFlag   = errors.New("Invalid --tiered-caching-enabled flag provided. The value must be either 'true' or 'false'. Run the command 'azion <command> <subcommand> --help' to display more information and try again.")
	ErrorUpdateCacheSettings = errors.New("Failed to update the Cache Settings configuration: %s. Check your settings and try again. If the error persists, contact Azion support.")
)

// Used only by the v4 command tree.
var (
	ErrorBrowserMaxAgeWithoutBehavior = errors.New("The --browser-cache-max-age flag must be sent together with --browser-cache-behavior. Run the command 'azion update cache-setting --help' to display more information and try again.")
)

// Used only by the v6 command tree.
var (
	ErrorListCacheSettings      = errors.New("Failed to list your Cache Settings configurations: %s. Check your settings and try again. If the error persists, contact Azion support.")
	ErrorInvalidApplicationID   = errors.New("The Application ID you provided is invalid. The value must be a positive integer. You may run the 'azion list application' command to check your Application ID")
	ErrorInvalidCacheSettingID  = errors.New("The Cache Setting ID you provided is invalid. The value must be a positive integer. You may run the 'azion list cache-setting' command to check your Cache Setting ID")
	ErrorMandatoryName          = errors.New("The Cache Setting's name is missing. Provide the --name flag, or the --file flag followed by the filepath with the settings. Run the command 'azion create cache-setting --help' to display more information and try again")
	ErrorNoFieldInformed        = errors.New("No setting to update was provided. Provide at least one setting flag, or the --file flag followed by the filepath with the settings. Run the command 'azion update cache-setting --help' to display more information and try again")
	ErrorFileWithSettingFlag    = errors.New("The --file flag cannot be used together with --%s: the settings come either from the file or from the flags. Remove one of them and try again")
	ErrorUpdateFileUnknownField = errors.New("The file has a field that a Cache Settings update cannot send: %s. Remove it from the file and try again. Run the command 'azion update cache-setting --help' to display more information")
)

// Used only by the v3 command tree (bug-fix-only; see doc/plan.md).
var (
	ErrorSliceConfigurationFlag            = errors.New("Invalid --slice-configuration-enable flag provided. The value must be either 'true' or 'false'. Run the command 'azion <command> <subcommand> --help' to display more information and try again.")
	ErrorSliceL2CachingFlag                = errors.New("Invalid --slice-l2-caching-enabled flag provided. The value must be either 'true' or 'false'. Run the command 'azion <command> <subcommand> --help' to display more information and try again.")
	ErrorL2CachingEnabledFlag              = errors.New("Invalid --l2-caching-enabled flag provided. The value must be either 'true' or 'false'. Run the command 'azion <command> <subcommand> --help' to display more information and try again.")
	ErrorApplicationAccelerationNotEnabled = errors.New("When --enable-caching-string-sort, --enable-caching-for-post or --enable-caching-for-options is sent, application acceleration must be enabled.")
)
