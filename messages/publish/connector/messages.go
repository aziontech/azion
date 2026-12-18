package connector

// Used only by the v6 command tree.
var (
	Usage            = "connector"
	ShortDescription = "Publishes a Connector by building its draft version"
	LongDescription  = "Builds the draft version of a Connector and waits until it is ready to be used. By default the Connector's current version is built; pass --version-id to build another one"
	Kind             = "Connector"
	HelpFlag         = "Displays more information about the publish connector subcommand"
	FlagID           = "Unique identifier of the Connector"
	AskInput         = "Enter the ID of the Connector you wish to publish:"
)
