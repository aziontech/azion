package connector

import (
	"context"
	"fmt"

	"github.com/MakeNowJust/heredoc"
	msg "github.com/aziontech/azion-cli/messages/connector"
	"github.com/aziontech/azion-cli/pkg/cmdutil"
	"github.com/aziontech/azion-cli/pkg/iostreams"
	"github.com/aziontech/azion-cli/pkg/output"
	"github.com/aziontech/azion-cli/pkg/registry"
	"github.com/aziontech/azion-cli/utils"
	"github.com/spf13/cobra"
)

type DeleteCmd struct {
	Io              *iostreams.IOStreams
	AskInput        func(string) (string, error)
	DeleteConnector func(context.Context, int64) error
	ConnectorID     int64
}

func NewDeleteCmd(f *cmdutil.Factory) *DeleteCmd {
	return &DeleteCmd{
		Io:       f.IOStreams,
		AskInput: utils.AskInput,
		DeleteConnector: func(ctx context.Context, connectorID int64) error {
			return registry.ConnectorsV6(f).Delete(ctx, connectorID)
		},
	}
}

func NewCobraCmd(delete *DeleteCmd, f *cmdutil.Factory) *cobra.Command {
	cobraCmd := &cobra.Command{
		Use:           msg.Usage,
		Short:         msg.DeleteShortDescription,
		Long:          msg.DeleteLongDescription,
		SilenceUsage:  true,
		SilenceErrors: true,
		Example: heredoc.Doc(`
		$ azion delete connector --connector-id 1234
		`),
		RunE: func(cmd *cobra.Command, args []string) error {
			connectorID, err := cmdutil.ResolveID(cmd, "connector-id", delete.ConnectorID, delete.AskInput, msg.AskConnectorID, msg.ErrorInvalidConnectorID)
			if err != nil {
				return err
			}

			err = delete.DeleteConnector(context.Background(), connectorID)
			if err != nil {
				return fmt.Errorf(msg.ErrorFailToDeleteConnector.Error(), err)
			}

			deleteOut := output.GeneralOutput{
				Msg:   fmt.Sprintf(msg.DeleteOutputSuccess, connectorID),
				Out:   f.IOStreams.Out,
				Flags: f.Flags,
			}
			return output.Print(&deleteOut)
		},
	}

	cobraCmd.Flags().Int64Var(&delete.ConnectorID, "connector-id", 0, msg.FlagID)
	cobraCmd.Flags().BoolP("help", "h", false, msg.DeleteHelpFlag)

	return cobraCmd
}

func NewCmd(f *cmdutil.Factory) *cobra.Command {
	return NewCobraCmd(NewDeleteCmd(f), f)
}
