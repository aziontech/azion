package function

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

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

const example = `
        $ azion create function --name myfunction --code ./code/function.js
        $ azion create function --name with-args --code ./code/function.js --args ./args.json
        $ azion create function --name myfirewallfunction --code ./code/function.js --execution-environment firewall
        $ azion create function --file "create.json"
        `

// Fields are the v4 command's, without --active: v6 Functions have no
// active setting.
type Fields struct {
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
		Short:         msg.CreateShortDescription,
		Long:          msg.CreateLongDescription,
		SilenceUsage:  true,
		SilenceErrors: true,
		Example:       heredoc.Doc(example),
		RunE: func(cmd *cobra.Command, args []string) error {
			request := sdk.FunctionsRequest{}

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

			response, err := registry.FunctionsV6(f).Create(context.Background(), request)
			if err != nil {
				return fmt.Errorf(msg.ErrorCreateFunction.Error(), err)
			}

			outMsg := fmt.Sprintf(msg.CreateOutputSuccess, response.GetId())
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

func createRequestFromFlags(cmd *cobra.Command, fields *Fields, request *sdk.FunctionsRequest) error {
	if utils.IsEmpty(fields.Name) {
		answer, err := utils.AskInput(msg.AskName)
		if err != nil {
			logger.Debug("Error while parsing answer", zap.Error(err))
			return utils.ErrorParseResponse
		}

		fields.Name = answer
	}

	if utils.IsEmpty(fields.Code) {
		answer, err := utils.AskInput(msg.AskCode)
		if err != nil {
			logger.Debug("Error while parsing answer", zap.Error(err))
			return utils.ErrorParseResponse
		}

		fields.Code = answer
	}

	if utils.IsEmpty(fields.Name) || utils.IsEmpty(fields.Code) {
		return msg.ErrorMandatoryCreateFlags
	}

	request.SetName(fields.Name)

	code, err := os.ReadFile(fields.Code)
	if err != nil {
		return fmt.Errorf("%s: %w", msg.ErrorCodeFlag, err)
	}
	request.SetCode(string(code))

	if cmd.Flags().Changed("args") {
		args, err := readArgs(fields.Args)
		if err != nil {
			return err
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

// readArgs reads the JSON object a function receives as its default args.
func readArgs(path string) (map[string]interface{}, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", msg.ErrorArgsFlag, err)
	}

	args := make(map[string]interface{})
	if err := json.Unmarshal(data, &args); err != nil {
		return nil, fmt.Errorf("%s: %w", msg.ErrorParseArgs, err)
	}
	return args, nil
}

func addFlags(flags *pflag.FlagSet, fields *Fields) {
	flags.StringVar(&fields.Name, "name", "", msg.FlagName)
	flags.StringVar(&fields.Code, "code", "", msg.FlagCode)
	flags.StringVar(&fields.Args, "args", "", msg.FlagArgs)
	flags.StringVar(&fields.ExecutionEnvironment, "execution-environment", "", msg.FlagExecutionEnvironmentV6)
	flags.StringVar(&fields.Runtime, "runtime", "", msg.FlagRuntime)
	flags.StringVar(&fields.InPath, "file", "", msg.FlagIn)
	flags.BoolP("help", "h", false, msg.CreateFlagHelp)
}
