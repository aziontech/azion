package environment

import (
	"context"
	"fmt"

	"github.com/MakeNowJust/heredoc"
	msg "github.com/aziontech/azion-cli/messages/delete/environment"
	"github.com/aziontech/azion-cli/pkg/cmdutil"
	"github.com/aziontech/azion-cli/pkg/iostreams"
	"github.com/aziontech/azion-cli/pkg/output"
	"github.com/aziontech/azion-cli/pkg/registry"
	"github.com/aziontech/azion-cli/utils"
	"github.com/spf13/cobra"
)

type DeleteCmd struct {
	Io                *iostreams.IOStreams
	AskInput          func(string) (string, error)
	DeleteEnvironment func(context.Context, int64) error
	EnvironmentID     int64
}

func NewDeleteCmd(f *cmdutil.Factory) *DeleteCmd {
	return &DeleteCmd{
		Io:       f.IOStreams,
		AskInput: utils.AskInput,
		DeleteEnvironment: func(ctx context.Context, environmentID int64) error {
			return registry.EnvironmentsV6(f).Delete(ctx, environmentID)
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
		$ azion delete environment --environment-id 1234
		`),
		RunE: func(cmd *cobra.Command, args []string) error {
			environmentID, err := cmdutil.ResolveID(cmd, "environment-id", delete.EnvironmentID, delete.AskInput, msg.AskDeleteInput, msg.ErrorInvalidEnvironmentID)
			if err != nil {
				return err
			}

			err = delete.DeleteEnvironment(context.Background(), environmentID)
			if err != nil {
				return fmt.Errorf(msg.ErrorFailToDelete.Error(), err)
			}

			deleteOut := output.GeneralOutput{
				Msg:   fmt.Sprintf(msg.OutputSuccess, environmentID),
				Out:   f.IOStreams.Out,
				Flags: f.Flags,
			}
			return output.Print(&deleteOut)
		},
	}

	cobraCmd.Flags().Int64Var(&delete.EnvironmentID, "environment-id", 0, msg.FlagID)
	cobraCmd.Flags().BoolP("help", "h", false, msg.HelpFlag)

	return cobraCmd
}

func NewCmd(f *cmdutil.Factory) *cobra.Command {
	return NewCobraCmd(NewDeleteCmd(f), f)
}
