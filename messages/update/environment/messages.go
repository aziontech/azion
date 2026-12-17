package environment

// Used only by the v6 command tree: v3 and v4 have no Environments.
var (
	Usage             = "environment"
	ShortDescription  = "Updates an Environment"
	LongDescription   = "Updates an Environment's name and other attributes based on a given ID. Its deployment policy cannot be changed"
	FlagEnvironmentID = "Unique identifier of the Environment"
	FlagName          = "The Environment's name"
	FlagDescription   = "A description of the Environment"
	FlagLogVerbosity  = "How much the Environment logs: 'normal' or 'verbose'"
	FlagRobotsPolicy  = "What the Environment tells crawlers: 'index', 'noindex' or 'respect_origin'"
	FlagFile          = "Path to a JSON file containing the attributes of the Environment being updated; you can use - for reading from stdin"
	OutputSuccess     = "Updated Environment with ID %d"
	// OutputVersion follows OutputSuccess when the API returns the version
	// the change was written to.
	OutputVersion         = " (version %s, %s)"
	HelpFlag              = "Displays more information about the 'update environment' command"
	AskInputEnvironmentID = "Enter the ID of the Environment you wish to update:"
)
