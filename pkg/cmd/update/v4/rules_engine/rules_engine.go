package rules_engine

import (
	"context"
	"fmt"
	"strconv"

	"github.com/MakeNowJust/heredoc"
	msg "github.com/aziontech/azion-cli/messages/update/rules_engine"
	api "github.com/aziontech/azion-cli/pkg/api/rules_engine"
	"github.com/aziontech/azion-cli/pkg/cmdutil"
	"github.com/aziontech/azion-cli/pkg/logger"
	"github.com/aziontech/azion-cli/pkg/output"
	"github.com/aziontech/azion-cli/pkg/registry"
	"github.com/aziontech/azion-cli/utils"
	"github.com/spf13/cobra"
	"go.uber.org/zap"
)

type Fields struct {
	ApplicationID int64
	RuleID        int64
	Phase         string
	Path          string
}

func NewCmd(f *cmdutil.Factory) *cobra.Command {
	fields := &Fields{}

	cmd := &cobra.Command{
		Use:           msg.Usage,
		Short:         msg.ShortDescription,
		Long:          msg.LongDescription,
		SilenceUsage:  true,
		SilenceErrors: true,
		Example: heredoc.Doc(`
		$ azion update rules-engine -h"
		$ azion update rules-engine --rule-id 1234 --application-id 1673635839 --file ruleengine.json"
        `),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := validateUserInput(cmd, fields); err != nil {
				return err
			}

			var id int64
			client := registry.RulesEngine(f)
			switch fields.Phase {
			case "request":
				request := api.UpdateRulesEngineRequest{}

				err := utils.FlagFileUnmarshalJSON(fields.Path, &request)
				if err == nil {
					err = api.ValidateBehaviors(request.Behaviors)
				}
				if err != nil {
					logger.Debug("Error while parsing <"+fields.Path+"> file", zap.Error(err))
					return utils.ErrorUnmarshalReader
				}

				request.ApplicationID = fields.ApplicationID
				request.RulesID = fields.RuleID
				response, err := client.UpdateRequest(context.Background(), &request)
				if err != nil {
					return fmt.Errorf(msg.ErrorUpdate.Error(), err)
				}
				id = response.GetId()
			case "response":
				request := api.UpdateRulesEngineResponse{}

				err := utils.FlagFileUnmarshalJSON(fields.Path, &request)
				if err == nil {
					err = api.ValidateBehaviors(request.Behaviors)
				}
				if err != nil {
					logger.Debug("Error while parsing <"+fields.Path+"> file", zap.Error(err))
					return utils.ErrorUnmarshalReader
				}

				request.ApplicationID = fields.ApplicationID
				request.RulesID = fields.RuleID
				response, err := client.UpdateResponse(context.Background(), &request)
				if err != nil {
					return fmt.Errorf(msg.ErrorUpdate.Error(), err)
				}
				id = response.GetId()
			default:
				return msg.ErrorInvalidPhase
			}

			updateOut := output.GeneralOutput{
				Msg:   fmt.Sprintf(msg.OutputSuccess, id),
				Out:   f.IOStreams.Out,
				Flags: f.Flags,
			}
			return output.Print(&updateOut)
		},
	}

	flags := cmd.Flags()
	flags.Int64Var(&fields.ApplicationID, "application-id", 0, msg.FlagApplicationID)
	flags.Int64Var(&fields.RuleID, "rule-id", 0, msg.FlagRulesEngineID)
	flags.StringVar(&fields.Phase, "phase", "", msg.RulesEnginePhase)
	flags.StringVar(&fields.Path, "file", "", msg.FlagFile)
	flags.BoolP("help", "h", false, msg.FlagHelp)
	return cmd
}

func validateUserInput(cmd *cobra.Command, fields *Fields) error {
	if !cmd.Flags().Changed("application-id") {
		answer, err := utils.AskInput(msg.AskInputApplicationID)
		if err != nil {
			return err
		}

		num, err := strconv.ParseInt(answer, 10, 64)
		if err != nil {
			logger.Debug("Error while converting answer to int64", zap.Error(err))
			return msg.ErrorConvertApplicationID
		}

		fields.ApplicationID = num
	}

	if !cmd.Flags().Changed("rule-id") {
		answer, err := utils.AskInput(msg.AskInputRulesID)
		if err != nil {
			return err
		}

		num, err := strconv.ParseInt(answer, 10, 64)
		if err != nil {
			logger.Debug("Error while converting answer to int64", zap.Error(err))
			return msg.ErrorConvertRulesID
		}

		fields.RuleID = num
	}

	if !cmd.Flags().Changed("phase") {
		answer, err := utils.AskInput(msg.AskInputPhase)
		if err != nil {
			return err
		}

		fields.Phase = answer
	}

	if !cmd.Flags().Changed("file") {
		answer, err := utils.AskInput(msg.AskInputPathFile)
		if err != nil {
			return err
		}

		fields.Path = answer
	}

	return nil
}
