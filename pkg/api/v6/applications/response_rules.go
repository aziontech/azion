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

// ListResponseRules lists the response rules of one version, one page at a time.
func (c *Client) ListResponseRules(ctx context.Context, id int64, versionID string, opts *contracts.ListOptions) (*sdk.PaginatedResponsePhaseRuleList, error) {
	logger.Debug("List Application response rules")

	req := c.apiClient.ApplicationsResponseRulesAPI.
		ListApplicationVersionResponseRules(ctx, id, versionID).Page(opts.Page).PageSize(int32(opts.PageSize))
	if opts.OrderBy != "" {
		req = req.Ordering(opts.OrderBy)
	}
	res, httpResp, err := req.Execute()
	if err != nil {
		errBody := ""
		if httpResp != nil {
			logger.Debug("Error while listing response rules", zap.Error(err))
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

// CreateResponseRule creates a response rule in a Draft.
func (c *Client) CreateResponseRule(ctx context.Context, id int64, versionID string, req sdk.ResponsePhaseRuleRequest) (version.Item, error) {
	logger.Debug("Create Application response rule")

	res, httpResp, err := c.apiClient.ApplicationsResponseRulesAPI.
		CreateApplicationVersionResponseRules(ctx, id, versionID).ResponsePhaseRuleRequest(req).Execute()
	if err != nil {
		errBody := ""
		if httpResp != nil {
			logger.Debug("Error while creating a response rule", zap.Error(err))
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

// UpdateResponseRule replaces a response rule in a Draft.
func (c *Client) UpdateResponseRule(ctx context.Context, id int64, versionID string, subID int64, req sdk.ResponsePhaseRuleRequest) (version.Item, error) {
	logger.Debug("Update Application response rule")

	res, httpResp, err := c.apiClient.ApplicationsResponseRulesAPI.
		UpdateApplicationVersionResponseRule(ctx, id, subID, versionID).ResponsePhaseRuleRequest(req).Execute()
	if err != nil {
		errBody := ""
		if httpResp != nil {
			logger.Debug("Error while updating a response rule", zap.Error(err))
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

// DeleteResponseRule removes a response rule from a Draft.
func (c *Client) DeleteResponseRule(ctx context.Context, id int64, versionID string, subID int64) error {
	logger.Debug("Delete Application response rule")

	httpResp, err := c.apiClient.ApplicationsResponseRulesAPI.
		DeleteApplicationVersionResponseRule(ctx, id, subID, versionID).Execute()
	if err != nil {
		errBody := ""
		if httpResp != nil {
			logger.Debug("Error while deleting a response rule", zap.Error(err))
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

// OrderResponseRules sets the order of the response rules in a Draft.
func (c *Client) OrderResponseRules(ctx context.Context, id int64, versionID string, ids []int64) error {
	logger.Debug("Order Application response rules")

	_, httpResp, err := c.apiClient.ApplicationsResponseRulesAPI.
		UpdateApplicationVersionResponseRulesOrder(ctx, id, versionID).ApplicationResponsePhaseRuleEngineOrderRequest(sdk.ApplicationResponsePhaseRuleEngineOrderRequest{Order: ids}).Execute()
	if err != nil {
		errBody := ""
		if httpResp != nil {
			logger.Debug("Error while ordering response rules", zap.Error(err))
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

// ListApplicationResponseRules returns one page of the Application's response
// rules. opts.Filter narrows it by name and opts.OrderBy sets the ordering.
func (c *Client) ListApplicationResponseRules(ctx context.Context, id int64, opts *contracts.ListOptions) (*sdk.PaginatedResponsePhaseRuleList, error) {
	logger.Debug("List Application response rules", zap.Int64("id", id))

	req := c.apiClient.ApplicationsResponseRulesAPI.ListApplicationResponseRules(ctx, id)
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
		return nil, apiError("listing response rules", httpResp, err)
	}
	return res, nil
}

// GetApplicationResponseRule returns one response rule of the Application.
func (c *Client) GetApplicationResponseRule(ctx context.Context, id, ruleID int64) (*sdk.ResponsePhaseRule, error) {
	logger.Debug("Get Application response rule", zap.Int64("id", id), zap.Int64("rule_id", ruleID))

	res, httpResp, err := c.apiClient.ApplicationsResponseRulesAPI.
		RetrieveApplicationResponseRule(ctx, id, ruleID).Execute()
	if err != nil {
		return nil, apiError("getting a response rule", httpResp, err)
	}
	return &res.Data, nil
}

// CreateApplicationResponseRule creates a response rule in the Application.
func (c *Client) CreateApplicationResponseRule(ctx context.Context, id int64, req sdk.ResponsePhaseRuleRequest) (*sdk.ResponsePhaseRule, error) {
	logger.Debug("Create Application response rule", zap.Int64("id", id))

	res, httpResp, err := c.apiClient.ApplicationsResponseRulesAPI.
		CreateApplicationResponseRule(ctx, id).ResponsePhaseRuleRequest(req).Execute()
	if err != nil {
		return nil, apiError("creating a response rule", httpResp, err)
	}
	return &res.Data, nil
}

// PartialUpdateApplicationResponseRule changes only the fields set in req (PATCH).
func (c *Client) PartialUpdateApplicationResponseRule(ctx context.Context, id, ruleID int64, req sdk.PatchedResponsePhaseRuleRequest) (*sdk.ResponsePhaseRule, error) {
	logger.Debug("Partial update Application response rule", zap.Int64("id", id), zap.Int64("rule_id", ruleID))

	res, httpResp, err := c.apiClient.ApplicationsResponseRulesAPI.
		PartialUpdateApplicationResponseRule(ctx, id, ruleID).PatchedResponsePhaseRuleRequest(req).Execute()
	if err != nil {
		return nil, apiError("updating a response rule", httpResp, err)
	}
	return &res.Data, nil
}

// DeleteApplicationResponseRule deletes a response rule of the Application.
func (c *Client) DeleteApplicationResponseRule(ctx context.Context, id, ruleID int64) error {
	logger.Debug("Delete Application response rule", zap.Int64("id", id), zap.Int64("rule_id", ruleID))

	httpResp, err := c.apiClient.ApplicationsResponseRulesAPI.
		DeleteApplicationResponseRule(ctx, id, ruleID).Execute()
	if err != nil {
		return apiError("deleting a response rule", httpResp, err)
	}
	return nil
}
