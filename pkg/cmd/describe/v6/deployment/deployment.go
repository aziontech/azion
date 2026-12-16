package deployment

import (
	"context"
	"fmt"
	"path/filepath"

	"github.com/MakeNowJust/heredoc"
	msg "github.com/aziontech/azion-cli/messages/describe/deployment"
	"github.com/aziontech/azion-cli/pkg/cmdutil"
	"github.com/aziontech/azion-cli/pkg/contracts"
	"github.com/aziontech/azion-cli/pkg/iostreams"
	"github.com/aziontech/azion-cli/pkg/output"
	"github.com/aziontech/azion-cli/pkg/registry"
	"github.com/aziontech/azion-cli/utils"
	sdk "github.com/aziontech/azionapi-v6-go-sdk/azion-api"
	"github.com/spf13/cobra"
)

type DescribeCmd struct {
	Io           *iostreams.IOStreams
	AskInput     func(string) (string, error)
	Get          func(context.Context, int64) (*sdk.Deployment, error)
	DeploymentID int64
}

func NewDescribeCmd(f *cmdutil.Factory) *DescribeCmd {
	return &DescribeCmd{
		Io:       f.IOStreams,
		AskInput: utils.AskInput,
		Get: func(ctx context.Context, deploymentID int64) (*sdk.Deployment, error) {
			return registry.DeploymentsV6(f).Retrieve(ctx, deploymentID)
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
			deploymentID, err := cmdutil.ResolveID(cmd, "deployment-id", describe.DeploymentID, describe.AskInput, msg.AskInputDeploymentID, msg.ErrorInvalidDeploymentID)
			if err != nil {
				return err
			}

			resp, err := describe.Get(context.Background(), deploymentID)
			if err != nil {
				return fmt.Errorf(msg.ErrorGetDeployment.Error(), err)
			}

			// The strategy defaults are nested: the table prints them as
			// JSON, and --format json carries them as they are.
			fields := map[string]string{
				"Id":               "ID",
				"Name":             "Name",
				"Description":      "Description",
				"BindingPolicy":    "Binding Policy",
				"DeploymentPolicy": "Deployment Policy",
				"StrategyDefaults": "Strategy Defaults",
				"VersionId":        "Version",
				"VersionState":     "Version State",
				"ProductVersion":   "Product Version",
				"CreatedBy":        "Created By",
				"CreatedAt":        "Created At",
				"LastEditor":       "Last Editor",
				"LastModified":     "Last Modified",
			}

			describeOut := output.DescribeOutput{
				GeneralOutput: output.GeneralOutput{
					Out:   f.IOStreams.Out,
					Msg:   filepath.Clean(opts.OutPath),
					Flags: f.Flags,
				},
				Fields: fields,
				Values: resp,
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
