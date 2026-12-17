package deployment

// Used only by the v6 command tree: v3 and v4 have no Deployments.
var (
	Usage                = "deployment"
	ShortDescription     = "Updates a Deployment"
	LongDescription      = "Updates a Deployment's name and other attributes based on a given ID"
	FlagDeploymentID     = "Unique identifier of the Deployment"
	FlagName             = "The Deployment's name"
	FlagDescription      = "A description of the Deployment"
	FlagBindingPolicy    = "How a Workload bound to the Deployment follows its releases: 'STRICT' or 'FLEXIBLE'"
	FlagDeploymentPolicy = "Which releases the Deployment serves: 'single_version', 'versioned_urls' or 'latest'"
	FlagFile             = "Path to a JSON file containing the attributes of the Deployment being updated; you can use - for reading from stdin"
	OutputSuccess        = "Updated Deployment with ID %d"
	// OutputVersion follows OutputSuccess when the API returns the version
	// the change was written to.
	OutputVersion        = " (version %s, %s)"
	HelpFlag             = "Displays more information about the 'update deployment' command"
	AskInputDeploymentID = "Enter the ID of the Deployment you wish to update:"
)
