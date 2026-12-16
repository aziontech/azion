package deployment

// Used only by the v6 command tree: v3 and v4 have no Deployments.
var (
	Usage                = "deployment"
	ShortDescription     = "Returns the Deployment data"
	LongDescription      = "Displays information in detail about the Deployment via a given ID"
	HelpFlag             = "Displays more information about the describe deployment command"
	FlagDeploymentID     = "Unique identifier of the Deployment"
	AskInputDeploymentID = "Enter the Deployment's ID:"
)
