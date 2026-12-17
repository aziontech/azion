package functioninstance

import (
	"context"
	"errors"
	"fmt"
	"os"

	"github.com/MakeNowJust/heredoc"
	msg "github.com/aziontech/azion-cli/messages/update/function_instance"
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
	InstanceID    int64
	FunctionID    int64
	Name          string
	Args          string
	Path          string
}

// settingFlags are the flags that change the Function Instance. Global flags
// such as --format are inherited into cmd.Flags() and must not let an empty
// PATCH through, so only these and --file count as a field to update.
//
// --file carries the same settings, so it is refused together with any of
// them: taking one source and dropping the other would report a setting that
// was never sent.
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
        $ azion update function-instance --application-id 1673635839 --instance-id 42069 --name "auth"
        $ azion update function-instance --application-id 1673635839 --instance-id 42069 --function-id 4312 --args "args.json"
        $ azion update function-instance --application-id 1673635839 --instance-id 42069 --file "update.json"
        `),
		RunE: func(cmd *cobra.Command, args []string) error {
			fromFile := cmd.Flags().Changed("file")
			givenFlag := ""
			for _, flag := range settingFlags {
				if cmd.Flags().Changed(flag) {
					givenFlag = flag
					break
				}
			}
			if !fromFile && givenFlag == "" {
				return msg.ErrorNoFieldInformed
			}
			if fromFile && givenFlag != "" {
				return fmt.Errorf(msg.ErrorFileWithSettingFlag.Error(), givenFlag)
			}

			// The IDs are never in the file: the v6 request body has none.
			applicationID, err := cmdutil.ResolveID(cmd, "application-id", fields.ApplicationID, askInput, msg.AskInputApplicationID, msg.ErrorInvalidApplicationID)
			if err != nil {
				return err
			}
			instanceID, err := cmdutil.ResolveID(cmd, "instance-id", fields.InstanceID, askInput, msg.AskInputInstanceID, msg.ErrorInvalidInstanceID)
			if err != nil {
				return err
			}

			var request sdk.PatchedFunctionInstanceRequest
			if fromFile {
				request, err = requestFromFile(fields.Path)
			} else {
				request, err = requestFromFlags(cmd, fields)
			}
			if err != nil {
				return err
			}

			response, err := registry.ApplicationsV6(f).PatchAppFunctionInstance(context.Background(), applicationID, instanceID, request)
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
	flags.Int64Var(&fields.ApplicationID, "application-id", 0, msg.FlagApplicationID)
	flags.Int64Var(&fields.InstanceID, "instance-id", 0, msg.FlagInstanceID)
	flags.Int64Var(&fields.FunctionID, "function-id", 0, msg.FlagFunctionID)
	flags.StringVar(&fields.Name, "name", "", msg.FlagName)
	flags.StringVar(&fields.Args, "args", "", msg.FlagArgsFile)
	flags.StringVar(&fields.Path, "file", "", msg.FlagFile)
	flags.BoolP("help", "h", false, msg.HelpFlag)
	return cmd
}

func requestFromFile(path string) (sdk.PatchedFunctionInstanceRequest, error) {
	data, err := utils.ReadFlagFile(path)
	if err != nil {
		logger.Debug("Failed to read file", zap.Error(err))
		return sdk.PatchedFunctionInstanceRequest{}, err
	}

	request, err := api.ParseFunctionInstanceUpdate(data)
	if err != nil {
		logger.Debug("Error while parsing <"+path+"> file", zap.Error(err))
		var dropped *strictjson.DroppedFieldError
		switch {
		case errors.Is(err, api.ErrNothingToUpdate):
			return sdk.PatchedFunctionInstanceRequest{}, msg.ErrorNoFieldInformed
		case errors.As(err, &dropped):
			return sdk.PatchedFunctionInstanceRequest{}, fmt.Errorf(msg.ErrorFileDroppedField.Error(), dropped.Field)
		}
		return sdk.PatchedFunctionInstanceRequest{}, fmt.Errorf(msg.ErrorParseFile.Error(), err)
	}
	return request, nil
}

// requestFromFlags sets only the settings whose flag was given.
func requestFromFlags(cmd *cobra.Command, fields *Fields) (sdk.PatchedFunctionInstanceRequest, error) {
	request := sdk.PatchedFunctionInstanceRequest{}
	changed := cmd.Flags().Changed

	if changed("name") {
		request.SetName(fields.Name)
	}

	if changed("function-id") {
		if fields.FunctionID <= 0 {
			return request, msg.ErrorInvalidFunctionID
		}
		request.SetFunction(fields.FunctionID)
	}

	if changed("args") {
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
