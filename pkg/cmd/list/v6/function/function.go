package function

import (
	"context"
	"fmt"
	"time"

	"github.com/MakeNowJust/heredoc"
	msg "github.com/aziontech/azion-cli/messages/function"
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
	Io            *iostreams.IOStreams
	ListFunctions func(context.Context, *contracts.ListOptions) (*sdk.PaginatedFunctionSummaryList, error)
}

func NewListCmd(f *cmdutil.Factory) *ListCmd {
	return &ListCmd{
		Io: f.IOStreams,
		ListFunctions: func(ctx context.Context, opts *contracts.ListOptions) (*sdk.PaginatedFunctionSummaryList, error) {
			return registry.FunctionsV6(f).List(ctx, opts)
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
			$ azion list function
			$ azion list function --details
			$ azion list function --filter "my-function"
			$ azion list function --order-by "name"
			$ azion list function --order-by "-name"
			$ azion list function --page 1
			$ azion list function --page-size 5
		`),
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := PrintTable(list, f, opts); err != nil {
				return fmt.Errorf(msg.ErrorGetFunctions.Error(), err)
			}
			return nil
		},
	}

	cmd.Flags().BoolP("help", "h", false, msg.ListHelpFlag)
	cmdutil.AddAzionApiFlags(cmd, opts)

	return cmd
}

func PrintTable(list *ListCmd, f *cmdutil.Factory, opts *contracts.ListOptions) error {
	resp, err := list.ListFunctions(context.Background(), opts)
	if err != nil {
		return err
	}

	listOut := output.ListOutput{}
	listOut.Columns = []string{"ID", "NAME", "EXECUTION ENVIRONMENT", "VERSION", "VERSION STATE"}
	listOut.Out = f.IOStreams.Out
	listOut.Flags = f.Flags

	if opts.Details {
		listOut.Columns = []string{
			"ID", "NAME", "EXECUTION ENVIRONMENT", "VERSION", "VERSION STATE",
			"RUNTIME", "REFERENCE COUNT", "LAST EDITOR", "LAST MODIFIED",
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

		var ln []string
		if opts.Details {
			lastModified := ""
			if v.LastModified != nil {
				lastModified = v.LastModified.Format(time.RFC3339)
			}
			ln = []string{
				fmt.Sprintf("%d", v.GetId()),
				name,
				v.GetExecutionEnvironment(),
				v.GetVersionId(),
				v.GetVersionState(),
				v.GetRuntime(),
				fmt.Sprintf("%d", v.GetReferenceCount()),
				v.GetLastEditor(),
				lastModified,
			}
		} else {
			ln = []string{
				fmt.Sprintf("%d", v.GetId()),
				name,
				v.GetExecutionEnvironment(),
				v.GetVersionId(),
				v.GetVersionState(),
			}
		}

		listOut.Lines = append(listOut.Lines, ln)
	}

	return output.Print(&listOut)
}

func NewCmd(f *cmdutil.Factory) *cobra.Command {
	return NewCobraCmd(NewListCmd(f), f)
}
