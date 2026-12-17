package functioninstance

import (
	"context"
	"errors"
	"fmt"
	"os"

	"github.com/MakeNowJust/heredoc"
	msg "github.com/aziontech/azion-cli/messages/create/function_instance"
	api "github.com/aziontech/azion-cli/pkg/api/v6/applications"
	"github.com/aziontech/azion-cli/pkg/cmdutil"
	"github.com/aziontech/azion-cli/pkg/logger"
	"github.com/aziontech/azion-cli/pkg/output"
	"github.com/aziontech/azion-cli/pkg/registry"
	"github.com/aziontech/azion-cli/pkg/strictjson"
	"github.com/aziontech/azion-cli/utils"
	sdk "github.com/aziontech/azionapi-v6-go-sdk/azion-api"
	"github.com/spf13/cobra"
	"go.uber.org/zap"
)

// Fields are the v4 command's, without --active: a v6 Function Instance has
// no active setting. The azion_form is a setting only --file sets.
type Fields struct {
	ApplicationID int64
	FunctionID    int64
	Name          string
	Args          string
	Path          string
}

// settingFlags are the flags that set the Function Instance. --file carries
// the same settings, so it is refused together with any of them: taking one
// source and dropping the other would report a setting that was never sent.
var settingFlags = []string{"name", "function-id", "args"}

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
        $ azion create function-instance --application-id 1673635839 --function-id 4312 --name "auth"
        $ azion create function-instance --application-id 1673635839 --function-id 4312 --name "auth" --args "args.json"
        $ azion create function-instance --application-id 1673635839 --file "create.json"
        `),
		RunE: func(cmd *cobra.Command, args []string) error {
			fromFile := cmd.Flags().Changed("file")
			if fromFile {
				for _, flag := range settingFlags {
					if cmd.Flags().Changed(flag) {
						return fmt.Errorf(msg.ErrorFileWithSettingFlag.Error(), flag)
					}
				}
			}

			applicationID, err := cmdutil.ResolveID(cmd, "application-id", fields.ApplicationID, askInput, msg.AskInputApplicationID, msg.ErrorInvalidApplicationID)
			if err != nil {
				return err
			}

			var request sdk.FunctionInstanceRequest
			if fromFile {
				request, err = requestFromFile(fields.Path)
			} else {
				request, err = requestFromFlags(cmd, fields)
			}
			if err != nil {
				return err
			}

			response, err := registry.ApplicationsV6(f).CreateAppFunctionInstance(context.Background(), applicationID, request)
			if err != nil {
				return fmt.Errorf(msg.ErrorCreate.Error(), err)
			}

			createOut := output.GeneralOutput{
				Msg:   fmt.Sprintf(msg.OutputSuccess, response.GetId()),
				Out:   f.IOStreams.Out,
				Flags: f.Flags,
			}
			return output.Print(&createOut)
		},
	}

	flags := cmd.Flags()
	flags.Int64Var(&fields.ApplicationID, "application-id", 0, msg.FlagApplicationID)
	flags.Int64Var(&fields.FunctionID, "function-id", 0, msg.FlagFunctionID)
	flags.StringVar(&fields.Name, "name", "", msg.FlagName)
	flags.StringVar(&fields.Args, "args", "", msg.FlagArgsFile)
	flags.StringVar(&fields.Path, "file", "", msg.FlagCreateFile)
	flags.BoolP("help", "h", false, msg.HelpFlag)
	return cmd
}

func requestFromFile(path string) (sdk.FunctionInstanceRequest, error) {
	data, err := utils.ReadFlagFile(path)
	if err != nil {
		logger.Debug("Failed to read file", zap.Error(err))
		return sdk.FunctionInstanceRequest{}, err
	}

	request, err := api.ParseFunctionInstanceCreate(data)
	if err != nil {
		logger.Debug("Error while parsing <"+path+"> file", zap.Error(err))
		var dropped *strictjson.DroppedFieldError
		if errors.As(err, &dropped) {
			return sdk.FunctionInstanceRequest{}, fmt.Errorf(msg.ErrorFileDroppedField.Error(), dropped.Field)
		}
		return sdk.FunctionInstanceRequest{}, fmt.Errorf(msg.ErrorParseFile.Error(), err)
	}
	return request, nil
}

// requestFromFlags asks for the Function and the name when their flag was not
// given. The arguments are optional: without --args the API's default applies.
func requestFromFlags(cmd *cobra.Command, fields *Fields) (sdk.FunctionInstanceRequest, error) {
	request := sdk.FunctionInstanceRequest{}

	functionID, err := cmdutil.ResolveID(cmd, "function-id", fields.FunctionID, askInput, msg.AskInputFunctionID, msg.ErrorInvalidFunctionID)
	if err != nil {
		return request, err
	}
	request.SetFunction(functionID)

	if !cmd.Flags().Changed("name") {
		answer, err := askInput(msg.AskInputName)
		if err != nil {
			logger.Debug("Error while parsing answer", zap.Error(err))
			return request, utils.ErrorParseResponse
		}
		fields.Name = answer
	}
	if utils.IsEmpty(fields.Name) {
		return request, msg.ErrorMandatoryName
	}
	request.SetName(fields.Name)

	if cmd.Flags().Changed("args") {
		instanceArgs, err := readArgs(fields.Args)
		if err != nil {
			return request, err
		}
		request.SetArgs(instanceArgs)
	}

	return request, nil
}

// readArgs reads the arguments from a file that must hold one JSON object.
func readArgs(path string) (map[string]interface{}, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", msg.ErrorArgsFlag, err)
	}

	instanceArgs, err := api.ParseFunctionInstanceArgs(data)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", msg.ErrorParseArgs, err)
	}
	return instanceArgs, nil
}
