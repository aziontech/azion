package deployment

import (
	"context"
	"fmt"
	"path/filepath"
	"strconv"

	"github.com/MakeNowJust/heredoc"
	msg "github.com/aziontech/azion-cli/messages/describe/deployment"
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
	Get          func(context.Context, int64) (sdk.Deployment, error)
	DeploymentID int64
}

func NewDescribeCmd(f *cmdutil.Factory) *DescribeCmd {
	return &DescribeCmd{
		Io: f.IOStreams,
		AskInput: func(prompt string) (string, error) {
			return utils.AskInput(prompt)
		},
		Get: func(ctx context.Context, deploymentID int64) (sdk.Deployment, error) {
			return registry.DeploymentsV6(f).Describe(ctx, deploymentID)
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
        $ azion describe deployment --deployment-id 4312
        $ azion describe deployment --deployment-id 1337 --out "./tmp/test.json" --format json
        $ azion describe deployment --deployment-id 1337 --format json
        `),
		RunE: func(cmd *cobra.Command, args []string) error {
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

			resp, err := describe.Get(context.Background(), describe.DeploymentID)
			if err != nil {
				return fmt.Errorf(msg.ErrorGetDeployment.Error(), err)
			}

			// The description, last editor and dates are nullable, and skew
			// protection is nested: the table would print them as structs.
			// --format json carries them.
			fields := map[string]string{
				"Id":               "ID",
				"Name":             "Name",
				"BindingPolicy":    "Binding Policy",
				"DeploymentPolicy": "Deployment Policy",
				"VersionId":        "Version",
				"VersionState":     "Version State",
				"ProductVersion":   "Product Version",
				"CreatedAt":        "Created At",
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

	cobraCmd.Flags().Int64Var(&describe.DeploymentID, "deployment-id", 0, msg.FlagDeploymentID)
	cobraCmd.Flags().BoolP("help", "h", false, msg.HelpFlag)

	return cobraCmd
}

func NewCmd(f *cmdutil.Factory) *cobra.Command {
	return NewCobraCmd(NewDescribeCmd(f), f)
}
