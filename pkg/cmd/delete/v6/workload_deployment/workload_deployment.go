package workloaddeployment

import (
	"context"
	"fmt"
	"strconv"

	"github.com/MakeNowJust/heredoc"
	msg "github.com/aziontech/azion-cli/messages/delete/workload_deployment"
	"github.com/aziontech/azion-cli/pkg/cmdutil"
	"github.com/aziontech/azion-cli/pkg/iostreams"
	"github.com/aziontech/azion-cli/pkg/logger"
	"github.com/aziontech/azion-cli/pkg/output"
	"github.com/aziontech/azion-cli/pkg/registry"
	"github.com/aziontech/azion-cli/utils"
	"github.com/spf13/cobra"
	"go.uber.org/zap"
)

type DeleteCmd struct {
	Io               *iostreams.IOStreams
	AskInput         func(string) (string, error)
	DeleteDeployment func(context.Context, int64, int64) error
	WorkloadID       int64
	DeploymentID     int64
}

func NewDeleteCmd(f *cmdutil.Factory) *DeleteCmd {
	return &DeleteCmd{
		Io:       f.IOStreams,
		AskInput: utils.AskInput,
		DeleteDeployment: func(ctx context.Context, workloadID, deploymentID int64) error {
			return registry.WorkloadsV6(f).DeleteDeployment(ctx, workloadID, deploymentID)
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
		$ azion delete workload-deployment --workload-id 1234 --deployment-id 5678
		`),
		RunE: func(cmd *cobra.Command, args []string) error {
			if !cmd.Flags().Changed("workload-id") {
				answer, err := delete.AskInput(msg.AskInputWorkloadID)
				if err != nil {
					return err
				}

				num, err := strconv.ParseInt(answer, 10, 64)
				if err != nil {
					logger.Debug("Error while converting answer to int64", zap.Error(err))
					return msg.ErrorConvertWorkloadId
				}

				delete.WorkloadID = num
			}

			if !cmd.Flags().Changed("deployment-id") {
				answer, err := delete.AskInput(msg.AskInputDeploymentID)
				if err != nil {
					return err
				}

				num, err := strconv.ParseInt(answer, 10, 64)
				if err != nil {
					logger.Debug("Error while converting answer to int64", zap.Error(err))
					return msg.ErrorConvertDeploymentId
				}

				delete.DeploymentID = num
			}

			err := delete.DeleteDeployment(context.Background(), delete.WorkloadID, delete.DeploymentID)
			if err != nil {
				return fmt.Errorf(msg.ErrorFailToDeleteDeployment.Error(), err)
			}

			deleteOut := output.GeneralOutput{
				Msg:   fmt.Sprintf(msg.OutputSuccess, delete.DeploymentID),
				Out:   f.IOStreams.Out,
				Flags: f.Flags,
			}
			return output.Print(&deleteOut)
		},
	}

	cobraCmd.Flags().Int64Var(&delete.WorkloadID, "workload-id", 0, msg.FlagWorkloadID)
	cobraCmd.Flags().Int64Var(&delete.DeploymentID, "deployment-id", 0, msg.FlagDeploymentID)
	cobraCmd.Flags().BoolP("help", "h", false, msg.HelpFlag)

	return cobraCmd
}

func NewCmd(f *cmdutil.Factory) *cobra.Command {
	return NewCobraCmd(NewDeleteCmd(f), f)
}
