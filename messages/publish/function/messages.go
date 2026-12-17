package function

// Used only by the v6 command tree.
var (
	Usage            = "function"
	ShortDescription = "Publishes a Function by building its draft version"
	LongDescription  = "Builds the draft version of a Function and waits until it is ready to be used. By default the Function's current version is built; pass --version-id to build another one"
	Kind             = "Function"
	HelpFlag         = "Displays more information about the publish function subcommand"
	FlagID           = "Unique identifier of the Function"
	AskInput         = "Enter the ID of the Function you wish to publish:"
)
