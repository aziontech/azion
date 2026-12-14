package function

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strconv"

	"github.com/MakeNowJust/heredoc"
	msg "github.com/aziontech/azion-cli/messages/function"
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

// Fields are the v4 command's, without --active: v6 Functions have no
// active setting.
type Fields struct {
	ID                   int64
	Name                 string
	Code                 string
	Args                 string
	ExecutionEnvironment string
	Runtime              string
	InPath               string
}

func NewCmd(f *cmdutil.Factory) *cobra.Command {
	fields := &Fields{}

	cmd := &cobra.Command{
		Use:           msg.Usage,
		Short:         msg.UpdateShortDescription,
		Long:          msg.UpdateLongDescription,
		SilenceUsage:  true,
		SilenceErrors: true,
		Example: heredoc.Doc(`
		$ azion update function --function-id 1234 --name 'Hello'
		$ azion update function --function-id 4185 --code ./mycode/function.js --args ./mycode/myargs.json
		$ azion update function --function-id 9123 --execution-environment firewall
		$ azion update function --file "update.json"
        `),
		RunE: func(cmd *cobra.Command, args []string) error {
			if !returnAnyField(cmd) {
				return msg.ErrorNoFieldInformed
			}

			hasID := cmd.Flags().Changed("function-id")
			request := sdk.PatchedFunctionsRequest{}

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
				err := updateRequestFromFlags(cmd, fields, &request)
				if err != nil {
					return err
				}
			}

			if !hasID {
				answer, err := utils.AskInput(msg.UpdateAskFunctionID)
				if err != nil {
					logger.Debug("Error while parsing answer", zap.Error(err))
					return utils.ErrorParseResponse
				}

				num, err := strconv.ParseInt(answer, 10, 64)
				if err != nil {
					logger.Debug("Error while converting answer to int64", zap.Error(err))
					return msg.ErrorConvertFunctionId
				}

				fields.ID = num
			}

			response, err := registry.FunctionsV6(f).Update(context.Background(), fields.ID, request)
			if err != nil {
				return fmt.Errorf(msg.ErrorUpdateFunction.Error(), err)
			}

			outMsg := fmt.Sprintf(msg.UpdateOutputSuccess, response.GetId())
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
func updateRequestFromFlags(cmd *cobra.Command, fields *Fields, request *sdk.PatchedFunctionsRequest) error {
	if cmd.Flags().Changed("name") {
		request.SetName(fields.Name)
	}

	if cmd.Flags().Changed("code") {
		code, err := os.ReadFile(fields.Code)
		if err != nil {
			return fmt.Errorf("%s: %w", msg.ErrorCodeFlag, err)
		}
		request.SetCode(string(code))
	}

	if cmd.Flags().Changed("args") {
		data, err := os.ReadFile(fields.Args)
		if err != nil {
			return fmt.Errorf("%s: %w", msg.ErrorArgsFlag, err)
		}
		args := make(map[string]interface{})
		if err := json.Unmarshal(data, &args); err != nil {
			return fmt.Errorf("%s: %w", msg.ErrorParseArgs, err)
		}
		request.SetDefaultArgs(args)
	}

	if cmd.Flags().Changed("execution-environment") {
		request.SetExecutionEnvironment(fields.ExecutionEnvironment)
	}

	if cmd.Flags().Changed("runtime") {
		request.SetRuntime(fields.Runtime)
	}

	return nil
}

func returnAnyField(cmd *cobra.Command) bool {
	anyFlagChanged := false
	// Only the settings count: global flags such as --format are inherited
	// into cmd.Flags() and must not let an empty PATCH through.
	cmd.Flags().Visit(func(flag *pflag.Flag) {
		switch flag.Name {
		case "name", "code", "args", "execution-environment", "runtime", "file":
			anyFlagChanged = true
		}
	})
	return anyFlagChanged
}

func addFlags(flags *pflag.FlagSet, fields *Fields) {
	flags.Int64Var(&fields.ID, "function-id", 0, msg.FlagID)
	flags.StringVar(&fields.Name, "name", "", msg.UpdateFlagName)
	flags.StringVar(&fields.Code, "code", "", msg.UpdateFlagCode)
	flags.StringVar(&fields.Args, "args", "", msg.UpdateFlagArgs)
	flags.StringVar(&fields.ExecutionEnvironment, "execution-environment", "", msg.FlagExecutionEnvironmentV6)
	flags.StringVar(&fields.Runtime, "runtime", "", msg.FlagRuntime)
	flags.StringVar(&fields.InPath, "file", "", msg.UpdateFlagFile)
	flags.BoolP("help", "h", false, msg.UpdateHelpFlag)
}
