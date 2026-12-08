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
//
// Each id is written to azion.json as soon as the API returns it, so a run
// that fails halfway does not create the same WAF again next time. WAFs that
// azion.json tracks and this manifest leaves out stay tracked: they still
// exist, and a rule may still name them.
func (rc *ResourceContext) ApplyWAFs(wafs []contracts.WAFManifest) error {
	if len(wafs) == 0 {
		return nil
	}

	for _, wafMan := range wafs {
		var id int64
		var msgf string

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
			id = updated.GetId()
			msgf = fmt.Sprintf(msg.ManifestUpdateWAF, updated.GetName(), id)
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
			id = created.GetId()
			msgf = fmt.Sprintf(msg.ManifestCreateWAF, created.GetName(), id)
		}

		rc.WAFIds[wafMan.Name] = id
		rc.trackWAF(contracts.AzionJsonDataWAF{Id: id, Name: wafMan.Name})
		if err := rc.WriteConfig(); err != nil {
			return err
		}
		logger.FInfoFlags(rc.Factory.IOStreams.Out, msgf, rc.Factory.Format, rc.Factory.Out)
		*rc.Msgs = append(*rc.Msgs, msgf)
	}

	return nil
}

// trackWAF records a WAF in azion.json under the name the manifest gives it,
// replacing the entry of the same name if there is one.
func (rc *ResourceContext) trackWAF(entry contracts.AzionJsonDataWAF) {
	for i := range rc.Conf.WAFs {
		if rc.Conf.WAFs[i].Name == entry.Name {
			rc.Conf.WAFs[i] = entry
			return
		}
	}
	rc.Conf.WAFs = append(rc.Conf.WAFs, entry)
}

// retainReferencedFirewalls returns the Firewalls azion.json tracks that this
// run did not apply but a Deployment in the manifest still names. They are
// kept in azion.json so that the name keeps resolving on the next run.
func retainReferencedFirewalls(
	tracked, applied []contracts.AzionJsonDataFirewall,
	deployments []contracts.WorkloadDeployment,
) []contracts.AzionJsonDataFirewall {
	referenced := make(map[string]bool, len(deployments))
	for _, d := range deployments {
		if ref := d.Strategy.Attributes.Firewall; ref != nil {
			referenced[*ref] = true
		}
	}
	appliedIDs := make(map[int64]bool, len(applied))
	for _, fw := range applied {
		appliedIDs[fw.Id] = true
	}

	var retained []contracts.AzionJsonDataFirewall
	for _, fw := range tracked {
		if fw.Id > 0 && referenced[fw.Name] && !appliedIDs[fw.Id] {
			retained = append(retained, fw)
		}
	}
	return retained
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
// each Deployment, and the WAF and Function Instance of each Firewall
// rule. Names of resources the manifest declares count as resolvable, since
// the run creates them before they are needed.
func (rc *ResourceContext) ValidateReferences() error {
	const placeholder = int64(1)

	wafs := make(map[string]bool, len(rc.Manifest.WAFs))
	for _, w := range rc.Manifest.WAFs {
		// Rules refer to a WAF by name, and the second entry would be applied
		// as an update of the first.
		if wafs[w.Name] {
			return fmt.Errorf(msg.ErrorWafDuplicate, w.Name)
		}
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
