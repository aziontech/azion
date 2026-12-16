package deployment

import (
	"context"
	"fmt"

	"github.com/MakeNowJust/heredoc"
	msg "github.com/aziontech/azion-cli/messages/create/deployment"
	apiDeployments "github.com/aziontech/azion-cli/pkg/api/v6/deployments"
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
        $ azion create deployment --name mydeployment
        $ azion create deployment --name mydeployment --description "My site" --deployment-policy single_version
        $ azion create deployment --name mydeployment --binding-policy STRICT
        $ azion create deployment --file "create.json"
        `

// defaultBindingPolicy is what the deploy sends for the Deployment it creates
// (see withDefaults in pkg/cmd/deploy_remote/v6), so a Deployment made here
// behaves like one made there. Skew protection is nested, which only --file
// sets.
const defaultBindingPolicy = apiDeployments.BindingFlexible

type Fields struct {
	Name             string
	Description      string
	BindingPolicy    string
	DeploymentPolicy string
	InPath           string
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
			request := sdk.DeploymentCreateRequest{}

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

			response, err := registry.DeploymentsV6(f).Create(context.Background(), request)
			if err != nil {
				return fmt.Errorf(msg.ErrorCreate.Error(), err)
			}

			outMsg := fmt.Sprintf(msg.OutputSuccess, response.ID)
			if response.VersionID != "" {
				outMsg += fmt.Sprintf(msg.OutputVersion, response.VersionID, response.VersionState)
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

func createRequestFromFlags(cmd *cobra.Command, fields *Fields, request *sdk.DeploymentCreateRequest) error {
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
	request.SetBindingPolicy(fields.BindingPolicy)

	if cmd.Flags().Changed("description") {
		request.SetDescription(fields.Description)
	}

	// Without the flag nothing is sent, so the API's default applies.
	if cmd.Flags().Changed("deployment-policy") {
		request.SetDeploymentPolicy(fields.DeploymentPolicy)
	}

	return nil
}

func addFlags(flags *pflag.FlagSet, fields *Fields) {
	flags.StringVar(&fields.Name, "name", "", msg.FlagName)
	flags.StringVar(&fields.Description, "description", "", msg.FlagDescription)
	flags.StringVar(&fields.BindingPolicy, "binding-policy", defaultBindingPolicy, msg.FlagBindingPolicy)
	flags.StringVar(&fields.DeploymentPolicy, "deployment-policy", "", msg.FlagDeploymentPolicy)
	flags.StringVar(&fields.InPath, "file", "", msg.FlagFile)
	flags.BoolP("help", "h", false, msg.HelpFlag)
}
