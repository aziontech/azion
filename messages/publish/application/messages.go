package application

// Used only by the v6 command tree.
var (
	Usage            = "application"
	ShortDescription = "Publishes an Application by building its draft version"
	LongDescription  = "Builds the draft version of an Application and waits until it is ready to be used. By default the Application's current version is built; pass --version-id to build another one"
	Kind             = "Application"
	HelpFlag         = "Displays more information about the publish application subcommand"
	FlagID           = "Unique identifier of the Application"
	AskInput         = "Enter the ID of the Application you wish to publish:"
)
