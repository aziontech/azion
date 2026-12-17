package environment

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/MakeNowJust/heredoc"
	msg "github.com/aziontech/azion-cli/messages/update/environment"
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

// Fields are the settings a flag changes. The protection and the branch
// tracking are nested, which only --file sets. The deployment policy cannot
// change after the Environment is created, so it has no flag.
type Fields struct {
	ID           int64
	Name         string
	Description  string
	LogVerbosity string
	RobotsPolicy string
	InPath       string
}

// settingFlags are the flags that change the Environment. Global flags such as
// --format are inherited into cmd.Flags() and must not let an empty PATCH
// through, so only these and --file count as a field to update.
//
// --file carries the same settings, so it is refused together with any of
// them: taking one source and dropping the other would report a setting that
// was never sent.
var settingFlags = []string{"name", "description", "log-verbosity", "robots-policy"}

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
		$ azion update environment --environment-id 1234 --name 'Hello'
		$ azion update environment --environment-id 1234 --description 'Staging site'
		$ azion update environment --environment-id 1234 --robots-policy noindex --log-verbosity verbose
		$ azion update environment --environment-id 1234 --file "update.json"
        `),
		RunE: func(cmd *cobra.Command, args []string) error {
			fromFile := cmd.Flags().Changed("file")
			if !fromFile && !anyFlagChanged(cmd, settingFlags...) {
				return msg.ErrorNoFieldInformed
			}
			if fromFile {
				for _, flag := range settingFlags {
					if cmd.Flags().Changed(flag) {
						return fmt.Errorf(msg.ErrorFileWithSettingFlag.Error(), flag)
					}
				}
			}

			// The ID is never in the file: the v6 request body has none.
			environmentID, err := cmdutil.ResolveID(cmd, "environment-id", fields.ID, askInput, msg.AskInputEnvironmentID, msg.ErrorInvalidEnvironmentID)
			if err != nil {
				return err
			}

			request := sdk.PatchedEnvironmentRequest{}

			if fromFile {
				err := utils.FlagFileUnmarshalJSON(fields.InPath, &request)
				if err != nil {
					logger.Debug("Error while parsing <"+fields.InPath+"> file", zap.Error(err))
					return utils.ErrorUnmarshalReader
				}

				// A file with no setting must not send an empty PATCH.
				body, err := json.Marshal(request)
				if err != nil {
					return err
				}
				if string(body) == "{}" {
					return msg.ErrorNoFieldInformed
				}
			} else {
				updateRequestFromFlags(cmd, fields, &request)
			}

			response, err := registry.EnvironmentsV6(f).PartialUpdate(context.Background(), environmentID, request)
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

	addFlags(cmd.Flags(), fields)
	return cmd
}

// updateRequestFromFlags sets only the settings whose flag was given.
func updateRequestFromFlags(cmd *cobra.Command, fields *Fields, request *sdk.PatchedEnvironmentRequest) {
	changed := cmd.Flags().Changed

	if changed("name") {
		request.SetName(fields.Name)
	}
	if changed("description") {
		request.SetDescription(fields.Description)
	}
	if changed("log-verbosity") {
		request.SetLogVerbosity(fields.LogVerbosity)
	}
	if changed("robots-policy") {
		request.SetRobotsPolicy(fields.RobotsPolicy)
	}
}

func anyFlagChanged(cmd *cobra.Command, names ...string) bool {
	for _, name := range names {
		if cmd.Flags().Changed(name) {
			return true
		}
	}
	return false
}

func addFlags(flags *pflag.FlagSet, fields *Fields) {
	flags.Int64Var(&fields.ID, "environment-id", 0, msg.FlagEnvironmentID)
	flags.StringVar(&fields.Name, "name", "", msg.FlagName)
	flags.StringVar(&fields.Description, "description", "", msg.FlagDescription)
	flags.StringVar(&fields.LogVerbosity, "log-verbosity", "", msg.FlagLogVerbosity)
	flags.StringVar(&fields.RobotsPolicy, "robots-policy", "", msg.FlagRobotsPolicy)
	flags.StringVar(&fields.InPath, "file", "", msg.FlagFile)
	flags.BoolP("help", "h", false, msg.HelpFlag)
}
