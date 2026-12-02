package function

// Used by both the v3 and the v4 command trees.
var (
	Usage            = "function"
	ShortDescription = "Displays function console logs"
	LongDescription  = "Displays function console logs"
	FlagHelp         = "Displays more information about the logs function command"
	FlagPretty       = "Displays logs in a prettified way"
	FlagFunctionId   = "ID of the function you wish the see the logs for; if not informed, logs for all functions will be displayed"
	FlagTail         = "Displays logs continuously"
	LimitFlag        = "Defines how many logs will be shown per request"
	NewLogs          = "Waiting for the next event..."
)
