package publish

import "errors"

// Used only by the v6 command tree.
var (
	ErrorNoVersion      = errors.New("The resource has no version to build. Pass one with --version-id")
	ErrorCannotPublish  = errors.New("This version cannot be built anymore. Update the resource to save a new draft version, then publish it")
	ErrorBuildFailed    = errors.New("The build did not finish with a ready version")
	ErrorBuildTimeout   = errors.New("The build did not finish in time. It may still be running: check it with 'azion describe', or wait longer with --timeout")
	ErrorInvalidTimeout = errors.New("The --timeout value must be greater than zero")
)
