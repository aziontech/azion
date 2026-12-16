package workloaddeployment

// Used by the v3, v4 and v6 command trees.
var (
	Usage                = "workload-deployment"
	ShortDescription     = "Updates a Workload Deployment"
	LongDescription      = "Updates a Workload Deployment's attributes based on a given ID"
	FlagWorkloadID       = "Unique identifier of the Workload"
	FlagDeploymentID     = "Unique identifier of the Workload Deployment"
	FlagName             = "The Workload Deployment's name"
	FlagIsActive         = "Whether the Workload Deployment is active or not"
	FlagIsCurrent        = "Whether the Workload Deployment is current or not"
	FlagFile             = "Given path and JSON file to automatically update the Workload Deployment attributes; you can use - for reading from stdin"
	OutputSuccess        = "Updated Workload Deployment with ID %d"
	HelpFlag             = "Displays more information about the 'update workload-deployment' command"
	AskInputWorkloadID   = "Enter the Workload's ID:"
	AskInputDeploymentID = "Enter the Workload Deployment's ID:"
)

// Used by the v3 and v4 command trees.
var (
	FlagStrategyType      = "The type of deployment strategy"
	FlagEdgeApplicationId = "Unique identifier of the Application"
	FlagEdgeFirewallId    = "Unique identifier of the Firewall"
	FlagCustomPageId      = "Unique identifier of the Custom Page"
)

// Used only by the v6 command tree.
var (
	FlagApplicationID = "ID of the Application the Workload Deployment serves"
	FlagFirewallID    = "ID of the Firewall the Workload Deployment applies"
	FlagCustomPageID  = "ID of the Custom Page the Workload Deployment serves on errors"
)
