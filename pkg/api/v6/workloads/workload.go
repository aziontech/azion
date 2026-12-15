package workloads

import (
	"context"
	"errors"
	"fmt"
	"math"
	"net/http"

	"github.com/aziontech/azion-cli/pkg/api/v6/version"
	"github.com/aziontech/azion-cli/pkg/contracts"
	"github.com/aziontech/azion-cli/pkg/logger"
	"github.com/aziontech/azion-cli/utils"
	sdk "github.com/aziontech/azionapi-v6-go-sdk/azion-api"
	"go.uber.org/zap"
)

// Get reads one Workload.
func (c *Client) Get(ctx context.Context, id int64) (sdk.Workload, error) {
	logger.Debug("Get Workload")

	res, httpResp, err := c.apiClient.WorkloadsAPI.
		RetrieveWorkload(ctx, id).Execute()
	if err != nil {
		errBody := ""
		if httpResp != nil {
			logger.Debug("Error while getting a Workload", zap.Error(err))
			var bodyErr error
			errBody, bodyErr = utils.LogAndRewindBodyV4(httpResp)
			if bodyErr != nil {
				return sdk.Workload{}, bodyErr
			}
		}
		return sdk.Workload{}, version.ErrorFor(errBody, httpResp, err)
	}

	return res.Data, nil
}

// FindByName returns the Workload with exactly this name, if any.
func (c *Client) FindByName(ctx context.Context, name string) (sdk.Workload, bool, error) {
	logger.Debug("List Workloads")

	res, httpResp, err := c.apiClient.WorkloadsAPI.
		ListWorkloads(ctx).Name(name).PageSize(100).Execute()
	if err != nil {
		errBody := ""
		if httpResp != nil {
			logger.Debug("Error while listing Workloads", zap.Error(err))
			var bodyErr error
			errBody, bodyErr = utils.LogAndRewindBodyV4(httpResp)
			if bodyErr != nil {
				return sdk.Workload{}, false, bodyErr
			}
		}
		return sdk.Workload{}, false, version.ErrorFor(errBody, httpResp, err)
	}

	for _, w := range res.GetResults() {
		if w.GetName() == name {
			return w, true, nil
		}
	}
	return sdk.Workload{}, false, nil
}

// Create creates a Workload.
func (c *Client) Create(ctx context.Context, req sdk.WorkloadRequest) (sdk.Workload, error) {
	logger.Debug("Create Workload")

	res, httpResp, err := c.apiClient.WorkloadsAPI.
		CreateWorkload(ctx).WorkloadRequest(req).Execute()
	if err != nil {
		errBody := ""
		if httpResp != nil {
			logger.Debug("Error while creating a Workload", zap.Error(err))
			var bodyErr error
			errBody, bodyErr = utils.LogAndRewindBodyV4(httpResp)
			if bodyErr != nil {
				return sdk.Workload{}, bodyErr
			}
		}
		return sdk.Workload{}, version.ErrorFor(errBody, httpResp, err)
	}

	return res.Data, nil
}

// Update replaces a Workload. The request is complete: fields left out are
// reset, which is why callers start from Get.
func (c *Client) Update(ctx context.Context, id int64, req sdk.WorkloadRequest) (sdk.Workload, error) {
	logger.Debug("Update Workload")

	res, httpResp, err := c.apiClient.WorkloadsAPI.
		UpdateWorkload(ctx, id).WorkloadRequest(req).Execute()
	if err != nil {
		errBody := ""
		if httpResp != nil {
			logger.Debug("Error while updating a Workload", zap.Error(err))
			var bodyErr error
			errBody, bodyErr = utils.LogAndRewindBodyV4(httpResp)
			if bodyErr != nil {
				return sdk.Workload{}, bodyErr
			}
		}
		return sdk.Workload{}, version.ErrorFor(errBody, httpResp, err)
	}

	return res.Data, nil
}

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

// List returns one page of the account's Workloads. opts.Filter narrows it
// by name and opts.OrderBy sets the API's ordering.
func (c *Client) List(ctx context.Context, opts *contracts.ListOptions) (*sdk.PaginatedWorkloadList, error) {
	logger.Debug("List Workloads")

	req := c.apiClient.WorkloadsAPI.ListWorkloads(ctx)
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
		return nil, apiError("listing Workloads", httpResp, err)
	}
	return res, nil
}

// PartialUpdate changes only the fields set in req (PATCH). Update, which
// deploy uses, replaces the whole Workload (PUT).
func (c *Client) PartialUpdate(ctx context.Context, id int64, req sdk.PatchedWorkloadRequest) (sdk.Workload, error) {
	logger.Debug("Partial update Workload", zap.Int64("id", id))

	res, httpResp, err := c.apiClient.WorkloadsAPI.
		PartialUpdateWorkload(ctx, id).PatchedWorkloadRequest(req).Execute()
	if err != nil {
		return sdk.Workload{}, apiError("updating a Workload", httpResp, err)
	}
	return res.Data, nil
}

// Delete deletes the Workload with this id.
func (c *Client) Delete(ctx context.Context, id int64) error {
	logger.Debug("Delete Workload", zap.Int64("id", id))

	httpResp, err := c.apiClient.WorkloadsAPI.DeleteWorkload(ctx, id).Execute()
	if err != nil {
		return apiError("deleting a Workload", httpResp, err)
	}
	return nil
}
