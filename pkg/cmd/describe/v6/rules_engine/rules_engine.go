package rulesengine

import (
	"context"
	"fmt"
	"strconv"

	"github.com/MakeNowJust/heredoc"
	msg "github.com/aziontech/azion-cli/messages/describe/rules_engine"
	"github.com/aziontech/azion-cli/pkg/cmdutil"
	"github.com/aziontech/azion-cli/pkg/iostreams"
	"github.com/aziontech/azion-cli/pkg/logger"
	"github.com/aziontech/azion-cli/pkg/output"
	"github.com/aziontech/azion-cli/pkg/registry"
	"github.com/aziontech/azion-cli/utils"
	sdk "github.com/aziontech/azionapi-v6-go-sdk/azion-api"
	"github.com/spf13/cobra"
	"go.uber.org/zap"
)

// DescribeCmd is the v4 command. Both phases come back as a ResponsePhaseRule:
// the SDK types the request rule read that way, and the fields are the same.
type DescribeCmd struct {
	Io                     *iostreams.IOStreams
	AskInput               func(string) (string, error)
	GetRulesEngineRequest  func(context.Context, int64, int64) (*sdk.ResponsePhaseRule, error)
	GetRulesEngineResponse func(context.Context, int64, int64) (*sdk.ResponsePhaseRule, error)
	ApplicationID          int64
	Phase                  string
	RuleID                 int64
}

func NewDescribeCmd(f *cmdutil.Factory) *DescribeCmd {
	return &DescribeCmd{
		Io:       f.IOStreams,
		AskInput: utils.AskInput,
		GetRulesEngineRequest: func(ctx context.Context, appID, ruleID int64) (*sdk.ResponsePhaseRule, error) {
			return registry.ApplicationsV6(f).GetApplicationRequestRule(ctx, appID, ruleID)
		},
		GetRulesEngineResponse: func(ctx context.Context, appID, ruleID int64) (*sdk.ResponsePhaseRule, error) {
			return registry.ApplicationsV6(f).GetApplicationResponseRule(ctx, appID, ruleID)
		},
	}
}

func NewCobraCmd(describe *DescribeCmd, f *cmdutil.Factory) *cobra.Command {
	cobraCmd := &cobra.Command{
		Use:           msg.Usage,
		Short:         msg.ShortDescription,
		Long:          msg.LongDescription,
		SilenceUsage:  true,
		SilenceErrors: true,
		Example: heredoc.Doc(`
		$ azion describe rules-engine --application-id 1673635839 --rule-id 31223 --phase request
		$ azion describe rules-engine --application-id 1673635839 --rule-id 31223 --phase response --format json
		$ azion describe rules-engine --application-id 1673635839 --rule-id 31223 --phase request --out "./tmp/test.json"
		`),
		RunE: func(cmd *cobra.Command, args []string) error {
			if !cmd.Flags().Changed("rule-id") {
				answer, err := describe.AskInput(msg.AskInputRulesId)
				if err != nil {
					return err
				}

				num, err := strconv.ParseInt(answer, 10, 64)
				if err != nil {
					logger.Debug("Error while converting answer to int64", zap.Error(err))
					return msg.ErrorConvertIdRule
				}

				describe.RuleID = num
			}

			if !cmd.Flags().Changed("application-id") {
				answer, err := describe.AskInput(msg.AskInputApplicationId)
				if err != nil {
					return err
				}

				num, err := strconv.ParseInt(answer, 10, 64)
				if err != nil {
					logger.Debug("Error while converting answer to int64", zap.Error(err))
					return msg.ErrorConvertIdApplication
				}

				describe.ApplicationID = num
			}

			if !cmd.Flags().Changed("phase") {
				answer, err := describe.AskInput(msg.AskInputPhase)
				if err != nil {
					return err
				}

				describe.Phase = answer
			}

			ctx := context.Background()
			var rule *sdk.ResponsePhaseRule
			var err error
			switch describe.Phase {
			case "request":
				rule, err = describe.GetRulesEngineRequest(ctx, describe.ApplicationID, describe.RuleID)
			case "response":
				rule, err = describe.GetRulesEngineResponse(ctx, describe.ApplicationID, describe.RuleID)
			default:
				return msg.ErrorInvalidPhase
			}
			if err != nil {
				return fmt.Errorf(msg.ErrorGetRulesEngine.Error(), err)
			}

			// The last editor and last modified are nullable in the SDK model,
			// which the table would print as JSON; --format json carries them.
			fields := map[string]string{
				"Id":          "Rules Engine ID",
				"Name":        "Name",
				"Description": "Description",
				"Order":       "Order",
				"Criteria":    "Criteria",
				"Behaviors":   "Behaviors",
				"CreatedAt":   "Created At",
			}

			describeOut := output.DescribeOutput{
				GeneralOutput: output.GeneralOutput{
					Out:   f.IOStreams.Out,
					Flags: f.Flags,
				},
				Fields: fields,
				Values: rule,
			}
			return output.Print(&describeOut)
		},
	}

	cobraCmd.Flags().Int64Var(&describe.ApplicationID, "application-id", 0, msg.FlagAppID)
	cobraCmd.Flags().Int64Var(&describe.RuleID, "rule-id", 0, msg.FlagRuleID)
	cobraCmd.Flags().StringVar(&describe.Phase, "phase", "", msg.FlagPhase)
	cobraCmd.Flags().BoolP("help", "h", false, msg.HelpFlag)

	return cobraCmd
}

func NewCmd(f *cmdutil.Factory) *cobra.Command {
	return NewCobraCmd(NewDescribeCmd(f), f)
}
