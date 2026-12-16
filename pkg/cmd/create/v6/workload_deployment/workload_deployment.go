package workloaddeployment

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/MakeNowJust/heredoc"
	msg "github.com/aziontech/azion-cli/messages/create/workload_deployment"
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

const example = `
        $ azion create workload-deployment --workload-id 1234 --name mydeployment --application-id 56
        $ azion create workload-deployment --workload-id 1234 --name mydeployment --application-id 56 --firewall-id 78 --custom-page 90
        $ azion create workload-deployment --workload-id 1234 --name mydeployment --application-id 56 --active true --current true
        $ azion create workload-deployment --workload-id 1234 --file "create.json"
        `

// strategyType is the only deployment strategy the API offers, so there is
// no --strategy-type flag as in v4; --file still sends whatever it holds.
const strategyType = "default"

// Fields are the v4 command's, without --strategy-type (see strategyType).
// The Workload ID is not part of the request body: it is a flag, or asked
// for, also with --file.
type Fields struct {
	WorkloadID    string
	Name          string
	ApplicationID string
	FirewallID    int64
	CustomPageID  int64
	Active        string
	Current       string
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
		Example:       heredoc.Doc(example),
		RunE: func(cmd *cobra.Command, args []string) error {
			request := sdk.WorkloadDeploymentRequest{}

			if cmd.Flags().Changed("file") {
				err := utils.FlagFileUnmarshalJSON(fields.InPath, &request)
				if err != nil {
					logger.Debug("Error while parsing <"+fields.InPath+"> file", zap.Error(err))
					return utils.ErrorUnmarshalReader
				}
			}

			workloadID, err := askID(fields.WorkloadID, msg.AskInputWorkloadID, msg.ErrorConvertWorkloadID)
			if err != nil {
				return err
			}

			if !cmd.Flags().Changed("file") {
				err := createRequestFromFlags(cmd, fields, &request)
				if err != nil {
					return err
				}
			}

			response, err := registry.WorkloadsV6(f).CreateDeployment(context.Background(), workloadID, request)
			if err != nil {
				return fmt.Errorf(msg.ErrorCreateWorkloadDeployment.Error(), err)
			}

			creatOut := output.GeneralOutput{
				Msg:   fmt.Sprintf(msg.OutputSuccess, response.GetId()),
				Out:   f.IOStreams.Out,
				Flags: f.Flags,
			}
			return output.Print(&creatOut)
		},
	}

	flags := cmd.Flags()
	addFlags(flags, fields)

	return cmd
}

func createRequestFromFlags(cmd *cobra.Command, fields *Fields, request *sdk.WorkloadDeploymentRequest) error {
	if utils.IsEmpty(fields.Name) {
		answer, err := askInput(msg.AskInputName)
		if err != nil {
			logger.Debug("Error while parsing answer", zap.Error(err))
			return utils.ErrorParseResponse
		}

		fields.Name = answer
	}

	if utils.IsEmpty(fields.Name) {
		return msg.ErrorMandatoryCreateFlags
	}

	request.SetName(fields.Name)

	applicationID, err := askID(fields.ApplicationID, msg.AskInputApplicationID, msg.ErrorConvertApplicationID)
	if err != nil {
		return err
	}

	attributes := sdk.DefaultDeploymentStrategyAttrsRequest{Application: applicationID}
	// Without the flags nothing is sent: the Workload Deployment has no
	// Firewall and no Custom Page.
	if cmd.Flags().Changed("firewall-id") {
		attributes.SetFirewall(fields.FirewallID)
	}
	if cmd.Flags().Changed("custom-page") {
		attributes.SetCustomPage(fields.CustomPageID)
	}
	request.SetStrategy(sdk.DeploymentStrategyDefaultDeploymentStrategyRequest{Type: strategyType, Attributes: attributes})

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

// askID returns the ID given by the flag, or asks for it when the flag is
// empty. A missing, non-numeric or non-positive ID is refused with invalid.
func askID(value, prompt string, invalid error) (int64, error) {
	if utils.IsEmpty(value) {
		answer, err := askInput(prompt)
		if err != nil {
			logger.Debug("Error while parsing answer", zap.Error(err))
			return 0, utils.ErrorParseResponse
		}
		value = answer
	}

	if utils.IsEmpty(value) {
		return 0, msg.ErrorMandatoryCreateFlags
	}

	id, err := strconv.ParseInt(strings.TrimSpace(value), 10, 64)
	if err != nil || id <= 0 {
		logger.Debug("Error while converting <"+value+"> to int64", zap.Error(err))
		return 0, invalid
	}
	return id, nil
}

func addFlags(flags *pflag.FlagSet, fields *Fields) {
	flags.StringVar(&fields.WorkloadID, "workload-id", "", msg.FlagWorkloadID)
	flags.StringVar(&fields.Name, "name", "", msg.FlagName)
	flags.StringVar(&fields.ApplicationID, "application-id", "", msg.FlagApplicationID)
	flags.Int64Var(&fields.FirewallID, "firewall-id", 0, msg.FlagFirewallID)
	flags.Int64Var(&fields.CustomPageID, "custom-page", 0, msg.FlagCustomPageID)
	flags.StringVar(&fields.Active, "active", "", msg.FlagIsActive)
	flags.StringVar(&fields.Current, "current", "", msg.FlagIsCurrent)
	flags.StringVar(&fields.InPath, "file", "", msg.FlagFile)
	flags.BoolP("help", "h", false, msg.HelpFlag)
}
