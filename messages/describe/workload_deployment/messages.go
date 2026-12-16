package workloaddeployment

// Used by the v4 and v6 command trees.
var (
	Usage                = "workload-deployment"
	ShortDescription     = "Returns the Workload Deployment data"
	LongDescription      = "Displays information in detail about the Workload Deployment via a given ID"
	HelpFlag             = "Displays more information about the 'describe workload-deployment' command"
	FlagDeploymentID     = "Unique identifier of the Workload Deployment"
	FlagWorkloadID       = "Unique identifier of the Workload"
	AskInputDeploymentID = "Enter the Workload Deployment's ID:"
	AskInputWorkloadID   = "Enter the Workload's ID:"
)
