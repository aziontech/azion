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

// ListCacheSettings lists the cache settings of one version, one page at a time.
func (c *Client) ListCacheSettings(ctx context.Context, id int64, versionID string, opts *contracts.ListOptions) (*sdk.PaginatedCacheSettingList, error) {
	logger.Debug("List Application cache settings")

	req := c.apiClient.ApplicationsCacheSettingsAPI.
		ListApplicationVersionCacheSettings(ctx, id, versionID).Page(opts.Page).PageSize(int32(opts.PageSize))
	if opts.OrderBy != "" {
		req = req.Ordering(opts.OrderBy)
	}
	res, httpResp, err := req.Execute()
	if err != nil {
		errBody := ""
		if httpResp != nil {
			logger.Debug("Error while listing cache settings", zap.Error(err))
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

// CreateCacheSetting creates a cache setting in a Draft.
func (c *Client) CreateCacheSetting(ctx context.Context, id int64, versionID string, req sdk.CacheSettingRequest) (version.Item, error) {
	logger.Debug("Create Application cache setting")

	res, httpResp, err := c.apiClient.ApplicationsCacheSettingsAPI.
		CreateApplicationVersionCacheSettings(ctx, id, versionID).CacheSettingRequest(req).Execute()
	if err != nil {
		errBody := ""
		if httpResp != nil {
			logger.Debug("Error while creating a cache setting", zap.Error(err))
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

// UpdateCacheSetting replaces a cache setting in a Draft.
func (c *Client) UpdateCacheSetting(ctx context.Context, id int64, versionID string, subID int64, req sdk.CacheSettingRequest) (version.Item, error) {
	logger.Debug("Update Application cache setting")

	res, httpResp, err := c.apiClient.ApplicationsCacheSettingsAPI.
		UpdateApplicationVersionCacheSetting(ctx, id, subID, versionID).CacheSettingRequest(req).Execute()
	if err != nil {
		errBody := ""
		if httpResp != nil {
			logger.Debug("Error while updating a cache setting", zap.Error(err))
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

// DeleteCacheSetting removes a cache setting from a Draft.
func (c *Client) DeleteCacheSetting(ctx context.Context, id int64, versionID string, subID int64) error {
	logger.Debug("Delete Application cache setting")

	httpResp, err := c.apiClient.ApplicationsCacheSettingsAPI.
		DeleteApplicationVersionCacheSetting(ctx, id, subID, versionID).Execute()
	if err != nil {
		errBody := ""
		if httpResp != nil {
			logger.Debug("Error while deleting a cache setting", zap.Error(err))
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

// The methods below address a cache setting through its Application alone,
// without naming a version, which is what the `cache-setting` commands do: the
// API chooses the version the call reads or writes. The deploy pipeline uses
// the methods above instead, because it writes to the Draft it opened.
//
// Which version the API chooses when the latest one is already built has not
// been checked against the live API, and the response does not name it.

// ListAppCacheSettings returns one page of an Application's cache settings.
// opts.Filter narrows it by name and opts.OrderBy sets the API's ordering.
func (c *Client) ListAppCacheSettings(ctx context.Context, id int64, opts *contracts.ListOptions) (*sdk.PaginatedCacheSettingList, error) {
	logger.Debug("List Application cache settings", zap.Int64("application_id", id))

	req := c.apiClient.ApplicationsCacheSettingsAPI.ListCacheSettings(ctx, id)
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
		return nil, apiError("listing cache settings", httpResp, err)
	}
	return res, nil
}

// GetAppCacheSetting returns one cache setting of an Application.
func (c *Client) GetAppCacheSetting(ctx context.Context, id, subID int64) (*sdk.CacheSetting, error) {
	logger.Debug("Get Application cache setting", zap.Int64("application_id", id), zap.Int64("id", subID))

	res, httpResp, err := c.apiClient.ApplicationsCacheSettingsAPI.RetrieveCacheSetting(ctx, id, subID).Execute()
	if err != nil {
		return nil, apiError("getting a cache setting", httpResp, err)
	}
	return &res.Data, nil
}

// CreateAppCacheSetting creates a cache setting in an Application.
func (c *Client) CreateAppCacheSetting(ctx context.Context, id int64, req sdk.CacheSettingRequest) (*sdk.CacheSetting, error) {
	logger.Debug("Create Application cache setting", zap.Int64("application_id", id))

	res, httpResp, err := c.apiClient.ApplicationsCacheSettingsAPI.
		CreateCacheSetting(ctx, id).CacheSettingRequest(req).Execute()
	if err != nil {
		return nil, apiError("creating a cache setting", httpResp, err)
	}
	return &res.Data, nil
}

// PatchAppCacheSetting changes only the fields set in req (PATCH).
func (c *Client) PatchAppCacheSetting(ctx context.Context, id, subID int64, req sdk.PatchedCacheSettingRequest) (*sdk.CacheSetting, error) {
	logger.Debug("Update Application cache setting", zap.Int64("application_id", id), zap.Int64("id", subID))

	res, httpResp, err := c.apiClient.ApplicationsCacheSettingsAPI.
		PartialUpdateCacheSetting(ctx, id, subID).PatchedCacheSettingRequest(req).Execute()
	if err != nil {
		return nil, apiError("updating a cache setting", httpResp, err)
	}
	return &res.Data, nil
}

// DeleteAppCacheSetting deletes one cache setting of an Application.
func (c *Client) DeleteAppCacheSetting(ctx context.Context, id, subID int64) error {
	logger.Debug("Delete Application cache setting", zap.Int64("application_id", id), zap.Int64("id", subID))

	httpResp, err := c.apiClient.ApplicationsCacheSettingsAPI.DeleteCacheSetting(ctx, id, subID).Execute()
	if err != nil {
		return apiError("deleting a cache setting", httpResp, err)
	}
	return nil
}
