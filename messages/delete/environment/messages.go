package environment

// Used only by the v6 command tree: v3 and v4 have no Environments.
var (
	Usage            = "environment"
	ShortDescription = "Deletes an Environment"
	LongDescription  = "Removes an Environment based on a given ID"
	OutputSuccess    = "Environment %d was successfully deleted"
	HelpFlag         = "Displays more information about the delete environment subcommand"
	FlagID           = "Unique identifier of the Environment"
	AskDeleteInput   = "Enter the ID of the Environment you wish to delete:"
)
