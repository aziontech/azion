package deployment

import (
	"context"
	"fmt"
	"time"

	"github.com/MakeNowJust/heredoc"
	msg "github.com/aziontech/azion-cli/messages/list/deployment"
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
	Io              *iostreams.IOStreams
	ListDeployments func(context.Context, *contracts.ListOptions) (*sdk.PaginatedDeploymentList, error)
}

func NewListCmd(f *cmdutil.Factory) *ListCmd {
	return &ListCmd{
		Io: f.IOStreams,
		ListDeployments: func(ctx context.Context, opts *contracts.ListOptions) (*sdk.PaginatedDeploymentList, error) {
			return registry.DeploymentsV6(f).List(ctx, opts)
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
			$ azion list deployment
			$ azion list deployment --details
			$ azion list deployment --filter "my-deployment"
			$ azion list deployment --order-by "name"
			$ azion list deployment --order-by "-name"
			$ azion list deployment --page 1
			$ azion list deployment --page-size 5
		`),
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := PrintTable(list, f, opts); err != nil {
				return fmt.Errorf(msg.ErrorGetDeployments.Error(), err)
			}
			return nil
		},
	}

	cmd.Flags().BoolP("help", "h", false, msg.HelpFlag)
	cmdutil.AddAzionApiFlags(cmd, opts)

	return cmd
}

func PrintTable(list *ListCmd, f *cmdutil.Factory, opts *contracts.ListOptions) error {
	resp, err := list.ListDeployments(context.Background(), opts)
	if err != nil {
		return err
	}

	listOut := output.ListOutput{}
	listOut.Columns = []string{
		"ID", "NAME", "BINDING POLICY", "DEPLOYMENT POLICY", "VERSION", "VERSION STATE",
	}
	listOut.Out = f.IOStreams.Out
	listOut.Flags = f.Flags

	if opts.Details {
		listOut.Columns = []string{
			"ID", "NAME", "BINDING POLICY", "DEPLOYMENT POLICY",
			"VERSION", "VERSION STATE", "LAST EDITOR", "LAST MODIFIED",
		}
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

		ln := []string{
			fmt.Sprintf("%d", v.GetId()),
			name,
			v.GetBindingPolicy(),
			v.GetDeploymentPolicy(),
			v.GetVersionId(),
			v.GetVersionState(),
		}
		if opts.Details {
			lastModified := ""
			if t := v.LastModified.Get(); t != nil {
				lastModified = t.Format(time.RFC3339)
			}
			ln = append(ln,
				v.GetLastEditor(),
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
