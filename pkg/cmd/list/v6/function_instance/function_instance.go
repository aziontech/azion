package functioninstance

import (
	"context"
	"fmt"
	"time"

	"github.com/MakeNowJust/heredoc"
	msg "github.com/aziontech/azion-cli/messages/list/function_instance"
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
	AskInput      func(string) (string, error)
	ListInstances func(context.Context, int64, *contracts.ListOptions) (*sdk.PaginatedFunctionInstanceList, error)
	ApplicationID int64
}

func NewListCmd(f *cmdutil.Factory) *ListCmd {
	return &ListCmd{
		Io:       f.IOStreams,
		AskInput: utils.AskInput,
		ListInstances: func(ctx context.Context, applicationID int64, opts *contracts.ListOptions) (*sdk.PaginatedFunctionInstanceList, error) {
			return registry.ApplicationsV6(f).ListAppFunctionInstances(ctx, applicationID, opts)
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
			$ azion list function-instance --application-id 16736354321
			$ azion list function-instance --application-id 16736354321 --details
			$ azion list function-instance --application-id 16736354321 --filter "auth"
			$ azion list function-instance --application-id 16736354321 --order-by "-name"
			$ azion list function-instance --application-id 16736354321 --page 1 --page-size 5
		`),
		RunE: func(cmd *cobra.Command, _ []string) error {
			applicationID, err := cmdutil.ResolveID(cmd, "application-id", list.ApplicationID, list.AskInput, msg.AskInputApplicationId, msg.ErrorInvalidApplicationID)
			if err != nil {
				return err
			}
			list.ApplicationID = applicationID

			if err := PrintTable(list, f, opts); err != nil {
				return fmt.Errorf(msg.ErrorGetAll, err)
			}
			return nil
		},
	}

	cmdutil.AddAzionApiFlags(cmd, opts)
	cmd.Flags().Int64Var(&list.ApplicationID, "application-id", 0, msg.ApplicationIdFlag)
	cmd.Flags().BoolP("help", "h", false, msg.HelpFlag)

	return cmd
}

func PrintTable(list *ListCmd, f *cmdutil.Factory, opts *contracts.ListOptions) error {
	resp, err := list.ListInstances(context.Background(), list.ApplicationID, opts)
	if err != nil {
		return err
	}

	listOut := output.ListOutput{}
	listOut.Columns = []string{"ID", "NAME", "FUNCTION"}
	listOut.Out = f.IOStreams.Out
	listOut.Flags = f.Flags

	if opts.Details {
		listOut.Columns = []string{"ID", "NAME", "FUNCTION", "LAST EDITOR", "LAST MODIFIED"}
	}

	if resp == nil {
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

		ln := []string{fmt.Sprintf("%d", v.GetId()), name, fmt.Sprintf("%d", v.GetFunction())}
		if opts.Details {
			// An instance the API returns without a modification date gets
			// an empty column, not the zero date.
			lastModified := ""
			if t := v.GetLastModified(); !t.IsZero() {
				lastModified = t.Format(time.RFC3339)
			}
			ln = append(ln, v.GetLastEditor(), lastModified)
		}

		listOut.Lines = append(listOut.Lines, ln)
	}

	return output.Print(&listOut)
}

func NewCmd(f *cmdutil.Factory) *cobra.Command {
	return NewCobraCmd(NewListCmd(f), f)
}
