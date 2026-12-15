package workloads

// Used by the v4 and v6 command trees.
var (
	Usage              = "workload"
	ShortDescription   = "Updates a Workload"
	LongDescription    = "Updates a Workload's name and other attributes based on a given ID"
	FlagWorkloadID     = "Unique identifier of the Workload"
	FlagName           = "The Workload's name"
	FlagFile           = "Given path and JSON file to automatically update the Workload attributes; you can use - for reading from stdin"
	OutputSuccess      = "Updated Workload with ID %d"
	HelpFlag           = "Displays more information about the 'update workload' command"
	AskInputWorkloadID = "Enter the Workload's ID:"
)

// Used only by the v4 command tree.
var (
	FlagDomains = "List of domains"
	FlagActive  = "Whether the Workload should be active or not"
)

// Used only by the v6 command tree.
var (
	FlagInfrastructure            = "Where the Workload runs: 1 for Production (all locations) or 2 for Staging"
	FlagWorkloadDomainAllowAccess = "Whether the Workload's own domain serves traffic: 'true' or 'false'. 'true' requires binding the Workload to an Environment that does not use versioned URLs"
	// OutputVersion follows OutputSuccess when the API returns the version
	// the change was written to.
	OutputVersion = " (version %s, %s)"
)
