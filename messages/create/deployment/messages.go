package deployment

// Used only by the v6 command tree: v3 and v4 have no Deployments.
var (
	Usage                = "deployment"
	ShortDescription     = "Creates a new Deployment"
	LongDescription      = "Creates a Deployment based on given attributes. A Deployment groups the releases that Workloads serve"
	FlagName             = "The Deployment's name"
	FlagDescription      = "A description of the Deployment"
	FlagBindingPolicy    = "How a Workload bound to the Deployment follows its releases: 'STRICT' or 'FLEXIBLE'"
	FlagDeploymentPolicy = "Which releases the Deployment serves: 'single_version', 'versioned_urls' or 'latest'. Without it the API's default applies"
	FlagFile             = "Path to a JSON file containing the attributes of the Deployment being created; you can use - for reading from stdin"
	OutputSuccess        = "Created Deployment with ID %d"
	// OutputVersion follows OutputSuccess when the API returns the version
	// the change was written to.
	OutputVersion         = " (version %s, %s)"
	HelpFlag              = "Displays more information about the create deployment command"
	AskInputName          = "Enter the new Deployment's name:"
	AskInputBindingPolicy = "Enter the new Deployment's binding policy (STRICT/FLEXIBLE):"
)
