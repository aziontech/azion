package rulesengine

import (
	"context"
	"fmt"
	"strconv"

	"github.com/MakeNowJust/heredoc"
	msg "github.com/aziontech/azion-cli/messages/create/rules_engine"
	"github.com/aziontech/azion-cli/pkg/cmdutil"
	"github.com/aziontech/azion-cli/pkg/logger"
	"github.com/aziontech/azion-cli/pkg/output"
	"github.com/aziontech/azion-cli/pkg/registry"
	"github.com/aziontech/azion-cli/utils"
	sdk "github.com/aziontech/azionapi-v6-go-sdk/azion-api"
	"github.com/spf13/cobra"
	"go.uber.org/zap"
)

// Fields are the v4 command's. The rule itself (name, description, criteria
// and behaviors) only comes from --file: v6 rules have no active setting.
type Fields struct {
	ApplicationID int64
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
        $ azion create rules-engine --application-id 1679423488 --phase request --file ./rule.json
        $ azion create rules-engine --application-id 1679423488 --phase response --file ./rule.json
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
				request := sdk.RequestPhaseRuleRequest{}
				if err := utils.FlagFileUnmarshalJSON(fields.Path, &request); err != nil {
					logger.Debug("Error while parsing <"+fields.Path+"> file", zap.Error(err))
					return utils.ErrorUnmarshalReader
				}

				response, err := client.CreateApplicationRequestRule(ctx, fields.ApplicationID, request)
				if err != nil {
					return fmt.Errorf(msg.ErrorCreateRulesEngine.Error(), err)
				}
				id = response.GetId()
			case "response":
				request := sdk.ResponsePhaseRuleRequest{}
				if err := utils.FlagFileUnmarshalJSON(fields.Path, &request); err != nil {
					logger.Debug("Error while parsing <"+fields.Path+"> file", zap.Error(err))
					return utils.ErrorUnmarshalReader
				}

				response, err := client.CreateApplicationResponseRule(ctx, fields.ApplicationID, request)
				if err != nil {
					return fmt.Errorf(msg.ErrorCreateRulesEngine.Error(), err)
				}
				id = response.GetId()
			}

			creatOut := output.GeneralOutput{
				Msg:   fmt.Sprintf(msg.OutputSuccess, id),
				Out:   f.IOStreams.Out,
				Flags: f.Flags,
			}
			return output.Print(&creatOut)
		},
	}

	flags := cmd.Flags()
	flags.Int64Var(&fields.ApplicationID, "application-id", 0, msg.FlagEdgeApplicationID)
	flags.StringVar(&fields.Phase, "phase", "", msg.FlagPhase)
	flags.StringVar(&fields.Path, "file", "", msg.FlagFile)
	flags.BoolP("help", "h", false, msg.HelpFlag)
	return cmd
}

// askMissingInputs asks for each input whose flag was not given. The phase is
// checked before the file is asked for, so a wrong phase fails at once.
func askMissingInputs(cmd *cobra.Command, fields *Fields) error {
	if !cmd.Flags().Changed("application-id") {
		answer, err := askInput(msg.AskInputApplicationId)
		if err != nil {
			return err
		}

		num, err := strconv.ParseInt(answer, 10, 64)
		if err != nil {
			logger.Debug("Error while converting answer to int64", zap.Error(err))
			return msg.ErrorConvertApplicationId
		}

		fields.ApplicationID = num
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
