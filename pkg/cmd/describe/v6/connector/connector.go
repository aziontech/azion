package connector

import (
	"context"
	"fmt"
	"path/filepath"

	"github.com/MakeNowJust/heredoc"
	msg "github.com/aziontech/azion-cli/messages/connector"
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
	Io          *iostreams.IOStreams
	AskInput    func(string) (string, error)
	Get         func(context.Context, int64) (*sdk.Connector, error)
	ConnectorID int64
}

func NewDescribeCmd(f *cmdutil.Factory) *DescribeCmd {
	return &DescribeCmd{
		Io:       f.IOStreams,
		AskInput: utils.AskInput,
		Get: func(ctx context.Context, connectorID int64) (*sdk.Connector, error) {
			return registry.ConnectorsV6(f).Get(ctx, connectorID)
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
        $ azion describe connector --connector-id 4312
        $ azion describe connector --connector-id 1337 --format json
        $ azion describe connector --connector-id 1337 --out "./tmp/test.json"
        `),
		RunE: func(cmd *cobra.Command, args []string) error {
			connectorID, err := cmdutil.ResolveID(cmd, "connector-id", describe.ConnectorID, describe.AskInput, msg.AskConnectorID, msg.ErrorInvalidConnectorID)
			if err != nil {
				return err
			}

			resp, err := describe.Get(context.Background(), connectorID)
			if err != nil {
				return fmt.Errorf(msg.ErrorGetConnector.Error(), err)
			}

			// The attributes differ per type and are nested: the table prints
			// them as JSON, and --format json carries them as they are. The
			// version id and state are nullable in the SDK model, which the
			// table would print as structs; --format json carries them.
			fields := map[string]string{
				"Id":             "ID",
				"Name":           "Name",
				"Type":           "Type",
				"Attributes":     "Attributes",
				"ProductVersion": "Product Version",
				"LastEditor":     "Last Editor",
				"LastModified":   "Last Modified",
			}

			describeOut := output.DescribeOutput{
				GeneralOutput: output.GeneralOutput{
					Out:   f.IOStreams.Out,
					Msg:   filepath.Clean(opts.OutPath),
					Flags: f.Flags,
				},
				Fields: fields,
				// The variant the Connector holds (HTTP, storage or live
				// ingest), which is what has the fields above.
				Values: resp.GetActualInstance(),
			}
			return output.Print(&describeOut)
		},
	}

	cobraCmd.Flags().Int64Var(&describe.ConnectorID, "connector-id", 0, msg.FlagID)
	cobraCmd.Flags().BoolP("help", "h", false, msg.DescribeHelpFlag)

	return cobraCmd
}

func NewCmd(f *cmdutil.Factory) *cobra.Command {
	return NewCobraCmd(NewDescribeCmd(f), f)
}
