package connector

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/MakeNowJust/heredoc"
	msg "github.com/aziontech/azion-cli/messages/connector"
	api "github.com/aziontech/azion-cli/pkg/api/v6/connectors"
	"github.com/aziontech/azion-cli/pkg/cmdutil"
	"github.com/aziontech/azion-cli/pkg/logger"
	"github.com/aziontech/azion-cli/pkg/output"
	"github.com/aziontech/azion-cli/pkg/registry"
	"github.com/aziontech/azion-cli/utils"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	"go.uber.org/zap"
)

// Fields are the v4 command's.
type Fields struct {
	ID   int64
	Type string
	Path string
}

// askInput prompts for a missing input; tests replace it.
var askInput = utils.AskInput

func NewCmd(f *cmdutil.Factory) *cobra.Command {
	fields := &Fields{}

	cmd := &cobra.Command{
		Use:           msg.Usage,
		Short:         msg.UpdateShortDescription,
		Long:          msg.UpdateLongDescriptionV6,
		SilenceUsage:  true,
		SilenceErrors: true,
		Example: heredoc.Doc(`
        $ azion update connector --connector-id 1234 --file "update.json"
        $ azion update connector --connector-id 1234 --type http --file "update.json"
        $ azion update connector --file "update.json"
        `),
		RunE: func(cmd *cobra.Command, args []string) error {
			if !cmd.Flags().Changed("file") {
				answer, err := askInput(msg.UpdateAskConnectorFile)
				if err != nil {
					logger.Debug("Error while parsing answer", zap.Error(err))
					return utils.ErrorParseResponse
				}
				fields.Path = answer
			}

			data, err := utils.ReadFlagFile(fields.Path)
			if err != nil {
				logger.Debug("Failed to read file", zap.Error(err))
				return err
			}

			fileType, typeInFile, err := api.FileType(data)
			if err != nil {
				logger.Debug("Error while parsing <"+fields.Path+"> file", zap.Error(err))
				return utils.ErrorUnmarshalReader
			}

			// The type comes from the flag or from the file. When both name
			// one they must agree: picking either would send an update the
			// other did not describe.
			connectorType := fileType
			if cmd.Flags().Changed("type") {
				if typeInFile && fileType != fields.Type {
					return fmt.Errorf(msg.ErrorTypeConflict.Error(), fields.Type, fileType)
				}
				connectorType = fields.Type
			}
			// Asked for only when neither names one. An empty type, in the
			// flag or in the file, is a type given, which the check below
			// refuses.
			if !typeInFile && !cmd.Flags().Changed("type") {
				answer, err := askInput(msg.UpdateAskConnectorType)
				if err != nil {
					logger.Debug("Error while parsing answer", zap.Error(err))
					return utils.ErrorParseResponse
				}
				connectorType = strings.TrimSpace(answer)
			}
			if !api.IsValidType(connectorType) {
				return fmt.Errorf(msg.ErrorInvalidType.Error(), connectorType, strings.Join(api.Types, ", "))
			}

			request, err := api.ParseUpdate(data, connectorType)
			if errors.Is(err, api.ErrNothingToUpdate) {
				return msg.ErrorNoFieldInformed
			}
			if err != nil {
				logger.Debug("Error while parsing <"+fields.Path+"> file", zap.Error(err))
				return fmt.Errorf(msg.ErrorParseConnectorFile.Error(), err, connectorType)
			}

			connectorID, err := resolveID(cmd, fields.ID, data)
			if err != nil {
				return err
			}

			response, err := registry.ConnectorsV6(f).Update(context.Background(), connectorID, request)
			if err != nil {
				return fmt.Errorf(msg.ErrorUpdateConnector.Error(), err)
			}

			outMsg := fmt.Sprintf(msg.UpdateOutputSuccess, response.GetId())
			if response.GetVersionId() != "" {
				outMsg += fmt.Sprintf(msg.OutputVersion, response.GetVersionId(), response.GetVersionState())
			}

			updateOut := output.GeneralOutput{
				Msg:   outMsg,
				Out:   f.IOStreams.Out,
				Flags: f.Flags,
			}
			return output.Print(&updateOut)
		},
	}

	addFlags(cmd.Flags(), fields)
	return cmd
}

// resolveID reads the Connector ID from --connector-id, then from the "id"
// field of the file, then from a prompt. Wherever it comes from, it must be a
// positive integer.
func resolveID(cmd *cobra.Command, flagValue int64, data []byte) (int64, error) {
	if !cmd.Flags().Changed("connector-id") {
		fileID := utils.FileID{}
		if err := json.Unmarshal(data, &fileID); err != nil {
			logger.Debug("Error while reading the id in the file", zap.Error(err))
			return 0, msg.ErrorInvalidConnectorID
		}
		if fileID.ID != nil {
			if *fileID.ID <= 0 {
				return 0, msg.ErrorInvalidConnectorID
			}
			return *fileID.ID, nil
		}
	}
	return cmdutil.ResolveID(cmd, "connector-id", flagValue, askInput, msg.UpdateAskConnectorID, msg.ErrorInvalidConnectorID)
}

func addFlags(flags *pflag.FlagSet, fields *Fields) {
	flags.Int64Var(&fields.ID, "connector-id", 0, msg.FlagID)
	flags.StringVar(&fields.Path, "file", "", msg.UpdateFlagFile)
	flags.StringVar(&fields.Type, "type", "", msg.FlagType)
	flags.BoolP("help", "h", false, msg.UpdateHelpFlag)
}
