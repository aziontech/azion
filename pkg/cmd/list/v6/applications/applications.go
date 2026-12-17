package applications

import (
	"context"
	"fmt"
	"time"

	"github.com/aziontech/azion-cli/pkg/iostreams"
	"github.com/aziontech/azion-cli/pkg/output"
	sdk "github.com/aziontech/azionapi-v6-go-sdk/azion-api"

	"github.com/MakeNowJust/heredoc"
	msg "github.com/aziontech/azion-cli/messages/list/applications"
	"github.com/aziontech/azion-cli/pkg/cmdutil"
	"github.com/aziontech/azion-cli/pkg/contracts"
	"github.com/aziontech/azion-cli/pkg/registry"
	"github.com/aziontech/azion-cli/utils"
	"github.com/spf13/cobra"
)

type ListCmd struct {
	Io               *iostreams.IOStreams
	ListApplications func(context.Context, *contracts.ListOptions) (*sdk.PaginatedApplicationList, error)
}

func NewListCmd(f *cmdutil.Factory) *ListCmd {
	return &ListCmd{
		Io: f.IOStreams,
		ListApplications: func(ctx context.Context, opts *contracts.ListOptions) (*sdk.PaginatedApplicationList, error) {
			client := registry.ApplicationsV6(f)
			return client.List(ctx, opts)
		},
	}
}

func NewCobraCmd(list *ListCmd, f *cmdutil.Factory) *cobra.Command {
	opts := &contracts.ListOptions{}

	cmd := &cobra.Command{
		Use:           msg.Usage,
		Short:         msg.ShortDescription,
		Long:          msg.LongDescription,
		SilenceUsage:  true,
		SilenceErrors: true,
		Example: heredoc.Doc(`
			$ azion list application
			$ azion list application --details
			$ azion list application --filter "my-app"
			$ azion list application --order-by "name"
			$ azion list application --order-by "-name"
			$ azion list application --page 1
			$ azion list application --page-size 5
		`),
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := PrintTable(cmd, list, f, opts); err != nil {
				return fmt.Errorf(msg.ErrorGetAll.Error(), err)
			}
			return nil
		},
	}

	flags := cmd.Flags()
	flags.BoolP("help", "h", false, msg.HelpFlag)
	cmdutil.AddAzionApiFlags(cmd, opts)

	return cmd
}

func PrintTable(cmd *cobra.Command, list *ListCmd, f *cmdutil.Factory, opts *contracts.ListOptions) error {
	ctx := context.Background()

	resp, err := list.ListApplications(ctx, opts)
	if err != nil {
		return err
	}

	listOut := output.ListOutput{}
	listOut.Columns = []string{"ID", "NAME", "VERSION", "VERSION STATE"}
	listOut.Out = f.IOStreams.Out
	listOut.Flags = f.Flags

	if opts.Details {
		listOut.Columns = []string{"ID", "NAME", "VERSION", "VERSION STATE", "DEBUG", "LAST EDITOR", "LAST MODIFIED"}
	}

	if resp == nil || len(resp.Results) == 0 {
		return output.Print(&listOut)
	}

	// Only the table is truncated: --format and --out export the whole name,
	// which scripts reuse as a filter.
	truncate := len(listOut.Flags.Format) == 0 && len(listOut.Flags.Out) == 0

	for _, v := range resp.Results {
		name := v.GetName()
		if truncate {
			name = utils.TruncateString(name)
		}

		var ln []string
		if opts.Details {
			lastModified := ""
			if v.LastModified != nil {
				lastModified = v.LastModified.Format(time.RFC3339)
			}
			ln = []string{
				fmt.Sprintf("%d", v.GetId()),
				name,
				v.GetVersionId(),
				v.GetVersionState(),
				fmt.Sprintf("%v", v.GetDebug()),
				v.GetLastEditor(),
				lastModified,
			}
		} else {
			ln = []string{
				fmt.Sprintf("%d", v.GetId()),
				name,
				v.GetVersionId(),
				v.GetVersionState(),
			}
		}

		listOut.Lines = append(listOut.Lines, ln)
	}

	return output.Print(&listOut)
}

func NewCmd(f *cmdutil.Factory) *cobra.Command {
	listCmd := NewListCmd(f)
	return NewCobraCmd(listCmd, f)
}
