package wafexceptions

import "errors"

// Used only by the v4 command tree.
var (
	ErrorCreate             = errors.New("failed to create the WAF Exception: %w")
	ErrorConvertWafID       = errors.New("invalid WAF ID. The value must be an integer")
	ErrorIsActiveFlag       = errors.New("invalid value for 'active' flag")
	ErrorConditionsFlag     = errors.New("invalid value for 'conditions' flag. It must be a JSON array of conditions, e.g. '[{\"match\":\"any_url\"}]'")
	ErrorConditionsRequired = errors.New("at least one condition is required. Use the '--conditions' flag, e.g. --conditions '[{\"match\":\"any_url\"}]'")
)
