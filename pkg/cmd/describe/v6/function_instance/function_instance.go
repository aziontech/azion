package functioninstance

import (
	"context"
	"fmt"
	"path/filepath"

	"github.com/MakeNowJust/heredoc"
	msg "github.com/aziontech/azion-cli/messages/describe/function_instance"
	"github.com/aziontech/azion-cli/pkg/cmdutil"
	"github.com/aziontech/azion-cli/pkg/contracts"
	"github.com/aziontech/azion-cli/pkg/iostreams"
	"github.com/aziontech/azion-cli/pkg/output"
	"github.com/aziontech/azion-cli/pkg/registry"
	"github.com/aziontech/azion-cli/utils"
	sdk "github.com/aziontech/azionapi-v6-go-sdk/azion-api"
	"github.com/spf13/cobra"
)

type DescribeCmd struct {
	Io            *iostreams.IOStreams
	AskInput      func(string) (string, error)
	Get           func(context.Context, int64, int64) (*sdk.FunctionInstance, error)
	ApplicationID int64
	InstanceID    int64
}

func NewDescribeCmd(f *cmdutil.Factory) *DescribeCmd {
	return &DescribeCmd{
		Io:       f.IOStreams,
		AskInput: utils.AskInput,
		Get: func(ctx context.Context, applicationID, instanceID int64) (*sdk.FunctionInstance, error) {
			return registry.ApplicationsV6(f).GetAppFunctionInstance(ctx, applicationID, instanceID)
		},
	}
}

func NewCobraCmd(describe *DescribeCmd, f *cmdutil.Factory) *cobra.Command {
	opts := &contracts.DescribeOptions{}
	cobraCmd := &cobra.Command{
		Use:           msg.Usage,
		Short:         msg.ShortDescription,
		Long:          msg.LongDescription,
		SilenceUsage:  true,
		SilenceErrors: true,
		Example: heredoc.Doc(`
		$ azion describe function-instance --application-id 1673635839 --instance-id 42069
		$ azion describe function-instance --application-id 1673635839 --instance-id 42069 --format json
		$ azion describe function-instance --application-id 1673635839 --instance-id 42069 --out "./functioninstance.json" --format json
		`),
		RunE: func(cmd *cobra.Command, _ []string) error {
			applicationID, err := cmdutil.ResolveID(cmd, "application-id", describe.ApplicationID, describe.AskInput, msg.AskInputApplicationID, msg.ErrorInvalidApplicationID)
			if err != nil {
				return err
			}
			instanceID, err := cmdutil.ResolveID(cmd, "instance-id", describe.InstanceID, describe.AskInput, msg.AskInputFunctionInstanceID, msg.ErrorInvalidInstanceID)
			if err != nil {
				return err
			}

			instance, err := describe.Get(context.Background(), applicationID, instanceID)
			if err != nil {
				return fmt.Errorf(msg.ErrorGetFunctionInstance, err.Error())
			}

			// The arguments are nested: the table prints them as JSON, and
			// --format json carries them as they are.
			fields := map[string]string{
				"Id":           "ID",
				"Name":         "Name",
				"Function":     "Function",
				"Args":         "Args",
				"LastEditor":   "Last Editor",
				"LastModified": "Last Modified",
			}

			describeOut := output.DescribeOutput{
				GeneralOutput: output.GeneralOutput{
					Msg:   filepath.Clean(opts.OutPath),
					Flags: f.Flags,
					Out:   f.IOStreams.Out,
				},
				Fields: fields,
				Values: instance,
			}
			return output.Print(&describeOut)
		},
	}

	cobraCmd.Flags().Int64Var(&describe.ApplicationID, "application-id", 0, msg.FlagApplicationID)
	cobraCmd.Flags().Int64Var(&describe.InstanceID, "instance-id", 0, msg.FlagFunctionInstanceID)
	cobraCmd.Flags().BoolP("help", "h", false, msg.HelpFlag)

	return cobraCmd
}

func NewCmd(f *cmdutil.Factory) *cobra.Command {
	return NewCobraCmd(NewDescribeCmd(f), f)
}
