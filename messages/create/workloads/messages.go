package workloads

// Used by the v4 and v6 command trees.
var (
	Usage            = "workload"
	ShortDescription = "Creates a new Workload"
	LongDescription  = "Creates a Workload based on given attributes"
	FlagName         = "The Workload's name"
	FlagFile         = "Path to a JSON file containing the attributes of the Workload being created; you can use - for reading from stdin"
	OutputSuccess    = "Created Workload with ID %d"
	HelpFlag         = "Displays more information about the create workload command"
	AskInputName     = "Enter the new Workload's name:"
)

// Used only by the v4 command tree: v6 Workloads have no active setting.
var (
	FlagIsActive = "Whether the Workload is active or not"
)

// Used only by the v6 command tree.
var (
	FlagInfrastructure            = "Where the Workload runs: 1 for Production (all locations) or 2 for Staging"
	FlagWorkloadDomainAllowAccess = "Whether the Workload's own domain serves traffic: 'true' or 'false'. 'true' requires binding the Workload to an Environment that does not use versioned URLs"
	FlagEnvironmentID             = "ID of the Environment the Workload is bound to"
	FlagDeploymentID              = "ID of the Deployment whose active release the Workload serves in that Environment"
	FlagDomains                   = "Comma-separated domains the binding answers on; without it the API generates an azion.run domain"
	AskInputEnvironmentID         = "Enter the ID of the Environment to bind the Workload to:"
	AskInputDeploymentID          = "Enter the ID of the Deployment the Workload serves:"
	// OutputVersion follows OutputSuccess when the API returns the version
	// the change was written to.
	OutputVersion = " (version %s, %s)"
)
