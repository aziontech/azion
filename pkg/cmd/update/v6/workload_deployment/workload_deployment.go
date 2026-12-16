package workloaddeployment

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"

	"github.com/MakeNowJust/heredoc"
	msg "github.com/aziontech/azion-cli/messages/update/workload_deployment"
	"github.com/aziontech/azion-cli/pkg/cmdutil"
	"github.com/aziontech/azion-cli/pkg/logger"
	"github.com/aziontech/azion-cli/pkg/output"
	"github.com/aziontech/azion-cli/pkg/registry"
	"github.com/aziontech/azion-cli/utils"
	sdk "github.com/aziontech/azionapi-v6-go-sdk/azion-api"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	"go.uber.org/zap"
)

// strategyType is the only deployment strategy the API offers, so there is
// no --strategy-type flag as in v4.
const strategyType = "default"

// Fields are the v4 command's, without --strategy-type (see strategyType),
// and with the strategy's IDs named as in create: --application-id,
// --firewall-id and --custom-page.
type Fields struct {
	WorkloadID    int64
	DeploymentID  int64
	Name          string
	Active        string
	Current       string
	ApplicationID int64
	FirewallID    int64
	CustomPageID  int64
	InPath        string
}

// askInput prompts for a missing input; tests replace it.
var askInput = utils.AskInput

func NewCmd(f *cmdutil.Factory) *cobra.Command {
	fields := &Fields{}

	cmd := &cobra.Command{
		Use:           msg.Usage,
		Short:         msg.ShortDescription,
		Long:          msg.LongDescription,
		SilenceUsage:  true,
		SilenceErrors: true,
		Example: heredoc.Doc(`
		$ azion update workload-deployment --workload-id 1234 --deployment-id 5678 --name 'Hello'
		$ azion update workload-deployment --workload-id 1234 --deployment-id 5678 --active true --current true
		$ azion update workload-deployment --workload-id 1234 --deployment-id 5678 --application-id 56 --firewall-id 78
		$ azion update workload-deployment --workload-id 1234 --file "update.json"
        `),
		RunE: func(cmd *cobra.Command, args []string) error {
			if !returnAnyField(cmd) {
				return msg.ErrorNoFieldInformed
			}

			hasDeploymentID := cmd.Flags().Changed("deployment-id")
			request := sdk.PatchedWorkloadDeploymentRequest{}

			if cmd.Flags().Changed("file") {
				fileID := utils.FileID{}
				err := utils.FlagFileUnmarshalJSONWithExtras(fields.InPath, &request, &fileID)
				if err != nil {
					logger.Debug("Error while parsing <"+fields.InPath+"> file", zap.Error(err))
					return utils.ErrorUnmarshalReader
				}

				// --file counted as a field above; a file with no setting
				// (only an "id", or nothing) must not send an empty PATCH.
				body, err := json.Marshal(request)
				if err != nil {
					return err
				}
				if string(body) == "{}" {
					return msg.ErrorNoFieldInformed
				}

				// The ID flag takes precedence over the "id" in the file,
				// which is the Workload Deployment's.
				if !hasDeploymentID && fileID.ID != nil {
					fields.DeploymentID = *fileID.ID
					hasDeploymentID = true
				}
			}

			if !cmd.Flags().Changed("workload-id") {
				id, err := askID(msg.AskInputWorkloadID, msg.ErrorConvertWorkloadId)
				if err != nil {
					return err
				}
				fields.WorkloadID = id
			}

			if !hasDeploymentID {
				id, err := askID(msg.AskInputDeploymentID, msg.ErrorConvertDeploymentId)
				if err != nil {
					return err
				}
				fields.DeploymentID = id
			}

			client := registry.WorkloadsV6(f)
			ctx := context.Background()

			if !cmd.Flags().Changed("file") {
				err := updateRequestFromFlags(cmd, fields, &request)
				if err != nil {
					return err
				}

				// The strategy is sent whole, and the API requires its
				// Application: the settings not given are kept as they are.
				if strategyChanged(cmd) {
					current, err := client.GetDeployment(ctx, fields.WorkloadID, fields.DeploymentID)
					if err != nil {
						return fmt.Errorf(msg.ErrorUpdate.Error(), err)
					}
					request.SetStrategy(strategyFromFlags(cmd, fields, current))
				}
			}

			response, err := client.PartialUpdateDeployment(ctx, fields.WorkloadID, fields.DeploymentID, request)
			if err != nil {
				return fmt.Errorf(msg.ErrorUpdate.Error(), err)
			}

			updateOut := output.GeneralOutput{
				Msg:   fmt.Sprintf(msg.OutputSuccess, response.GetId()),
				Out:   f.IOStreams.Out,
				Flags: f.Flags,
			}
			return output.Print(&updateOut)
		},
	}

	flags := cmd.Flags()
	addFlags(flags, fields)

	return cmd
}

// updateRequestFromFlags sets only the settings whose flag was given, apart
// from the strategy (see strategyFromFlags).
func updateRequestFromFlags(cmd *cobra.Command, fields *Fields, request *sdk.PatchedWorkloadDeploymentRequest) error {
	if cmd.Flags().Changed("name") {
		request.SetName(fields.Name)
	}

	if cmd.Flags().Changed("active") {
		active, err := strconv.ParseBool(fields.Active)
		if err != nil {
			logger.Debug("Error while parsing <"+fields.Active+"> ", zap.Error(err))
			return utils.ErrorConvertingStringToBool
		}
		request.SetActive(active)
	}

	if cmd.Flags().Changed("current") {
		current, err := strconv.ParseBool(fields.Current)
		if err != nil {
			logger.Debug("Error while parsing <"+fields.Current+"> ", zap.Error(err))
			return utils.ErrorConvertingStringToBool
		}
		request.SetCurrent(current)
	}

	return nil
}

// strategyFromFlags is the Workload Deployment's current strategy with the
// IDs whose flag was given replaced.
func strategyFromFlags(cmd *cobra.Command, fields *Fields, current sdk.WorkloadDeployment) sdk.DeploymentStrategyDefaultDeploymentStrategyRequest {
	attrs := current.GetStrategy().Attributes
	attributes := sdk.DefaultDeploymentStrategyAttrsRequest{
		Application: attrs.GetApplication(),
		Firewall:    attrs.Firewall,
		CustomPage:  attrs.CustomPage,
	}

	if cmd.Flags().Changed("application-id") {
		attributes.SetApplication(fields.ApplicationID)
	}
	if cmd.Flags().Changed("firewall-id") {
		attributes.SetFirewall(fields.FirewallID)
	}
	if cmd.Flags().Changed("custom-page") {
		attributes.SetCustomPage(fields.CustomPageID)
	}

	return sdk.DeploymentStrategyDefaultDeploymentStrategyRequest{Type: strategyType, Attributes: attributes}
}

func strategyChanged(cmd *cobra.Command) bool {
	return cmd.Flags().Changed("application-id") ||
		cmd.Flags().Changed("firewall-id") ||
		cmd.Flags().Changed("custom-page")
}

// askID asks for an ID whose flag was not given.
func askID(prompt string, invalid error) (int64, error) {
	answer, err := askInput(prompt)
	if err != nil {
		logger.Debug("Error while parsing answer", zap.Error(err))
		return 0, utils.ErrorParseResponse
	}

	num, err := strconv.ParseInt(answer, 10, 64)
	if err != nil {
		logger.Debug("Error while converting answer to int64", zap.Error(err))
		return 0, invalid
	}
	return num, nil
}

func returnAnyField(cmd *cobra.Command) bool {
	anyFlagChanged := false
	// Only the settings count: global flags such as --format are inherited
	// into cmd.Flags() and must not let an empty PATCH through.
	cmd.Flags().Visit(func(flag *pflag.Flag) {
		switch flag.Name {
		case "name", "active", "current", "application-id", "firewall-id", "custom-page", "file":
			anyFlagChanged = true
		}
	})
	return anyFlagChanged
}

func addFlags(flags *pflag.FlagSet, fields *Fields) {
	flags.Int64Var(&fields.WorkloadID, "workload-id", 0, msg.FlagWorkloadID)
	flags.Int64Var(&fields.DeploymentID, "deployment-id", 0, msg.FlagDeploymentID)
	flags.StringVar(&fields.Name, "name", "", msg.FlagName)
	flags.StringVar(&fields.Active, "active", "", msg.FlagIsActive)
	flags.StringVar(&fields.Current, "current", "", msg.FlagIsCurrent)
	flags.Int64Var(&fields.ApplicationID, "application-id", 0, msg.FlagApplicationID)
	flags.Int64Var(&fields.FirewallID, "firewall-id", 0, msg.FlagFirewallID)
	flags.Int64Var(&fields.CustomPageID, "custom-page", 0, msg.FlagCustomPageID)
	flags.StringVar(&fields.InPath, "file", "", msg.FlagFile)
	flags.BoolP("help", "h", false, msg.HelpFlag)
}
