package deployment

// Used only by the v6 command tree: v3 and v4 have no Deployments.
var (
	Usage            = "deployment"
	ShortDescription = "Deletes a Deployment"
	LongDescription  = "Removes a Deployment based on a given ID"
	OutputSuccess    = "Deployment %d was successfully deleted"
	HelpFlag         = "Displays more information about the delete deployment subcommand"
	FlagID           = "Unique identifier of the Deployment"
	AskDeleteInput   = "Enter the ID of the Deployment you wish to delete:"
)
