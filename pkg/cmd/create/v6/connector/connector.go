package connector

import (
	"context"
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

// Fields are the v4 command's: the Connector comes from a JSON file, and
// --type names its type when the file does not.
type Fields struct {
	Type string
	Path string
}

// askInput prompts for a missing input; tests replace it.
var askInput = utils.AskInput

func NewCmd(f *cmdutil.Factory) *cobra.Command {
	fields := &Fields{}

	cmd := &cobra.Command{
		Use:           msg.Usage,
		Short:         msg.CreateShortDescription,
		Long:          msg.CreateLongDescription,
		SilenceUsage:  true,
		SilenceErrors: true,
		Example: heredoc.Doc(`
        $ azion create connector --file "create.json"
        $ azion create connector --type http --file "create.json"
        `),
		RunE: func(cmd *cobra.Command, args []string) error {
			if !cmd.Flags().Changed("file") {
				answer, err := askInput(msg.CreateAskConnectorFile)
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
			// one they must agree: picking either would create a Connector
			// the other did not describe.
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
				answer, err := askInput(msg.CreateAskConnectorType)
				if err != nil {
					logger.Debug("Error while parsing answer", zap.Error(err))
					return utils.ErrorParseResponse
				}
				connectorType = strings.TrimSpace(answer)
			}
			if !api.IsValidType(connectorType) {
				return fmt.Errorf(msg.ErrorInvalidType.Error(), connectorType, strings.Join(api.Types, ", "))
			}

			request, err := api.ParseCreate(data, connectorType)
			if err != nil {
				logger.Debug("Error while parsing <"+fields.Path+"> file", zap.Error(err))
				return fmt.Errorf(msg.ErrorParseConnectorFile.Error(), err, connectorType)
			}

			response, err := registry.ConnectorsV6(f).Create(context.Background(), request)
			if err != nil {
				return fmt.Errorf(msg.ErrorCreateConnector.Error(), err)
			}

			outMsg := fmt.Sprintf(msg.CreateOutputSuccess, response.GetId())
			if response.GetVersionId() != "" {
				outMsg += fmt.Sprintf(msg.OutputVersion, response.GetVersionId(), response.GetVersionState())
			}

			creatOut := output.GeneralOutput{
				Msg:   outMsg,
				Out:   f.IOStreams.Out,
				Flags: f.Flags,
			}
			return output.Print(&creatOut)
		},
	}

	addFlags(cmd.Flags(), fields)
	return cmd
}

func addFlags(flags *pflag.FlagSet, fields *Fields) {
	flags.StringVar(&fields.Path, "file", "", msg.FlagIn)
	flags.StringVar(&fields.Type, "type", "", msg.FlagType)
	flags.BoolP("help", "h", false, msg.CreateFlagHelp)
}
