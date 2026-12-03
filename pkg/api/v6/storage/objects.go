package storage

import (
	"context"
	"errors"
	"io"
	"os"

	"github.com/aziontech/azion-cli/pkg/logger"
	sdk "github.com/aziontech/azionapi-v6-go-sdk/azion-api"
	"go.uber.org/zap"
)

// ObjectListOptions is what ListObjects filters and pages by.
type ObjectListOptions struct {
	// PageSize is the number of objects per page, up to 1000. Zero leaves the
	// API's default.
	PageSize int64
	// ContinuationToken is the token of the previous page, empty for the first.
	ContinuationToken string
	// Prefix limits the listing to keys that start with it.
	Prefix string
	// AllLevels lists the whole tree under Prefix when true, and its first
	// level alone when false. Nil leaves the API's default, which is the whole
	// tree.
	AllLevels *bool
}

// ErrInvalidObjectPageSize is a negative page size, which ListObjects refuses.
var ErrInvalidObjectPageSize = errors.New("the page size must not be negative")

// ListObjects returns one page of the objects in bucket.
func (c *Client) ListObjects(ctx context.Context, bucket string, opts ObjectListOptions) (*sdk.ResponseBucketObject, error) {
	logger.Debug("Listing objects", zap.String("bucket", bucket))

	// Only zero means "not set": a negative size would otherwise be dropped
	// and the API's default sent instead.
	if opts.PageSize < 0 {
		return nil, ErrInvalidObjectPageSize
	}
	req := c.apiClient.StorageObjectsAPI.ListObjects(ctx, bucket)
	if opts.PageSize > 0 {
		req = req.MaxObjectCount(opts.PageSize)
	}
	if opts.ContinuationToken != "" {
		req = req.ContinuationToken(opts.ContinuationToken)
	}
	if opts.Prefix != "" {
		req = req.Prefix(opts.Prefix)
	}
	if opts.AllLevels != nil {
		req = req.AllLevels(*opts.AllLevels)
	}
	res, httpResp, err := req.Execute()
	if err != nil {
		return nil, apiError("listing objects", httpResp, err)
	}
	return res, nil
}

// CreateObject uploads body as a new object. An empty contentType lets the API
// detect it.
func (c *Client) CreateObject(ctx context.Context, bucket, key, contentType string, body *os.File) error {
	logger.Debug("Creating object", zap.String("bucket", bucket), zap.String("key", key))
	if key == "" {
		return errEmptyKey
	}

	req := c.apiClient.StorageObjectsAPI.CreateObject(ctx, bucket, key).Body(body)
	if contentType != "" {
		req = req.ContentType(contentType)
	}
	_, httpResp, err := req.Execute()
	if err != nil {
		return apiError("creating the object", httpResp, err)
	}
	return nil
}

// UpdateObject replaces the content of an existing object with body. An empty
// contentType lets the API detect it.
func (c *Client) UpdateObject(ctx context.Context, bucket, key, contentType string, body *os.File) error {
	logger.Debug("Updating object", zap.String("bucket", bucket), zap.String("key", key))
	if key == "" {
		return errEmptyKey
	}

	req := c.apiClient.StorageObjectsAPI.UpdateObject(ctx, bucket, key).Body(body)
	if contentType != "" {
		req = req.ContentType(contentType)
	}
	_, httpResp, err := req.Execute()
	if err != nil {
		return apiError("updating the object", httpResp, err)
	}
	return nil
}

// GetObject downloads the object's content. The SDK always reads a download
// whole into memory and copies it to a temporary file; the content is read
// back from that file, so the CLI holds no second copy. Closing the reader
// removes the file.
func (c *Client) GetObject(ctx context.Context, bucket, key string) (io.ReadCloser, error) {
	logger.Debug("Retrieving object", zap.String("bucket", bucket), zap.String("key", key))
	if key == "" {
		return nil, errEmptyKey
	}

	file, httpResp, err := c.apiClient.StorageObjectsAPI.RetrieveObject(ctx, bucket, key).Execute()
	if err != nil {
		if file != nil {
			_ = (&tempFile{file}).Close()
		}
		return nil, apiError("retrieving the object", httpResp, err)
	}
	if file == nil {
		// Nothing was decoded, which an empty body may cause: the rewound
		// body holds whatever there is.
		return httpResp.Body, nil
	}
	return &tempFile{file}, nil
}

// tempFile is the SDK's temporary copy of a download, removed once read.
type tempFile struct{ *os.File }

func (t *tempFile) Close() error {
	name := t.Name()
	err := t.File.Close()
	if rmErr := os.Remove(name); rmErr != nil && !errors.Is(rmErr, os.ErrNotExist) && err == nil {
		err = rmErr
	}
	return err
}

// DeleteObject deletes the object.
func (c *Client) DeleteObject(ctx context.Context, bucket, key string) error {
	logger.Debug("Deleting object", zap.String("bucket", bucket), zap.String("key", key))
	if key == "" {
		return errEmptyKey
	}

	httpResp, err := c.apiClient.StorageObjectsAPI.DeleteObject(ctx, bucket, key).Execute()
	if err != nil {
		return apiError("deleting the object", httpResp, err)
	}
	return nil
}

// ErrRepeatedToken is the API handing back a continuation token it already
// gave during the same listing. Tokens move forward through the keys, so a
// repeat means no progress: following it would request the same page forever.
var ErrRepeatedToken = errors.New("the storage API repeated an object listing continuation token")

// DeleteAllObjects empties bucket, page by page, and returns how many objects
// it deleted. Folder entries are skipped: they go away with their objects.
func (c *Client) DeleteAllObjects(ctx context.Context, bucket string) (int, error) {
	all := true
	deleted := 0
	token := ""
	seen := map[string]bool{}
	for {
		page, err := c.ListObjects(ctx, bucket, ObjectListOptions{
			PageSize: 1000, ContinuationToken: token, AllLevels: &all,
		})
		if err != nil {
			return deleted, err
		}
		for _, obj := range page.GetResults() {
			if obj.GetIsFolder() {
				continue
			}
			if err := c.DeleteObject(ctx, bucket, obj.GetKey()); err != nil {
				return deleted, err
			}
			deleted++
		}
		next, ok := page.GetContinuationTokenOk()
		if !ok || next == nil || *next == "" {
			return deleted, nil
		}
		if seen[*next] {
			return deleted, ErrRepeatedToken
		}
		seen[*next] = true
		token = *next
	}
}
