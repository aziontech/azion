package wafexceptions

import "errors"

// Used only by the v4 command tree.
var (
	ErrorUpdate             = errors.New("failed to update the WAF Exception: %w")
	ErrorConvertWafID       = errors.New("invalid WAF ID. The value must be an integer")
	ErrorConvertExceptionID = errors.New("invalid WAF Exception ID. The value must be an integer")
	ErrorIsActiveFlag       = errors.New("invalid value for 'active' flag")
	ErrorConditionsFlag     = errors.New("invalid value for 'conditions' flag. It must be a JSON array of conditions, e.g. '[{\"match\":\"any_url\"}]'")
)
