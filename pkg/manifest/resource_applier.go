package manifest

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path"
	"strings"

	msg "github.com/aziontech/azion-cli/messages/manifest"
	apiApplications "github.com/aziontech/azion-cli/pkg/api/applications"
	apiCache "github.com/aziontech/azion-cli/pkg/api/cache_setting"
	apiConnector "github.com/aziontech/azion-cli/pkg/api/connector"
	apiFirewall "github.com/aziontech/azion-cli/pkg/api/firewall"
	apiFirewallInstance "github.com/aziontech/azion-cli/pkg/api/firewall_instance"
	functionsApi "github.com/aziontech/azion-cli/pkg/api/function"
	apiPurge "github.com/aziontech/azion-cli/pkg/api/realtime_purge"
	apiStorage "github.com/aziontech/azion-cli/pkg/api/storage"
	apiWaf "github.com/aziontech/azion-cli/pkg/api/waf"
	apiWorkloads "github.com/aziontech/azion-cli/pkg/api/workloads"
	"github.com/aziontech/azion-cli/pkg/cmdutil"
	"github.com/aziontech/azion-cli/pkg/contracts"
	"github.com/aziontech/azion-cli/pkg/logger"
	"github.com/aziontech/azion-cli/pkg/registry"
	vulcanPkg "github.com/aziontech/azion-cli/pkg/vulcan"
	"github.com/aziontech/azion-cli/utils"
	edgesdk "github.com/aziontech/azionapi-v4-go-sdk-dev/azion-api"
	storagesdk "github.com/aziontech/azionapi-v4-go-sdk-dev/storage-api"
	"go.uber.org/zap"
)

type ResourceContext struct {
	Ctx             context.Context
	Factory         *cmdutil.Factory
	Conf            *contracts.AzionApplicationOptions
	Manifest        *contracts.ManifestV4
	ProjectConf     string
	ConfigFile      string
	Msgs            *[]string
	WriteConfigFunc func(conf *contracts.AzionApplicationOptions, confPath string) error

	// API Clients
	ApplicationClient          *apiApplications.Client
	CacheClient                *apiCache.ClientV4
	WorkloadClient             *apiWorkloads.Client
	ConnectorClient            *apiConnector.Client
	FunctionClient             *functionsApi.Client
	PurgeClient                *apiPurge.Client
	FirewallClient             *apiFirewall.Client
	FirewallFunctionInstClient *apiFirewallInstance.Client
	StorageClient              *apiStorage.Client
	WAFClient                  *apiWaf.Client

	// ID Mappings - these track created/existing resource IDs
	CacheIds                map[string]int64
	CacheIdsBackup          map[string]int64
	RuleIds                 map[string]contracts.RuleIdsStruct
	ConnectorIds            map[string]int64
	DeploymentIds           map[string]int64
	FunctionIds             map[string]contracts.AzionJsonDataFunction
	FirewallIds             map[string]int64
	FirewallRuleIds         map[string]firewallRuleIdRef
	FirewallFunctionInstIds map[string]firewallFunctionInstIdRef
	WAFIds                  map[string]int64
}

type firewallRuleIdRef struct {
	FirewallId int64
	RuleId     int64
}

type firewallFunctionInstIdRef struct {
	FirewallId         int64
	FunctionInstanceId int64
}

func NewResourceContext(
	f *cmdutil.Factory,
	conf *contracts.AzionApplicationOptions,
	manifest *contracts.ManifestV4,
	projectConf string,
	msgs *[]string,
	writeConfigFunc func(conf *contracts.AzionApplicationOptions, confPath string) error,
) *ResourceContext {
	ctx := context.Background()

	rc := &ResourceContext{
		Ctx:             ctx,
		Factory:         f,
		Conf:            conf,
		Manifest:        manifest,
		ProjectConf:     projectConf,
		Msgs:            msgs,
		WriteConfigFunc: writeConfigFunc,

		// Initialize clients
		ApplicationClient:          registry.Applications(f),
		CacheClient:                registry.CacheSettings(f),
		WorkloadClient:             registry.Workloads(f),
		ConnectorClient:            registry.Connector(f),
		FunctionClient:             registry.Function(f),
		PurgeClient:                registry.RealtimePurge(f),
		FirewallClient:             registry.Firewall(f),
		FirewallFunctionInstClient: registry.FirewallInstance(f),
		StorageClient:              registry.Storage(f),
		WAFClient:                  registry.WAF(f),

		// Initialize ID maps
		CacheIds:                make(map[string]int64),
		CacheIdsBackup:          make(map[string]int64),
		RuleIds:                 make(map[string]contracts.RuleIdsStruct),
		ConnectorIds:            make(map[string]int64),
		DeploymentIds:           make(map[string]int64),
		FunctionIds:             make(map[string]contracts.AzionJsonDataFunction),
		FirewallIds:             make(map[string]int64),
		FirewallRuleIds:         make(map[string]firewallRuleIdRef),
		FirewallFunctionInstIds: make(map[string]firewallFunctionInstIdRef),
		WAFIds:                  make(map[string]int64),
	}

	// Populate ID maps from existing config
	rc.populateIdMapsFromConfig()

	return rc
}

func (rc *ResourceContext) populateIdMapsFromConfig() {
	for _, cacheConf := range rc.Conf.CacheSettings {
		rc.CacheIds[cacheConf.Name] = cacheConf.Id
	}

	for i, funcConf := range rc.Conf.Function {
		// Entries written before args paths were recorded (or by hand) carry no
		// path at all; point them at the project's args file so the arguments
		// are picked up and azion.json shows where they come from.
		if funcConf.Args == "" {
			funcConf.Args = rc.argsFilePath()
			rc.Conf.Function[i].Args = funcConf.Args
		}
		rc.FunctionIds[funcConf.Name] = funcConf
	}

	for _, deploymentConf := range rc.Conf.Workloads.Deployments {
		rc.DeploymentIds[deploymentConf.Name] = deploymentConf.Id
	}

	for _, ruleConf := range rc.Conf.RulesEngine.Rules {
		rc.RuleIds[ruleConf.Name] = contracts.RuleIdsStruct{
			Id:    ruleConf.Id,
			Phase: ruleConf.Phase,
		}
	}

	for _, connectorConf := range rc.Conf.Connectors {
		rc.ConnectorIds[connectorConf.Name] = connectorConf.Id
	}

	for _, wafConf := range rc.Conf.WAFs {
		rc.WAFIds[wafConf.Name] = wafConf.Id
	}

	for _, fwConf := range rc.Conf.Firewalls {
		rc.FirewallIds[fwConf.Name] = fwConf.Id
		for _, ruleConf := range fwConf.Rules {
			rc.FirewallRuleIds[ruleConf.Name] = firewallRuleIdRef{
				FirewallId: fwConf.Id,
				RuleId:     ruleConf.Id,
			}
		}
		for _, funcInstConf := range fwConf.FunctionInstances {
			rc.FirewallFunctionInstIds[funcInstConf.Name] = firewallFunctionInstIdRef{
				FirewallId:         fwConf.Id,
				FunctionInstanceId: funcInstConf.Id,
			}
		}
	}
}

// argsFilePath returns the path to the project's args.json file, honoring the
// --config-dir flag instead of assuming the default "azion" directory.
func (rc *ResourceContext) argsFilePath() string {
	return path.Join(rc.ProjectConf, "args.json")
}

// argsPathFor returns the args file a function instance should read. Functions
// resolved by id alone are not described in azion.json, so they fall back to
// the project's args file.
func (rc *ResourceContext) argsPathFor(funcConf contracts.AzionJsonDataFunction) string {
	if funcConf.Args != "" {
		return funcConf.Args
	}
	return rc.argsFilePath()
}

// resolveInstanceArgs returns the arguments to send for a function instance.
// Arguments declared inline in the manifest win over the project's args file.
// The boolean report is false when neither source exists, in which case the
// caller must leave the field out of the request.
func (rc *ResourceContext) resolveInstanceArgs(
	manifestArgs map[string]interface{},
	funcConf contracts.AzionJsonDataFunction,
) (map[string]interface{}, bool, error) {
	if len(manifestArgs) > 0 {
		return manifestArgs, true, nil
	}
	return unmarshalJsonArgs(rc.argsPathFor(funcConf))
}

func (rc *ResourceContext) WriteConfig() error {
	err := rc.WriteConfigFunc(rc.Conf, rc.ProjectConf)
	if err != nil {
		logger.Debug("Error while writing azion.json file", zap.Error(err))
		return err
	}
	return nil
}

// runConfigReplace executes the "config replace --replacements" command to update the azion.config file
// with the new resource name after a successful creation with a renamed resource.
// It uses the original name (from manifest) as key and the new name (that succeeded) as value.
func (rc *ResourceContext) runConfigReplace(originalName, newName string) error {
	logger.FInfoFlags(rc.Factory.IOStreams.Out, msg.UpdateAzionConfig, rc.Factory.Format, rc.Factory.Out)
	logger.Debug("Running config replace to update azion.config with new resource name",
		zap.String("originalName", originalName),
		zap.String("newName", newName))

	replacements := map[string]string{originalName: newName}
	replacementsJSON, err := json.Marshal(replacements)
	if err != nil {
		return fmt.Errorf("failed to marshal replacements: %w", err)
	}

	// Escape backslashes and single quotes before embedding JSON in a single-quoted shell string.
	jsonStr := string(replacementsJSON)
	jsonStr = strings.ReplaceAll(jsonStr, `\`, `\\`)
	jsonStr = strings.ReplaceAll(jsonStr, "'", "\\'")

	vul := vulcanPkg.For(rc.Factory)
	cmdStr := fmt.Sprintf("config replace --replacements '%s'", jsonStr) + vulcanPkg.ConfigFileArg(rc.ConfigFile)
	command := vul.Command("", cmdStr, rc.Factory)
	logger.Debug("Running the following command", zap.Any("Command", command))

	cmd := exec.Command("sh", "-c", command)
	cmd.Stdin = rc.Factory.IOStreams.In
	cmd.Stdout = rc.Factory.IOStreams.Out
	cmd.Stderr = rc.Factory.IOStreams.Err
	err = cmd.Run()
	if err != nil {
		logger.Debug("Error running config replace command", zap.Error(err))
		return err
	}
	return nil
}

func (rc *ResourceContext) ApplyFunctions(functions []contracts.Function) error {
	for _, funcMan := range functions {
		code, err := os.ReadFile(path.Join(".edge", funcMan.Path))
		if err != nil {
			return fmt.Errorf(msg.ErrorReadCodeFile.Error(), err)
		}

		if funcConf := rc.FunctionIds[funcMan.Name]; funcConf.ID > 0 {
			request := functionsApi.UpdateRequest{}
			request.SetActive(true)
			request.SetDefaultArgs(funcMan.DefaultArgs)
			request.SetName(funcMan.Name)
			request.SetCode(string(code))
			request.SetExecutionEnvironment(funcMan.ExecutionEnvironment)
			updated, err := rc.FunctionClient.Update(rc.Ctx, &request, funcConf.ID)
			if err != nil {
				return err
			}
			msgf := fmt.Sprintf(msg.ManifestUpdateFunction, updated.GetName(), updated.GetId())
			logger.FInfoFlags(rc.Factory.IOStreams.Out, msgf, rc.Factory.Format, rc.Factory.Out)
			*rc.Msgs = append(*rc.Msgs, msgf)
		} else {
			// Keep track of function name for potential retry
			originalName := funcMan.Name
			funcName := funcMan.Name
			nameWasChanged := false
			for {
				request := functionsApi.CreateRequest{}
				request.SetActive(true)
				request.SetDefaultArgs(funcMan.DefaultArgs)
				request.SetName(funcName)
				request.SetCode(string(code))
				request.SetExecutionEnvironment(funcMan.ExecutionEnvironment)
				resp, err := rc.FunctionClient.Create(rc.Ctx, &request)
				if err != nil {
					// if the name is already in use, we ask for another one
					if errors.Is(err, utils.ErrorNameInUse) || strings.Contains(err.Error(), utils.ErrorNameInUse.Error()) {
						logger.FInfoFlags(rc.Factory.IOStreams.Out, msg.FunctionInUse, rc.Factory.Format, rc.Factory.Out)
						*rc.Msgs = append(*rc.Msgs, msg.FunctionInUse)
						// Prompt user for a new name
						newName, inputErr := askForInput(msg.AskInputName, fmt.Sprintf("%s-%s", funcName, utils.Timestamp()))
						if inputErr != nil {
							return inputErr
						}
						funcName = newName
						nameWasChanged = true
						continue
					}
					return err
				}
				newFunc := contracts.AzionJsonDataFunction{
					ID:   resp.GetId(),
					Name: resp.GetName(),
					File: funcMan.Argument,
					Args: rc.argsFilePath(),
				}
				rc.FunctionIds[resp.GetName()] = newFunc
				rc.Conf.Function = append(rc.Conf.Function, newFunc)
				msgf := fmt.Sprintf(msg.ManifestCreateFunction, resp.GetName(), resp.GetId())
				logger.FInfoFlags(rc.Factory.IOStreams.Out, msgf, rc.Factory.Format, rc.Factory.Out)
				*rc.Msgs = append(*rc.Msgs, msgf)
				if nameWasChanged {
					if err := rc.runConfigReplace(originalName, resp.GetName()); err != nil {
						return err
					}
				}
				break
			}
		}
	}

	return rc.WriteConfig()
}

// resolveFunctionReference resolves a FunctionReference to a function ID and its config.
// It handles both name-based references (string) and direct ID references (int64).
// Returns the function ID, the function config from FunctionIds map, and whether it was found.
func (rc *ResourceContext) resolveFunctionReference(ref contracts.FunctionReference) (int64, contracts.AzionJsonDataFunction, bool) {
	// If the reference has a direct ID, use it
	if ref.ID > 0 {
		logger.Debug("resolveFunctionReference: using direct ID from manifest",
			zap.Int64("id", ref.ID),
			zap.String("name", ref.Name))
		for _, funcConf := range rc.FunctionIds {
			if funcConf.ID == ref.ID {
				logger.Debug("resolveFunctionReference: ID found in azion.json map",
					zap.Int64("id", ref.ID),
					zap.String("name_from_map", funcConf.Name))
				return ref.ID, funcConf, true
			}
		}
		// ID was specified but not found in map - return the ID anyway for API calls
		logger.Debug("resolveFunctionReference: ID not found in azion.json map, using ID directly",
			zap.Int64("id", ref.ID))
		return ref.ID, contracts.AzionJsonDataFunction{ID: ref.ID}, true
	}

	// Otherwise, look up by name
	logger.Debug("resolveFunctionReference: looking up by name in azion.json map",
		zap.String("name", ref.Name),
		zap.Int64("id", ref.ID))
	if funcConf, ok := rc.FunctionIds[ref.Name]; ok {
		logger.Debug("resolveFunctionReference: name found in azion.json map",
			zap.String("name", ref.Name),
			zap.Int64("id_from_map", funcConf.ID))
		return funcConf.ID, funcConf, true
	}

	logger.Debug("resolveFunctionReference: name not found in azion.json map",
		zap.String("name", ref.Name))
	return 0, contracts.AzionJsonDataFunction{}, false
}

func (rc *ResourceContext) ApplyFunctionInstances(instances []contracts.FunctionInstance) error {
	if rc.Conf.Application.ID == 0 {
		return msg.ErrorApplicationIDRequired
	}

	for _, funcMan := range instances {
		// Resolve the function reference to get the function ID and config
		funcID, funcConf, found := rc.resolveFunctionReference(funcMan.Function)
		if !found {
			logger.Debug("Function not found for function instance", zap.Any("function", funcMan.Function))
			return msg.ErrorFuncNotFound
		}

		// Check if this function instance already exists (by name in FunctionIds map)
		instanceKey := funcMan.Name
		if existingFunc, ok := rc.FunctionIds[instanceKey]; ok && existingFunc.InstanceID > 0 {
			request := apiApplications.UpdateInstanceRequest{}
			request.SetActive(funcMan.Active)
			request.SetFunction(funcID)
			args, hasArgs, err := rc.resolveInstanceArgs(funcMan.Args, funcConf)
			if err != nil {
				return err
			}
			if hasArgs {
				request.SetArgs(args)
			}
			request.SetName(funcMan.Name)
			updated, err := rc.ApplicationClient.UpdateInstance(rc.Ctx, &request, rc.Conf.Application.ID, existingFunc.InstanceID)
			if err != nil {
				return err
			}
			msgf := fmt.Sprintf(msg.ManifestUpdateFunctionInstance, updated.GetName(), updated.GetId())
			logger.FInfoFlags(rc.Factory.IOStreams.Out, msgf, rc.Factory.Format, rc.Factory.Out)
			*rc.Msgs = append(*rc.Msgs, msgf)
		} else {
			request := apiApplications.CreateInstanceRequest{}
			request.SetActive(true)
			args, hasArgs, err := rc.resolveInstanceArgs(funcMan.Args, funcConf)
			if err != nil {
				return err
			}
			if hasArgs {
				request.SetArgs(args)
			}
			request.SetName(funcMan.Name)
			request.SetFunction(funcID)
			resp, err := rc.ApplicationClient.CreateFuncInstances(rc.Ctx, &request, rc.Conf.Application.ID)
			if err != nil {
				return err
			}
			// Update or create the function config entry with the new instance ID
			newFunc := contracts.AzionJsonDataFunction{
				ID:         funcID,
				CacheId:    funcConf.CacheId,
				Name:       funcMan.Name,
				File:       funcConf.File,
				Args:       rc.argsPathFor(funcConf),
				InstanceID: resp.GetId(),
			}
			rc.FunctionIds[funcMan.Name] = newFunc
			msgf := fmt.Sprintf(msg.ManifestCreateFunctionInstance, resp.GetName(), resp.GetId())
			logger.FInfoFlags(rc.Factory.IOStreams.Out, msgf, rc.Factory.Format, rc.Factory.Out)
			*rc.Msgs = append(*rc.Msgs, msgf)
		}
	}

	// Update config with all function data
	funcsToWrite := []contracts.AzionJsonDataFunction{}
	for _, funcs := range rc.FunctionIds {
		funcsToWrite = append(funcsToWrite, funcs)
	}
	rc.Conf.Function = funcsToWrite

	return rc.WriteConfig()
}

func (rc *ResourceContext) ApplyEdgeApplication(app contracts.Applications) error {
	if rc.Conf.Application.ID > 0 {
		req := transformEdgeApplicationRequestUpdate(app)
		req.Id = rc.Conf.Application.ID
		updated, err := rc.ApplicationClient.Update(rc.Ctx, req)
		if err != nil {
			return err
		}
		rc.Conf.Application.Name = updated.GetName()
		msgf := fmt.Sprintf(msg.ManifestUpdateEdgeApplication, updated.GetName(), updated.GetId())
		logger.FInfoFlags(rc.Factory.IOStreams.Out, msgf, rc.Factory.Format, rc.Factory.Out)
		*rc.Msgs = append(*rc.Msgs, msgf)
	} else {
		originalName := app.Name
		appName := app.Name
		nameWasChanged := false
		for {
			createreq := transformEdgeApplicationRequestCreate(app)
			createreq.SetName(appName)
			resp, err := rc.ApplicationClient.Create(rc.Ctx, createreq)
			if err != nil {
				if errors.Is(err, utils.ErrorNameInUse) || strings.Contains(err.Error(), utils.ErrorNameInUse.Error()) {
					logger.FInfoFlags(rc.Factory.IOStreams.Out, msg.AppInUse, rc.Factory.Format, rc.Factory.Out)
					*rc.Msgs = append(*rc.Msgs, msg.AppInUse)
					newName, inputErr := askForInput(msg.AskInputName, fmt.Sprintf("%s-%s", appName, utils.Timestamp()))
					if inputErr != nil {
						return inputErr
					}
					appName = newName
					nameWasChanged = true
					continue
				}
				return err
			}
			rc.Conf.Application.ID = resp.GetId()
			rc.Conf.Application.Name = resp.GetName()
			rc.Conf.Name = resp.GetName()
			msgf := fmt.Sprintf(msg.ManifestCreateEdgeApplication, resp.GetName(), resp.GetId())
			logger.FInfoFlags(rc.Factory.IOStreams.Out, msgf, rc.Factory.Format, rc.Factory.Out)
			*rc.Msgs = append(*rc.Msgs, msgf)
			if nameWasChanged {
				if err := rc.runConfigReplace(originalName, resp.GetName()); err != nil {
					return err
				}
			}
			break
		}
	}

	return rc.WriteConfig()
}

// askForInput prompts the user for input with a message and default value
func askForInput(promptMsg string, defaultIn string) (string, error) {
	fmt.Println(promptMsg)
	fmt.Printf("(default: %s): ", defaultIn)

	reader := bufio.NewReader(os.Stdin)
	userInput, err := reader.ReadString('\n')
	if err != nil {
		return "", err
	}

	userInput = strings.TrimSpace(userInput)
	if userInput == "" {
		return defaultIn, nil
	}

	return userInput, nil
}

func (rc *ResourceContext) ApplyCacheSettings(cacheSettings []contracts.ManifestCacheSetting) error {
	if rc.Conf.Application.ID == 0 {
		return msg.ErrorApplicationIDRequired
	}

	CacheConf := []contracts.AzionJsonDataCacheSettings{}
	for _, cache := range cacheSettings {
		if r := rc.CacheIds[cache.Name]; r > 0 {
			updated, err := rc.updateCache(cache, r)
			if err != nil {
				return err
			}
			CacheConf = append(CacheConf, updated)
		} else {
			newCache, err := rc.createCache(cache)
			if err != nil {
				return err
			}
			CacheConf = append(CacheConf, newCache)
			rc.CacheIds[newCache.Name] = newCache.Id
		}
	}

	// Backup cache IDs for behavior transformations
	for k, v := range rc.CacheIds {
		rc.CacheIdsBackup[k] = v
	}

	rc.Conf.CacheSettings = CacheConf
	return rc.WriteConfig()
}

func (rc *ResourceContext) updateCache(cache contracts.ManifestCacheSetting, cacheId int64) (contracts.AzionJsonDataCacheSettings, error) {
	request := transformCacheRequest(cache)
	updated, err := rc.CacheClient.Update(rc.Ctx, request, rc.Conf.Application.ID, cacheId)
	if errors.Is(err, utils.ErrorNotFound404) {
		logger.Debug("Cache Setting not found. Trying to create", zap.Any("Error", err))
		logger.FInfoFlags(rc.Factory.IOStreams.Out, msg.MessageDeleteResource+"\n", rc.Factory.Format, rc.Factory.Out)
		return rc.createCache(cache)
	}
	if err != nil {
		return contracts.AzionJsonDataCacheSettings{}, err
	}
	data := updated.GetData()
	newCache := contracts.AzionJsonDataCacheSettings{
		Id:   data.GetId(),
		Name: data.Name,
	}
	msgf := fmt.Sprintf(msg.ManifestUpdateCache, newCache.Name, newCache.Id)
	logger.FInfoFlags(rc.Factory.IOStreams.Out, msgf, rc.Factory.Format, rc.Factory.Out)
	*rc.Msgs = append(*rc.Msgs, msgf)
	return newCache, nil
}

func (rc *ResourceContext) createCache(cache contracts.ManifestCacheSetting) (contracts.AzionJsonDataCacheSettings, error) {
	request := transformCacheRequestCreate(cache)
	responseCache, err := rc.CacheClient.Create(rc.Ctx, request.CacheSettingRequest, rc.Conf.Application.ID)
	if err != nil {
		return contracts.AzionJsonDataCacheSettings{}, err
	}
	newCache := contracts.AzionJsonDataCacheSettings{
		Id:   responseCache.GetId(),
		Name: responseCache.GetName(),
	}
	rc.CacheIds[newCache.Name] = newCache.Id
	msgf := fmt.Sprintf(msg.ManifestCreateCache, newCache.Name, newCache.Id)
	logger.FInfoFlags(rc.Factory.IOStreams.Out, msgf, rc.Factory.Format, rc.Factory.Out)
	*rc.Msgs = append(*rc.Msgs, msgf)
	return newCache, nil
}

func (rc *ResourceContext) ApplyConnectors(connectors []edgesdk.ConnectorRequest) error {
	connectorConf := []contracts.AzionJsonDataConnectors{}

	for _, connector := range connectors {
		connName, connType := getConnectorName(connector, rc.Conf.Name)
		if id := rc.ConnectorIds[connName]; id > 0 {
			request := transformEdgeConnectorRequest(connector)
			connectorResp, err := rc.ConnectorClient.Update(rc.Ctx, request, id)
			if err != nil {
				return err
			}
			conn := contracts.AzionJsonDataConnectors{}
			switch connType {
			case "http":
				http := connectorResp.ConnectorHTTP
				conn.Id = http.GetId()
				conn.Name = http.GetName()
				conn.Address = http.Attributes.Addresses
			case "storage":
				storage := connectorResp.ConnectorStorage
				conn.Id = storage.GetId()
				conn.Name = storage.GetName()
			default:
				return msg.ErrorConnectorTypeNotFound
			}
			msgf := fmt.Sprintf(msg.ManifestUpdateConnector, conn.Name, conn.Id)
			logger.FInfoFlags(rc.Factory.IOStreams.Out, msgf, rc.Factory.Format, rc.Factory.Out)
			*rc.Msgs = append(*rc.Msgs, msgf)
			connectorConf = append(connectorConf, conn)
		} else {
			request := apiConnector.CreateRequest{
				ConnectorRequest: connector,
			}
			connectorResp, err := rc.ConnectorClient.Create(rc.Ctx, &request)
			if err != nil {
				return err
			}
			conn := contracts.AzionJsonDataConnectors{}
			switch connType {
			case "http":
				http := connectorResp.ConnectorHTTP
				conn.Id = http.GetId()
				conn.Name = http.GetName()
			case "storage":
				storage := connectorResp.ConnectorStorage
				conn.Id = storage.GetId()
				conn.Name = storage.GetName()
			default:
				return msg.ErrorConnectorTypeNotFound
			}
			rc.ConnectorIds[conn.Name] = conn.Id
			msgf := fmt.Sprintf(msg.ManifestCreateConnector, conn.Name, conn.Id)
			logger.FInfoFlags(rc.Factory.IOStreams.Out, msgf, rc.Factory.Format, rc.Factory.Out)
			*rc.Msgs = append(*rc.Msgs, msgf)
			connectorConf = append(connectorConf, conn)
		}
	}

	rc.Conf.Connectors = connectorConf
	return rc.WriteConfig()
}

func (rc *ResourceContext) ApplyRulesEngine(rules []contracts.ManifestRulesEngine) error {
	if rc.Conf.Application.ID == 0 {
		return msg.ErrorApplicationIDRequired
	}

	ruleConf := []contracts.AzionJsonDataRules{}

	// Collect rule IDs per phase in the order they appear in the manifest so we
	// can define the execution order through the ordering endpoint afterwards.
	requestOrder := []int64{}
	responseOrder := []int64{}

	appendOrder := func(rule contracts.AzionJsonDataRules) {
		switch rule.Phase {
		case "response":
			responseOrder = append(responseOrder, rule.Id)
		default:
			requestOrder = append(requestOrder, rule.Id)
		}
	}

	for _, rule := range rules {
		if r := rc.RuleIds[rule.Rule.Name]; r.Id > 0 {
			newRule, err := rc.updateRule(rule, r)
			if err != nil {
				if errors.Is(err, utils.ErrorNotFound404) {
					logger.Debug("Rule not found. Skipping update", zap.Any("Error", err))
					delete(rc.RuleIds, rule.Rule.Name)
					continue
				}
				return err
			}
			msgf := fmt.Sprintf(msg.ManifestUpdateRule, newRule.Name, newRule.Id)
			logger.FInfoFlags(rc.Factory.IOStreams.Out, msgf, rc.Factory.Format, rc.Factory.Out)
			*rc.Msgs = append(*rc.Msgs, msgf)
			ruleConf = append(ruleConf, newRule)
			appendOrder(newRule)
			delete(rc.RuleIds, newRule.Name)
		} else {
			newRule, err := rc.createRule(rule)
			if err != nil {
				return err
			}
			msgf := fmt.Sprintf(msg.ManifestCreateRule, newRule.Name, newRule.Id)
			logger.FInfoFlags(rc.Factory.IOStreams.Out, msgf, rc.Factory.Format, rc.Factory.Out)
			*rc.Msgs = append(*rc.Msgs, msgf)
			ruleConf = append(ruleConf, newRule)
			appendOrder(newRule)
		}
	}

	rc.Conf.RulesEngine.Rules = ruleConf
	if err := rc.WriteConfig(); err != nil {
		return err
	}

	// Always order the rules whenever rules exist, following the manifest order.
	if len(requestOrder) > 0 {
		if err := rc.ApplicationClient.OrderRulesEngineRequest(rc.Ctx, rc.Conf.Application.ID, requestOrder); err != nil {
			return err
		}
		msgf := fmt.Sprintf(msg.ManifestOrderRule, rc.Conf.Application.ID, "request")
		logger.FInfoFlags(rc.Factory.IOStreams.Out, msgf, rc.Factory.Format, rc.Factory.Out)
		*rc.Msgs = append(*rc.Msgs, msgf)
	}
	if len(responseOrder) > 0 {
		if err := rc.ApplicationClient.OrderRulesEngineResponse(rc.Ctx, rc.Conf.Application.ID, responseOrder); err != nil {
			return err
		}
		msgf := fmt.Sprintf(msg.ManifestOrderRule, rc.Conf.Application.ID, "response")
		logger.FInfoFlags(rc.Factory.IOStreams.Out, msgf, rc.Factory.Format, rc.Factory.Out)
		*rc.Msgs = append(*rc.Msgs, msgf)
	}

	return nil
}

func (rc *ResourceContext) updateRule(rule contracts.ManifestRulesEngine, existing contracts.RuleIdsStruct) (contracts.AzionJsonDataRules, error) {
	switch rule.Phase {
	case "request":
		req := transformRuleRequest(rule.Rule)
		req.IdApplication = rc.Conf.Application.ID
		req.Id = existing.Id
		behs, err := rc.transformBehaviorsRequest(rule.Rule.Behaviors)
		if err != nil {
			return contracts.AzionJsonDataRules{}, err
		}
		req.Behaviors = behs
		updated, err := rc.ApplicationClient.UpdateRulesEngineRequest(rc.Ctx, req)
		if err != nil {
			return contracts.AzionJsonDataRules{}, err
		}
		return contracts.AzionJsonDataRules{
			Id:    updated.GetId(),
			Name:  updated.GetName(),
			Phase: rule.Phase,
		}, nil
	case "response":
		req := transformRuleResponse(rule.Rule)
		req.IdApplication = rc.Conf.Application.ID
		req.Id = existing.Id
		behs, err := rc.transformBehaviorsResponse(rule.Rule.Behaviors)
		if err != nil {
			return contracts.AzionJsonDataRules{}, err
		}
		req.Behaviors = behs
		updated, err := rc.ApplicationClient.UpdateRulesEngineResponse(rc.Ctx, req)
		if err != nil {
			return contracts.AzionJsonDataRules{}, err
		}
		return contracts.AzionJsonDataRules{
			Id:    updated.GetId(),
			Name:  updated.GetName(),
			Phase: rule.Phase,
		}, nil
	default:
		return contracts.AzionJsonDataRules{}, msg.ErrorInvalidPhase
	}
}

func (rc *ResourceContext) createRule(rule contracts.ManifestRulesEngine) (contracts.AzionJsonDataRules, error) {
	switch rule.Phase {
	case "request":
		req := &apiApplications.CreateRulesEngineRequest{}
		createRequest := transformRuleRequestCreate(rule.Rule)
		bh, err := rc.transformBehaviorsRequest(rule.Rule.Behaviors)
		if err != nil {
			return contracts.AzionJsonDataRules{}, err
		}
		req.RequestPhaseRuleRequest = createRequest
		req.Behaviors = bh
		created, err := rc.ApplicationClient.CreateRulesEngineRequest(rc.Ctx, rc.Conf.Application.ID, rule.Phase, req)
		if err != nil {
			return contracts.AzionJsonDataRules{}, err
		}
		return contracts.AzionJsonDataRules{
			Id:    created.GetId(),
			Name:  created.GetName(),
			Phase: rule.Phase,
		}, nil
	case "response":
		req := &apiApplications.CreateRulesEngineResponse{}
		createRequest := transformRuleResponseCreate(rule.Rule)
		bh, err := rc.transformBehaviorsResponse(rule.Rule.Behaviors)
		if err != nil {
			return contracts.AzionJsonDataRules{}, err
		}
		req.ResponsePhaseRuleRequest = createRequest
		req.Behaviors = bh
		created, err := rc.ApplicationClient.CreateRulesEngineResponse(rc.Ctx, rc.Conf.Application.ID, rule.Phase, req)
		if err != nil {
			return contracts.AzionJsonDataRules{}, err
		}
		return contracts.AzionJsonDataRules{
			Id:    created.GetId(),
			Name:  created.GetName(),
			Phase: rule.Phase,
		}, nil
	default:
		return contracts.AzionJsonDataRules{}, msg.ErrorInvalidPhase
	}
}

func (rc *ResourceContext) ApplyWorkloads(workloads []contracts.WorkloadManifest) error {
	if len(workloads) == 0 {
		return nil
	}

	workloadMan := workloads[0]
	if rc.Conf.Workloads.Id > 0 {
		request := transformWorkloadRequestUpdate(workloadMan)
		request.Id = rc.Conf.Workloads.Id
		updated, err := rc.WorkloadClient.Update(rc.Ctx, request)
		if err != nil {
			return err
		}
		rc.Conf.Workloads.Domains = updated.GetDomains()
		rc.Conf.Workloads.Url = utils.Concat("https://", updated.GetWorkloadDomain())
		msgf := fmt.Sprintf(msg.ManifestUpdateWorkload, updated.GetName(), updated.GetId())
		logger.FInfoFlags(rc.Factory.IOStreams.Out, msgf, rc.Factory.Format, rc.Factory.Out)
		*rc.Msgs = append(*rc.Msgs, msgf)
	} else {
		// Keep track of workload name for potential retry
		originalName := workloadMan.Name
		workloadName := workloadMan.Name
		nameWasChanged := false
		for {
			workloadMan.Name = workloadName
			request := transformWorkloadRequestCreate(workloadMan, rc.Conf.Application.ID)
			resp, err := rc.WorkloadClient.Create(rc.Ctx, request)
			if err != nil {
				// if the name is already in use, we ask for another one
				if errors.Is(err, utils.ErrorNameInUse) || strings.Contains(err.Error(), utils.ErrorNameInUse.Error()) {
					logger.FInfoFlags(rc.Factory.IOStreams.Out, msg.WorkloadInUse, rc.Factory.Format, rc.Factory.Out)
					*rc.Msgs = append(*rc.Msgs, msg.WorkloadInUse)
					// Prompt user for a new name
					newName, inputErr := askForInput(msg.AskInputName, fmt.Sprintf("%s-%s", workloadName, utils.Timestamp()))
					if inputErr != nil {
						return inputErr
					}
					workloadName = newName
					nameWasChanged = true
					continue
				}
				return err
			}
			rc.Conf.Workloads.Id = resp.GetId()
			rc.Conf.Workloads.Name = resp.GetName()
			rc.Conf.Workloads.Domains = resp.GetDomains()
			rc.Conf.Workloads.Url = utils.Concat("https://", resp.GetWorkloadDomain())
			msgf := fmt.Sprintf(msg.ManifestCreateWorkload, resp.GetName(), resp.GetId())
			logger.FInfoFlags(rc.Factory.IOStreams.Out, msgf, rc.Factory.Format, rc.Factory.Out)
			*rc.Msgs = append(*rc.Msgs, msgf)
			if nameWasChanged {
				if err := rc.runConfigReplace(originalName, resp.GetName()); err != nil {
					return err
				}
			}
			break
		}
	}

	return rc.WriteConfig()
}

func (rc *ResourceContext) ApplyWorkloadDeployments(deployments []contracts.WorkloadDeployment) error {
	if rc.Conf.Workloads.Id == 0 {
		return msg.ErrorWorkloadIDRequired
	}

	for _, deployment := range deployments {
		firewallID, err := rc.resolveDeploymentFirewall(deployment)
		if err != nil {
			return err
		}

		if id := rc.DeploymentIds[deployment.Name]; id > 0 {
			request := transformWorkloadDeploymentRequestUpdate(deployment, rc.Conf, firewallID)
			updated, err := rc.WorkloadClient.UpdateDeployment(rc.Ctx, request, rc.Conf.Workloads.Id, id)
			if err != nil {
				return err
			}
			msgf := fmt.Sprintf(msg.ManifestUpdateWorkloadDeployment, updated.GetName(), updated.GetId())
			logger.FInfoFlags(rc.Factory.IOStreams.Out, msgf, rc.Factory.Format, rc.Factory.Out)
			*rc.Msgs = append(*rc.Msgs, msgf)
		} else {
			request := transformWorkloadDeploymentRequestCreate(deployment, rc.Conf, firewallID)
			resp, err := rc.WorkloadClient.CreateDeployment(rc.Ctx, request, rc.Conf.Workloads.Id)
			if err != nil {
				return err
			}
			rc.Conf.Workloads.Deployments = append(rc.Conf.Workloads.Deployments, contracts.Deployments{
				Id:   resp.GetId(),
				Name: resp.GetName(),
			})
			msgf := fmt.Sprintf(msg.ManifestCreateWorkloadDeployment, resp.GetName(), resp.GetId())
			logger.FInfoFlags(rc.Factory.IOStreams.Out, msgf, rc.Factory.Format, rc.Factory.Out)
			*rc.Msgs = append(*rc.Msgs, msgf)
		}
	}

	return rc.WriteConfig()
}

func (rc *ResourceContext) ApplyFirewalls(firewalls []contracts.FirewallManifest) error {
	if len(firewalls) == 0 {
		return nil
	}

	firewallConf := []contracts.AzionJsonDataFirewall{}

	for _, fwMan := range firewalls {
		var firewallId int64
		var firewallName string

		if id := rc.FirewallIds[fwMan.Name]; id > 0 {
			updateReq := apiFirewall.NewUpdateRequest()
			updateReq.SetName(fwMan.Name)
			if fwMan.Active != nil {
				updateReq.SetActive(*fwMan.Active)
			}
			if fwMan.Debug != nil {
				updateReq.SetDebug(*fwMan.Debug)
			}
			if fwMan.Modules != nil {
				updateReq.SetModules(*fwMan.Modules)
			}
			updated, err := rc.FirewallClient.Update(rc.Ctx, updateReq, id)
			if err != nil {
				logger.Debug("Error while updating firewall", zap.Error(err))
				return err
			}
			firewallId = updated.GetId()
			firewallName = updated.GetName()
			msgf := fmt.Sprintf(msg.ManifestUpdateFirewall, updated.GetName(), updated.GetId())
			logger.FInfoFlags(rc.Factory.IOStreams.Out, msgf, rc.Factory.Format, rc.Factory.Out)
			*rc.Msgs = append(*rc.Msgs, msgf)
		} else {
			// Keep track of firewall name for potential retry
			originalName := fwMan.Name
			firewallName = fwMan.Name
			nameWasChanged := false
			for {
				createReq := apiFirewall.NewCreateRequest()
				createReq.SetName(firewallName)
				if fwMan.Active != nil {
					createReq.SetActive(*fwMan.Active)
				}
				if fwMan.Debug != nil {
					createReq.SetDebug(*fwMan.Debug)
				}
				if fwMan.Modules != nil {
					createReq.SetModules(*fwMan.Modules)
				}
				created, err := rc.FirewallClient.Create(rc.Ctx, createReq)
				if err != nil {
					// if the name is already in use, we ask for another one
					if errors.Is(err, utils.ErrorNameInUse) || strings.Contains(err.Error(), utils.ErrorNameInUse.Error()) {
						logger.FInfoFlags(rc.Factory.IOStreams.Out, msg.FirewallInUse, rc.Factory.Format, rc.Factory.Out)
						*rc.Msgs = append(*rc.Msgs, msg.FirewallInUse)
						// Prompt user for a new name
						newName, inputErr := askForInput(msg.AskInputName, fmt.Sprintf("%s-%s", firewallName, utils.Timestamp()))
						if inputErr != nil {
							return inputErr
						}
						firewallName = newName
						nameWasChanged = true
						continue
					}
					logger.Debug("Error while creating firewall", zap.Error(err))
					return err
				}
				firewallId = created.GetId()
				firewallName = created.GetName()
				rc.FirewallIds[firewallName] = firewallId
				// Deployments refer to the Firewall by the name the manifest
				// gives it, which a rename after a name clash leaves behind.
				rc.FirewallIds[originalName] = firewallId
				msgf := fmt.Sprintf(msg.ManifestCreateFirewall, created.GetName(), created.GetId())
				logger.FInfoFlags(rc.Factory.IOStreams.Out, msgf, rc.Factory.Format, rc.Factory.Out)
				*rc.Msgs = append(*rc.Msgs, msgf)
				if nameWasChanged {
					if err := rc.runConfigReplace(originalName, firewallName); err != nil {
						return err
					}
				}
				break
			}
		}

		fwFuncInstConf := []contracts.AzionJsonDataFirewallFunctionInstance{}
		for _, funcInst := range fwMan.FunctionsInstances {
			funcID, funcConf, found := rc.resolveFunctionReference(funcInst.Function)
			if !found {
				logger.Debug("Function not found for firewall function instance",
					zap.Any("function", funcInst.Function))
				return msg.ErrorFuncNotFound
			}

			if funcInstRef := rc.FirewallFunctionInstIds[funcInst.Name]; funcInstRef.FunctionInstanceId > 0 {
				updateReq := apiFirewallInstance.NewUpdateRequest()
				updateReq.SetName(funcInst.Name)
				updateReq.SetActive(funcInst.Active)
				updateReq.SetFunction(funcID)
				args, hasArgs, err := rc.resolveInstanceArgs(funcInst.Args, funcConf)
				if err != nil {
					return err
				}
				if hasArgs {
					updateReq.SetArgs(args)
				}

				updated, err := rc.FirewallFunctionInstClient.Update(rc.Ctx, firewallId, funcInstRef.FunctionInstanceId, updateReq)
				if err != nil {
					logger.Debug("Error while updating firewall function instance", zap.Error(err))
					return err
				}
				fwFuncInstConf = append(fwFuncInstConf, contracts.AzionJsonDataFirewallFunctionInstance{
					Id:         updated.GetId(),
					Name:       updated.GetName(),
					FunctionId: funcID,
					Active:     funcInst.Active,
					Args:       funcInst.Args,
				})
				msgf := fmt.Sprintf(msg.ManifestUpdateFirewallFunctionInstance, updated.GetName(), updated.GetId())
				logger.FInfoFlags(rc.Factory.IOStreams.Out, msgf, rc.Factory.Format, rc.Factory.Out)
				*rc.Msgs = append(*rc.Msgs, msgf)
			} else {
				createReq := apiFirewallInstance.NewCreateRequest()
				createReq.SetName(funcInst.Name)
				createReq.SetActive(funcInst.Active)
				createReq.SetFunction(funcID)
				args, hasArgs, err := rc.resolveInstanceArgs(funcInst.Args, funcConf)
				if err != nil {
					return err
				}
				if hasArgs {
					createReq.SetArgs(args)
				}

				created, err := rc.FirewallFunctionInstClient.Create(rc.Ctx, firewallId, createReq)
				if err != nil {
					logger.Debug("Error while creating firewall function instance", zap.Error(err))
					return err
				}
				fwFuncInstConf = append(fwFuncInstConf, contracts.AzionJsonDataFirewallFunctionInstance{
					Id:         created.GetId(),
					Name:       created.GetName(),
					FunctionId: funcID,
					Active:     funcInst.Active,
					Args:       funcInst.Args,
				})

				rc.FirewallFunctionInstIds[funcInst.Name] = firewallFunctionInstIdRef{
					FirewallId:         firewallId,
					FunctionInstanceId: created.GetId(),
				}
				msgf := fmt.Sprintf(msg.ManifestCreateFirewallFunctionInstance, created.GetName(), created.GetId())
				logger.FInfoFlags(rc.Factory.IOStreams.Out, msgf, rc.Factory.Format, rc.Factory.Out)
				*rc.Msgs = append(*rc.Msgs, msgf)
			}
		}

		// Create a lookup function for resolving function instance names to IDs
		// This is used when processing rules that reference function instances by name
		funcInstLookup := func(name string) (int64, bool) {
			if ref, ok := rc.FirewallFunctionInstIds[name]; ok {
				return ref.FunctionInstanceId, true
			}
			return 0, false
		}

		// Now process rules - they can reference function instances by name
		fwRuleConf := []contracts.AzionJsonDataFirewallRule{}
		for _, rule := range fwMan.RulesEngine {
			sdkRule, err := convertFirewallRuleToSDK(rule, funcInstLookup, rc.wafLookup)
			if err != nil {
				logger.Debug("Error converting firewall rule from manifest", zap.Error(err))
				return err
			}

			if ruleRef := rc.FirewallRuleIds[rule.Name]; ruleRef.RuleId > 0 {
				patchReq := edgesdk.PatchedFirewallRuleRequest{}
				patchReq.SetName(sdkRule.Name)
				if sdkRule.Active != nil {
					patchReq.SetActive(*sdkRule.Active)
				}
				if sdkRule.Description != nil {
					patchReq.SetDescription(*sdkRule.Description)
				}
				patchReq.SetCriteria(sdkRule.Criteria)
				patchReq.SetBehaviors(sdkRule.Behaviors)

				updated, err := rc.FirewallClient.UpdateRule(rc.Ctx, firewallId, ruleRef.RuleId, patchReq)
				if err != nil {
					logger.Debug("Error while updating firewall rule", zap.Error(err))
					return err
				}
				fwRuleConf = append(fwRuleConf, contracts.AzionJsonDataFirewallRule{
					Id:   updated.GetId(),
					Name: updated.GetName(),
				})
				msgf := fmt.Sprintf(msg.ManifestUpdateFirewallRule, updated.GetName(), updated.GetId())
				logger.FInfoFlags(rc.Factory.IOStreams.Out, msgf, rc.Factory.Format, rc.Factory.Out)
				*rc.Msgs = append(*rc.Msgs, msgf)
			} else {
				created, err := rc.FirewallClient.CreateRule(rc.Ctx, firewallId, sdkRule)
				if err != nil {
					logger.Debug("Error while creating firewall rule", zap.Error(err))
					return err
				}
				fwRuleConf = append(fwRuleConf, contracts.AzionJsonDataFirewallRule{
					Id:   created.GetId(),
					Name: created.GetName(),
				})
				msgf := fmt.Sprintf(msg.ManifestCreateFirewallRule, created.GetName(), created.GetId())
				logger.FInfoFlags(rc.Factory.IOStreams.Out, msgf, rc.Factory.Format, rc.Factory.Out)
				*rc.Msgs = append(*rc.Msgs, msgf)
			}
		}

		// Always order the firewall rules whenever rules exist, following the
		// order in which they appear in the manifest.
		if len(fwRuleConf) > 0 {
			orderIds := make([]int64, 0, len(fwRuleConf))
			for _, r := range fwRuleConf {
				orderIds = append(orderIds, r.Id)
			}
			if err := rc.FirewallClient.OrderRules(rc.Ctx, firewallId, orderIds); err != nil {
				logger.Debug("Error while ordering firewall rules", zap.Error(err))
				return err
			}
			msgf := fmt.Sprintf(msg.ManifestOrderFirewallRule, firewallId)
			logger.FInfoFlags(rc.Factory.IOStreams.Out, msgf, rc.Factory.Format, rc.Factory.Out)
			*rc.Msgs = append(*rc.Msgs, msgf)
		}

		firewallConf = append(firewallConf, contracts.AzionJsonDataFirewall{
			Id:                firewallId,
			Name:              firewallName,
			Rules:             fwRuleConf,
			FunctionInstances: fwFuncInstConf,
		})
	}

	var deployments []contracts.WorkloadDeployment
	if rc.Manifest != nil {
		deployments = rc.Manifest.WorkloadDeployments
	}
	rc.Conf.Firewalls = append(retainReferencedFirewalls(rc.Conf.Firewalls, firewallConf, deployments), firewallConf...)
	return rc.WriteConfig()
}

func (rc *ResourceContext) ApplyPurge(purges []contracts.PurgeManifest) error {
	for _, purgeObj := range purges {
		err := rc.PurgeClient.PurgeCache(rc.Ctx, purgeObj.Items, purgeObj.Type, *purgeObj.Layer)
		if err != nil {
			logger.Debug("Error while purging domains", zap.Error(err))
			return err
		}
		msgf := fmt.Sprintf(msg.ManifestPurgeSuccess, purgeObj.Type)
		logger.FInfoFlags(rc.Factory.IOStreams.Out, msgf, rc.Factory.Format, rc.Factory.Out)
		*rc.Msgs = append(*rc.Msgs, msgf)
	}
	return nil
}

func (rc *ResourceContext) DeleteOrphanedResources() error {
	return deleteResources(rc.Ctx, rc.Factory, rc.Conf, rc.Msgs)
}

func (rc *ResourceContext) transformBehaviorsRequest(behaviors []contracts.ManifestRuleBehavior) ([]edgesdk.RequestPhaseBehaviorRequest, error) {
	behaviorsRequest := make([]edgesdk.RequestPhaseBehaviorRequest, 0, len(behaviors))
	for _, behavior := range behaviors {
		var withArgs edgesdk.BehaviorArgs
		var withoutArgs edgesdk.BehaviorNoArgs
		var captureMatchGroups edgesdk.BehaviorCapture
		var beh edgesdk.RequestPhaseBehaviorRequest
		switch behavior.Type {
		case "run_function":
			attributesJSON, err := json.Marshal(behavior.Attributes)
			if err != nil {
				return nil, err
			}
			var attributes edgesdk.BehaviorArgsAttributes
			if err := json.Unmarshal(attributesJSON, &attributes); err != nil {
				return nil, err
			}
			withArgs.SetType("run_function")
			if attributes.Value.Int64 != nil {
				withArgs.SetAttributes(attributes)
			} else if attributes.Value.String != nil {
				funcName := *attributes.Value.String
				if _, ok := rc.FunctionIds[funcName]; !ok {
					return nil, msg.ErrorFuncNotFound
				}
				funcToWorkWith := rc.FunctionIds[funcName]
				v := edgesdk.BehaviorArgsAttributesValue{
					Int64: &funcToWorkWith.InstanceID,
				}
				attributes.SetValue(v)
				withArgs.SetAttributes(attributes)
			}
			beh.BehaviorArgs = &withArgs
			behaviorsRequest = append(behaviorsRequest, beh)
		case "set_cache_policy":
			attributesJSON, err := json.Marshal(behavior.Attributes)
			if err != nil {
				return nil, err
			}
			var attributes edgesdk.BehaviorArgsAttributes
			if err := json.Unmarshal(attributesJSON, &attributes); err != nil {
				return nil, err
			}
			withArgs.SetType("set_cache_policy")
			if attributes.Value.Int64 != nil {
				withArgs.SetAttributes(attributes)
			} else if attributes.Value.String != nil {
				cacheName := *attributes.Value.String
				if id := rc.CacheIdsBackup[cacheName]; id > 0 {
					v := edgesdk.BehaviorArgsAttributesValue{
						Int64: &id,
					}
					attributes.SetValue(v)
					withArgs.SetAttributes(attributes)
					delete(rc.CacheIds, cacheName)
				} else {
					logger.Debug("Cache Setting not found", zap.Any("Target", *attributes.Value.String))
					return nil, msg.ErrorCacheNotFound
				}
			}
			beh.BehaviorArgs = &withArgs
			behaviorsRequest = append(behaviorsRequest, beh)
		case "set_connector":
			attributesJSON, err := json.Marshal(behavior.Attributes)
			if err != nil {
				return nil, err
			}
			var attributes edgesdk.BehaviorArgsAttributes
			if err := json.Unmarshal(attributesJSON, &attributes); err != nil {
				return nil, err
			}
			withArgs.SetType("set_connector")
			if attributes.Value.Int64 != nil {
				withArgs.SetAttributes(attributes)
			} else if attributes.Value.String != nil {
				connectorName := *attributes.Value.String
				if id := rc.ConnectorIds[connectorName]; id > 0 {
					v := edgesdk.BehaviorArgsAttributesValue{
						Int64: &id,
					}
					attributes.SetValue(v)
					withArgs.SetAttributes(attributes)
				} else {
					logger.Debug("Connector not found", zap.Any("Target", connectorName))
					return nil, msg.ErrorConnectorNotFound
				}
			}
			beh.BehaviorArgs = &withArgs
			behaviorsRequest = append(behaviorsRequest, beh)
		case "capture_match_groups":
			attributesJSON, err := json.Marshal(behavior.Attributes)
			if err != nil {
				return nil, err
			}
			var attributes edgesdk.BehaviorCaptureMatchGroupsAttributes
			if err := json.Unmarshal(attributesJSON, &attributes); err != nil {
				return nil, err
			}
			captureMatchGroups.SetType("capture_match_groups")
			captureMatchGroups.SetAttributes(attributes)
			beh.BehaviorCapture = &captureMatchGroups
			behaviorsRequest = append(behaviorsRequest, beh)
		case "redirect_to_301", "redirect_to_302", "filter_request_cookie", "rewrite_request", "add_request_header", "filter_request_header", "add_request_cookie":
			attributesJSON, err := json.Marshal(behavior.Attributes)
			if err != nil {
				return nil, err
			}
			var attributes edgesdk.BehaviorArgsAttributes
			if err := json.Unmarshal(attributesJSON, &attributes); err != nil {
				return nil, err
			}
			withArgs.SetType(behavior.Type)
			withArgs.SetAttributes(attributes)
			beh.BehaviorArgs = &withArgs
			behaviorsRequest = append(behaviorsRequest, beh)
		default:
			withoutArgs.SetType(behavior.Type)
			beh.BehaviorNoArgs = &withoutArgs
			behaviorsRequest = append(behaviorsRequest, beh)
		}
	}

	return behaviorsRequest, nil
}

func (rc *ResourceContext) transformBehaviorsResponse(behaviors []contracts.ManifestRuleBehavior) ([]edgesdk.ResponsePhaseBehaviorRequest, error) {
	behaviorsResponse := make([]edgesdk.ResponsePhaseBehaviorRequest, 0, len(behaviors))

	for _, behavior := range behaviors {
		var withArgs edgesdk.BehaviorArgs
		var withoutArgs edgesdk.BehaviorNoArgs
		var captureMatchGroups edgesdk.BehaviorCapture
		var beh edgesdk.ResponsePhaseBehaviorRequest

		switch behavior.Type {
		case "capture_match_groups":
			attributesJSON, err := json.Marshal(behavior.Attributes)
			if err != nil {
				return nil, err
			}
			var attributes edgesdk.BehaviorCaptureMatchGroupsAttributes
			if err := json.Unmarshal(attributesJSON, &attributes); err != nil {
				return nil, err
			}
			captureMatchGroups.SetType("capture_match_groups")
			captureMatchGroups.SetAttributes(attributes)
			beh.BehaviorCapture = &captureMatchGroups
			behaviorsResponse = append(behaviorsResponse, beh)
		case "enable_gzip", "deliver":
			withoutArgs.SetType(behavior.Type)
			beh.BehaviorNoArgs = &withoutArgs
			behaviorsResponse = append(behaviorsResponse, beh)
		default:
			attributesJSON, err := json.Marshal(behavior.Attributes)
			if err != nil {
				return nil, err
			}
			var attributes edgesdk.BehaviorArgsAttributes
			if err := json.Unmarshal(attributesJSON, &attributes); err != nil {
				return nil, err
			}
			withArgs.SetType(behavior.Type)
			withArgs.SetAttributes(attributes)
			beh.BehaviorArgs = &withArgs
			behaviorsResponse = append(behaviorsResponse, beh)
		}
	}

	return behaviorsResponse, nil
}

func (rc *ResourceContext) ApplyStorage(storages []contracts.StorageManifest) error {
	if len(storages) == 0 {
		return nil
	}

	logger.Debug("Applying storage buckets")

	for _, storage := range storages {
		// Check if bucket already exists in config (by checking if Bucket field is set)
		if rc.Conf.Bucket != "" {
			// Bucket already exists, update it if needed
			logger.Debug("Bucket already exists, updating", zap.String("name", storage.Name))
			if storage.WorkloadsAccess != "" {
				err := rc.StorageClient.UpdateBucket(rc.Ctx, storage.Name, storage.WorkloadsAccess)
				if err != nil {
					return err
				}
			}
			msgf := fmt.Sprintf(msg.ManifestUpdateStorage, storage.Name)
			logger.FInfoFlags(rc.Factory.IOStreams.Out, msgf, rc.Factory.Format, rc.Factory.Out)
			*rc.Msgs = append(*rc.Msgs, msgf)
		} else {
			// Create new bucket
			logger.Debug("Creating bucket", zap.String("name", storage.Name))
			request := apiStorage.RequestBucket{
				BucketCreateRequest: storagesdk.BucketCreateRequest{
					Name:            storage.Name,
					WorkloadsAccess: storage.WorkloadsAccess,
				},
			}
			err := rc.StorageClient.CreateBucket(rc.Ctx, request)
			if err != nil {
				return err
			}
			rc.Conf.Bucket = storage.Name
			msgf := fmt.Sprintf(msg.ManifestCreateStorage, storage.Name)
			logger.FInfoFlags(rc.Factory.IOStreams.Out, msgf, rc.Factory.Format, rc.Factory.Out)
			*rc.Msgs = append(*rc.Msgs, msgf)
		}
	}

	return rc.WriteConfig()
}
