package rulesengine

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"

	"github.com/MakeNowJust/heredoc"
	msg "github.com/aziontech/azion-cli/messages/update/rules_engine"
	"github.com/aziontech/azion-cli/pkg/cmdutil"
	"github.com/aziontech/azion-cli/pkg/logger"
	"github.com/aziontech/azion-cli/pkg/output"
	"github.com/aziontech/azion-cli/pkg/registry"
	"github.com/aziontech/azion-cli/utils"
	sdk "github.com/aziontech/azionapi-v6-go-sdk/azion-api"
	"github.com/spf13/cobra"
	"go.uber.org/zap"
)

// Fields are the v4 command's. The update is a PATCH: only what the file
// sets changes, and v6 rules have no active setting.
type Fields struct {
	ApplicationID int64
	RuleID        int64
	Phase         string
	Path          string
}

// askInput prompts for a missing input; tests replace it.
var askInput = utils.AskInput

func NewCmd(f *cmdutil.Factory) *cobra.Command {
	fields := &Fields{}

	cmd := &cobra.Command{
		Use:           msg.Usage,
		Short:         msg.ShortDescription,
		Long:          msg.LongDescription,
		SilenceUsage:  true,
		SilenceErrors: true,
		Example: heredoc.Doc(`
		$ azion update rules-engine --application-id 1673635839 --rule-id 1234 --phase request --file ./rule.json
		$ azion update rules-engine --application-id 1673635839 --rule-id 1234 --phase response --file ./rule.json
        `),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := askMissingInputs(cmd, fields); err != nil {
				return err
			}

			client := registry.ApplicationsV6(f)
			ctx := context.Background()

			var id int64
			switch fields.Phase {
			case "request":
				request := sdk.PatchedRequestPhaseRuleRequest{}
				if err := readFile(fields.Path, &request); err != nil {
					return err
				}

				response, err := client.PartialUpdateApplicationRequestRule(ctx, fields.ApplicationID, fields.RuleID, request)
				if err != nil {
					return fmt.Errorf(msg.ErrorUpdate.Error(), err)
				}
				id = response.GetId()
			case "response":
				request := sdk.PatchedResponsePhaseRuleRequest{}
				if err := readFile(fields.Path, &request); err != nil {
					return err
				}

				response, err := client.PartialUpdateApplicationResponseRule(ctx, fields.ApplicationID, fields.RuleID, request)
				if err != nil {
					return fmt.Errorf(msg.ErrorUpdate.Error(), err)
				}
				id = response.GetId()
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

// readFile reads the PATCH body from path. A file that sets no field would
// send an empty PATCH, which is refused instead.
func readFile(path string, request any) error {
	if err := utils.FlagFileUnmarshalJSON(path, request); err != nil {
		logger.Debug("Error while parsing <"+path+"> file", zap.Error(err))
		return utils.ErrorUnmarshalReader
	}

	body, err := json.Marshal(request)
	if err != nil {
		return err
	}
	if string(body) == "{}" {
		return msg.ErrorNoFieldInformed
	}
	return nil
}

// askMissingInputs asks for each input whose flag was not given. The phase is
// checked before the file is asked for, so a wrong phase fails at once.
func askMissingInputs(cmd *cobra.Command, fields *Fields) error {
	if !cmd.Flags().Changed("application-id") {
		answer, err := askInput(msg.AskInputApplicationID)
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
		answer, err := askInput(msg.AskInputRulesID)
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
		answer, err := askInput(msg.AskInputPhase)
		if err != nil {
			return err
		}

		fields.Phase = answer
	}

	if fields.Phase != "request" && fields.Phase != "response" {
		return msg.ErrorInvalidPhase
	}

	if !cmd.Flags().Changed("file") {
		answer, err := askInput(msg.AskInputPathFile)
		if err != nil {
			return err
		}

		fields.Path = answer
	}

	return nil
}
