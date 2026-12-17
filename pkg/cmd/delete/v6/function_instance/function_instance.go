package functioninstance

import (
	"context"
	"fmt"

	"github.com/MakeNowJust/heredoc"
	msg "github.com/aziontech/azion-cli/messages/delete/function_instance"
	"github.com/aziontech/azion-cli/pkg/cmdutil"
	"github.com/aziontech/azion-cli/pkg/iostreams"
	"github.com/aziontech/azion-cli/pkg/output"
	"github.com/aziontech/azion-cli/pkg/registry"
	"github.com/aziontech/azion-cli/utils"
	"github.com/spf13/cobra"
)

type DeleteCmd struct {
	Io            *iostreams.IOStreams
	AskInput      func(string) (string, error)
	Delete        func(context.Context, int64, int64) error
	ApplicationID int64
	InstanceID    int64
}

func NewDeleteCmd(f *cmdutil.Factory) *DeleteCmd {
	return &DeleteCmd{
		Io:       f.IOStreams,
		AskInput: utils.AskInput,
		Delete: func(ctx context.Context, applicationID, instanceID int64) error {
			return registry.ApplicationsV6(f).DeleteAppFunctionInstance(ctx, applicationID, instanceID)
		},
	}
}

func NewCobraCmd(delete *DeleteCmd, f *cmdutil.Factory) *cobra.Command {
	cobraCmd := &cobra.Command{
		Use:           msg.Usage,
		Short:         msg.ShortDescription,
		Long:          msg.LongDescription,
		SilenceUsage:  true,
		SilenceErrors: true,
		Example: heredoc.Doc(`
		$ azion delete function-instance --application-id 1673635839 --instance-id 42069
		`),
		RunE: func(cmd *cobra.Command, args []string) error {
			applicationID, err := cmdutil.ResolveID(cmd, "application-id", delete.ApplicationID, delete.AskInput, msg.AskDeleteApplicationInput, msg.ErrorInvalidApplicationID)
			if err != nil {
				return err
			}
			instanceID, err := cmdutil.ResolveID(cmd, "instance-id", delete.InstanceID, delete.AskInput, msg.AskDeleteInput, msg.ErrorInvalidInstanceID)
			if err != nil {
				return err
			}

			err = delete.Delete(context.Background(), applicationID, instanceID)
			if err != nil {
				return fmt.Errorf(msg.ErrorFailToDeletInstance.Error(), err)
			}

			deleteOut := output.GeneralOutput{
				Msg:   fmt.Sprintf(msg.OutputSuccess, instanceID),
				Out:   f.IOStreams.Out,
				Flags: f.Flags,
			}
			return output.Print(&deleteOut)
		},
	}

	cobraCmd.Flags().Int64Var(&delete.ApplicationID, "application-id", 0, msg.FlagApplicationID)
	cobraCmd.Flags().Int64Var(&delete.InstanceID, "instance-id", 0, msg.FlagId)
	cobraCmd.Flags().BoolP("help", "h", false, msg.HelpFlag)

	return cobraCmd
}

func NewCmd(f *cmdutil.Factory) *cobra.Command {
	return NewCobraCmd(NewDeleteCmd(f), f)
}
