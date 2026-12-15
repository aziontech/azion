package purge

import "errors"

// Used by the v3, v4 and v6 command trees.
var (
	ErrorTooManyUrls = errors.New("Only one item is allowed for the Wildcard option")
	ErrorNoItems     = errors.New("No items to purge. Provide at least one URL, Wildcard expression or Cache Key")
)
