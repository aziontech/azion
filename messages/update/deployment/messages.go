package deployment

// Used only by the v6 command tree.
var (
	Usage                = "deployment"
	ShortDescription     = "Updates a Deployment"
	LongDescription      = "Updates a Deployment's name and other attributes based on a given ID"
	FlagDeploymentID     = "Unique identifier of the Deployment"
	FlagName             = "The Deployment's name"
	FlagDescription      = "The Deployment's description"
	FlagDeploymentPolicy = "How the Deployment serves its releases: 'single_version', 'versioned_urls' or 'latest'"
	FlagFile             = "Given path and JSON file to automatically update the Deployment attributes; you can use - for reading from stdin"
	OutputSuccess        = "Updated Deployment with ID %d"
	HelpFlag             = "Displays more information about the 'update deployment' command"
	AskInputDeploymentID = "Enter the Deployment's ID:"
	// OutputVersion follows OutputSuccess when the API returns the version
	// the change was written to.
	OutputVersion = " (version %s, %s)"
)
