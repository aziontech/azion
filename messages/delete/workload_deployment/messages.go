package workloaddeployment

// Used only by the v6 command tree.
var (
	Usage                = "workload-deployment"
	ShortDescription     = "Deletes a Workload Deployment"
	LongDescription      = "Removes a Workload Deployment from a Workload based on the given IDs"
	OutputSuccess        = "Workload Deployment %d was successfully deleted"
	HelpFlag             = "Displays more information about the delete workload-deployment subcommand"
	FlagWorkloadID       = "Unique identifier of the Workload"
	FlagDeploymentID     = "Unique identifier of the Workload Deployment"
	AskInputWorkloadID   = "Enter the Workload's ID:"
	AskInputDeploymentID = "Enter the ID of the Workload Deployment you wish to delete:"
)
