package wafexceptions

import (
	"context"
	"net/http"

	"github.com/aziontech/azion-cli/pkg/contracts"
	"github.com/aziontech/azion-cli/pkg/logger"
	"github.com/aziontech/azion-cli/utils"
	sdk "github.com/aziontech/azionapi-v4-go-sdk-dev/azion-api"
	"go.uber.org/zap"
)

func (c *Client) List(ctx context.Context, opts *contracts.ListOptions, wafID int64) (*sdk.PaginatedWAFRuleList, error) {

	logger.Debug("List WAF Exceptions")

	req := c.apiClient.WAFsExceptionsAPI.
		ListWafExceptions(ctx, wafID).
		Page(opts.Page).
		PageSize(opts.PageSize).
		Search(opts.Filter)
	resp, httpResp, err := req.Execute()

	if err != nil {
		return nil, apiError("Error while listing WAF Exceptions", httpResp, err)
	}

	return resp, nil
}

func (c *Client) Get(ctx context.Context, wafID, exceptionID int64) (sdk.WAFRule, error) {

	logger.Debug("Get WAF Exception")
	req := c.apiClient.WAFsExceptionsAPI.RetrieveWafException(ctx, exceptionID, wafID)
	resp, httpResp, err := req.Execute()

	if err != nil {
		return sdk.WAFRule{}, apiError("Error while getting WAF Exception", httpResp, err)
	}

	return resp.Data, nil
}

func (c *Client) Delete(ctx context.Context, wafID, exceptionID int64) error {
	logger.Debug("Delete WAF Exception")
	req := c.apiClient.WAFsExceptionsAPI.DeleteWafException(ctx, exceptionID, wafID)
	_, httpResp, err := req.Execute()

	if err != nil {
		return apiError("Error while deleting WAF Exception", httpResp, err)
	}

	return nil
}

func (c *Client) Create(ctx context.Context, wafID int64, req sdk.WAFRuleRequest) (sdk.WAFRule, error) {
	logger.Debug("Create WAF Exception")
	request := c.apiClient.WAFsExceptionsAPI.CreateWafException(ctx, wafID).WAFRuleRequest(req)
	resp, httpResp, err := request.Execute()

	if err != nil {
		return sdk.WAFRule{}, apiError("Error while creating WAF Exception", httpResp, err)
	}

	return resp.Data, nil
}

func (c *Client) Update(ctx context.Context, wafID, exceptionID int64, req sdk.PatchedWAFRuleRequest) (sdk.WAFRule, error) {
	logger.Debug("Update WAF Exception")
	request := c.apiClient.WAFsExceptionsAPI.PartialUpdateWafException(ctx, exceptionID, wafID).PatchedWAFRuleRequest(req)
	resp, httpResp, err := request.Execute()

	if err != nil {
		return sdk.WAFRule{}, apiError("Error while updating WAF Exception", httpResp, err)
	}

	return resp.Data, nil
}

// apiError turns a failed SDK call into the error the CLI reports. It keeps the
// SDK's error apart from the one returned while reading the response body: if
// the body read replaced it, a status ErrorPerStatusCodeV4 has no case for
// (such as 429), or a 2xx whose body could not be decoded, would come back as
// nil and be reported as a success.
func apiError(msg string, httpResp *http.Response, err error) error {
	errBody := ""
	if httpResp != nil {
		logger.Debug(msg, zap.Error(err))
		var bodyErr error
		errBody, bodyErr = utils.LogAndRewindBodyV4(httpResp)
		if bodyErr != nil {
			return bodyErr
		}
	}
	return utils.ErrorPerStatusCodeV4(errBody, httpResp, err)
}
