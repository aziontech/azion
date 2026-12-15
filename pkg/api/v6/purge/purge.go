package purge

import (
	"context"

	"github.com/aziontech/azion-cli/pkg/api/v6/version"
	"github.com/aziontech/azion-cli/pkg/logger"
	"github.com/aziontech/azion-cli/utils"
	sdk "github.com/aziontech/azionapi-v6-go-sdk/azion-api"
	"go.uber.org/zap"
)

// The purge types the API accepts.
const (
	TypeURL      = "url"
	TypeWildcard = "wildcard"
	TypeCacheKey = "cachekey"
)

// PurgeCache asks the API to purge items from layer. purgeType is one of the
// Type constants. An empty layer is left out, so the API applies its default.
func (c *Client) PurgeCache(ctx context.Context, items []string, purgeType, layer string) error {
	// The items stay out of the log: a cache key can carry a cookie value.
	logger.Debug("Purge cache", zap.String("purge type", purgeType), zap.Int("item_count", len(items)))

	req := *sdk.NewPurgeRequest(items)
	if layer != "" {
		req.SetLayer(layer)
	}

	_, httpResp, err := c.apiClient.PurgeAPI.
		CreatePurgeRequest(ctx, purgeType).PurgeRequest(req).Execute()
	if err != nil {
		errBody := ""
		if httpResp != nil {
			logger.Debug("Error while purging cache", zap.Error(err))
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
