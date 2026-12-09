package manifest

import (
	"encoding/json"
	"io"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"github.com/aziontech/azion-cli/pkg/contracts"
	"github.com/aziontech/azion-cli/pkg/httpmock"
	"github.com/aziontech/azion-cli/pkg/testutils"
)

func setWaf(wafID interface{}, mode string) contracts.FirewallManifestBehavior {
	return contracts.FirewallManifestBehavior{
		Type:       "set_waf",
		Attributes: map[string]interface{}{"waf_id": wafID, "mode": mode},
	}
}

func strPtr(s string) *string { return &s }

// newTestContext builds a ResourceContext whose API calls go to mock and whose
// azion.json writes are discarded.
func newTestContext(t *testing.T, mock *httpmock.Registry, conf *contracts.AzionApplicationOptions, man *contracts.ManifestV4) *ResourceContext {
	t.Helper()
	f, _, _ := testutils.NewFactory(mock)
	msgs := []string{}
	return NewResourceContext(f, conf, man, "azion", &msgs,
		func(*contracts.AzionApplicationOptions, string) error { return nil })
}

// capture registers a responder that records the JSON body it receives.
func capture(t *testing.T, mock *httpmock.Registry, method, path, response string) *map[string]interface{} {
	t.Helper()
	payload := map[string]interface{}{}
	mock.Register(httpmock.REST(method, path), func(req *http.Request) (*http.Response, error) {
		body, err := io.ReadAll(req.Body)
		if err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(body, &payload); err != nil {
			t.Fatal(err)
		}
		return httpmock.JSONFromString(response)(req)
	})
	return &payload
}

func TestConvertWafBehavior(t *testing.T) {
	lookup := func(name string) (int64, bool) {
		switch name {
		case "storefront-waf":
			return 77, true
		case "12": // a WAF named with digits does not shadow the id 12
			return 99, true
		}
		return 0, false
	}

	tests := []struct {
		name     string
		behavior contracts.FirewallManifestBehavior
		wantID   float64
		wantMode string
		wantErr  string
	}{
		{name: "WAF by name", behavior: setWaf("storefront-waf", "blocking"), wantID: 77, wantMode: "blocking"},
		{name: "WAF by numeric id", behavior: setWaf(float64(12), "blocking"), wantID: 12, wantMode: "blocking"},
		{name: "WAF by id written as a string", behavior: setWaf("12", "blocking"), wantID: 12, wantMode: "blocking"},
		{name: "mode is sent as written", behavior: setWaf(float64(12), "logging"), wantID: 12, wantMode: "logging"},
		{name: "unknown WAF name", behavior: setWaf("nope", "blocking"), wantErr: `references WAF "nope"`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := convertWafBehavior(tt.behavior, lookup)
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("error = %v, want it to contain %q", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			raw, err := json.Marshal(got)
			if err != nil {
				t.Fatal(err)
			}
			var sent struct {
				Attributes map[string]interface{} `json:"attributes"`
			}
			if err := json.Unmarshal(raw, &sent); err != nil {
				t.Fatal(err)
			}
			if sent.Attributes["waf_id"] != tt.wantID || sent.Attributes["mode"] != tt.wantMode {
				t.Errorf("sent %s, want waf_id %v and mode %q", raw, tt.wantID, tt.wantMode)
			}
		})
	}
}

// The mock has no responder registered, so any API call fails the test: a
// reference that cannot be resolved must be reported before anything is created.
func TestValidateReferences(t *testing.T) {
	rule := func(b contracts.FirewallManifestBehavior) []contracts.FirewallManifestRule {
		return []contracts.FirewallManifestRule{{Name: "Apply WAF", Behaviors: []contracts.FirewallManifestBehavior{b}}}
	}
	deployment := func(firewall string) []contracts.WorkloadDeployment {
		d := contracts.WorkloadDeployment{Name: "main"}
		d.Strategy.Attributes.Firewall = strPtr(firewall)
		return []contracts.WorkloadDeployment{d}
	}

	tests := []struct {
		name     string
		conf     contracts.AzionApplicationOptions
		manifest contracts.ManifestV4
		wantErr  string
	}{
		{
			name: "WAF and Firewall declared in the manifest",
			manifest: contracts.ManifestV4{
				WAFs:                []contracts.WAFManifest{{Name: "storefront-waf"}},
				Firewalls:           []contracts.FirewallManifest{{Name: "fw", RulesEngine: rule(setWaf("storefront-waf", "logging"))}},
				WorkloadDeployments: deployment("fw"),
			},
		},
		{
			name: "WAF and Firewall recorded by a previous run",
			conf: contracts.AzionApplicationOptions{
				WAFs:      []contracts.AzionJsonDataWAF{{Id: 7, Name: "storefront-waf"}},
				Firewalls: []contracts.AzionJsonDataFirewall{{Id: 9, Name: "fw"}},
			},
			manifest: contracts.ManifestV4{
				Firewalls:           []contracts.FirewallManifest{{Name: "other", RulesEngine: rule(setWaf("storefront-waf", "blocking"))}},
				WorkloadDeployments: deployment("fw"),
			},
		},
		{
			name:     "Firewall by numeric id",
			manifest: contracts.ManifestV4{WorkloadDeployments: deployment("4321")},
		},
		{
			name: "set_waf names a WAF nobody declares",
			manifest: contracts.ManifestV4{
				Firewalls: []contracts.FirewallManifest{{Name: "fw", RulesEngine: rule(setWaf("storefront-waf", "blocking"))}},
			},
			wantErr: `references WAF "storefront-waf"`,
		},
		{
			name: "the same WAF name declared twice",
			manifest: contracts.ManifestV4{
				WAFs: []contracts.WAFManifest{{Name: "storefront-waf"}, {Name: "storefront-waf"}},
			},
			wantErr: `WAF "storefront-waf" is declared more than once`,
		},
		{
			name:     "Deployment names a Firewall nobody declares",
			manifest: contracts.ManifestV4{WorkloadDeployments: deployment("ghost")},
			wantErr:  `references Firewall "ghost"`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rc := newTestContext(t, &httpmock.Registry{}, &tt.conf, &tt.manifest)
			err := rc.ValidateReferences()
			if tt.wantErr == "" {
				if err != nil {
					t.Fatal(err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("error = %v, want it to contain %q", err, tt.wantErr)
			}
		})
	}
}

const deploymentResponse = `{"state":"executed","data":{"id":55,"name":"main","current":true,"active":true,
"strategy":{"type":"default","attributes":{"application":99,"firewall":9,"custom_page":null}},
"last_editor":"a@b.c","last_modified":"2026-01-01T00:00:00Z"}}`

func TestApplyWorkloadDeployments_SetsFirewall(t *testing.T) {
	tests := []struct {
		name     string
		firewall *string
		tracked  bool // the deployment already exists, so it is updated
		want     interface{}
	}{
		{name: "created with a Firewall by name", firewall: strPtr("fw"), want: float64(9)},
		{name: "created with a Firewall by id", firewall: strPtr("4321"), want: float64(4321)},
		{name: "created without a Firewall", firewall: nil, want: nil},
		{name: "updated with a Firewall by name", firewall: strPtr("fw"), tracked: true, want: float64(9)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			conf := &contracts.AzionApplicationOptions{
				Firewalls: []contracts.AzionJsonDataFirewall{{Id: 9, Name: "fw"}},
			}
			conf.Application.ID = 99
			conf.Workloads.Id = 10

			mock := &httpmock.Registry{}
			var payload *map[string]interface{}
			if tt.tracked {
				conf.Workloads.Deployments = []contracts.Deployments{{Id: 55, Name: "main"}}
				payload = capture(t, mock, "PATCH", "workspace/workloads/10/deployments/55", deploymentResponse)
			} else {
				payload = capture(t, mock, "POST", "workspace/workloads/10/deployments", deploymentResponse)
			}

			d := contracts.WorkloadDeployment{Name: "main", Current: true, Active: true}
			d.Strategy.Type = "default"
			d.Strategy.Attributes.Firewall = tt.firewall

			rc := newTestContext(t, mock, conf, &contracts.ManifestV4{})
			if err := rc.ApplyWorkloadDeployments([]contracts.WorkloadDeployment{d}); err != nil {
				t.Fatal(err)
			}

			attrs := (*payload)["strategy"].(map[string]interface{})["attributes"].(map[string]interface{})
			if attrs["firewall"] != tt.want {
				t.Errorf("firewall sent = %v, want %v (body %v)", attrs["firewall"], tt.want, *payload)
			}
			if attrs["application"] != float64(99) {
				t.Errorf("application sent = %v, want 99", attrs["application"])
			}
		})
	}
}

const wafResponse = `{"state":"executed","data":{"id":7,"name":"storefront-waf","active":true,
"last_editor":"a@b.c","last_modified":"2026-01-01T00:00:00Z","product_version":"1.0",
"engine_settings":{"engine_version":"2021-Q3","type":"score","attributes":{"rulesets":[1],"thresholds":[]}}}}`

func TestApplyWAFs(t *testing.T) {
	var man contracts.ManifestV4
	if err := json.Unmarshal([]byte(`{"waf":[{"name":"storefront-waf","product_version":"1.0",
		"engine_settings":{"engine_version":"2021-Q3","type":"score","attributes":{"rulesets":[1],
		"thresholds":[{"threat":"sql_injection","sensitivity":"high"}]}}}]}`), &man); err != nil {
		t.Fatalf("manifest with a waf entry does not parse: %v", err)
	}
	if len(man.WAFs) != 1 {
		t.Fatalf("parsed %d WAFs from the manifest, want 1", len(man.WAFs))
	}

	t.Run("creates the WAF and records its id", func(t *testing.T) {
		mock := &httpmock.Registry{}
		payload := capture(t, mock, "POST", "workspace/wafs", wafResponse)
		conf := &contracts.AzionApplicationOptions{}
		rc := newTestContext(t, mock, conf, &man)

		if err := rc.ApplyWAFs(man.WAFs); err != nil {
			t.Fatal(err)
		}
		if (*payload)["name"] != "storefront-waf" || (*payload)["engine_settings"] == nil {
			t.Errorf("unexpected body sent: %v", *payload)
		}
		if len(conf.WAFs) != 1 || conf.WAFs[0].Id != 7 {
			t.Errorf("azion.json WAFs = %+v, want the created one with id 7", conf.WAFs)
		}
		if id, ok := rc.wafLookup("storefront-waf"); !ok || id != 7 {
			t.Errorf("wafLookup = %d, %v; want 7, true", id, ok)
		}
	})

	t.Run("keeps what was created when a later WAF fails", func(t *testing.T) {
		mock := &httpmock.Registry{}
		calls := 0
		mock.Register(httpmock.REST("POST", "workspace/wafs"), func(req *http.Request) (*http.Response, error) {
			calls++
			if calls == 1 {
				return httpmock.JSONFromString(wafResponse)(req)
			}
			return httpmock.StatusStringResponse(http.StatusBadRequest, `{"errors":[{"detail":"bad"}]}`)(req)
		})
		// A WAF tracked by a previous run that this manifest does not declare.
		conf := &contracts.AzionApplicationOptions{WAFs: []contracts.AzionJsonDataWAF{{Id: 3, Name: "legacy-waf"}}}
		var written []contracts.AzionJsonDataWAF
		rc := newTestContext(t, mock, conf, &man)
		rc.WriteConfigFunc = func(c *contracts.AzionApplicationOptions, _ string) error {
			written = append([]contracts.AzionJsonDataWAF(nil), c.WAFs...)
			return nil
		}

		wafs := []contracts.WAFManifest{man.WAFs[0], {Name: "second-waf"}}
		if err := rc.ApplyWAFs(wafs); err == nil {
			t.Fatal("ApplyWAFs succeeded, want the error of the second WAF")
		}
		want := []contracts.AzionJsonDataWAF{{Id: 3, Name: "legacy-waf"}, {Id: 7, Name: "storefront-waf"}}
		if !reflect.DeepEqual(written, want) {
			t.Errorf("azion.json WAFs written = %+v, want %+v", written, want)
		}
	})

	t.Run("updates a WAF recorded by a previous run", func(t *testing.T) {
		mock := &httpmock.Registry{}
		capture(t, mock, "PATCH", "workspace/wafs/7", wafResponse)
		conf := &contracts.AzionApplicationOptions{WAFs: []contracts.AzionJsonDataWAF{{Id: 7, Name: "storefront-waf"}}}
		rc := newTestContext(t, mock, conf, &man)

		if err := rc.ApplyWAFs(man.WAFs); err != nil {
			t.Fatal(err)
		}
		if len(conf.WAFs) != 1 || conf.WAFs[0].Id != 7 {
			t.Errorf("azion.json WAFs = %+v, want id 7 kept", conf.WAFs)
		}
	})
}

func TestRetainReferencedFirewalls(t *testing.T) {
	deployment := func(firewall *string) contracts.WorkloadDeployment {
		d := contracts.WorkloadDeployment{Name: "main"}
		d.Strategy.Attributes.Firewall = firewall
		return d
	}
	tracked := []contracts.AzionJsonDataFirewall{{Id: 9, Name: "fw"}, {Id: 8, Name: "unused"}, {Id: 5, Name: "applied"}}
	applied := []contracts.AzionJsonDataFirewall{{Id: 5, Name: "applied"}}

	got := retainReferencedFirewalls(tracked, applied, []contracts.WorkloadDeployment{
		deployment(strPtr("fw")), deployment(strPtr("applied")), deployment(nil),
	})
	want := []contracts.AzionJsonDataFirewall{{Id: 9, Name: "fw"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("retained = %+v, want %+v", got, want)
	}
}
