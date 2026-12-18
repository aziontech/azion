package connector

import (
	"context"
	"fmt"
	"time"

	"github.com/MakeNowJust/heredoc"
	msg "github.com/aziontech/azion-cli/messages/connector"
	api "github.com/aziontech/azion-cli/pkg/api/v6/connectors"
	"github.com/aziontech/azion-cli/pkg/cmdutil"
	"github.com/aziontech/azion-cli/pkg/contracts"
	"github.com/aziontech/azion-cli/pkg/iostreams"
	"github.com/aziontech/azion-cli/pkg/output"
	"github.com/aziontech/azion-cli/pkg/registry"
	"github.com/aziontech/azion-cli/utils"
	sdk "github.com/aziontech/azionapi-v6-go-sdk/azion-api"
	"github.com/spf13/cobra"
)

type ListCmd struct {
	Io             *iostreams.IOStreams
	ListConnectors func(context.Context, *contracts.ListOptions) (*sdk.PaginatedConnectorList, error)
}

func NewListCmd(f *cmdutil.Factory) *ListCmd {
	return &ListCmd{
		Io: f.IOStreams,
		ListConnectors: func(ctx context.Context, opts *contracts.ListOptions) (*sdk.PaginatedConnectorList, error) {
			return registry.ConnectorsV6(f).List(ctx, opts)
		},
	}
}

func NewCobraCmd(list *ListCmd, f *cmdutil.Factory) *cobra.Command {
	opts := &contracts.ListOptions{}

	cmd := &cobra.Command{
		Use:           msg.Usage,
		Short:         msg.ListShortDescription,
		Long:          msg.ListLongDescription,
		SilenceUsage:  true,
		SilenceErrors: true,
		Example: heredoc.Doc(`
			$ azion list connector
			$ azion list connector --details
			$ azion list connector --filter "origin"
			$ azion list connector --order-by "-name"
			$ azion list connector --page 1 --page-size 5
		`),
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := PrintTable(list, f, opts); err != nil {
				return fmt.Errorf(msg.ErrorGetConnectors.Error(), err)
			}
			return nil
		},
	}

	cmdutil.AddAzionApiFlags(cmd, opts)
	cmd.Flags().BoolP("help", "h", false, msg.ListHelpFlag)

	return cmd
}

func PrintTable(list *ListCmd, f *cmdutil.Factory, opts *contracts.ListOptions) error {
	resp, err := list.ListConnectors(context.Background(), opts)
	if err != nil {
		return err
	}

	listOut := output.ListOutput{}
	listOut.Columns = []string{"ID", "NAME", "TYPE", "VERSION", "VERSION STATE"}
	listOut.Out = f.IOStreams.Out
	listOut.Flags = f.Flags

	if opts.Details {
		listOut.Columns = []string{"ID", "NAME", "TYPE", "VERSION", "VERSION STATE", "LAST EDITOR", "LAST MODIFIED"}
	}

	if resp == nil {
		return output.Print(&listOut)
	}

	// Only the table is truncated: --format and --out export the whole name,
	// which scripts reuse as a filter.
	truncate := len(listOut.Flags.Format) == 0 && len(listOut.Flags.Out) == 0

	for i := range resp.Results {
		connector, ok := api.SummaryOf(&resp.Results[i])
		if !ok {
			continue
		}

		name := connector.GetName()
		if truncate {
			name = utils.TruncateString(name)
		}

		ln := []string{
			fmt.Sprintf("%d", connector.GetId()),
			name,
			connector.GetType(),
			connector.GetVersionId(),
			connector.GetVersionState(),
		}
		if opts.Details {
			// A Connector the API returns without a modification date gets
			// an empty column, not the zero date.
			lastModified := ""
			if t := connector.GetLastModified(); !t.IsZero() {
				lastModified = t.Format(time.RFC3339)
			}
			ln = append(ln,
				connector.GetLastEditor(),
				lastModified,
			)
		}

		listOut.Lines = append(listOut.Lines, ln)
	}

	return output.Print(&listOut)
}

func NewCmd(f *cmdutil.Factory) *cobra.Command {
	return NewCobraCmd(NewListCmd(f), f)
}
