package applications

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"math"

	"github.com/aziontech/azion-cli/pkg/contracts"

	"github.com/aziontech/azion-cli/pkg/api/v6/version"
	"github.com/aziontech/azion-cli/pkg/logger"
	"github.com/aziontech/azion-cli/pkg/strictjson"
	"github.com/aziontech/azion-cli/utils"
	sdk "github.com/aziontech/azionapi-v6-go-sdk/azion-api"
	"go.uber.org/zap"
)

// ListFunctionInstances lists the function instances of one version, one page at a time.
func (c *Client) ListFunctionInstances(ctx context.Context, id int64, versionID string, opts *contracts.ListOptions) (*sdk.PaginatedFunctionInstanceList, error) {
	logger.Debug("List Application function instances")

	req := c.apiClient.ApplicationsFunctionAPI.
		ListApplicationVersionFunctions(ctx, id, versionID).Page(opts.Page).PageSize(int32(opts.PageSize))
	if opts.OrderBy != "" {
		req = req.Ordering(opts.OrderBy)
	}
	res, httpResp, err := req.Execute()
	if err != nil {
		errBody := ""
		if httpResp != nil {
			logger.Debug("Error while listing function instances", zap.Error(err))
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

// CreateFunctionInstance creates a function instance in a Draft.
func (c *Client) CreateFunctionInstance(ctx context.Context, id int64, versionID string, req sdk.FunctionInstanceRequest) (version.Item, error) {
	logger.Debug("Create Application function instance")

	res, httpResp, err := c.apiClient.ApplicationsFunctionAPI.
		CreateApplicationVersionFunctions(ctx, id, versionID).FunctionInstanceRequest(req).Execute()
	if err != nil {
		errBody := ""
		if httpResp != nil {
			logger.Debug("Error while creating a function instance", zap.Error(err))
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

// UpdateFunctionInstance replaces a function instance in a Draft.
func (c *Client) UpdateFunctionInstance(ctx context.Context, id int64, versionID string, subID int64, req sdk.FunctionInstanceRequest) (version.Item, error) {
	logger.Debug("Update Application function instance")

	res, httpResp, err := c.apiClient.ApplicationsFunctionAPI.
		UpdateApplicationVersionFunction(ctx, id, subID, versionID).FunctionInstanceRequest(req).Execute()
	if err != nil {
		errBody := ""
		if httpResp != nil {
			logger.Debug("Error while updating a function instance", zap.Error(err))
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

// DeleteFunctionInstance removes a function instance from a Draft.
func (c *Client) DeleteFunctionInstance(ctx context.Context, id int64, versionID string, subID int64) error {
	logger.Debug("Delete Application function instance")

	httpResp, err := c.apiClient.ApplicationsFunctionAPI.
		DeleteApplicationVersionFunction(ctx, id, subID, versionID).Execute()
	if err != nil {
		errBody := ""
		if httpResp != nil {
			logger.Debug("Error while deleting a function instance", zap.Error(err))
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

// The methods below address a function instance through its Application
// alone, without naming a version, which is what the `function-instance`
// commands do: the API chooses the version the call reads or writes. The
// deploy pipeline uses the methods above instead, because it writes to the
// Draft it opened.
//
// Which version the API chooses when the latest one is already built has not
// been checked against the live API, and the response does not name it.

// ListAppFunctionInstances returns one page of an Application's function
// instances. opts.Filter narrows it by name and opts.OrderBy sets the API's
// ordering.
func (c *Client) ListAppFunctionInstances(ctx context.Context, id int64, opts *contracts.ListOptions) (*sdk.PaginatedFunctionInstanceList, error) {
	logger.Debug("List Application function instances", zap.Int64("application_id", id))

	req := c.apiClient.ApplicationsFunctionAPI.ListApplicationFunctionInstances(ctx, id)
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
		return nil, apiError("listing function instances", httpResp, err)
	}
	return res, nil
}

// GetAppFunctionInstance returns one function instance of an Application.
func (c *Client) GetAppFunctionInstance(ctx context.Context, id, subID int64) (*sdk.FunctionInstance, error) {
	logger.Debug("Get Application function instance", zap.Int64("application_id", id), zap.Int64("id", subID))

	res, httpResp, err := c.apiClient.ApplicationsFunctionAPI.RetrieveApplicationFunctionInstance(ctx, id, subID).Execute()
	if err != nil {
		return nil, apiError("getting a function instance", httpResp, err)
	}
	return &res.Data, nil
}

// CreateAppFunctionInstance creates a function instance in an Application.
func (c *Client) CreateAppFunctionInstance(ctx context.Context, id int64, req sdk.FunctionInstanceRequest) (*sdk.FunctionInstance, error) {
	logger.Debug("Create Application function instance", zap.Int64("application_id", id))

	res, httpResp, err := c.apiClient.ApplicationsFunctionAPI.
		CreateApplicationFunctionInstance(ctx, id).FunctionInstanceRequest(req).Execute()
	if err != nil {
		return nil, apiError("creating a function instance", httpResp, err)
	}
	return &res.Data, nil
}

// PatchAppFunctionInstance changes only the fields set in req (PATCH).
func (c *Client) PatchAppFunctionInstance(ctx context.Context, id, subID int64, req sdk.PatchedFunctionInstanceRequest) (*sdk.FunctionInstance, error) {
	logger.Debug("Update Application function instance", zap.Int64("application_id", id), zap.Int64("id", subID))

	res, httpResp, err := c.apiClient.ApplicationsFunctionAPI.
		PartialUpdateApplicationFunctionInstance(ctx, id, subID).PatchedFunctionInstanceRequest(req).Execute()
	if err != nil {
		return nil, apiError("updating a function instance", httpResp, err)
	}
	return &res.Data, nil
}

// DeleteAppFunctionInstance deletes one function instance of an Application.
func (c *Client) DeleteAppFunctionInstance(ctx context.Context, id, subID int64) error {
	logger.Debug("Delete Application function instance", zap.Int64("application_id", id), zap.Int64("id", subID))

	httpResp, err := c.apiClient.ApplicationsFunctionAPI.DeleteApplicationFunctionInstance(ctx, id, subID).Execute()
	if err != nil {
		return apiError("deleting a function instance", httpResp, err)
	}
	return nil
}

// ErrNothingToUpdate is what ParseFunctionInstanceUpdate returns for a body
// with no field: sending it would report an update that changed nothing.
var ErrNothingToUpdate = errors.New("the Function Instance JSON has no field to update")

// ParseFunctionInstanceCreate builds the create body from the JSON a user
// wrote. It refuses a body without "name" or "function", anything after the
// JSON value, and a field the request would not send (a
// *strictjson.DroppedFieldError).
func ParseFunctionInstanceCreate(data []byte) (sdk.FunctionInstanceRequest, error) {
	request, err := strictjson.Decode[sdk.FunctionInstanceRequest](data)
	if err != nil {
		return sdk.FunctionInstanceRequest{}, err
	}

	free, err := decodeFreeForm(data)
	if err != nil {
		return sdk.FunctionInstanceRequest{}, err
	}
	request.Args = free.Args
	if request.AzionForm != nil {
		request.AzionForm.Arg = free.AzionForm.Arg
	}
	return *request, nil
}

// ParseFunctionInstanceUpdate builds the PATCH body the way
// ParseFunctionInstanceCreate builds the create body. Every field is
// optional, and a body with none of them is refused with ErrNothingToUpdate.
func ParseFunctionInstanceUpdate(data []byte) (sdk.PatchedFunctionInstanceRequest, error) {
	request, err := strictjson.Decode[sdk.PatchedFunctionInstanceRequest](data)
	if err != nil {
		return sdk.PatchedFunctionInstanceRequest{}, err
	}

	free, err := decodeFreeForm(data)
	if err != nil {
		return sdk.PatchedFunctionInstanceRequest{}, err
	}
	request.Args = free.Args
	if request.AzionForm != nil {
		request.AzionForm.Arg = free.AzionForm.Arg
	}

	body, err := request.ToMap()
	if err != nil {
		return sdk.PatchedFunctionInstanceRequest{}, err
	}
	if len(body) == 0 {
		return sdk.PatchedFunctionInstanceRequest{}, ErrNothingToUpdate
	}
	return *request, nil
}

// freeForm holds the fields of a function instance body whose content is any
// JSON the user wrote.
type freeForm struct {
	Args      any `json:"args"`
	AzionForm struct {
		Arg map[string]any `json:"arg"`
	} `json:"azion_form"`
}

// decodeFreeForm reads the free-form fields of a body the strict decoding
// already accepted, keeping every number as the digits the user wrote. The
// SDK models decode them as float64, which rounds an integer above 2^53, such
// as an ID, and the request would carry another number than the file has.
func decodeFreeForm(data []byte) (freeForm, error) {
	var free freeForm
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	if err := dec.Decode(&free); err != nil {
		return freeForm{}, err
	}
	return free, nil
}

// ParseFunctionInstanceArgs reads the arguments of a function instance, which
// must be one JSON object and nothing after it. A null is refused: the
// request would leave it out and the command would report arguments it never
// sent. Numbers keep the digits the user wrote, as decodeFreeForm explains.
func ParseFunctionInstanceArgs(data []byte) (map[string]any, error) {
	var args map[string]any
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	if err := dec.Decode(&args); err != nil {
		return nil, err
	}
	if _, err := dec.Token(); err != io.EOF {
		return nil, errors.New("the arguments must be one JSON object, with nothing after it")
	}
	if args == nil {
		return nil, errors.New("the arguments must be a JSON object, not null")
	}
	return args, nil
}
