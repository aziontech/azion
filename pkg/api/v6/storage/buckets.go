package storage

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/aziontech/azion-cli/pkg/api/v6/version"
	"github.com/aziontech/azion-cli/pkg/contracts"
	"github.com/aziontech/azion-cli/pkg/logger"
	"github.com/aziontech/azion-cli/utils"
	sdk "github.com/aziontech/azionapi-v6-go-sdk/azion-api"
	"go.uber.org/zap"
)

// apiError turns a failed call into the error the CLI shows, the same way
// every v6 client does: the body is logged and rewound, then version.ErrorFor
// maps the status.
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

// ListBuckets returns one page of the account's buckets.
func (c *Client) ListBuckets(ctx context.Context, opts *contracts.ListOptions) (*sdk.PaginatedBucketList, error) {
	logger.Debug("Listing buckets")

	req := c.apiClient.StorageBucketsAPI.ListBuckets(ctx)
	if opts != nil {
		if opts.Page > 0 {
			req = req.Page(opts.Page)
		}
		if opts.PageSize > 0 {
			req = req.PageSize(int32(opts.PageSize))
		}
	}
	res, httpResp, err := req.Execute()
	if err != nil {
		return nil, apiError("listing buckets", httpResp, err)
	}
	return res, nil
}

// GetBucket returns the bucket called name.
func (c *Client) GetBucket(ctx context.Context, name string) (*sdk.BucketCreate, error) {
	logger.Debug("Retrieving bucket", zap.String("name", name))

	res, httpResp, err := c.apiClient.StorageBucketsAPI.RetrieveBucket(ctx, name).Execute()
	if err != nil {
		return nil, apiError("retrieving the bucket", httpResp, err)
	}
	return &res.Data, nil
}

// UpdateBucket changes the bucket's workloads access.
func (c *Client) UpdateBucket(ctx context.Context, name, workloadsAccess string) error {
	logger.Debug("Updating bucket", zap.String("name", name))

	_, httpResp, err := c.apiClient.StorageBucketsAPI.
		PartialUpdateBucket(ctx, name).
		PatchedBucketRequest(sdk.PatchedBucketRequest{WorkloadsAccess: &workloadsAccess}).
		Execute()
	if err != nil {
		return apiError("updating the bucket", httpResp, err)
	}
	return nil
}

// DeleteBucket deletes the bucket called name. The API refuses a bucket that
// still holds objects, or held some in the last 24 hours; IsBucketNotEmpty
// recognises that refusal.
func (c *Client) DeleteBucket(ctx context.Context, name string) error {
	logger.Debug("Deleting bucket", zap.String("name", name))

	httpResp, err := c.apiClient.StorageBucketsAPI.DeleteBucket(ctx, name).Execute()
	if err != nil {
		return apiError("deleting the bucket", httpResp, err)
	}
	return nil
}

// IsBucketNotEmpty reports whether err is the API refusing to delete a bucket
// because it is not empty.
func IsBucketNotEmpty(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "non-empty") || strings.Contains(msg, "not empty")
}

// errEmptyKey guards the object calls: an empty key would address the bucket
// itself.
var errEmptyKey = errors.New("the object key is empty")
