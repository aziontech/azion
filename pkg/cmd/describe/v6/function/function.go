package function

import (
	"context"
	"fmt"
	"path/filepath"
	"strconv"

	"github.com/MakeNowJust/heredoc"
	msg "github.com/aziontech/azion-cli/messages/function"
	"github.com/aziontech/azion-cli/pkg/cmdutil"
	"github.com/aziontech/azion-cli/pkg/contracts"
	"github.com/aziontech/azion-cli/pkg/iostreams"
	"github.com/aziontech/azion-cli/pkg/logger"
	"github.com/aziontech/azion-cli/pkg/output"
	"github.com/aziontech/azion-cli/pkg/registry"
	"github.com/aziontech/azion-cli/utils"
	sdk "github.com/aziontech/azionapi-v6-go-sdk/azion-api"
	"github.com/spf13/cobra"
	"go.uber.org/zap"
)

type DescribeCmd struct {
	Io         *iostreams.IOStreams
	AskInput   func(string) (string, error)
	Get        func(context.Context, int64) (*sdk.Functions, error)
	FunctionID int64
}

func NewDescribeCmd(f *cmdutil.Factory) *DescribeCmd {
	return &DescribeCmd{
		Io: f.IOStreams,
		AskInput: func(prompt string) (string, error) {
			return utils.AskInput(prompt)
		},
		Get: func(ctx context.Context, functionID int64) (*sdk.Functions, error) {
			return registry.FunctionsV6(f).Get(ctx, functionID)
		},
	}
}

func NewCobraCmd(describe *DescribeCmd, f *cmdutil.Factory) *cobra.Command {
	opts := &contracts.DescribeOptions{}
	cobraCmd := &cobra.Command{
		Use:           msg.Usage,
		Short:         msg.DescribeShortDescription,
		Long:          msg.DescribeLongDescription,
		SilenceUsage:  true,
		SilenceErrors: true,
		Example: heredoc.Doc(`
        $ azion describe function --function-id 4312
        $ azion describe function --function-id 1337 --with-code
        $ azion describe function --function-id 1337 --out "./tmp/test.json" --format json
        $ azion describe function --function-id 1337 --format json
        `),
		RunE: func(cmd *cobra.Command, args []string) error {
			if !cmd.Flags().Changed("function-id") {
				answer, err := describe.AskInput(msg.AskFunctionID)
				if err != nil {
					return err
				}

				num, err := strconv.ParseInt(answer, 10, 64)
				if err != nil {
					logger.Debug("Error while converting answer to int64", zap.Error(err))
					return msg.ErrorConvertFunctionId
				}

				describe.FunctionID = num
			}

			resp, err := describe.Get(context.Background(), describe.FunctionID)
			if err != nil {
				return fmt.Errorf(msg.ErrorGetFunction.Error(), err)
			}

			// The code is printed only with --with-code. The version id and
			// state are nullable in the SDK model, which the table would print
			// as structs; --format json carries them.
			fields := map[string]string{
				"Id":                   "ID",
				"Name":                 "Name",
				"Runtime":              "Runtime",
				"ExecutionEnvironment": "Execution Environment",
				"ReferenceCount":       "Reference Count",
				"Vendor":               "Vendor",
				"Version":              "Version",
				"ProductVersion":       "Product Version",
				"LastEditor":           "Last Editor",
				"LastModified":         "Last Modified",
				"DefaultArgs":          "Default Args",
			}

			describeOut := output.DescribeOutput{
				GeneralOutput: output.GeneralOutput{
					Out:   f.IOStreams.Out,
					Msg:   filepath.Clean(opts.OutPath),
					Flags: f.Flags,
				},
				Fields: fields,
				Values: resp,
			}

			withCode, err := cmd.Flags().GetBool("with-code")
			if err != nil {
				return err
			}
			// --format and --out export Values whole, not Field: the code is
			// dropped from it unless --with-code asks for it, and a vendor's
			// code is never exported.
			vendor := resp.GetVendor()
			if !withCode || vendor != "" {
				redacted := *resp
				redacted.Code = nil
				describeOut.Values = &redacted
			}
			if withCode {
				if vendor != "" {
					describeOut.Field = fmt.Sprintf(msg.DescribeVendorCodeWarning, vendor)
				} else {
					describeOut.Field = resp.GetCode()
				}
			}

			return output.Print(&describeOut)
		},
	}

	cobraCmd.Flags().Int64Var(&describe.FunctionID, "function-id", 0, msg.FlagID)
	cobraCmd.Flags().Bool("with-code", false, msg.DescribeFlagWithCode)
	cobraCmd.Flags().BoolP("help", "h", false, msg.DescribeHelpFlag)

	return cobraCmd
}

func NewCmd(f *cmdutil.Factory) *cobra.Command {
	return NewCobraCmd(NewDescribeCmd(f), f)
}
