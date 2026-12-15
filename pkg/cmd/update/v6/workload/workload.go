package workload

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"

	"github.com/MakeNowJust/heredoc"
	msg "github.com/aziontech/azion-cli/messages/update/workloads"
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

// Fields are the v4 command's, without --active and --domains: v6 Workloads
// have no active setting, and their domains belong to the Environment
// bindings, which only --file sets, as it does TLS, protocols and mTLS.
type Fields struct {
	ID                        int64
	Name                      string
	Infrastructure            int32
	WorkloadDomainAllowAccess string
	InPath                    string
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
		$ azion update workload --workload-id 1234 --name 'Hello'
		$ azion update workload --workload-id 1234 --infrastructure 2
		$ azion update workload --workload-id 1234 --workload-domain-allow-access false
		$ azion update workload --file "update.json"
        `),
		RunE: func(cmd *cobra.Command, args []string) error {
			if !returnAnyField(cmd) {
				return msg.ErrorNoFieldInformed
			}

			hasID := cmd.Flags().Changed("workload-id")
			request := sdk.PatchedWorkloadRequest{}

			if cmd.Flags().Changed("file") {
				fileID := utils.FileID{}
				err := utils.FlagFileUnmarshalJSONWithExtras(fields.InPath, &request, &fileID)
				if err != nil {
					logger.Debug("Error while parsing <"+fields.InPath+"> file", zap.Error(err))
					return utils.ErrorUnmarshalReader
				}

				// --file counted as a field above; a file with no setting
				// (only an "id", or nothing) must not send an empty PATCH.
				body, err := json.Marshal(request)
				if err != nil {
					return err
				}
				if string(body) == "{}" {
					return msg.ErrorNoFieldInformed
				}

				// The ID flag takes precedence over the "id" in the file.
				if !hasID && fileID.ID != nil {
					fields.ID = *fileID.ID
					hasID = true
				}
			} else {
				err := updateRequestFromFlags(cmd, fields, &request)
				if err != nil {
					return err
				}
			}

			if !hasID {
				answer, err := utils.AskInput(msg.AskInputWorkloadID)
				if err != nil {
					logger.Debug("Error while parsing answer", zap.Error(err))
					return utils.ErrorParseResponse
				}

				num, err := strconv.ParseInt(answer, 10, 64)
				if err != nil {
					logger.Debug("Error while converting answer to int64", zap.Error(err))
					return msg.ErrorConvertWorkloadID
				}

				fields.ID = num
			}

			response, err := registry.WorkloadsV6(f).PartialUpdate(context.Background(), fields.ID, request)
			if err != nil {
				return fmt.Errorf(msg.ErrorUpdateDomain.Error(), err)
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
	addFlags(flags, fields)

	return cmd
}

// updateRequestFromFlags sets only the settings whose flag was given.
func updateRequestFromFlags(cmd *cobra.Command, fields *Fields, request *sdk.PatchedWorkloadRequest) error {
	if cmd.Flags().Changed("name") {
		request.SetName(fields.Name)
	}

	if cmd.Flags().Changed("infrastructure") {
		request.SetInfrastructure(fields.Infrastructure)
	}

	if cmd.Flags().Changed("workload-domain-allow-access") {
		allowAccess, err := strconv.ParseBool(fields.WorkloadDomainAllowAccess)
		if err != nil {
			logger.Debug("Error while parsing <"+fields.WorkloadDomainAllowAccess+"> ", zap.Error(err))
			return utils.ErrorConvertingStringToBool
		}
		request.SetWorkloadDomainAllowAccess(allowAccess)
	}

	return nil
}

func returnAnyField(cmd *cobra.Command) bool {
	anyFlagChanged := false
	// Only the settings count: global flags such as --format are inherited
	// into cmd.Flags() and must not let an empty PATCH through.
	cmd.Flags().Visit(func(flag *pflag.Flag) {
		switch flag.Name {
		case "name", "infrastructure", "workload-domain-allow-access", "file":
			anyFlagChanged = true
		}
	})
	return anyFlagChanged
}

func addFlags(flags *pflag.FlagSet, fields *Fields) {
	flags.Int64Var(&fields.ID, "workload-id", 0, msg.FlagWorkloadID)
	flags.StringVar(&fields.Name, "name", "", msg.FlagName)
	flags.Int32Var(&fields.Infrastructure, "infrastructure", 0, msg.FlagInfrastructure)
	flags.StringVar(&fields.WorkloadDomainAllowAccess, "workload-domain-allow-access", "", msg.FlagWorkloadDomainAllowAccess)
	flags.StringVar(&fields.InPath, "file", "", msg.FlagFile)
	flags.BoolP("help", "h", false, msg.HelpFlag)
}
