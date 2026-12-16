package connectors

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

// Create creates a Connector. Its first version comes back as a Draft.
func (c *Client) Create(ctx context.Context, req sdk.ConnectorRequest) (version.Object, error) {
	logger.Debug("Create Connector")

	res, httpResp, err := c.apiClient.ConnectorsAPI.
		CreateConnector(ctx).ConnectorRequest(req).Execute()
	if err != nil {
		errBody := ""
		if httpResp != nil {
			logger.Debug("Error while creating a Connector", zap.Error(err))
			var bodyErr error
			errBody, bodyErr = utils.LogAndRewindBodyV4(httpResp)
			if bodyErr != nil {
				return nil, bodyErr
			}
		}
		return nil, version.ErrorFor(errBody, httpResp, err)
	}

	return object(&res.Data), nil
}

// FindByName returns the Connector with exactly this name, if there is one. The
// list filter may also return near matches, which are ignored.
func (c *Client) FindByName(ctx context.Context, name string) (version.Object, bool, error) {
	logger.Debug("List Connectors")

	res, httpResp, err := c.apiClient.ConnectorsAPI.
		ListConnectors(ctx).Name(name).PageSize(100).Execute()
	if err != nil {
		errBody := ""
		if httpResp != nil {
			logger.Debug("Error while listing Connectors", zap.Error(err))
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
		if obj := object(&results[i]); obj.GetName() == name {
			return obj, true, nil
		}
	}
	return nil, false, nil
}

// The methods below are what the `connector` commands call. They address a
// Connector without naming a version: the API chooses the version the call
// reads or writes. The deploy pipeline uses the version methods instead,
// because it writes to the Draft it opened.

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

// List returns one page of the account's Connectors. opts.Filter narrows it
// by name and opts.OrderBy sets the API's ordering.
func (c *Client) List(ctx context.Context, opts *contracts.ListOptions) (*sdk.PaginatedConnectorList, error) {
	logger.Debug("List Connectors")

	req := c.apiClient.ConnectorsAPI.ListConnectors(ctx)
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
		return nil, apiError("listing Connectors", httpResp, err)
	}
	return res, nil
}

// Get returns the Connector with this id.
func (c *Client) Get(ctx context.Context, id int64) (*sdk.Connector, error) {
	logger.Debug("Get Connector", zap.Int64("id", id))

	res, httpResp, err := c.apiClient.ConnectorsAPI.RetrieveConnector(ctx, id).Execute()
	if err != nil {
		return nil, apiError("getting a Connector", httpResp, err)
	}
	return &res.Data, nil
}

// Update changes only the fields set in req (PATCH). The Connector comes back
// with the version the change was written to.
func (c *Client) Update(ctx context.Context, id int64, req sdk.PatchedConnectorRequest) (version.Object, error) {
	logger.Debug("Update Connector", zap.Int64("id", id))

	res, httpResp, err := c.apiClient.ConnectorsAPI.
		PartialUpdateConnector(ctx, id).PatchedConnectorRequest(req).Execute()
	if err != nil {
		return nil, apiError("updating a Connector", httpResp, err)
	}
	return object(&res.Data), nil
}

// Delete deletes the Connector with this id.
func (c *Client) Delete(ctx context.Context, id int64) error {
	logger.Debug("Delete Connector", zap.Int64("id", id))

	httpResp, err := c.apiClient.ConnectorsAPI.DeleteConnector(ctx, id).Execute()
	if err != nil {
		return apiError("deleting a Connector", httpResp, err)
	}
	return nil
}

// object returns the variant a Connector holds (HTTP, storage or live
// ingest); each has the getters version.Object asks for.
// versionMeta reads the variant a ConnectorVersion holds. An empty one (no
// variant matched) has no id and no state, which no wait treats as settled.
func versionMeta(v *sdk.ConnectorVersion) version.Meta {
	if v != nil {
		if m, ok := v.GetActualInstance().(version.Meta); ok {
			return m
		}
	}
	return &sdk.ConnectorHTTPVersion{}
}

func object(c *sdk.Connector) version.Object {
	if obj, ok := c.GetActualInstance().(version.Object); ok {
		return obj
	}
	return &sdk.ConnectorHTTP{}
}
