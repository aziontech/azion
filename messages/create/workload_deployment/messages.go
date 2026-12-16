package workloaddeployment

// Used by the v4 and v6 command trees.
var (
	Usage                 = "workload-deployment"
	ShortDescription      = "Creates a new Workload Deployment"
	LongDescription       = "Creates a Workload Deployment based on given attributes"
	FlagName              = "The Workload Deployment's name"
	FlagIsActive          = "Whether the Workload Deployment is active or not"
	FlagIsCurrent         = "Whether the Workload Deployment is current or not"
	FlagFile              = "Path to a JSON file containing the attributes of the Workload Deployment being created; you can use - for reading from stdin"
	OutputSuccess         = "Created Workload Deployment with ID %d"
	HelpFlag              = "Displays more information about the create workload-deployment command"
	AskInputName          = "Enter the new Workload Deployment's name:"
	AskInputWorkloadID    = "Enter the Workload's ID:"
	AskInputApplicationID = "Enter the Application's ID:"
)

// Used only by the v4 command tree.
var (
	FlagStrategyType = "The type of deployment strategy"
)

// Used only by the v6 command tree.
var (
	FlagWorkloadID    = "Unique identifier of the Workload the Deployment belongs to"
	FlagApplicationID = "ID of the Application the Workload Deployment serves"
	FlagFirewallID    = "ID of the Firewall the Workload Deployment applies"
	FlagCustomPageID  = "ID of the Custom Page the Workload Deployment serves on errors"
)
