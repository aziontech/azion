package manifest

import (
	"fmt"
	"strconv"

	msg "github.com/aziontech/azion-cli/messages/manifest"
	apiWaf "github.com/aziontech/azion-cli/pkg/api/waf"
	"github.com/aziontech/azion-cli/pkg/contracts"
	"github.com/aziontech/azion-cli/pkg/logger"
	"go.uber.org/zap"
)

// ApplyWAFs creates the WAF rule sets the manifest declares, or updates the
// ones a previous run recorded in azion.json. It runs before the Firewalls,
// whose set_waf rules refer to these by name.
func (rc *ResourceContext) ApplyWAFs(wafs []contracts.WAFManifest) error {
	if len(wafs) == 0 {
		return nil
	}

	wafConf := make([]contracts.AzionJsonDataWAF, 0, len(wafs))

	for _, wafMan := range wafs {
		var id int64
		var name, msgf string

		if existing := rc.WAFIds[wafMan.Name]; existing > 0 {
			req := apiWaf.NewUpdateRequest()
			req.SetName(wafMan.Name)
			if wafMan.Active != nil {
				req.SetActive(*wafMan.Active)
			}
			if wafMan.EngineSettings != nil {
				req.SetEngineSettings(*wafMan.EngineSettings)
			}
			updated, err := rc.WAFClient.Update(rc.Ctx, req, existing)
			if err != nil {
				logger.Debug("Error while updating WAF", zap.Error(err))
				return err
			}
			id, name = updated.GetId(), updated.GetName()
			msgf = fmt.Sprintf(msg.ManifestUpdateWAF, name, id)
		} else {
			req := apiWaf.NewCreateRequest()
			req.SetName(wafMan.Name)
			if wafMan.Active != nil {
				req.SetActive(*wafMan.Active)
			}
			if wafMan.EngineSettings != nil {
				req.SetEngineSettings(*wafMan.EngineSettings)
			}
			created, err := rc.WAFClient.Create(rc.Ctx, req)
			if err != nil {
				logger.Debug("Error while creating WAF", zap.Error(err))
				return err
			}
			id, name = created.GetId(), created.GetName()
			msgf = fmt.Sprintf(msg.ManifestCreateWAF, name, id)
		}

		rc.WAFIds[wafMan.Name] = id
		wafConf = append(wafConf, contracts.AzionJsonDataWAF{Id: id, Name: name})
		logger.FInfoFlags(rc.Factory.IOStreams.Out, msgf, rc.Factory.Format, rc.Factory.Out)
		*rc.Msgs = append(*rc.Msgs, msgf)
	}

	rc.Conf.WAFs = wafConf
	return rc.WriteConfig()
}

// wafLookup resolves a WAF name to the id this run, or a previous one, gave it.
func (rc *ResourceContext) wafLookup(name string) (int64, bool) {
	id, ok := rc.WAFIds[name]
	return id, ok && id > 0
}

// resolveDeploymentFirewall returns the id of the Firewall a Deployment
// declares, which the manifest carries as a string: the name of a Firewall it
// declares, or the id of one that already exists. The name is tried first.
// Zero means the Deployment declares no Firewall.
func (rc *ResourceContext) resolveDeploymentFirewall(deployment contracts.WorkloadDeployment) (int64, error) {
	ref := deployment.Strategy.Attributes.Firewall
	if ref == nil || *ref == "" {
		return 0, nil
	}
	if id := rc.FirewallIds[*ref]; id > 0 {
		return id, nil
	}
	if id, err := strconv.ParseInt(*ref, 10, 64); err == nil && id > 0 {
		return id, nil
	}
	return 0, fmt.Errorf(msg.ErrorDeploymentFirewallRef, deployment.Name, *ref)
}

// ValidateReferences checks, before anything is sent to the API, that every
// reference between resources in the manifest can be resolved: the Firewall of
// each Deployment, and the WAF, mode and Function Instance of each Firewall
// rule. Names of resources the manifest declares count as resolvable, since
// the run creates them before they are needed.
func (rc *ResourceContext) ValidateReferences() error {
	const placeholder = int64(1)

	wafs := make(map[string]bool, len(rc.Manifest.WAFs))
	for _, w := range rc.Manifest.WAFs {
		wafs[w.Name] = true
	}
	wafLookup := func(name string) (int64, bool) {
		if wafs[name] {
			return placeholder, true
		}
		return rc.wafLookup(name)
	}

	firewalls := make(map[string]bool, len(rc.Manifest.Firewalls))
	for _, fw := range rc.Manifest.Firewalls {
		firewalls[fw.Name] = true

		instances := make(map[string]bool, len(fw.FunctionsInstances))
		for _, inst := range fw.FunctionsInstances {
			instances[inst.Name] = true
		}
		funcInstLookup := func(name string) (int64, bool) {
			if instances[name] {
				return placeholder, true
			}
			ref, ok := rc.FirewallFunctionInstIds[name]
			return ref.FunctionInstanceId, ok
		}

		for _, rule := range fw.RulesEngine {
			if _, err := convertFirewallRuleToSDK(rule, funcInstLookup, wafLookup); err != nil {
				return err
			}
		}
	}

	for _, deployment := range rc.Manifest.WorkloadDeployments {
		ref := deployment.Strategy.Attributes.Firewall
		if ref != nil && firewalls[*ref] {
			continue
		}
		if _, err := rc.resolveDeploymentFirewall(deployment); err != nil {
			return err
		}
	}

	return nil
}
