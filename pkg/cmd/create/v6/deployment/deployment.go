package deployment

import (
	"context"
	"fmt"
	"strings"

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
        $ azion create deployment --name mydeployment --binding-policy FLEXIBLE
        $ azion create deployment --name mydeployment --binding-policy STRICT --deployment-policy versioned_urls
        $ azion create deployment --name mydeployment --binding-policy FLEXIBLE --description "Main site"
        $ azion create deployment --file "create.json"
        `

// Fields are the settings a flag sets. The strategy defaults (skew
// protection) are nested, which only --file sets.
type Fields struct {
	Name             string
	Description      string
	BindingPolicy    string
	DeploymentPolicy string
	InPath           string
}

// settingFlags are the flags that set the Deployment. --file carries the same
// settings, so it is refused together with any of them: taking one source and
// dropping the other would report a setting that was never sent.
var settingFlags = []string{"name", "description", "binding-policy", "deployment-policy"}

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
				for _, flag := range settingFlags {
					if cmd.Flags().Changed(flag) {
						return fmt.Errorf(msg.ErrorFileWithSettingFlag.Error(), flag)
					}
				}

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

	addFlags(cmd.Flags(), fields)
	return cmd
}

// createRequestFromFlags asks for the name and the binding policy, which the
// API requires, and sets the other settings only when their flag was given,
// so the API's defaults apply to the rest.
func createRequestFromFlags(cmd *cobra.Command, fields *Fields, request *sdk.DeploymentCreateRequest) error {
	changed := cmd.Flags().Changed

	if !changed("name") {
		answer, err := askInput(msg.AskInputName)
		if err != nil {
			logger.Debug("Error while parsing answer", zap.Error(err))
			return utils.ErrorParseResponse
		}
		fields.Name = answer
	}
	if utils.IsEmpty(fields.Name) {
		return msg.ErrorMandatoryName
	}
	request.SetName(fields.Name)

	if !changed("binding-policy") {
		answer, err := askInput(msg.AskInputBindingPolicy)
		if err != nil {
			logger.Debug("Error while parsing answer", zap.Error(err))
			return utils.ErrorParseResponse
		}
		fields.BindingPolicy = answer
	}
	policy, ok := bindingPolicy(fields.BindingPolicy)
	if !ok {
		return msg.ErrorInvalidBindingPolicy
	}
	request.SetBindingPolicy(policy)

	if changed("description") {
		request.SetDescription(fields.Description)
	}
	if changed("deployment-policy") {
		request.SetDeploymentPolicy(fields.DeploymentPolicy)
	}

	return nil
}

// bindingPolicy returns the binding policy the API takes for value, in any
// case, and whether value names one.
func bindingPolicy(value string) (string, bool) {
	policy := strings.ToUpper(strings.TrimSpace(value))
	return policy, policy == apiDeployments.BindingStrict || policy == apiDeployments.BindingFlexible
}

func addFlags(flags *pflag.FlagSet, fields *Fields) {
	flags.StringVar(&fields.Name, "name", "", msg.FlagName)
	flags.StringVar(&fields.Description, "description", "", msg.FlagDescription)
	flags.StringVar(&fields.BindingPolicy, "binding-policy", "", msg.FlagBindingPolicy)
	flags.StringVar(&fields.DeploymentPolicy, "deployment-policy", "", msg.FlagDeploymentPolicy)
	flags.StringVar(&fields.InPath, "file", "", msg.FlagFile)
	flags.BoolP("help", "h", false, msg.HelpFlag)
}
