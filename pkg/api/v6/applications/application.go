package applications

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

// Create creates an Application. Its first version comes back as a Draft.
func (c *Client) Create(ctx context.Context, req sdk.ApplicationRequest) (version.Object, error) {
	logger.Debug("Create Application")

	res, httpResp, err := c.apiClient.ApplicationsAPI.
		CreateApplication(ctx).ApplicationRequest(req).Execute()
	if err != nil {
		errBody := ""
		if httpResp != nil {
			logger.Debug("Error while creating an Application", zap.Error(err))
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

// FindByName returns the Application with exactly this name, if there is one. The
// list filter may also return near matches, which are ignored.
func (c *Client) FindByName(ctx context.Context, name string) (version.Object, bool, error) {
	logger.Debug("List Applications")

	res, httpResp, err := c.apiClient.ApplicationsAPI.
		ListApplications(ctx).Name(name).PageSize(100).Execute()
	if err != nil {
		errBody := ""
		if httpResp != nil {
			logger.Debug("Error while listing Applications", zap.Error(err))
			var bodyErr error
			errBody, bodyErr = utils.LogAndRewindBodyV4(httpResp)
			if bodyErr != nil {
				return nil, false, bodyErr
			}
		}
		return nil, false, version.ErrorFor(errBody, httpResp, err)
	}

	results := res.GetResults()
	for i := range results {
		if obj := &results[i]; obj.GetName() == name {
			return obj, true, nil
		}
	}
	return nil, false, nil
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

// List returns one page of the account's Applications. opts.Filter narrows
// it by name and opts.OrderBy sets the API's ordering.
func (c *Client) List(ctx context.Context, opts *contracts.ListOptions) (*sdk.PaginatedApplicationList, error) {
	logger.Debug("List Applications")

	req := c.apiClient.ApplicationsAPI.ListApplications(ctx)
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
		return nil, apiError("listing Applications", httpResp, err)
	}
	return res, nil
}

// Get returns the Application with this id.
func (c *Client) Get(ctx context.Context, id int64) (*sdk.Application, error) {
	logger.Debug("Get Application", zap.Int64("id", id))

	res, httpResp, err := c.apiClient.ApplicationsAPI.RetrieveApplication(ctx, id).Execute()
	if err != nil {
		return nil, apiError("getting an Application", httpResp, err)
	}
	return &res.Data, nil
}

// Update changes only the fields set in req (PATCH).
func (c *Client) Update(ctx context.Context, id int64, req sdk.PatchedApplicationRequest) (*sdk.Application, error) {
	logger.Debug("Update Application", zap.Int64("id", id))

	res, httpResp, err := c.apiClient.ApplicationsAPI.
		PartialUpdateApplication(ctx, id).PatchedApplicationRequest(req).Execute()
	if err != nil {
		return nil, apiError("updating an Application", httpResp, err)
	}
	return &res.Data, nil
}

// Delete deletes the Application with this id.
func (c *Client) Delete(ctx context.Context, id int64) error {
	logger.Debug("Delete Application", zap.Int64("id", id))

	httpResp, err := c.apiClient.ApplicationsAPI.DeleteApplication(ctx, id).Execute()
	if err != nil {
		return apiError("deleting an Application", httpResp, err)
	}
	return nil
}
