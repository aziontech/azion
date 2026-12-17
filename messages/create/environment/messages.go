package environment

// Used only by the v6 command tree: v3 and v4 have no Environments.
var (
	Usage                = "environment"
	ShortDescription     = "Creates a new Environment"
	LongDescription      = "Creates an Environment based on given attributes. Workloads are bound to a Deployment in an Environment, such as Production"
	FlagName             = "The Environment's name"
	FlagDescription      = "A description of the Environment"
	FlagDeploymentPolicy = "Which releases the Environment serves: 'single_version' or 'versioned_urls'. It cannot be changed after the Environment is created"
	FlagLogVerbosity     = "How much the Environment logs: 'normal' or 'verbose'. Without it the API's default applies"
	FlagRobotsPolicy     = "What the Environment tells crawlers: 'index', 'noindex' or 'respect_origin'. Without it the API's default applies"
	FlagFile             = "Path to a JSON file containing the attributes of the Environment being created; you can use - for reading from stdin"
	OutputSuccess        = "Created Environment with ID %d"
	// OutputVersion follows OutputSuccess when the API returns the version
	// the change was written to.
	OutputVersion            = " (version %s, %s)"
	HelpFlag                 = "Displays more information about the create environment command"
	AskInputName             = "Enter the new Environment's name:"
	AskInputDeploymentPolicy = "Enter the new Environment's deployment policy (single_version/versioned_urls):"
)
