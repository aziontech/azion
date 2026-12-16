package deployment

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"

	"github.com/MakeNowJust/heredoc"
	msg "github.com/aziontech/azion-cli/messages/update/deployment"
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

// Fields has no --binding-policy: a Deployment's binding policy cannot change
// after it is created. Skew protection is nested, which only --file sets.
type Fields struct {
	ID               int64
	Name             string
	Description      string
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
		Example: heredoc.Doc(`
		$ azion update deployment --deployment-id 1234 --name 'Hello'
		$ azion update deployment --deployment-id 1234 --description "My site"
		$ azion update deployment --deployment-id 1234 --deployment-policy versioned_urls
		$ azion update deployment --file "update.json"
        `),
		RunE: func(cmd *cobra.Command, args []string) error {
			if !returnAnyField(cmd) {
				return msg.ErrorNoFieldInformed
			}

			hasID := cmd.Flags().Changed("deployment-id")
			request := sdk.PatchedDeploymentRequest{}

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

				// The ID flag takes precedence over the "id" in the file.
				if !hasID && fileID.ID != nil {
					fields.ID = *fileID.ID
					hasID = true
				}
			} else {
				updateRequestFromFlags(cmd, fields, &request)
			}

			if !hasID {
				answer, err := askInput(msg.AskInputDeploymentID)
				if err != nil {
					logger.Debug("Error while parsing answer", zap.Error(err))
					return utils.ErrorParseResponse
				}

				num, err := strconv.ParseInt(answer, 10, 64)
				if err != nil {
					logger.Debug("Error while converting answer to int64", zap.Error(err))
					return msg.ErrorConvertDeploymentId
				}

				fields.ID = num
			}

			response, err := registry.DeploymentsV6(f).PartialUpdate(context.Background(), fields.ID, request)
			if err != nil {
				return fmt.Errorf(msg.ErrorUpdate.Error(), err)
			}

			outMsg := fmt.Sprintf(msg.OutputSuccess, response.GetId())
			if response.GetVersionId() != "" {
				outMsg += fmt.Sprintf(msg.OutputVersion, response.GetVersionId(), response.GetVersionState())
			}

			updateOut := output.GeneralOutput{
				Msg:   outMsg,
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

// updateRequestFromFlags sets only the settings whose flag was given.
func updateRequestFromFlags(cmd *cobra.Command, fields *Fields, request *sdk.PatchedDeploymentRequest) {
	if cmd.Flags().Changed("name") {
		request.SetName(fields.Name)
	}

	if cmd.Flags().Changed("description") {
		request.SetDescription(fields.Description)
	}

	if cmd.Flags().Changed("deployment-policy") {
		request.SetDeploymentPolicy(fields.DeploymentPolicy)
	}
}

func returnAnyField(cmd *cobra.Command) bool {
	anyFlagChanged := false
	// Only the settings count: global flags such as --format are inherited
	// into cmd.Flags() and must not let an empty PATCH through.
	cmd.Flags().Visit(func(flag *pflag.Flag) {
		switch flag.Name {
		case "name", "description", "deployment-policy", "file":
			anyFlagChanged = true
		}
	})
	return anyFlagChanged
}

func addFlags(flags *pflag.FlagSet, fields *Fields) {
	flags.Int64Var(&fields.ID, "deployment-id", 0, msg.FlagDeploymentID)
	flags.StringVar(&fields.Name, "name", "", msg.FlagName)
	flags.StringVar(&fields.Description, "description", "", msg.FlagDescription)
	flags.StringVar(&fields.DeploymentPolicy, "deployment-policy", "", msg.FlagDeploymentPolicy)
	flags.StringVar(&fields.InPath, "file", "", msg.FlagFile)
	flags.BoolP("help", "h", false, msg.HelpFlag)
}
