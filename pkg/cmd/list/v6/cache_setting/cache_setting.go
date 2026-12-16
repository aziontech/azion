package cachesetting

import (
	"context"
	"fmt"
	"strconv"

	"github.com/MakeNowJust/heredoc"
	msg "github.com/aziontech/azion-cli/messages/cache_setting"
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
	ListCaches    func(context.Context, int64, *contracts.ListOptions) (*sdk.PaginatedCacheSettingList, error)
	ApplicationID int64
}

func NewListCmd(f *cmdutil.Factory) *ListCmd {
	return &ListCmd{
		Io:       f.IOStreams,
		AskInput: utils.AskInput,
		ListCaches: func(ctx context.Context, applicationID int64, opts *contracts.ListOptions) (*sdk.PaginatedCacheSettingList, error) {
			return registry.ApplicationsV6(f).ListAppCacheSettings(ctx, applicationID, opts)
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
			$ azion list cache-setting --application-id 16736354321
			$ azion list cache-setting --application-id 16736354321 --details
			$ azion list cache-setting --application-id 16736354321 --filter "images"
			$ azion list cache-setting --application-id 16736354321 --order-by "-name"
			$ azion list cache-setting --application-id 16736354321 --page 1 --page-size 5
		`),
		RunE: func(cmd *cobra.Command, _ []string) error {
			applicationID, err := cmdutil.ResolveID(cmd, "application-id", list.ApplicationID, list.AskInput, msg.ListAskInputApplicationID, msg.ErrorInvalidApplicationID)
			if err != nil {
				return err
			}
			list.ApplicationID = applicationID

			if err := PrintTable(list, f, opts); err != nil {
				return fmt.Errorf(msg.ErrorListCacheSettings.Error(), err)
			}
			return nil
		},
	}

	cmdutil.AddAzionApiFlags(cmd, opts)
	cmd.Flags().Int64Var(&list.ApplicationID, "application-id", 0, msg.FlagApplicationID)
	cmd.Flags().BoolP("help", "h", false, msg.ListHelpFlag)

	return cmd
}

func PrintTable(list *ListCmd, f *cmdutil.Factory, opts *contracts.ListOptions) error {
	resp, err := list.ListCaches(context.Background(), list.ApplicationID, opts)
	if err != nil {
		return err
	}

	listOut := output.ListOutput{}
	listOut.Columns = []string{"ID", "NAME", "BROWSER CACHE"}
	listOut.Out = f.IOStreams.Out
	listOut.Flags = f.Flags

	if opts.Details {
		listOut.Columns = []string{"ID", "NAME", "BROWSER CACHE", "BROWSER MAX AGE", "CACHE", "CACHE MAX AGE", "TIERED CACHE"}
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

		// The SDK getters are nil-safe: a module the API leaves out reads as
		// its zero value.
		browser := v.GetBrowserCache()
		ln := []string{fmt.Sprintf("%d", v.GetId()), name, browser.GetBehavior()}
		if opts.Details {
			modules := v.GetModules()
			cache := modules.GetCache()
			tiered := cache.GetTieredCache()
			ln = append(ln,
				fmt.Sprintf("%d", browser.GetMaxAge()),
				cache.GetBehavior(),
				fmt.Sprintf("%d", cache.GetMaxAge()),
				strconv.FormatBool(tiered.GetEnabled()),
			)
		}

		listOut.Lines = append(listOut.Lines, ln)
	}

	return output.Print(&listOut)
}

func NewCmd(f *cmdutil.Factory) *cobra.Command {
	return NewCobraCmd(NewListCmd(f), f)
}
