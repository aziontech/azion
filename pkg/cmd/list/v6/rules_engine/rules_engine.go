package rulesengine

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/MakeNowJust/heredoc"
	msg "github.com/aziontech/azion-cli/messages/list/rules_engine"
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

// ListCmd is the v4 command: --phase defaults to request. v6 rules have no
// active setting, so --details shows when and by whom a rule last changed.
type ListCmd struct {
	Io                      *iostreams.IOStreams
	AskInput                func(string) (string, error)
	ListRulesEngineRequest  func(context.Context, int64, *contracts.ListOptions) (*sdk.PaginatedRequestPhaseRuleList, error)
	ListRulesEngineResponse func(context.Context, int64, *contracts.ListOptions) (*sdk.PaginatedResponsePhaseRuleList, error)
	ApplicationID           int64
	Phase                   string
}

func NewListCmd(f *cmdutil.Factory) *ListCmd {
	return &ListCmd{
		Io:       f.IOStreams,
		AskInput: utils.AskInput,
		ListRulesEngineRequest: func(ctx context.Context, appID int64, opts *contracts.ListOptions) (*sdk.PaginatedRequestPhaseRuleList, error) {
			return registry.ApplicationsV6(f).ListApplicationRequestRules(ctx, appID, opts)
		},
		ListRulesEngineResponse: func(ctx context.Context, appID int64, opts *contracts.ListOptions) (*sdk.PaginatedResponsePhaseRuleList, error) {
			return registry.ApplicationsV6(f).ListApplicationResponseRules(ctx, appID, opts)
		},
	}
}

func NewCobraCmd(list *ListCmd, f *cmdutil.Factory) *cobra.Command {
	opts := &contracts.ListOptions{}

	cmd := &cobra.Command{
		Use:           msg.RulesEngineListUsage,
		Short:         msg.RulesEngineListShortDescription,
		Long:          msg.RulesEngineListLongDescription,
		SilenceUsage:  true,
		SilenceErrors: true,
		Example: heredoc.Doc(`
			$ azion list rules-engine --application-id 1673635839
			$ azion list rules-engine --application-id 1673635839 --phase response
			$ azion list rules-engine --application-id 1673635839 --details
			$ azion list rules-engine --application-id 1673635839 --filter "redirect"
			$ azion list rules-engine --application-id 1673635839 --order-by "name"
			$ azion list rules-engine --application-id 1673635839 --order-by "-name"
			$ azion list rules-engine --application-id 1673635839 --page 1 --page-size 5
		`),
		RunE: func(cmd *cobra.Command, _ []string) error {
			if list.Phase != "request" && list.Phase != "response" {
				return msg.ErrorInvalidPhase
			}

			if !cmd.Flags().Changed("application-id") {
				answer, err := list.AskInput(msg.AskInputApplicationId)
				if err != nil {
					return err
				}

				num, err := strconv.ParseInt(answer, 10, 64)
				if err != nil {
					logger.Debug("Error while converting answer to int64", zap.Error(err))
					return msg.ErrorConvertIdApplication
				}

				list.ApplicationID = num
			}

			if err := PrintTable(list, f, opts); err != nil {
				return fmt.Errorf(msg.ErrorGetRulesEngines.Error(), err)
			}
			return nil
		},
	}

	cmdutil.AddAzionApiFlags(cmd, opts)
	cmd.Flags().Int64Var(&list.ApplicationID, "application-id", 0, msg.ApplicationFlagId)
	cmd.Flags().StringVar(&list.Phase, "phase", "request", msg.RulesEnginePhase)
	cmd.Flags().BoolP("help", "h", false, msg.RulesEngineListHelpFlag)

	return cmd
}

// rule is what the table reads from a rule of either phase.
type rule interface {
	GetId() int64
	GetName() string
	GetDescription() string
	GetOrder() int32
	GetLastEditor() string
	GetLastModified() time.Time
}

func PrintTable(list *ListCmd, f *cmdutil.Factory, opts *contracts.ListOptions) error {
	ctx := context.Background()

	var rules []rule
	switch list.Phase {
	case "request":
		resp, err := list.ListRulesEngineRequest(ctx, list.ApplicationID, opts)
		if err != nil {
			return err
		}
		if resp != nil {
			for i := range resp.Results {
				rules = append(rules, &resp.Results[i])
			}
		}
	case "response":
		resp, err := list.ListRulesEngineResponse(ctx, list.ApplicationID, opts)
		if err != nil {
			return err
		}
		if resp != nil {
			for i := range resp.Results {
				rules = append(rules, &resp.Results[i])
			}
		}
	}

	listOut := output.ListOutput{}
	listOut.Columns = []string{"ID", "NAME"}
	listOut.Out = f.IOStreams.Out
	listOut.Flags = f.Flags

	if opts.Details {
		listOut.Columns = []string{"ID", "NAME", "ORDER", "PHASE", "DESCRIPTION", "LAST EDITOR", "LAST MODIFIED"}
	}

	// Only the table is truncated: --format and --out export the whole name,
	// which scripts reuse as a filter.
	truncate := len(listOut.Flags.Format) == 0 && len(listOut.Flags.Out) == 0

	for _, r := range rules {
		name := r.GetName()
		if truncate {
			name = utils.TruncateString(name)
		}

		if !opts.Details {
			listOut.Lines = append(listOut.Lines, []string{fmt.Sprintf("%d", r.GetId()), name})
			continue
		}

		lastModified := ""
		if t := r.GetLastModified(); !t.IsZero() {
			lastModified = t.Format(time.RFC3339)
		}
		listOut.Lines = append(listOut.Lines, []string{
			fmt.Sprintf("%d", r.GetId()),
			name,
			fmt.Sprintf("%d", r.GetOrder()),
			list.Phase,
			r.GetDescription(),
			r.GetLastEditor(),
			lastModified,
		})
	}

	return output.Print(&listOut)
}

func NewCmd(f *cmdutil.Factory) *cobra.Command {
	return NewCobraCmd(NewListCmd(f), f)
}
