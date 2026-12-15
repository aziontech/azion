package purge

import "errors"

// Used by the v3, v4 and v6 command trees.
var (
	ErrorTooManyUrls         = errors.New("Only one item is allowed for the Wildcard option")
	ErrorNoItems             = errors.New("No items to purge. Provide at least one URL, Wildcard expression or Cache Key")
	ErrorEmptyItem           = errors.New("Empty item in the list to purge. Check the list for a missing value or a stray comma and try again")
	ErrorUnexpectedArguments = errors.New("Unexpected arguments. Pass every item through the --urls, --wildcard or --cachekey flags, separated by commas. Run the command 'azion purge --help' to display more information and try again")
	ErrorEmptyLayer          = errors.New("Invalid --layer flag provided. The value must not be empty. Run the command 'azion purge --help' to display more information and try again")
)
