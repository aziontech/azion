package workloads

// Used by the v4 and v6 command trees.
var (
	Usage            = "workload"
	ShortDescription = "Deletes a Workload"
	LongDescription  = "Removes a Workload from the Workloads library based on a given ID"
	OutputSuccess    = "Workload %d was successfully deleted"
	HelpFlag         = "Displays more information about the delete workload subcommand"
	FlagId           = "Unique identifier of the Workload"
	AskDeleteInput   = "Enter the ID of the Workload you wish to delete:"
)
