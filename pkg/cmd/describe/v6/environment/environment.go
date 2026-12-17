package environment

import (
	"context"
	"fmt"
	"path/filepath"

	"github.com/MakeNowJust/heredoc"
	msg "github.com/aziontech/azion-cli/messages/describe/environment"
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
	Io            *iostreams.IOStreams
	AskInput      func(string) (string, error)
	Get           func(context.Context, int64) (*sdk.Environment, error)
	EnvironmentID int64
}

func NewDescribeCmd(f *cmdutil.Factory) *DescribeCmd {
	return &DescribeCmd{
		Io:       f.IOStreams,
		AskInput: utils.AskInput,
		Get: func(ctx context.Context, environmentID int64) (*sdk.Environment, error) {
			return registry.EnvironmentsV6(f).Retrieve(ctx, environmentID)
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
        $ azion describe environment --environment-id 4312
        $ azion describe environment --environment-id 1337 --out "./tmp/test.json" --format json
        $ azion describe environment --environment-id 1337 --format json
        `),
		RunE: func(cmd *cobra.Command, args []string) error {
			environmentID, err := cmdutil.ResolveID(cmd, "environment-id", describe.EnvironmentID, describe.AskInput, msg.AskInputEnvironmentID, msg.ErrorInvalidEnvironmentID)
			if err != nil {
				return err
			}

			resp, err := describe.Get(context.Background(), environmentID)
			if err != nil {
				return fmt.Errorf(msg.ErrorGetEnvironment.Error(), err)
			}

			// The protection and the branch tracking are nested: the table
			// prints them as JSON, and --format json carries them as they are.
			fields := map[string]string{
				"Id":               "ID",
				"Name":             "Name",
				"Description":      "Description",
				"DeploymentPolicy": "Deployment Policy",
				"LogVerbosity":     "Log Verbosity",
				"RobotsPolicy":     "Robots Policy",
				"Protection":       "Protection",
				"BranchTracking":   "Branch Tracking",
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

	cobraCmd.Flags().Int64Var(&describe.EnvironmentID, "environment-id", 0, msg.FlagEnvironmentID)
	cobraCmd.Flags().BoolP("help", "h", false, msg.HelpFlag)

	return cobraCmd
}

func NewCmd(f *cmdutil.Factory) *cobra.Command {
	return NewCobraCmd(NewDescribeCmd(f), f)
}
