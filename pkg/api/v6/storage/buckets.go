package storage

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"

	"github.com/aziontech/azion-cli/pkg/api/v6/version"
	"github.com/aziontech/azion-cli/pkg/contracts"
	"github.com/aziontech/azion-cli/pkg/logger"
	"github.com/aziontech/azion-cli/utils"
	sdk "github.com/aziontech/azionapi-v6-go-sdk/azion-api"
	"github.com/tidwall/gjson"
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
		// Zero means unspecified. A negative value, or a page size the SDK's
		// int32 cannot hold, is refused here rather than dropped or wrapped
		// around, which would list something else than was asked for. The
		// API checks its own, narrower limits.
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
	}
	res, httpResp, err := req.Execute()
	if err != nil {
		return nil, apiError("listing buckets", httpResp, err)
	}
	return res, nil
}

// ErrInvalidPage and ErrInvalidPageSize are list options ListBuckets refuses
// to send.
var (
	ErrInvalidPage     = errors.New("the page must not be negative")
	ErrInvalidPageSize = fmt.Errorf("the page size must be between 0 and %d", math.MaxInt32)
)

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
// still holds objects, or held some in the last 24 hours; that refusal comes
// back wrapping ErrBucketNotEmpty.
func (c *Client) DeleteBucket(ctx context.Context, name string) error {
	logger.Debug("Deleting bucket", zap.String("name", name))

	httpResp, err := c.apiClient.StorageBucketsAPI.DeleteBucket(ctx, name).Execute()
	if err != nil {
		if detail, ok := notEmptyRefusal(httpResp); ok {
			return fmt.Errorf("%w: %s", ErrBucketNotEmpty, detail)
		}
		return apiError("deleting the bucket", httpResp, err)
	}
	return nil
}

// ErrBucketNotEmpty is the API refusing to delete a bucket because it holds
// objects, or held some in the last 24 hours.
var ErrBucketNotEmpty = errors.New("the bucket is not empty")

// codeBucketNotEmpty is the API's error code for that refusal. It comes with
// a 400, and the code is what identifies it: the status is shared with other
// refusals, and the message is free text that may also carry resource names.
const codeBucketNotEmpty = "17006"

// notEmptyRefusal reports whether resp is the not-empty refusal, with the
// API's detail. The body is rewound for whoever reads it next.
func notEmptyRefusal(resp *http.Response) (string, bool) {
	if resp == nil || resp.Body == nil || resp.StatusCode < 400 || resp.StatusCode >= 500 {
		return "", false
	}
	data, err := io.ReadAll(resp.Body)
	resp.Body = io.NopCloser(bytes.NewReader(data))
	if err != nil {
		return "", false
	}
	for _, e := range gjson.GetBytes(data, "errors").Array() {
		if e.Get("code").String() == codeBucketNotEmpty {
			logger.Debug("Bucket is not empty", zap.String("detail", e.Get("detail").String()))
			return e.Get("detail").String(), true
		}
	}
	return "", false
}

// IsBucketNotEmpty reports whether err is the API refusing to delete a bucket
// because it is not empty.
func IsBucketNotEmpty(err error) bool {
	return errors.Is(err, ErrBucketNotEmpty)
}

// errEmptyKey guards the object calls: an empty key would address the bucket
// itself.
var errEmptyKey = errors.New("the object key is empty")
