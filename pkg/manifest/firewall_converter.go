package manifest

import (
	"errors"
	"fmt"
	"math"
	"strconv"

	msg "github.com/aziontech/azion-cli/messages/manifest"
	"github.com/aziontech/azion-cli/pkg/contracts"
	"github.com/aziontech/azion-cli/pkg/logger"
	edgesdk "github.com/aziontech/azionapi-v4-go-sdk-dev/azion-api"
)

type FuncInstLookup func(name string) (int64, bool)

// WafLookup resolves the name of a WAF declared in the manifest to its id.
type WafLookup func(name string) (int64, bool)

// The modes the API takes for set_waf. "learning" is what Logging used to be
// called, and is still the only spelling the bundler's validation lets through,
// so it is sent as "logging".
const (
	wafModeLogging  = "logging"
	wafModeBlocking = "blocking"
	wafModeLearning = "learning"
)

func convertFirewallRuleToSDK(rule contracts.FirewallManifestRule, funcInstLookup FuncInstLookup, wafLookup WafLookup) (edgesdk.FirewallRuleRequest, error) {
	criteria, err := convertFirewallCriteria(rule.Criteria)
	if err != nil {
		return edgesdk.FirewallRuleRequest{}, fmt.Errorf("error converting criteria for rule %q: %w", rule.Name, err)
	}

	behaviors, err := convertFirewallBehaviors(rule.Behaviors, funcInstLookup, wafLookup)
	if err != nil {
		return edgesdk.FirewallRuleRequest{}, fmt.Errorf("error converting behaviors for rule %q: %w", rule.Name, err)
	}

	sdkRule := edgesdk.FirewallRuleRequest{
		Name:      rule.Name,
		Active:    rule.Active,
		Criteria:  criteria,
		Behaviors: behaviors,
	}

	if rule.Description != nil {
		sdkRule.Description = rule.Description
	}

	return sdkRule, nil
}

func convertFirewallCriteria(criteria [][]contracts.FirewallManifestCriterion) ([][]edgesdk.FirewallCriterionFieldRequest, error) {
	result := make([][]edgesdk.FirewallCriterionFieldRequest, len(criteria))
	for i, group := range criteria {
		sdkGroup := make([]edgesdk.FirewallCriterionFieldRequest, len(group))
		for j, c := range group {
			sdkCriterion := edgesdk.FirewallCriterionFieldRequest{
				Variable:    c.Variable,
				Operator:    c.Operator,
				Conditional: c.Conditional,
			}

			if c.Argument != nil {
				arg := edgesdk.FirewallCriterionArgumentRequest{}
				switch v := c.Argument.(type) {
				case string:
					arg.String = &v
				case float64:
					intVal := int64(v)
					arg.Int64 = &intVal
				default:
					str := fmt.Sprintf("%v", v)
					arg.String = &str
				}
				nullableArg := edgesdk.NewNullableFirewallCriterionArgumentRequest(&arg)
				sdkCriterion.Argument = *nullableArg
			}

			sdkGroup[j] = sdkCriterion
		}
		result[i] = sdkGroup
	}
	return result, nil
}

// convertFirewallBehaviors converts manifest behaviors to SDK types.
func convertFirewallBehaviors(behaviors []contracts.FirewallManifestBehavior, funcInstLookup FuncInstLookup, wafLookup WafLookup) ([]edgesdk.FirewallBehaviorRequest, error) {
	result := make([]edgesdk.FirewallBehaviorRequest, len(behaviors))
	for i, b := range behaviors {
		sdkBehavior, err := convertSingleFirewallBehavior(b, funcInstLookup, wafLookup)
		if err != nil {
			return nil, fmt.Errorf("error converting behavior %q: %w", b.Type, err)
		}
		result[i] = sdkBehavior
	}
	return result, nil
}

// convertSingleFirewallBehavior converts a single manifest behavior to an SDK behavior.
func convertSingleFirewallBehavior(b contracts.FirewallManifestBehavior, funcInstLookup FuncInstLookup, wafLookup WafLookup) (edgesdk.FirewallBehaviorRequest, error) {
	switch b.Type {
	case "deny", "drop":
		// No-args behaviors
		return edgesdk.FirewallBehaviorNoArgsRequestAsFirewallBehaviorRequest(
			edgesdk.NewFirewallBehaviorNoArgsRequest(b.Type),
		), nil

	case "run_function":
		// Args behavior (simple argument)
		// First try to get the value directly as an int64
		value, err := toInt64(b.Attributes["value"])
		if err != nil {
			// If that fails, try to look it up by name (string)
			name, strErr := toString(b.Attributes["value"])
			if strErr != nil {
				return edgesdk.FirewallBehaviorRequest{}, fmt.Errorf("run_function behavior requires integer 'value' attribute or function instance name: %w", err)
			}
			// Look up the function instance ID by name
			instID, found := funcInstLookup(name)
			if !found {
				return edgesdk.FirewallBehaviorRequest{}, fmt.Errorf("run_function behavior: function instance %q not found", name)
			}
			value = instID
		}
		attrs := edgesdk.FirewallBehaviorRunFunctionAttributesRequest{
			Value: value,
		}
		return edgesdk.FirewallBehaviorArgsRequestAsFirewallBehaviorRequest(
			edgesdk.NewFirewallBehaviorArgsRequest(b.Type, attrs),
		), nil

	case "set_rate_limit":
		return convertRateLimitBehavior(b)

	case "set_custom_response":
		return convertCustomResponseBehavior(b)

	case "set_waf":
		return convertWafBehavior(b, wafLookup)

	default:
		logger.Debug(fmt.Sprintf("Unknown firewall behavior type: %s, attempting object args conversion", b.Type))
		return convertGenericObjectArgsBehavior(b)
	}
}

// convertRateLimitBehavior converts a set_rate_limit behavior.
func convertRateLimitBehavior(b contracts.FirewallManifestBehavior) (edgesdk.FirewallBehaviorRequest, error) {
	attrs := b.Attributes

	limitBy, err := toString(attrs["limit_by"])
	if err != nil {
		return edgesdk.FirewallBehaviorRequest{}, fmt.Errorf("set_rate_limit requires 'limit_by' attribute: %w", err)
	}

	averageRateLimit, err := toInt64(attrs["average_rate_limit"])
	if err != nil {
		return edgesdk.FirewallBehaviorRequest{}, fmt.Errorf("set_rate_limit requires integer 'average_rate_limit' attribute: %w", err)
	}

	rateLimitAttrs := edgesdk.NewFirewallBehaviorSetRateLimitAttributesRequest(limitBy, averageRateLimit)

	if typeVal, ok := attrs["type"]; ok {
		typeStr, err := toString(typeVal)
		if err == nil {
			rateLimitAttrs.SetType(typeStr)
		}
	}

	if burstVal, ok := attrs["maximum_burst_size"]; ok {
		burstSize, err := toInt64(burstVal)
		if err == nil {
			rateLimitAttrs.SetMaximumBurstSize(burstSize)
		}
	}

	objAttrs := edgesdk.FirewallBehaviorSetRateLimitAttributesRequestAsFirewallBehaviorObjectArgsRequestAttributes(rateLimitAttrs)
	objArgs := edgesdk.NewFirewallBehaviorObjectArgsRequest(b.Type, objAttrs)

	return edgesdk.FirewallBehaviorObjectArgsRequestAsFirewallBehaviorRequest(objArgs), nil
}

// convertCustomResponseBehavior converts a set_custom_response behavior.
func convertCustomResponseBehavior(b contracts.FirewallManifestBehavior) (edgesdk.FirewallBehaviorRequest, error) {
	attrs := b.Attributes

	statusCode, err := toInt64(attrs["status_code"])
	if err != nil {
		return edgesdk.FirewallBehaviorRequest{}, fmt.Errorf("set_custom_response requires integer 'status_code' attribute: %w", err)
	}

	customResponseAttrs := edgesdk.NewFirewallBehaviorSetCustomResponseAttributesRequest(statusCode)

	if ct, ok := attrs["content_type"]; ok {
		ctStr, err := toString(ct)
		if err == nil {
			customResponseAttrs.SetContentType(ctStr)
		}
	}

	if cb, ok := attrs["content_body"]; ok {
		cbStr, err := toString(cb)
		if err == nil {
			customResponseAttrs.SetContentBody(cbStr)
		}
	}

	objAttrs := edgesdk.FirewallBehaviorSetCustomResponseAttributesRequestAsFirewallBehaviorObjectArgsRequestAttributes(customResponseAttrs)
	objArgs := edgesdk.NewFirewallBehaviorObjectArgsRequest(b.Type, objAttrs)

	return edgesdk.FirewallBehaviorObjectArgsRequestAsFirewallBehaviorRequest(objArgs), nil
}

// convertWafBehavior converts a set_waf behavior.
//
// waf_id is either the name of a WAF declared in the manifest or the id of one
// that already exists. The name is tried first, so a WAF that happens to be
// named with digits still resolves to itself.
func convertWafBehavior(b contracts.FirewallManifestBehavior, wafLookup WafLookup) (edgesdk.FirewallBehaviorRequest, error) {
	attrs := b.Attributes

	wafId, err := resolveWafID(attrs["waf_id"], wafLookup)
	if err != nil {
		return edgesdk.FirewallBehaviorRequest{}, err
	}

	mode, err := toString(attrs["mode"])
	if err != nil {
		return edgesdk.FirewallBehaviorRequest{}, fmt.Errorf("set_waf requires string 'mode' attribute: %w", err)
	}
	mode, err = normalizeWafMode(mode)
	if err != nil {
		return edgesdk.FirewallBehaviorRequest{}, err
	}

	wafAttrs := edgesdk.NewFirewallBehaviorSetWafAttributesRequest(wafId, mode)

	objAttrs := edgesdk.FirewallBehaviorSetWafAttributesRequestAsFirewallBehaviorObjectArgsRequestAttributes(wafAttrs)
	objArgs := edgesdk.NewFirewallBehaviorObjectArgsRequest(b.Type, objAttrs)

	return edgesdk.FirewallBehaviorObjectArgsRequestAsFirewallBehaviorRequest(objArgs), nil
}

func resolveWafID(v interface{}, wafLookup WafLookup) (int64, error) {
	if v == nil {
		return 0, errors.New("set_waf requires the 'waf_id' attribute")
	}
	if name, ok := v.(string); ok && wafLookup != nil {
		if id, found := wafLookup(name); found {
			return id, nil
		}
	}
	id, err := toInt64(v)
	if err != nil {
		return 0, fmt.Errorf(msg.ErrorWafRef, fmt.Sprintf("%v", v))
	}
	return id, nil
}

func normalizeWafMode(mode string) (string, error) {
	switch mode {
	case wafModeLogging, wafModeLearning:
		return wafModeLogging, nil
	case wafModeBlocking:
		return wafModeBlocking, nil
	default:
		return "", fmt.Errorf(msg.ErrorWafMode, mode)
	}
}

// convertGenericObjectArgsBehavior attempts to convert an unknown behavior type
// as a no-args behavior (fallback).
func convertGenericObjectArgsBehavior(b contracts.FirewallManifestBehavior) (edgesdk.FirewallBehaviorRequest, error) {
	if len(b.Attributes) == 0 {
		return edgesdk.FirewallBehaviorNoArgsRequestAsFirewallBehaviorRequest(
			edgesdk.NewFirewallBehaviorNoArgsRequest(b.Type),
		), nil
	}
	return edgesdk.FirewallBehaviorRequest{}, fmt.Errorf("unsupported firewall behavior type %q with attributes", b.Type)
}

// toInt64 converts an interface{} value to int64, handling strings and float64.
func toInt64(v interface{}) (int64, error) {
	if v == nil {
		return 0, fmt.Errorf("value is nil")
	}
	switch val := v.(type) {
	case float64:
		if val != math.Trunc(val) {
			return 0, fmt.Errorf("value %f is not an integer", val)
		}
		return int64(val), nil
	case int64:
		return val, nil
	case int:
		return int64(val), nil
	case string:
		return strconv.ParseInt(val, 10, 64)
	default:
		return 0, fmt.Errorf("cannot convert %T to int64", v)
	}
}

// toString converts an interface{} value to string.
func toString(v interface{}) (string, error) {
	if v == nil {
		return "", fmt.Errorf("value is nil")
	}
	switch val := v.(type) {
	case string:
		return val, nil
	default:
		return fmt.Sprintf("%v", val), nil
	}
}
