package delete

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"strings"

	"github.com/MakeNowJust/heredoc"
	msg "github.com/aziontech/azion-cli/messages/config/delete"
	"github.com/aziontech/azion-cli/pkg/cmdutil"
	"github.com/aziontech/azion-cli/pkg/contracts"
	"github.com/aziontech/azion-cli/pkg/iostreams"
	"github.com/aziontech/azion-cli/pkg/logger"
	"github.com/aziontech/azion-cli/pkg/output"
	"github.com/aziontech/azion-cli/pkg/registry"
	"github.com/aziontech/azion-cli/utils"
	"github.com/spf13/cobra"
	"go.uber.org/zap"
)

func isNotFoundError(err error) bool {
	return errors.Is(err, utils.ErrorNotFound404)
}

type DeleteCmd struct {
	Io         *iostreams.IOStreams
	f          *cmdutil.Factory
	GetAzion   func(confPath string) (*contracts.AzionApplicationOptions, error)
	AskInput   func(string) (string, error)
	WriteFile  func(filename string, data []byte, perm fs.FileMode) error
	GetWorkDir func() (string, error)
}

type Fields struct {
	ConfigDir string
	Force     bool
}

func NewDeleteCmd(f *cmdutil.Factory) *DeleteCmd {
	return &DeleteCmd{
		Io:         f.IOStreams,
		f:          f,
		GetAzion:   utils.GetAzionJsonContent,
		AskInput:   utils.AskInput,
		WriteFile:  os.WriteFile,
		GetWorkDir: os.Getwd,
	}
}

func NewCobraCmd(delete *DeleteCmd) *cobra.Command {
	fields := &Fields{}

	cmd := &cobra.Command{
		Use:           msg.Usage,
		Short:         msg.ShortDescription,
		Long:          msg.LongDescription,
		SilenceUsage:  true,
		SilenceErrors: true,
		Example: heredoc.Doc(`
		$ azion config delete
		$ azion config delete --force
		$ azion config delete --config-dir ./my-project
        `),
		RunE: func(cmd *cobra.Command, args []string) error {
			return delete.Run(fields)
		},
	}

	cmd.Flags().StringVar(&fields.ConfigDir, "config-dir", ".", msg.FlagConfigDir)
	cmd.Flags().BoolVar(&fields.Force, "force", false, msg.FlagForce)
	cmd.Flags().BoolP("help", "h", false, msg.FlagHelp)

	return cmd
}

func NewCmd(f *cmdutil.Factory) *cobra.Command {
	return NewCobraCmd(NewDeleteCmd(f))
}

func (del *DeleteCmd) Run(fields *Fields) error {
	ctx := context.Background()
	logger.Debug("Running config delete command")

	azionJson, err := del.GetAzion(fields.ConfigDir)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return msg.ErrorMissingAzionJson
		}
		return err
	}

	if azionJson.Application.ID == 0 && len(azionJson.Firewalls) == 0 && len(azionJson.Function) == 0 && azionJson.Workloads.Id == 0 && len(azionJson.WAFs) == 0 && azionJson.Bucket == "" && len(azionJson.Connectors) == 0 {
		logger.FInfo(del.Io.Out, "No resources found in azion.json to delete\n")
		return nil
	}

	if !fields.Force {
		answer, err := del.AskInput(msg.ConfirmDeletion)
		if err != nil {
			return err
		}
		if strings.ToLower(answer) != "y" && strings.ToLower(answer) != "yes" {
			logger.FInfo(del.Io.Out, msg.DeletionAborted)
			return nil
		}
	}

	logger.FInfo(del.Io.Out, msg.DeletingResources)

	clientApp := registry.Applications(del.f)
	clientFunc := registry.Function(del.f)
	clientWorkload := registry.Workloads(del.f)
	clientFirewall := registry.Firewall(del.f)
	clientRulesEngine := registry.RulesEngine(del.f)
	clientCacheSetting := registry.CacheSettings(del.f)
	clientFuncInstance := registry.FunctionInstance(del.f)
	clientFwRules := registry.FirewallRules(del.f)
	clientConnector := registry.Connector(del.f)
	clientStorage := registry.Storage(del.f)
	clientWAF := registry.WAF(del.f)

	var errs []string
	successCount := 0
	failCount := 0

	// What could not be deleted stays in azion.json, so that running the
	// command again can still find it.
	remaining := &contracts.AzionApplicationOptions{}

	// The Workload goes first: it points at the Application and the Firewalls,
	// which cannot be deleted while it does.
	workloadRemains := false
	if azionJson.Workloads.Id != 0 {
		logger.FInfo(del.Io.Out, fmt.Sprintf(msg.DeletingWorkload, azionJson.Workloads.Name, azionJson.Workloads.Id))
		err := clientWorkload.Delete(ctx, azionJson.Workloads.Id)
		if err != nil && !isNotFoundError(err) {
			errs = append(errs, fmt.Sprintf("Failed to delete Workload '%s' (ID: %d): %v", azionJson.Workloads.Name, azionJson.Workloads.Id, err))
			logger.FInfo(del.Io.Out, fmt.Sprintf("Failed to delete Workload '%s': %v\n", azionJson.Workloads.Name, err))
			failCount++
			remaining.Workloads = azionJson.Workloads
			workloadRemains = true
		} else {
			successCount++
		}
	}

	// A Workload that is still there keeps serving from its Application and
	// Firewalls, so they are left whole rather than stripped of their rules.
	deleteApplication := azionJson.Application.ID != 0
	firewalls := azionJson.Firewalls
	if workloadRemains {
		if deleteApplication {
			errs = append(errs, fmt.Sprintf(msg.SkippedApplication, azionJson.Application.Name, azionJson.Application.ID))
			logger.FInfo(del.Io.Out, fmt.Sprintf(msg.SkippedApplication+"\n", azionJson.Application.Name, azionJson.Application.ID))
			remaining.Application = azionJson.Application
			deleteApplication = false
		}
		for _, fw := range firewalls {
			errs = append(errs, fmt.Sprintf(msg.SkippedFirewall, fw.Name, fw.Id))
			logger.FInfo(del.Io.Out, fmt.Sprintf(msg.SkippedFirewall+"\n", fw.Name, fw.Id))
		}
		remaining.Firewalls = firewalls
		firewalls = nil
	}

	if deleteApplication {
		listOpts := &contracts.ListOptions{PageSize: 100}
		for {
			requestRules, err := clientApp.ListRulesEngineRequest(ctx, listOpts, azionJson.Application.ID)
			if err != nil {
				if isNotFoundError(err) {
					logger.Debug("Application not found, skipping request phase rules deletion", zap.Int64("applicationID", azionJson.Application.ID))
					break
				}
				errs = append(errs, fmt.Sprintf("Failed to list request phase rules for application %d: %v", azionJson.Application.ID, err))
				break
			}
			if requestRules == nil || len(requestRules.Results) == 0 {
				break
			}
			for _, rule := range requestRules.Results {
				ruleName := rule.GetName()
				ruleId := rule.GetId()
				logger.FInfo(del.Io.Out, fmt.Sprintf(msg.DeletingRulesEngineApp, ruleName, ruleId))
				err := clientRulesEngine.DeleteRequest(ctx, azionJson.Application.ID, ruleId)
				if err != nil {
					errs = append(errs, fmt.Sprintf("Failed to delete Rules Engine rule '%s' (ID: %d): %v", ruleName, ruleId, err))
					logger.FInfo(del.Io.Out, fmt.Sprintf("Failed to delete Rules Engine rule '%s': %v\n", ruleName, err))
					failCount++
				} else {
					successCount++
				}
			}
			if requestRules.Results == nil || len(requestRules.Results) < int(listOpts.PageSize) {
				break
			}
			listOpts.Page++
		}

		listOpts = &contracts.ListOptions{PageSize: 100}
		for {
			responseRules, err := clientApp.ListRulesEngineResponse(ctx, listOpts, azionJson.Application.ID)
			if err != nil {
				if isNotFoundError(err) {
					logger.Debug("Application not found, skipping response phase rules deletion", zap.Int64("applicationID", azionJson.Application.ID))
					break
				}
				errs = append(errs, fmt.Sprintf("Failed to list response phase rules for application %d: %v", azionJson.Application.ID, err))
				break
			}
			if responseRules == nil || len(responseRules.Results) == 0 {
				break
			}
			for _, rule := range responseRules.Results {
				ruleName := rule.GetName()
				ruleId := rule.GetId()
				logger.FInfo(del.Io.Out, fmt.Sprintf(msg.DeletingRulesEngineApp, ruleName, ruleId))
				err := clientRulesEngine.DeleteResponse(ctx, azionJson.Application.ID, ruleId)
				if err != nil {
					errs = append(errs, fmt.Sprintf("Failed to delete Rules Engine rule '%s' (ID: %d): %v", ruleName, ruleId, err))
					logger.FInfo(del.Io.Out, fmt.Sprintf("Failed to delete Rules Engine rule '%s': %v\n", ruleName, err))
					failCount++
				} else {
					successCount++
				}
			}
			if responseRules.Results == nil || len(responseRules.Results) < int(listOpts.PageSize) {
				break
			}
			listOpts.Page++
		}
	}

	if len(firewalls) > 0 {
		for _, fw := range firewalls {
			listOpts := &contracts.ListOptions{PageSize: 100}
			for {
				fwRules, err := clientFwRules.List(ctx, listOpts, fw.Id)
				if err != nil {
					if isNotFoundError(err) {
						logger.Debug("Firewall not found, skipping firewall rules deletion", zap.Int64("firewallID", fw.Id))
						break
					}
					errs = append(errs, fmt.Sprintf("Failed to list rules for firewall %d: %v", fw.Id, err))
					break
				}
				if fwRules == nil || len(fwRules.Results) == 0 {
					break
				}
				for _, rule := range fwRules.Results {
					ruleName := rule.GetName()
					ruleId := rule.GetId()
					logger.FInfo(del.Io.Out, fmt.Sprintf(msg.DeletingRulesEngineFw, ruleName, ruleId, fw.Id))
					err := clientFwRules.Delete(ctx, fw.Id, ruleId)
					if err != nil {
						errs = append(errs, fmt.Sprintf("Failed to delete Firewall rule '%s' (ID: %d) from firewall %d: %v", ruleName, ruleId, fw.Id, err))
						logger.FInfo(del.Io.Out, fmt.Sprintf("Failed to delete Firewall rule '%s': %v\n", ruleName, err))
						failCount++
					} else {
						successCount++
					}
				}
				if fwRules.Results == nil || len(fwRules.Results) < int(listOpts.PageSize) {
					break
				}
				listOpts.Page++
			}
		}
	}

	// The Function Instances that are gone, so that a Function kept in
	// azion.json does not keep pointing at one of them.
	deletedInstances := make(map[int64]bool)
	if deleteApplication {
		listOpts := &contracts.ListOptions{PageSize: 100}
		for {
			funcInstances, err := clientApp.EdgeFuncInstancesList(ctx, listOpts, azionJson.Application.ID)
			if err != nil {
				if isNotFoundError(err) {
					logger.Debug("Application not found, skipping function instances deletion", zap.Int64("applicationID", azionJson.Application.ID))
					break
				}
				errs = append(errs, fmt.Sprintf("Failed to list function instances for application %d: %v", azionJson.Application.ID, err))
				break
			}
			if funcInstances == nil || len(funcInstances.Results) == 0 {
				break
			}
			for _, fn := range funcInstances.Results {
				fnName := fn.GetName()
				fnId := fn.GetId()
				logger.FInfo(del.Io.Out, fmt.Sprintf(msg.DeletingFuncInstanceApp, fnName, fnId))
				err := clientFuncInstance.Delete(ctx, azionJson.Application.ID, fnId)
				if err != nil && !isNotFoundError(err) {
					errs = append(errs, fmt.Sprintf("Failed to delete Function Instance '%s' (ID: %d): %v", fnName, fnId, err))
					logger.FInfo(del.Io.Out, fmt.Sprintf("Failed to delete Function Instance '%s': %v\n", fnName, err))
					failCount++
				} else {
					deletedInstances[fnId] = true
					successCount++
				}
			}
			if funcInstances.Results == nil || len(funcInstances.Results) < int(listOpts.PageSize) {
				break
			}
			listOpts.Page++
		}
	}

	if deleteApplication {
		listOpts := &contracts.ListOptions{PageSize: 100}
		for {
			cacheSettings, err := clientCacheSetting.List(ctx, listOpts, azionJson.Application.ID)
			if err != nil {
				if isNotFoundError(err) {
					logger.Debug("Application not found, skipping cache settings deletion", zap.Int64("applicationID", azionJson.Application.ID))
					break
				}
				errs = append(errs, fmt.Sprintf("Failed to list cache settings for application %d: %v", azionJson.Application.ID, err))
				break
			}
			if cacheSettings == nil {
				break
			}
			results := cacheSettings.GetResults()
			if len(results) == 0 {
				break
			}
			for _, cs := range results {
				csName := cs.GetName()
				csId := cs.GetId()
				logger.FInfo(del.Io.Out, fmt.Sprintf(msg.DeletingCacheSetting, csName, csId))
				_, err := clientCacheSetting.Delete(ctx, azionJson.Application.ID, csId)
				if err != nil {
					errs = append(errs, fmt.Sprintf("Failed to delete Cache Setting '%s' (ID: %d): %v", csName, csId, err))
					logger.FInfo(del.Io.Out, fmt.Sprintf("Failed to delete Cache Setting '%s': %v\n", csName, err))
					failCount++
				} else {
					successCount++
				}
			}
			if len(results) < int(listOpts.PageSize) {
				break
			}
			listOpts.Page++
		}
	}

	if deleteApplication {
		logger.FInfo(del.Io.Out, fmt.Sprintf(msg.DeletingApplication, azionJson.Application.Name, azionJson.Application.ID))
		err := clientApp.Delete(ctx, azionJson.Application.ID)
		if err != nil && !isNotFoundError(err) {
			errs = append(errs, fmt.Sprintf("Failed to delete Application '%s' (ID: %d): %v", azionJson.Application.Name, azionJson.Application.ID, err))
			logger.FInfo(del.Io.Out, fmt.Sprintf("Failed to delete Application '%s': %v\n", azionJson.Application.Name, err))
			failCount++
			remaining.Application = azionJson.Application
		} else {
			successCount++
		}
	}

	if len(firewalls) > 0 {
		for _, fw := range firewalls {
			logger.FInfo(del.Io.Out, fmt.Sprintf(msg.DeletingFirewall, fw.Name, fw.Id))
			err := clientFirewall.Delete(ctx, fw.Id)
			if err != nil && !isNotFoundError(err) {
				errs = append(errs, fmt.Sprintf("Failed to delete Firewall '%s' (ID: %d): %v", fw.Name, fw.Id, err))
				logger.FInfo(del.Io.Out, fmt.Sprintf("Failed to delete Firewall '%s': %v\n", fw.Name, err))
				failCount++
				remaining.Firewalls = append(remaining.Firewalls, fw)
			} else {
				successCount++
			}
		}
	}

	if len(azionJson.Function) > 0 {
		// azion.json can list one Function several times, once per instance:
		// it is deleted once, and the outcome holds for every entry.
		applicationGone := azionJson.Application.ID != 0 && remaining.Application.ID == 0
		failedByID := make(map[int64]bool)
		for _, fn := range azionJson.Function {
			if fn.ID == 0 {
				continue
			}
			failed, attempted := failedByID[fn.ID]
			if !attempted {
				logger.FInfo(del.Io.Out, fmt.Sprintf(msg.DeletingFunction, fn.Name, fn.ID))
				err := clientFunc.Delete(ctx, fn.ID)
				failed = err != nil && !isNotFoundError(err)
				failedByID[fn.ID] = failed
				if failed {
					errs = append(errs, fmt.Sprintf("Failed to delete Function '%s' (ID: %d): %v", fn.Name, fn.ID, err))
					logger.FInfo(del.Io.Out, fmt.Sprintf("Failed to delete Function '%s': %v\n", fn.Name, err))
					failCount++
				} else {
					successCount++
				}
			}
			if failed {
				// The instance went with its Application, or on its own.
				if applicationGone || deletedInstances[fn.InstanceID] {
					fn.InstanceID, fn.InstanceName = 0, ""
				}
				remaining.Function = append(remaining.Function, fn)
			}
		}
	}

	if len(azionJson.Connectors) > 0 {
		for _, conn := range azionJson.Connectors {
			if conn.Id != 0 {
				logger.FInfo(del.Io.Out, fmt.Sprintf(msg.DeletingConnector, conn.Name, conn.Id))
				err := clientConnector.Delete(ctx, conn.Id)
				if err != nil && !isNotFoundError(err) {
					errs = append(errs, fmt.Sprintf("Failed to delete Connector '%s' (ID: %d): %v", conn.Name, conn.Id, err))
					logger.FInfo(del.Io.Out, fmt.Sprintf("Failed to delete Connector '%s': %v\n", conn.Name, err))
					failCount++
					remaining.Connectors = append(remaining.Connectors, conn)
				} else {
					successCount++
				}
			}
		}
	}

	// After the Connectors: a Storage Connector points at the bucket, which
	// cannot be deleted while it does.
	if azionJson.Bucket != "" {
		logger.FInfo(del.Io.Out, fmt.Sprintf(msg.DeletingBucket, azionJson.Bucket))
		err := clientStorage.DeleteBucket(ctx, azionJson.Bucket)
		if err != nil && !isNotFoundError(err) {
			errs = append(errs, fmt.Sprintf("Failed to delete Storage Bucket '%s': %v", azionJson.Bucket, err))
			logger.FInfo(del.Io.Out, fmt.Sprintf("Failed to delete Storage Bucket '%s': %v\n", azionJson.Bucket, err))
			failCount++
			remaining.Bucket = azionJson.Bucket
		} else {
			successCount++
		}
	}

	// After the Firewalls, whose set_waf rules hold a reference to these.
	for _, waf := range azionJson.WAFs {
		if waf.Id <= 0 {
			continue
		}
		logger.FInfo(del.Io.Out, fmt.Sprintf(msg.DeletingWAF, waf.Name, waf.Id))
		err := clientWAF.Delete(ctx, waf.Id)
		if err != nil && !isNotFoundError(err) {
			errs = append(errs, fmt.Sprintf("Failed to delete WAF '%s' (ID: %d): %v", waf.Name, waf.Id, err))
			logger.FInfo(del.Io.Out, fmt.Sprintf("Failed to delete WAF '%s': %v\n", waf.Name, err))
			failCount++
			remaining.WAFs = append(remaining.WAFs, waf)
		} else {
			successCount++
		}
	}

	logger.FInfo(del.Io.Out, msg.ResettingConfig)
	err = del.resetAzionJson(fields.ConfigDir, remaining)
	if err != nil {
		errs = append(errs, fmt.Sprintf("Failed to reset azion.json: %v", err))
		logger.FInfo(del.Io.Out, fmt.Sprintf("Failed to reset azion.json: %v\n", err))
		failCount++
	} else if len(errs) > 0 {
		logger.FInfo(del.Io.Out, msg.ConfigResetKeptFailed)
	} else {
		logger.FInfo(del.Io.Out, msg.ConfigResetSuccess)
	}

	logger.FInfo(del.Io.Out, msg.DeletionSummary)
	logger.FInfo(del.Io.Out, fmt.Sprintf(msg.ResourcesDeleted, successCount))
	logger.FInfo(del.Io.Out, fmt.Sprintf(msg.ResourcesFailed, failCount))

	if len(errs) > 0 {
		logger.FInfo(del.Io.Out, msg.ErrorsDuringDeletion)
		for _, e := range errs {
			logger.FInfo(del.Io.Out, fmt.Sprintf("  - %s\n", e))
		}
		return fmt.Errorf(msg.ErrorPartialDeletion.Error(), len(errs))
	}

	deleteOut := output.GeneralOutput{
		Msg:   msg.DeleteSuccess,
		Out:   del.Io.Out,
		Flags: del.f.Flags,
	}
	return output.Print(&deleteOut)
}

// resetAzionJson empties azion.json, keeping only the resources given: the
// ones that could not be deleted.
func (del *DeleteCmd) resetAzionJson(configDir string, remaining *contracts.AzionApplicationOptions) error {
	wd, err := del.GetWorkDir()
	if err != nil {
		return err
	}

	var configPath string
	if path.IsAbs(configDir) {
		configPath = path.Join(configDir, "azion.json")
	} else {
		configPath = path.Join(wd, configDir, "azion.json")
	}

	data, err := json.MarshalIndent(remaining, "", "  ")
	if err != nil {
		logger.Debug("Error marshaling azion.json", zap.Error(err))
		return err
	}

	if err := del.WriteFile(configPath, data, 0644); err != nil {
		logger.Debug("Error creating config file", zap.Error(err))
		return err
	}

	return nil
}
