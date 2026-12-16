package rules_engine

import "errors"

// Used by the v3, v4 and v6 command trees.
var (
	ErrorUpdate               = errors.New("Failed to update the rule in Rules Engine: %s. Check your settings and try again. If the error persists, contact Azion support")
	ErrorConvertApplicationID = errors.New("The application ID you provided is invalid. The value must be an integer. You may run the 'azion list application' command to check your application ID")
	ErrorConvertRulesID       = errors.New("The Rules Engine ID you provided is invalid. The value must be an integer. You can run the 'azion list rules-engine' command to check your ID.")
)

// Used by the v4 and v6 command trees.
var (
	ErrorInvalidPhase = errors.New("Invalid phase. Accepted values are 'request' or 'response'")
)

// Used only by the v3 command tree (bug-fix-only; see doc/plan.md).
var (
	ErrorConditionalEmpty   = errors.New("The conditional field shouldn't be empty")
	ErrorVariableEmpty      = errors.New("The variable field shouldn't be empty")
	ErrorOperatorEmpty      = errors.New("The operator field shouldn't be empty")
	ErrorInputValueEmpty    = errors.New("The input value field shouldn't be empty")
	ErrorNameBehaviorsEmpty = errors.New("The behavior name field cannot be empty")
)

// Used only by the v6 command tree.
var (
	ErrorNoFieldInformed = errors.New("The file has no field to update. Inform at least one of 'name', 'description', 'criteria' or 'behaviors'. Run 'azion update rules-engine --help' to display more information and try again")
)
