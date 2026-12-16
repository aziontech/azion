package workloaddeployment

import (
	"context"
	"fmt"
	"path/filepath"
	"strconv"

	"github.com/MakeNowJust/heredoc"
	msg "github.com/aziontech/azion-cli/messages/describe/workload_deployment"
	"github.com/aziontech/azion-cli/pkg/cmdutil"
	"github.com/aziontech/azion-cli/pkg/contracts"
	"github.com/aziontech/azion-cli/pkg/iostreams"
	"github.com/aziontech/azion-cli/pkg/logger"
	"github.com/aziontech/azion-cli/pkg/output"
	"github.com/aziontech/azion-cli/pkg/registry"
	"github.com/aziontech/azion-cli/utils"
	sdk "github.com/aziontech/azionapi-v6-go-sdk/azion-api"
	"github.com/spf13/cobra"
	"go.uber.org/zap"
)

type DescribeCmd struct {
	Io           *iostreams.IOStreams
	AskInput     func(string) (string, error)
	Get          func(context.Context, int64, int64) (sdk.WorkloadDeployment, error)
	WorkloadID   int64
	DeploymentID int64
}

func NewDescribeCmd(f *cmdutil.Factory) *DescribeCmd {
	return &DescribeCmd{
		Io: f.IOStreams,
		AskInput: func(prompt string) (string, error) {
			return utils.AskInput(prompt)
		},
		Get: func(ctx context.Context, workloadID, deploymentID int64) (sdk.WorkloadDeployment, error) {
			return registry.WorkloadsV6(f).GetDeployment(ctx, workloadID, deploymentID)
		},
	}
}

func NewCobraCmd(describe *DescribeCmd, f *cmdutil.Factory) *cobra.Command {
	opts := &contracts.DescribeOptions{}
	cobraCmd := &cobra.Command{
		Use:           msg.Usage,
		Short:         msg.ShortDescription,
		Long:          msg.LongDescription,
		SilenceUsage:  true,
		SilenceErrors: true,
		Example: heredoc.Doc(`
		$ azion describe workload-deployment --workload-id 4312 --deployment-id 666
		$ azion describe workload-deployment --workload-id 1337 --deployment-id 42069 --out "./tmp/test.json" --format json
		$ azion describe workload-deployment --workload-id 1337 --deployment-id 6669 --format json
		`),
		RunE: func(cmd *cobra.Command, _ []string) error {
			if !cmd.Flags().Changed("workload-id") {
				answer, err := describe.AskInput(msg.AskInputWorkloadID)
				if err != nil {
					return err
				}

				num, err := strconv.ParseInt(answer, 10, 64)
				if err != nil {
					logger.Debug("Error while converting answer to int64", zap.Error(err))
					return msg.ErrorConvertWorkloadId
				}

				describe.WorkloadID = num
			}

			if !cmd.Flags().Changed("deployment-id") {
				answer, err := describe.AskInput(msg.AskInputDeploymentID)
				if err != nil {
					return err
				}

				num, err := strconv.ParseInt(answer, 10, 64)
				if err != nil {
					logger.Debug("Error while converting answer to int64", zap.Error(err))
					return msg.ErrorConvertDeploymentId
				}

				describe.DeploymentID = num
			}

			resp, err := describe.Get(context.Background(), describe.WorkloadID, describe.DeploymentID)
			if err != nil {
				return fmt.Errorf(msg.ErrorGetDeployment.Error(), err)
			}

			// The strategy is nested, which the table would print as a
			// struct: --format json carries it.
			fields := map[string]string{
				"Id":           "ID",
				"Name":         "Name",
				"Current":      "Current",
				"Active":       "Active",
				"LastEditor":   "Last Editor",
				"LastModified": "Last Modified",
				"CreatedAt":    "Created At",
			}

			describeOut := output.DescribeOutput{
				GeneralOutput: output.GeneralOutput{
					Out:   f.IOStreams.Out,
					Msg:   filepath.Clean(opts.OutPath),
					Flags: f.Flags,
				},
				Fields: fields,
				Values: &resp,
			}
			return output.Print(&describeOut)
		},
	}

	cobraCmd.Flags().Int64Var(&describe.WorkloadID, "workload-id", 0, msg.FlagWorkloadID)
	cobraCmd.Flags().Int64Var(&describe.DeploymentID, "deployment-id", 0, msg.FlagDeploymentID)
	cobraCmd.Flags().BoolP("help", "h", false, msg.HelpFlag)

	return cobraCmd
}

func NewCmd(f *cmdutil.Factory) *cobra.Command {
	return NewCobraCmd(NewDescribeCmd(f), f)
}
