package connector

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/MakeNowJust/heredoc"
	msg "github.com/aziontech/azion-cli/messages/connector"
	api "github.com/aziontech/azion-cli/pkg/api/connector"
	"github.com/aziontech/azion-cli/pkg/cmdutil"
	"github.com/aziontech/azion-cli/pkg/logger"
	"github.com/aziontech/azion-cli/pkg/output"
	"github.com/aziontech/azion-cli/pkg/registry"
	"github.com/aziontech/azion-cli/utils"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	"go.uber.org/zap"
)

type Fields struct {
	ID     int64
	InPath string
	Type   string
}

func NewCmd(f *cmdutil.Factory) *cobra.Command {
	fields := &Fields{}

	cmd := &cobra.Command{
		Use:           msg.Usage,
		Short:         msg.UpdateShortDescription,
		Long:          msg.UpdateLongDescription,
		SilenceUsage:  true,
		SilenceErrors: true,
		Example: heredoc.Doc(`
		$ azion update connector --connector-id 1234 --type http --file "update.json"
		$ azion update connector --file "update.json"
        `),
		RunE: func(cmd *cobra.Command, args []string) error {

			if !cmd.Flags().Changed("file") {
				answer, err := utils.AskInput(msg.UpdateAskConnectorFile)

				if err != nil {
					logger.Debug("Error while parsing answer", zap.Error(err))
					return utils.ErrorParseResponse
				}

				fields.InPath = answer
			}

			data, err := utils.ReadFlagFile(fields.InPath)
			if err != nil {
				logger.Debug("Failed to read file", zap.Error(err))
				return err
			}

			// the connector-id flag takes precedence over the "id" informed in the file
			hasID := cmd.Flags().Changed("connector-id")
			if !hasID {
				fileID := utils.FileID{}
				if err := json.Unmarshal(data, &fileID); err == nil && fileID.ID != nil {
					fields.ID = *fileID.ID
					hasID = true
				}
			}

			if !hasID {
				answer, err := utils.AskInput(msg.UpdateAskConnectorID)

				if err != nil {
					logger.Debug("Error while parsing answer", zap.Error(err))
					return utils.ErrorParseResponse
				}

				num, err := strconv.ParseInt(answer, 10, 64)
				if err != nil {
					logger.Debug("Error while converting answer to int64", zap.Error(err))
					return msg.ErrorConvertConnectorId
				}

				fields.ID = num
			}

			// the type flag takes precedence over the "type" informed in the file
			if !cmd.Flags().Changed("type") {
				fields.Type = api.TypeFromJSON(data)
			}

			if fields.Type == "" {
				answer, err := utils.AskInput(msg.UpdateAskConnectorType)

				if err != nil {
					logger.Debug("Error while parsing answer", zap.Error(err))
					return utils.ErrorParseResponse
				}

				fields.Type = answer
			}

			if !api.IsValidType(fields.Type) {
				return fmt.Errorf(msg.ErrorInvalidType.Error(), fields.Type, strings.Join(api.Types, ", "))
			}

			request, err := api.ParseUpdateRequest(data, fields.Type)
			if err != nil {
				logger.Debug("Failed to unmarshal file", zap.Error(err))
				return fmt.Errorf(msg.ErrorParseConnectorFile.Error(), err, fields.Type)
			}

			client := registry.Connector(f)

			ctx := context.Background()
			response, err := client.Update(ctx, request, fields.ID)

			if err != nil {
				return fmt.Errorf(msg.ErrorUpdateConnector.Error(), err)
			}

			id := api.ID(response)

			updateOut := output.GeneralOutput{
				Msg:   fmt.Sprintf(msg.UpdateOutputSuccess, id),
				Out:   f.IOStreams.Out,
				Flags: f.Flags,
			}
			return output.Print(&updateOut)
		},
	}

	flags := cmd.Flags()
	addFlags(flags, fields)

	return cmd
}

func addFlags(flags *pflag.FlagSet, fields *Fields) {
	flags.Int64Var(&fields.ID, "connector-id", 0, msg.FlagID)
	flags.StringVar(&fields.InPath, "file", "", msg.UpdateFlagFile)
	flags.StringVar(&fields.Type, "type", "", msg.FlagType)
	flags.BoolP("help", "h", false, msg.UpdateHelpFlag)
}
