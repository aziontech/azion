package deployment

// Used only by the v6 command tree.
var (
	Usage                = "deployment"
	ShortDescription     = "Creates a new Deployment"
	LongDescription      = "Creates a Deployment based on given attributes. A Workload serves a Deployment through its bindings, and a release activated on the Deployment sets the resources it serves"
	FlagName             = "The Deployment's name"
	FlagDescription      = "The Deployment's description"
	FlagBindingPolicy    = "How releases may change the Deployment's resources: 'FLEXIBLE' or 'STRICT'. It cannot change after the Deployment is created"
	FlagDeploymentPolicy = "How the Deployment serves its releases: 'single_version', 'versioned_urls' or 'latest'; without it the API's default applies"
	FlagFile             = "Path to a JSON file containing the attributes of the Deployment being created; you can use - for reading from stdin"
	OutputSuccess        = "Created Deployment with ID %d"
	HelpFlag             = "Displays more information about the create deployment command"
	AskInputName         = "Enter the new Deployment's name:"
	// OutputVersion follows OutputSuccess when the API returns the version
	// the change was written to.
	OutputVersion = " (version %s, %s)"
)
