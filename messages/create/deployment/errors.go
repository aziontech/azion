package deployment

import "errors"

// Used only by the v6 command tree.
var (
	ErrorCreate               = errors.New("Failed to create the Deployment: %s. Check your settings and try again. If the error persists, contact Azion support")
	ErrorMandatoryCreateFlags = errors.New("Required inputs are missing. You must provide a name, or the --file flag followed by the filepath with the settings. Run the command 'azion create deployment --help' to display more information and try again")
)
