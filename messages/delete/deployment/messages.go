package deployment

// Used only by the v6 command tree.
var (
	Usage            = "deployment"
	ShortDescription = "Deletes a Deployment"
	LongDescription  = "Removes a Deployment based on a given ID"
	OutputSuccess    = "Deployment %d was successfully deleted"
	HelpFlag         = "Displays more information about the delete deployment subcommand"
	FlagId           = "Unique identifier of the Deployment"
	AskDeleteInput   = "Enter the ID of the Deployment you wish to delete:"
)
