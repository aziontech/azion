package functioninstance

// Used by the v4 and v6 command trees.
var (
	Usage                     = "function-instance"
	ShortDescription          = "Deletes a Function Instance"
	LongDescription           = "Removes a Function Instance from the Function Instances library based on a given ID"
	OutputSuccess             = "Function Instance %d was successfully deleted"
	HelpFlag                  = "Displays more information about the delete function-instance subcommand"
	FlagId                    = "Unique identifier of the Function Instance"
	AskDeleteInput            = "Enter the ID of the Function Instance you wish to delete:"
	AskDeleteApplicationInput = "Enter the ID of the Application the Function Instance belongs to:"
)

// Used only by the v6 command tree.
var (
	FlagApplicationID = "Unique identifier of the Application"
)
