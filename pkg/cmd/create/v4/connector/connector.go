package connector

import (
	"context"
	"fmt"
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
	Name   string
	Type   string
	Path   string
	InPath string
}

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
				answer, err := utils.AskInput("Enter the path of the json to create the Connector:")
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

			// the type flag takes precedence over the "type" informed in the file
			if !cmd.Flags().Changed("type") {
				fields.Type = api.TypeFromJSON(data)
			}

			if fields.Type == "" {
				answer, err := utils.AskInput("Enter the type of your Connector")
				if err != nil {
					logger.Debug("Error while parsing answer", zap.Error(err))
					return utils.ErrorParseResponse
				}
				fields.Type = answer
			}

			if !api.IsValidType(fields.Type) {
				return fmt.Errorf(msg.ErrorInvalidType.Error(), fields.Type, strings.Join(api.Types, ", "))
			}

			request, err := api.ParseCreateRequest(data, fields.Type)
			if err != nil {
				logger.Debug("Failed to unmarshal file", zap.Error(err))
				return fmt.Errorf(msg.ErrorParseConnectorFile.Error(), err, fields.Type)
			}

			client := registry.Connector(f)

			ctx := context.Background()
			response, err := client.Create(ctx, request)
			if err != nil {
				return fmt.Errorf(msg.ErrorCreateConnector.Error(), err)
			}

			id := api.ID(response)

			creatOut := output.GeneralOutput{
				Msg: fmt.Sprintf(msg.CreateOutputSuccess, id),
				Out: f.IOStreams.Out,
			}
			return output.Print(&creatOut)
		},
	}

	flags := cmd.Flags()
	addFlags(flags, fields)

	return cmd
}

func addFlags(flags *pflag.FlagSet, fields *Fields) {
	flags.StringVar(&fields.InPath, "file", "", msg.FlagIn)
	flags.StringVar(&fields.Type, "type", "", msg.FlagType)
	flags.BoolP("help", "h", false, msg.CreateFlagHelp)
}
