package workload

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/MakeNowJust/heredoc"
	msg "github.com/aziontech/azion-cli/messages/create/workloads"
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
        $ azion create workload --name myworkload --environment-id 12 --deployment-id 34
        $ azion create workload --name myworkload --environment-id 12 --deployment-id 34 --domains www.example.com,example.com
        $ azion create workload --name myworkload --environment-id 12 --deployment-id 34 --infrastructure 2
        $ azion create workload --file "create.json"
        `

// Fields are the v4 command's, without --active: v6 Workloads have no
// active setting. The API requires at least one Environment binding: the
// flags set one, and --file any number. TLS, protocols, mTLS and a domain's
// certificate are nested settings, which only --file sets.
type Fields struct {
	Name                      string
	EnvironmentID             string
	DeploymentID              string
	Domains                   []string
	Infrastructure            int32
	WorkloadDomainAllowAccess string
	InPath                    string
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
			request := sdk.WorkloadRequest{}

			if cmd.Flags().Changed("file") {
				err := utils.FlagFileUnmarshalJSON(fields.InPath, &request)
				if err != nil {
					logger.Debug("Error while parsing <"+fields.InPath+"> file", zap.Error(err))
					return utils.ErrorUnmarshalReader
				}
			} else {
				err := createRequestFromFlags(cmd, fields, &request)
				if err != nil {
					return err
				}
			}

			response, err := registry.WorkloadsV6(f).Create(context.Background(), request)
			if err != nil {
				return fmt.Errorf(msg.ErrorCreate.Error(), err)
			}

			outMsg := fmt.Sprintf(msg.OutputSuccess, response.GetId())
			if response.GetVersionId() != "" {
				outMsg += fmt.Sprintf(msg.OutputVersion, response.GetVersionId(), response.GetVersionState())
			}

			creatOut := output.GeneralOutput{
				Msg:   outMsg,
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

func createRequestFromFlags(cmd *cobra.Command, fields *Fields, request *sdk.WorkloadRequest) error {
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

	environmentID, err := askID(fields.EnvironmentID, msg.AskInputEnvironmentID, msg.ErrorConvertEnvironmentID)
	if err != nil {
		return err
	}
	deploymentID, err := askID(fields.DeploymentID, msg.AskInputDeploymentID, msg.ErrorConvertDeploymentID)
	if err != nil {
		return err
	}

	// Without domains the API generates an azion.run domain for the binding.
	binding := sdk.WorkloadBindingRequest{EnvironmentId: environmentID, DeploymentId: deploymentID}
	for _, domain := range fields.Domains {
		if domain = strings.TrimSpace(domain); domain != "" {
			binding.Domains = append(binding.Domains, sdk.PatchedWorkloadBindingRequestDomainsInner{Domain: domain})
		}
	}
	request.SetBindings([]sdk.WorkloadBindingRequest{binding})

	// Without the flag nothing is sent, so the API's default applies.
	if cmd.Flags().Changed("infrastructure") {
		request.SetInfrastructure(fields.Infrastructure)
	}

	if cmd.Flags().Changed("workload-domain-allow-access") {
		allowAccess, err := strconv.ParseBool(fields.WorkloadDomainAllowAccess)
		if err != nil {
			logger.Debug("Error while parsing <"+fields.WorkloadDomainAllowAccess+"> ", zap.Error(err))
			return utils.ErrorConvertingStringToBool
		}
		request.SetWorkloadDomainAllowAccess(allowAccess)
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
	flags.StringVar(&fields.Name, "name", "", msg.FlagName)
	flags.StringVar(&fields.EnvironmentID, "environment-id", "", msg.FlagEnvironmentID)
	flags.StringVar(&fields.DeploymentID, "deployment-id", "", msg.FlagDeploymentID)
	flags.StringSliceVar(&fields.Domains, "domains", []string{}, msg.FlagDomains)
	flags.Int32Var(&fields.Infrastructure, "infrastructure", 0, msg.FlagInfrastructure)
	flags.StringVar(&fields.WorkloadDomainAllowAccess, "workload-domain-allow-access", "", msg.FlagWorkloadDomainAllowAccess)
	flags.StringVar(&fields.InPath, "file", "", msg.FlagFile)
	flags.BoolP("help", "h", false, msg.HelpFlag)
}
