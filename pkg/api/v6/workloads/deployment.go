package workloads

import (
	"context"
	"math"

	"github.com/aziontech/azion-cli/pkg/contracts"
	"github.com/aziontech/azion-cli/pkg/logger"
	sdk "github.com/aziontech/azionapi-v6-go-sdk/azion-api"
	"go.uber.org/zap"
)

// A Workload Deployment belongs to one Workload: every call takes the
// Workload's ID and, past create and list, the Workload Deployment's.

// CreateDeployment creates a Workload Deployment in the Workload.
func (c *Client) CreateDeployment(ctx context.Context, workloadID int64, req sdk.WorkloadDeploymentRequest) (sdk.WorkloadDeployment, error) {
	logger.Debug("Create Workload Deployment", zap.Int64("workload-id", workloadID))

	res, httpResp, err := c.deployments.
		CreateWorkloadDeployment(ctx, workloadID).WorkloadDeploymentRequest(req).Execute()
	if err != nil {
		return sdk.WorkloadDeployment{}, apiError("creating a Workload Deployment", httpResp, err)
	}
	return res.Data, nil
}

// GetDeployment reads one Workload Deployment.
func (c *Client) GetDeployment(ctx context.Context, workloadID, deploymentID int64) (sdk.WorkloadDeployment, error) {
	logger.Debug("Get Workload Deployment", zap.Int64("workload-id", workloadID), zap.Int64("deployment-id", deploymentID))

	res, httpResp, err := c.deployments.
		RetrieveWorkloadDeployment(ctx, deploymentID, workloadID).Execute()
	if err != nil {
		return sdk.WorkloadDeployment{}, apiError("getting a Workload Deployment", httpResp, err)
	}
	return res.Data, nil
}

// ListDeployments returns one page of the Workload's Deployments.
// opts.Filter is sent as the API's search and opts.OrderBy as its ordering.
func (c *Client) ListDeployments(ctx context.Context, workloadID int64, opts *contracts.ListOptions) (*sdk.PaginatedWorkloadDeploymentList, error) {
	logger.Debug("List Workload Deployments", zap.Int64("workload-id", workloadID))

	req := c.deployments.ListWorkloadDeployments(ctx, workloadID)
	if opts != nil {
		// As in List: zero means unspecified, and what the SDK would drop or
		// wrap around is refused.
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
			req = req.Search(opts.Filter)
		}
	}

	res, httpResp, err := req.Execute()
	if err != nil {
		return nil, apiError("listing Workload Deployments", httpResp, err)
	}
	return res, nil
}

// PartialUpdateDeployment changes only the fields set in req (PATCH).
func (c *Client) PartialUpdateDeployment(ctx context.Context, workloadID, deploymentID int64, req sdk.PatchedWorkloadDeploymentRequest) (sdk.WorkloadDeployment, error) {
	logger.Debug("Partial update Workload Deployment", zap.Int64("workload-id", workloadID), zap.Int64("deployment-id", deploymentID))

	res, httpResp, err := c.deployments.
		PartialUpdateWorkloadDeployment(ctx, deploymentID, workloadID).PatchedWorkloadDeploymentRequest(req).Execute()
	if err != nil {
		return sdk.WorkloadDeployment{}, apiError("updating a Workload Deployment", httpResp, err)
	}
	return res.Data, nil
}

// DeleteDeployment deletes one Workload Deployment.
func (c *Client) DeleteDeployment(ctx context.Context, workloadID, deploymentID int64) error {
	logger.Debug("Delete Workload Deployment", zap.Int64("workload-id", workloadID), zap.Int64("deployment-id", deploymentID))

	_, httpResp, err := c.deployments.
		DeleteWorkloadDeployment(ctx, deploymentID, workloadID).Execute()
	if err != nil {
		return apiError("deleting a Workload Deployment", httpResp, err)
	}
	return nil
}
