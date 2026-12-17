package environment

// Used only by the v6 command tree: v3 and v4 have no Environments.
var (
	Usage                 = "environment"
	ShortDescription      = "Returns the Environment data"
	LongDescription       = "Displays information in detail about the Environment via a given ID"
	HelpFlag              = "Displays more information about the describe environment command"
	FlagEnvironmentID     = "Unique identifier of the Environment"
	AskInputEnvironmentID = "Enter the Environment's ID:"
)
