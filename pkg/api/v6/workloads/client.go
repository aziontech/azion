// Package workloads is the API v6 client for Workloads. In v6 a Workload does
// not point at an Application and a Firewall: it carries one binding per
// Environment, naming the Deployment whose active release it serves and the
// domains it answers on.
package workloads

import (
	"net/http"

	"github.com/aziontech/azion-cli/pkg/cmd/version"
	sdk "github.com/aziontech/azionapi-v6-go-sdk/azion-api"
)

type Client struct {
	apiClient *sdk.APIClient

	// The Workload Deployment service. SDK 0.44.0 has it but does not attach
	// it to APIClient, so the client builds it itself (see services).
	deployments *sdk.WorkloadDeploymentsAPIService
}

func NewClient(c *http.Client, url string, token string) *Client {
	conf := sdk.NewConfiguration()
	conf.HTTPClient = c
	conf.AddDefaultHeader("Authorization", "token "+token)
	conf.AddDefaultHeader("Accept", "application/json")
	conf.UserAgent = "Azion_CLI/" + version.BinVersion
	conf.Servers = sdk.ServerConfigurations{
		{URL: url},
	}

	cl := &Client{apiClient: sdk.NewAPIClient(conf)}
	cl.services()
	return cl
}

// services builds the Workload Deployment service that SDK 0.44.0 leaves off
// APIClient, as the deployments client does for its own: every SDK service is
// the same struct under a different name, all pointing at one shared value, so
// converting an attached one gives a service bound to this client. Remove this
// once the SDK attaches it.
func (c *Client) services() {
	c.deployments = (*sdk.WorkloadDeploymentsAPIService)(c.apiClient.WorkloadsAPI)
}
