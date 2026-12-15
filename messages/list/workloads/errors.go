package workloads

import "errors"

// Used only by the v4 command tree.
var (
	ErrorGetDomains = errors.New("Failed to list your workloads. Check your settings and try again. If the error persists, contact Azion support.")
)

// Used only by the v6 command tree: it carries the cause, which the v4
// error drops.
var (
	ErrorGetWorkloads = errors.New("Failed to list your Workloads: %s. Check your settings and try again. If the error persists, contact Azion support")
)
