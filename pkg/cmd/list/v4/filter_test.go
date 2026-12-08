package v4_test

import (
	"net/http"
	"testing"

	"github.com/aziontech/azion-cli/pkg/cmd/list/v4/applications"
	"github.com/aziontech/azion-cli/pkg/cmd/list/v4/connector"
	"github.com/aziontech/azion-cli/pkg/cmd/list/v4/crl"
	custompages "github.com/aziontech/azion-cli/pkg/cmd/list/v4/custom_pages"
	datasources "github.com/aziontech/azion-cli/pkg/cmd/list/v4/data_stream/data_sources"
	"github.com/aziontech/azion-cli/pkg/cmd/list/v4/data_stream/streams"
	"github.com/aziontech/azion-cli/pkg/cmd/list/v4/data_stream/templates"
	digitalcertificate "github.com/aziontech/azion-cli/pkg/cmd/list/v4/digital_certificate"
	dnszone "github.com/aziontech/azion-cli/pkg/cmd/list/v4/dns_zone"
	"github.com/aziontech/azion-cli/pkg/cmd/list/v4/firewall"
	firewallinstance "github.com/aziontech/azion-cli/pkg/cmd/list/v4/firewall_instance"
	firewallrules "github.com/aziontech/azion-cli/pkg/cmd/list/v4/firewall_rules"
	"github.com/aziontech/azion-cli/pkg/cmd/list/v4/function"
	functioninstance "github.com/aziontech/azion-cli/pkg/cmd/list/v4/function_instance"
	networklist "github.com/aziontech/azion-cli/pkg/cmd/list/v4/network_list"
	"github.com/aziontech/azion-cli/pkg/cmd/list/v4/origin"
	ruleengine "github.com/aziontech/azion-cli/pkg/cmd/list/v4/rule_engine"
	"github.com/aziontech/azion-cli/pkg/cmd/list/v4/waf"
	wafexceptions "github.com/aziontech/azion-cli/pkg/cmd/list/v4/waf_exceptions"
	workloaddeployment "github.com/aziontech/azion-cli/pkg/cmd/list/v4/workload_deployment"
	"github.com/aziontech/azion-cli/pkg/cmd/list/v4/workloads"
	"github.com/aziontech/azion-cli/pkg/cmdutil"
	"github.com/aziontech/azion-cli/pkg/httpmock"
	"github.com/aziontech/azion-cli/pkg/logger"
	"github.com/aziontech/azion-cli/pkg/testutils"
	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap/zapcore"
)

const (
	emptyList   = `{"count":0,"total_pages":1,"page":1,"page_size":50,"results":[]}`
	emptyListV3 = `{"count":0,"total_pages":1,"schema_version":3,"links":{"previous":null,"next":null},"results":[]}`
)

// TestListFilterIsSentToAPI checks that every list command forwards the value
// of --filter to the API as its search term.
func TestListFilterIsSentToAPI(t *testing.T) {
	logger.New(zapcore.DebugLevel)

	tests := []struct {
		name   string
		newCmd func(*cmdutil.Factory) *cobra.Command
		args   []string
		param  string // query parameter that must carry the filter; "search" when empty
		body   string // response body; emptyList when empty
	}{
		{name: "applications", newCmd: applications.NewCmd},
		{name: "connector", newCmd: connector.NewCmd},
		{name: "crl", newCmd: crl.NewCmd},
		{name: "custom-pages", newCmd: custompages.NewCmd},
		{name: "data-stream data-sources", newCmd: datasources.NewCmd},
		{name: "data-stream streams", newCmd: streams.NewCmd},
		{name: "data-stream templates", newCmd: templates.NewCmd},
		{name: "digital-certificate", newCmd: digitalcertificate.NewCmd},
		{name: "dns-zone", newCmd: dnszone.NewCmd},
		{name: "firewall", newCmd: firewall.NewCmd},
		{name: "firewall-instance", newCmd: firewallinstance.NewCmd, args: []string{"--firewall-id", "1234"}},
		{name: "firewall-rules", newCmd: firewallrules.NewCmd, args: []string{"--firewall-id", "1234"}},
		{name: "function", newCmd: function.NewCmd},
		{name: "function-instance", newCmd: functioninstance.NewCmd, args: []string{"--application-id", "1234"}},
		{name: "network-list", newCmd: networklist.NewCmd},
		{name: "origin", newCmd: origin.NewCmd, args: []string{"--application-id", "1234"}, param: "filter", body: emptyListV3},
		{name: "rules-engine", newCmd: ruleengine.NewCmd, args: []string{"--application-id", "1234", "--phase", "request"}},
		{name: "waf", newCmd: waf.NewCmd},
		{name: "waf-exceptions", newCmd: wafexceptions.NewCmd, args: []string{"--waf-id", "1234"}},
		{name: "workload-deployment", newCmd: workloaddeployment.NewCmd, args: []string{"--workload-id", "1234"}},
		{name: "workloads", newCmd: workloads.NewCmd},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got *http.Request
			body := tt.body
			if body == "" {
				body = emptyList
			}
			respond := httpmock.JSONFromString(body)

			mock := &httpmock.Registry{}
			mock.Register(httpmock.MatchAny, func(req *http.Request) (*http.Response, error) {
				got = req
				return respond(req)
			})

			f, _, _ := testutils.NewFactory(mock)
			cmd := tt.newCmd(f)
			cmd.SetArgs(append(tt.args, "--filter", "needle"))

			_, err := cmd.ExecuteC()
			require.NoError(t, err)
			require.NotNil(t, got, "no request was sent")

			param := tt.param
			if param == "" {
				param = "search"
			}
			assert.Equal(t, "needle", got.URL.Query().Get(param), "request: %s", got.URL)
		})
	}
}
