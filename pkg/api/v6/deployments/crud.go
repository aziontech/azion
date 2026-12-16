package deployments

import (
	"context"
	"errors"
	"fmt"
	"math"
	"net/http"
	"strconv"

	"github.com/aziontech/azion-cli/pkg/api/v6/version"
	"github.com/aziontech/azion-cli/pkg/contracts"
	"github.com/aziontech/azion-cli/pkg/logger"
	"github.com/aziontech/azion-cli/utils"
	sdk "github.com/aziontech/azionapi-v6-go-sdk/azion-api"
	"go.uber.org/zap"
)

// The calls below serve the CRUD commands, which show the whole Deployment:
// they return the SDK model, where Get and Create, which the deploy uses,
// return the Deployment it needs.

// apiError turns a failed call into the error the CLI shows: the body is
// logged and rewound, then version.ErrorFor maps the status.
func apiError(what string, httpResp *http.Response, err error) error {
	errBody := ""
	if httpResp != nil {
		logger.Debug("Error while "+what, zap.Error(err))
		var bodyErr error
		errBody, bodyErr = utils.LogAndRewindBodyV4(httpResp)
		if bodyErr != nil {
			return bodyErr
		}
	}
	return version.ErrorFor(errBody, httpResp, err)
}

// ErrInvalidPage and ErrInvalidPageSize are list options List refuses to send.
var (
	ErrInvalidPage     = errors.New("the page must not be negative")
	ErrInvalidPageSize = fmt.Errorf("the page size must be between 0 and %d", math.MaxInt32)
)

// Describe reads one Deployment whole.
func (c *Client) Describe(ctx context.Context, id int64) (sdk.Deployment, error) {
	logger.Debug("Describe Deployment", zap.Int64("id", id))

	res, httpResp, err := c.deployments.
		RetrieveDeployment(ctx, strconv.FormatInt(id, 10)).Execute()
	if err != nil {
		return sdk.Deployment{}, apiError("getting a Deployment", httpResp, err)
	}
	return res.Data, nil
}

// List returns one page of the account's Deployments. opts.Filter narrows it
// by name and opts.OrderBy sets the API's ordering.
func (c *Client) List(ctx context.Context, opts *contracts.ListOptions) (*sdk.PaginatedDeploymentList, error) {
	logger.Debug("List Deployments")

	req := c.deployments.ListDeployments(ctx)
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
		return nil, apiError("listing Deployments", httpResp, err)
	}
	return res, nil
}

// PartialUpdate changes only the fields set in req (PATCH).
func (c *Client) PartialUpdate(ctx context.Context, id int64, req sdk.PatchedDeploymentRequest) (sdk.Deployment, error) {
	logger.Debug("Partial update Deployment", zap.Int64("id", id))

	res, httpResp, err := c.deployments.
		PartialUpdateDeployment(ctx, strconv.FormatInt(id, 10)).PatchedDeploymentRequest(req).Execute()
	if err != nil {
		return sdk.Deployment{}, apiError("updating a Deployment", httpResp, err)
	}
	return res.Data, nil
}

// Delete deletes the Deployment with this id.
func (c *Client) Delete(ctx context.Context, id int64) error {
	logger.Debug("Delete Deployment", zap.Int64("id", id))

	httpResp, err := c.deployments.DeleteDeployment(ctx, strconv.FormatInt(id, 10)).Execute()
	if err != nil {
		return apiError("deleting a Deployment", httpResp, err)
	}
	return nil
}
