package rulesengine

import (
	"context"
	"fmt"
	"strconv"

	"github.com/MakeNowJust/heredoc"
	msg "github.com/aziontech/azion-cli/messages/delete/rules_engine"
	"github.com/aziontech/azion-cli/pkg/cmdutil"
	"github.com/aziontech/azion-cli/pkg/iostreams"
	"github.com/aziontech/azion-cli/pkg/logger"
	"github.com/aziontech/azion-cli/pkg/output"
	"github.com/aziontech/azion-cli/pkg/registry"
	"github.com/aziontech/azion-cli/utils"
	"github.com/spf13/cobra"
	"go.uber.org/zap"
)

// DeleteCmd is the v4 command: --phase defaults to request.
type DeleteCmd struct {
	Io                 *iostreams.IOStreams
	AskInput           func(string) (string, error)
	DeleteRuleRequest  func(context.Context, int64, int64) error
	DeleteRuleResponse func(context.Context, int64, int64) error
	ApplicationID      int64
	Phase              string
	RuleID             int64
}

func NewDeleteCmd(f *cmdutil.Factory) *DeleteCmd {
	return &DeleteCmd{
		Io:       f.IOStreams,
		AskInput: utils.AskInput,
		DeleteRuleRequest: func(ctx context.Context, appID, ruleID int64) error {
			return registry.ApplicationsV6(f).DeleteApplicationRequestRule(ctx, appID, ruleID)
		},
		DeleteRuleResponse: func(ctx context.Context, appID, ruleID int64) error {
			return registry.ApplicationsV6(f).DeleteApplicationResponseRule(ctx, appID, ruleID)
		},
	}
}

func NewCobraCmd(delete *DeleteCmd, f *cmdutil.Factory) *cobra.Command {
	cobraCmd := &cobra.Command{
		Use:           msg.Usage,
		Short:         msg.ShortDescription,
		Long:          msg.LongDescription,
		SilenceUsage:  true,
		SilenceErrors: true,
		Example: heredoc.Doc(`
		$ azion delete rules-engine --application-id 1673635839 --rule-id 1234
		$ azion delete rules-engine --application-id 1673635839 --rule-id 1234 --phase response
		`),
		RunE: func(cmd *cobra.Command, args []string) error {
			if delete.Phase != "request" && delete.Phase != "response" {
				return msg.ErrorInvalidPhase
			}

			if !cmd.Flags().Changed("rule-id") {
				answer, err := delete.AskInput(msg.AskInputRulesId)
				if err != nil {
					return err
				}

				num, err := strconv.ParseInt(answer, 10, 64)
				if err != nil {
					logger.Debug("Error while converting answer to int64", zap.Error(err))
					return msg.ErrorConvertIdRule
				}

				delete.RuleID = num
			}

			if !cmd.Flags().Changed("application-id") {
				answer, err := delete.AskInput(msg.AskInputApplicationId)
				if err != nil {
					return err
				}

				num, err := strconv.ParseInt(answer, 10, 64)
				if err != nil {
					logger.Debug("Error while converting answer to int64", zap.Error(err))
					return msg.ErrorConvertIdApplication
				}

				delete.ApplicationID = num
			}

			ctx := context.Background()
			var err error
			if delete.Phase == "request" {
				err = delete.DeleteRuleRequest(ctx, delete.ApplicationID, delete.RuleID)
			} else {
				err = delete.DeleteRuleResponse(ctx, delete.ApplicationID, delete.RuleID)
			}
			if err != nil {
				return fmt.Errorf(msg.ErrorFailToDelete.Error(), err)
			}

			deleteOut := output.GeneralOutput{
				Msg:   fmt.Sprintf(msg.DeleteOutputSuccess, delete.RuleID),
				Out:   f.IOStreams.Out,
				Flags: f.Flags,
			}
			return output.Print(&deleteOut)
		},
	}

	cobraCmd.Flags().Int64Var(&delete.RuleID, "rule-id", 0, msg.FlagRuleID)
	cobraCmd.Flags().Int64Var(&delete.ApplicationID, "application-id", 0, msg.FlagAppID)
	cobraCmd.Flags().StringVar(&delete.Phase, "phase", "request", msg.FlagPhase)
	cobraCmd.Flags().BoolP("help", "h", false, msg.HelpFlag)

	return cobraCmd
}

func NewCmd(f *cmdutil.Factory) *cobra.Command {
	return NewCobraCmd(NewDeleteCmd(f), f)
}
