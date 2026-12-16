package workloaddeployment

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/MakeNowJust/heredoc"
	msg "github.com/aziontech/azion-cli/messages/list/workload_deployment"
	"github.com/aziontech/azion-cli/pkg/cmdutil"
	"github.com/aziontech/azion-cli/pkg/contracts"
	"github.com/aziontech/azion-cli/pkg/iostreams"
	"github.com/aziontech/azion-cli/pkg/logger"
	"github.com/aziontech/azion-cli/pkg/output"
	"github.com/aziontech/azion-cli/pkg/registry"
	"github.com/aziontech/azion-cli/utils"
	sdk "github.com/aziontech/azionapi-v6-go-sdk/azion-api"
	"github.com/spf13/cobra"
	"go.uber.org/zap"
)

type ListCmd struct {
	Io              *iostreams.IOStreams
	AskInput        func(string) (string, error)
	ListDeployments func(context.Context, int64, *contracts.ListOptions) (*sdk.PaginatedWorkloadDeploymentList, error)
	WorkloadID      int64
}

func NewListCmd(f *cmdutil.Factory) *ListCmd {
	return &ListCmd{
		Io: f.IOStreams,
		AskInput: func(prompt string) (string, error) {
			return utils.AskInput(prompt)
		},
		ListDeployments: func(ctx context.Context, workloadID int64, opts *contracts.ListOptions) (*sdk.PaginatedWorkloadDeploymentList, error) {
			return registry.WorkloadsV6(f).ListDeployments(ctx, workloadID, opts)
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
			$ azion list workload-deployment --workload-id 1234
			$ azion list workload-deployment --workload-id 1234 --details
			$ azion list workload-deployment --workload-id 1234 --filter "my-deployment"
			$ azion list workload-deployment --workload-id 1234 --order-by "-name"
			$ azion list workload-deployment --workload-id 1234 --page 1 --page-size 5
		`),
		RunE: func(cmd *cobra.Command, _ []string) error {
			if !cmd.Flags().Changed("workload-id") {
				answer, err := list.AskInput(msg.AskListInput)
				if err != nil {
					return err
				}

				num, err := strconv.ParseInt(answer, 10, 64)
				if err != nil {
					logger.Debug("Error while converting answer to int64", zap.Error(err))
					return msg.ErrorConvertId
				}

				list.WorkloadID = num
			}

			if err := PrintTable(list, f, opts); err != nil {
				return fmt.Errorf(msg.ErrorListWorkloadDeployments.Error(), err)
			}
			return nil
		},
	}

	cmd.Flags().Int64Var(&list.WorkloadID, "workload-id", 0, msg.WorkloadIdFlag)
	cmd.Flags().BoolP("help", "h", false, msg.HelpFlag)
	cmdutil.AddAzionApiFlags(cmd, opts)

	return cmd
}

func PrintTable(list *ListCmd, f *cmdutil.Factory, opts *contracts.ListOptions) error {
	resp, err := list.ListDeployments(context.Background(), list.WorkloadID, opts)
	if err != nil {
		return err
	}

	listOut := output.ListOutput{}
	listOut.Columns = []string{"ID", "NAME", "CURRENT", "ACTIVE"}
	listOut.Out = f.IOStreams.Out
	listOut.Flags = f.Flags

	if opts.Details {
		listOut.Columns = []string{
			"ID", "NAME", "CURRENT", "ACTIVE", "APPLICATION", "FIREWALL",
			"CUSTOM PAGE", "LAST EDITOR", "LAST MODIFIED",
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
			attrs := v.GetStrategy().Attributes
			lastModified := ""
			if v.LastModified != nil {
				lastModified = v.LastModified.Format(time.RFC3339)
			}
			ln = []string{
				fmt.Sprintf("%d", v.GetId()),
				name,
				fmt.Sprintf("%t", v.GetCurrent()),
				fmt.Sprintf("%t", v.GetActive()),
				fmt.Sprintf("%d", attrs.GetApplication()),
				optionalID(attrs.Firewall),
				optionalID(attrs.CustomPage),
				v.GetLastEditor(),
				lastModified,
			}
		} else {
			ln = []string{
				fmt.Sprintf("%d", v.GetId()),
				name,
				fmt.Sprintf("%t", v.GetCurrent()),
				fmt.Sprintf("%t", v.GetActive()),
			}
		}

		listOut.Lines = append(listOut.Lines, ln)
	}

	return output.Print(&listOut)
}

// optionalID prints a nullable ID, empty when it is not set, instead of the
// 0 its getter returns.
func optionalID(id sdk.NullableInt64) string {
	if id.Get() == nil {
		return ""
	}
	return fmt.Sprintf("%d", *id.Get())
}

func NewCmd(f *cmdutil.Factory) *cobra.Command {
	return NewCobraCmd(NewListCmd(f), f)
}
