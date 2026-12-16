package applications

import (
	"context"
	"math"

	"github.com/aziontech/azion-cli/pkg/contracts"

	"github.com/aziontech/azion-cli/pkg/api/v6/version"
	"github.com/aziontech/azion-cli/pkg/logger"
	"github.com/aziontech/azion-cli/utils"
	sdk "github.com/aziontech/azionapi-v6-go-sdk/azion-api"
	"go.uber.org/zap"
)

// ListRequestRules lists the request rules of one version, one page at a time.
func (c *Client) ListRequestRules(ctx context.Context, id int64, versionID string, opts *contracts.ListOptions) (*sdk.PaginatedRequestPhaseRuleList, error) {
	logger.Debug("List Application request rules")

	req := c.apiClient.ApplicationsRequestRulesAPI.
		ListApplicationVersionRequestRules(ctx, id, versionID).Page(opts.Page).PageSize(int32(opts.PageSize))
	if opts.OrderBy != "" {
		req = req.Ordering(opts.OrderBy)
	}
	res, httpResp, err := req.Execute()
	if err != nil {
		errBody := ""
		if httpResp != nil {
			logger.Debug("Error while listing request rules", zap.Error(err))
			var bodyErr error
			errBody, bodyErr = utils.LogAndRewindBodyV4(httpResp)
			if bodyErr != nil {
				return nil, bodyErr
			}
		}
		return nil, version.ErrorFor(errBody, httpResp, err)
	}

	return res, nil
}

// CreateRequestRule creates a request rule in a Draft.
func (c *Client) CreateRequestRule(ctx context.Context, id int64, versionID string, req sdk.RequestPhaseRuleRequest) (version.Item, error) {
	logger.Debug("Create Application request rule")

	res, httpResp, err := c.apiClient.ApplicationsRequestRulesAPI.
		CreateApplicationVersionRequestRules(ctx, id, versionID).RequestPhaseRuleRequest(req).Execute()
	if err != nil {
		errBody := ""
		if httpResp != nil {
			logger.Debug("Error while creating a request rule", zap.Error(err))
			var bodyErr error
			errBody, bodyErr = utils.LogAndRewindBodyV4(httpResp)
			if bodyErr != nil {
				return nil, bodyErr
			}
		}
		return nil, version.ErrorFor(errBody, httpResp, err)
	}

	return &res.Data, nil
}

// UpdateRequestRule replaces a request rule in a Draft.
func (c *Client) UpdateRequestRule(ctx context.Context, id int64, versionID string, subID int64, req sdk.RequestPhaseRuleRequest) (version.Item, error) {
	logger.Debug("Update Application request rule")

	res, httpResp, err := c.apiClient.ApplicationsRequestRulesAPI.
		UpdateApplicationVersionRequestRule(ctx, id, subID, versionID).RequestPhaseRuleRequest(req).Execute()
	if err != nil {
		errBody := ""
		if httpResp != nil {
			logger.Debug("Error while updating a request rule", zap.Error(err))
			var bodyErr error
			errBody, bodyErr = utils.LogAndRewindBodyV4(httpResp)
			if bodyErr != nil {
				return nil, bodyErr
			}
		}
		return nil, version.ErrorFor(errBody, httpResp, err)
	}

	return &res.Data, nil
}

// DeleteRequestRule removes a request rule from a Draft.
func (c *Client) DeleteRequestRule(ctx context.Context, id int64, versionID string, subID int64) error {
	logger.Debug("Delete Application request rule")

	httpResp, err := c.apiClient.ApplicationsRequestRulesAPI.
		DeleteApplicationVersionRequestRule(ctx, id, subID, versionID).Execute()
	if err != nil {
		errBody := ""
		if httpResp != nil {
			logger.Debug("Error while deleting a request rule", zap.Error(err))
			var bodyErr error
			errBody, bodyErr = utils.LogAndRewindBodyV4(httpResp)
			if bodyErr != nil {
				return bodyErr
			}
		}
		return version.ErrorFor(errBody, httpResp, err)
	}

	return nil
}

// OrderRequestRules sets the order of the request rules in a Draft.
func (c *Client) OrderRequestRules(ctx context.Context, id int64, versionID string, ids []int64) error {
	logger.Debug("Order Application request rules")

	_, httpResp, err := c.apiClient.ApplicationsRequestRulesAPI.
		UpdateApplicationVersionRequestRulesOrder(ctx, id, versionID).ApplicationRequestPhaseRuleEngineOrderRequest(sdk.ApplicationRequestPhaseRuleEngineOrderRequest{Order: ids}).Execute()
	if err != nil {
		errBody := ""
		if httpResp != nil {
			logger.Debug("Error while ordering request rules", zap.Error(err))
			var bodyErr error
			errBody, bodyErr = utils.LogAndRewindBodyV4(httpResp)
			if bodyErr != nil {
				return bodyErr
			}
		}
		return version.ErrorFor(errBody, httpResp, err)
	}

	return nil
}

// The calls below act on the Application itself rather than on one of its
// versions, as the application commands do: the API writes them to the
// Application's current Draft.

// ListApplicationRequestRules returns one page of the Application's request
// rules. opts.Filter narrows it by name and opts.OrderBy sets the ordering.
func (c *Client) ListApplicationRequestRules(ctx context.Context, id int64, opts *contracts.ListOptions) (*sdk.PaginatedRequestPhaseRuleList, error) {
	logger.Debug("List Application request rules", zap.Int64("id", id))

	req := c.apiClient.ApplicationsRequestRulesAPI.ListApplicationRequestRules(ctx, id)
	if opts != nil {
		// Zero means unspecified. A negative value, or a page size the SDK's
		// int32 cannot hold, is refused here rather than dropped or wrapped
		// around, which would list something else than was asked for.
		if opts.Page < 0 {
			return nil, ErrInvalidPage
		}
		if opts.PageSize < 0 || opts.PageSize > math.MaxInt32 {
			return nil, ErrInvalidPageSize
		}
		if opts.Page > 0 {
			req = req.Page(opts.Page)
		}
		if opts.PageSize > 0 {
			req = req.PageSize(int32(opts.PageSize))
		}
		if opts.OrderBy != "" {
			req = req.Ordering(opts.OrderBy)
		}
		if opts.Filter != "" {
			req = req.Name(opts.Filter)
		}
	}

	res, httpResp, err := req.Execute()
	if err != nil {
		return nil, apiError("listing request rules", httpResp, err)
	}
	return res, nil
}

// GetApplicationRequestRule returns one request rule of the Application. The
// SDK types this read as a response rule; both phases share the same fields,
// so the rule comes back whole.
func (c *Client) GetApplicationRequestRule(ctx context.Context, id, ruleID int64) (*sdk.ResponsePhaseRule, error) {
	logger.Debug("Get Application request rule", zap.Int64("id", id), zap.Int64("rule_id", ruleID))

	res, httpResp, err := c.apiClient.ApplicationsRequestRulesAPI.
		RetrieveApplicationRequestRule(ctx, id, ruleID).Execute()
	if err != nil {
		return nil, apiError("getting a request rule", httpResp, err)
	}
	return &res.Data, nil
}

// CreateApplicationRequestRule creates a request rule in the Application.
func (c *Client) CreateApplicationRequestRule(ctx context.Context, id int64, req sdk.RequestPhaseRuleRequest) (*sdk.RequestPhaseRule, error) {
	logger.Debug("Create Application request rule", zap.Int64("id", id))

	res, httpResp, err := c.apiClient.ApplicationsRequestRulesAPI.
		CreateApplicationRequestRule(ctx, id).RequestPhaseRuleRequest(req).Execute()
	if err != nil {
		return nil, apiError("creating a request rule", httpResp, err)
	}
	return &res.Data, nil
}

// PartialUpdateApplicationRequestRule changes only the fields set in req (PATCH).
func (c *Client) PartialUpdateApplicationRequestRule(ctx context.Context, id, ruleID int64, req sdk.PatchedRequestPhaseRuleRequest) (*sdk.RequestPhaseRule, error) {
	logger.Debug("Partial update Application request rule", zap.Int64("id", id), zap.Int64("rule_id", ruleID))

	res, httpResp, err := c.apiClient.ApplicationsRequestRulesAPI.
		PartialUpdateApplicationRequestRule(ctx, id, ruleID).PatchedRequestPhaseRuleRequest(req).Execute()
	if err != nil {
		return nil, apiError("updating a request rule", httpResp, err)
	}
	return &res.Data, nil
}

// DeleteApplicationRequestRule deletes a request rule of the Application.
func (c *Client) DeleteApplicationRequestRule(ctx context.Context, id, ruleID int64) error {
	logger.Debug("Delete Application request rule", zap.Int64("id", id), zap.Int64("rule_id", ruleID))

	httpResp, err := c.apiClient.ApplicationsRequestRulesAPI.
		DeleteApplicationRequestRule(ctx, id, ruleID).Execute()
	if err != nil {
		return apiError("deleting a request rule", httpResp, err)
	}
	return nil
}
