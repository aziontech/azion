package application

import (
	"context"
	"fmt"
	"strconv"

	"github.com/MakeNowJust/heredoc"
	msg "github.com/aziontech/azion-cli/messages/update/application"
	"github.com/aziontech/azion-cli/pkg/cmdutil"
	"github.com/aziontech/azion-cli/pkg/logger"
	"github.com/aziontech/azion-cli/pkg/output"
	"github.com/aziontech/azion-cli/pkg/registry"
	"github.com/aziontech/azion-cli/utils"
	sdk "github.com/aziontech/azionapi-v6-go-sdk/azion-api"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	"go.uber.org/zap"
)

// Fields are the v4 command's, without --active: v6 Applications have no
// active setting.
type Fields struct {
	ID                            int64  `json:"id,omitempty"`
	Name                          string `json:"name,omitempty"`
	EdgeCacheEnabled              string `json:"edge_cache_enabled,omitempty"`
	FunctionsEnabled              string `json:"functions_enabled,omitempty"`
	ApplicationAcceleratorEnabled string `json:"application_accelerator_enabled,omitempty"`
	ImageProcessorEnabled         string `json:"image_processor_enabled,omitempty"`
	DebugRules                    string `json:"debug,omitempty"`
	Path                          string
	OutPath                       string
	Format                        string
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
		$ azion update application --application-id 1234 --name 'Hello'
		$ azion update application --application-id 1234 --functions false --debug-enabled true
		$ azion update application --application-id 1234 --file "update.json"
        `),
		RunE: func(cmd *cobra.Command, args []string) error {
			if !returnAnyField(cmd) {
				return msg.ErrorNoFieldInformed
			}

			// The ID is never in the file: the v6 request body has no id.
			if !cmd.Flags().Changed("application-id") {
				answer, err := utils.AskInput(msg.AskInputApplicationId)
				if err != nil {
					return err
				}

				num, err := strconv.ParseInt(answer, 10, 64)
				if err != nil {
					logger.Debug("Error while converting answer to int64", zap.Error(err))
					return msg.ErrorConvertIdApplication
				}

				fields.ID = num
			}

			request := sdk.PatchedApplicationRequest{}
			if cmd.Flags().Changed("file") {
				err := utils.FlagFileUnmarshalJSON(fields.Path, &request)
				if err != nil {
					logger.Debug("Error while parsing <"+fields.Path+"> file", zap.Error(err))
					return utils.ErrorUnmarshalReader
				}
			} else {
				err := updateRequestFromFlags(cmd, fields, &request)
				if err != nil {
					return err
				}
			}

			client := registry.ApplicationsV6(f)

			ctx := context.Background()
			response, err := client.Update(ctx, fields.ID, request)

			if err != nil {
				return fmt.Errorf(msg.ErrorUpdateApplication.Error(), err.Error())
			}

			outMsg := fmt.Sprintf(msg.OutputSuccess, response.GetId())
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

	flags := cmd.Flags()
	flags.Int64Var(&fields.ID, "application-id", 0, msg.FlagID)
	flags.StringVar(&fields.Name, "name", "", msg.FlagName)
	flags.StringVar(&fields.EdgeCacheEnabled, "cache", "", msg.FlagCaching)
	flags.StringVar(&fields.FunctionsEnabled, "functions", "", msg.FlagFunctions)
	flags.StringVar(&fields.ApplicationAcceleratorEnabled, "application-accelerator", "", msg.FlagApplicationAcceleration)
	flags.StringVar(&fields.ImageProcessorEnabled, "image-processor", "", msg.FlagImageOptimization)
	flags.StringVar(&fields.DebugRules, "debug-enabled", "", msg.FlagDebugRules)
	flags.StringVar(&fields.Path, "file", "", msg.FlagFile)
	flags.BoolP("help", "h", false, msg.HelpFlag)
	return cmd
}

// updateRequestFromFlags sets only the settings whose flag was given.
func updateRequestFromFlags(cmd *cobra.Command, fields *Fields, request *sdk.PatchedApplicationRequest) error {
	if cmd.Flags().Changed("name") {
		request.SetName(fields.Name)
	}

	if cmd.Flags().Changed("debug-enabled") {
		debugRules, err := strconv.ParseBool(fields.DebugRules)
		if err != nil {
			logger.Debug("Error while parsing <"+fields.DebugRules+"> ", zap.Error(err))
			return utils.ErrorConvertingStringToBool
		}

		request.SetDebug(debugRules)
	}

	modules := sdk.PatchedApplicationModulesRequest{}
	modulesSet := false

	if cmd.Flags().Changed("cache") {
		edgeCache, err := strconv.ParseBool(fields.EdgeCacheEnabled)
		if err != nil {
			logger.Debug("Error while parsing <"+fields.EdgeCacheEnabled+"> ", zap.Error(err))
			return utils.ErrorConvertingStringToBool
		}

		modules.SetCache(sdk.PatchedCacheModuleRequest{Enabled: &edgeCache})
		modulesSet = true
	}

	if cmd.Flags().Changed("functions") {
		edgeFunctions, err := strconv.ParseBool(fields.FunctionsEnabled)
		if err != nil {
			logger.Debug("Error while parsing <"+fields.FunctionsEnabled+"> ", zap.Error(err))
			return utils.ErrorConvertingStringToBool
		}

		modules.SetFunctions(sdk.PatchedFunctionModuleRequest{Enabled: &edgeFunctions})
		modulesSet = true
	}

	if cmd.Flags().Changed("application-accelerator") {
		applicationAcc, err := strconv.ParseBool(fields.ApplicationAcceleratorEnabled)
		if err != nil {
			logger.Debug("Error while parsing <"+fields.ApplicationAcceleratorEnabled+"> ", zap.Error(err))
			return utils.ErrorConvertingStringToBool
		}

		modules.SetApplicationAccelerator(sdk.PatchedApplicationAcceleratorModuleRequest{Enabled: &applicationAcc})
		modulesSet = true
	}

	if cmd.Flags().Changed("image-processor") {
		imageProcessor, err := strconv.ParseBool(fields.ImageProcessorEnabled)
		if err != nil {
			logger.Debug("Error while parsing <"+fields.ImageProcessorEnabled+"> ", zap.Error(err))
			return utils.ErrorConvertingStringToBool
		}

		modules.SetImageProcessor(sdk.PatchedImageProcessorModuleRequest{Enabled: &imageProcessor})
		modulesSet = true
	}

	// A PATCH sends only what changes: no module flag, no modules.
	if modulesSet {
		request.SetModules(modules)
	}

	return nil
}

func returnAnyField(cmd *cobra.Command) bool {
	anyFlagChanged := false
	// Only the settings count: global flags such as --format are inherited
	// into cmd.Flags() and must not let an empty PATCH through.
	cmd.Flags().Visit(func(flag *pflag.Flag) {
		switch flag.Name {
		case "name", "cache", "functions", "application-accelerator", "image-processor", "debug-enabled", "file":
			anyFlagChanged = true
		}
	})
	return anyFlagChanged
}
