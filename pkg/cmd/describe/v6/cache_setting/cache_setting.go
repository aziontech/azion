package cachesetting

import (
	"context"
	"fmt"
	"path/filepath"

	"github.com/MakeNowJust/heredoc"
	msg "github.com/aziontech/azion-cli/messages/cache_setting"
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
	Io             *iostreams.IOStreams
	AskInput       func(string) (string, error)
	Get            func(context.Context, int64, int64) (*sdk.CacheSetting, error)
	ApplicationID  int64
	CacheSettingID int64
}

func NewDescribeCmd(f *cmdutil.Factory) *DescribeCmd {
	return &DescribeCmd{
		Io:       f.IOStreams,
		AskInput: utils.AskInput,
		Get: func(ctx context.Context, applicationID, cacheSettingID int64) (*sdk.CacheSetting, error) {
			return registry.ApplicationsV6(f).GetAppCacheSetting(ctx, applicationID, cacheSettingID)
		},
	}
}

func NewCobraCmd(describe *DescribeCmd, f *cmdutil.Factory) *cobra.Command {
	opts := &contracts.DescribeOptions{}
	cobraCmd := &cobra.Command{
		Use:           msg.Usage,
		Short:         msg.DescribeShortDescription,
		Long:          msg.DescribeLongDescription,
		SilenceUsage:  true,
		SilenceErrors: true,
		Example: heredoc.Doc(`
        $ azion describe cache-setting --application-id 1673635839 --cache-setting-id 107313
        $ azion describe cache-setting --application-id 1673635839 --cache-setting-id 107313 --format json
        $ azion describe cache-setting --application-id 1673635839 --cache-setting-id 107313 --out "./tmp/test.json"
        `),
		RunE: func(cmd *cobra.Command, args []string) error {
			applicationID, err := cmdutil.ResolveID(cmd, "application-id", describe.ApplicationID, describe.AskInput, msg.DescibeAskInputApplicationID, msg.ErrorInvalidApplicationID)
			if err != nil {
				return err
			}
			cacheSettingID, err := cmdutil.ResolveID(cmd, "cache-setting-id", describe.CacheSettingID, describe.AskInput, msg.DescribeAskInputCacheID, msg.ErrorInvalidCacheSettingID)
			if err != nil {
				return err
			}

			resp, err := describe.Get(context.Background(), applicationID, cacheSettingID)
			if err != nil {
				return fmt.Errorf(msg.ErrorGetCache.Error(), err)
			}

			// Browser Cache and Modules are nested: the table prints them as
			// JSON, and --format json carries them as they are.
			fields := map[string]string{
				"Id":           "ID",
				"Name":         "Name",
				"BrowserCache": "Browser Cache",
				"Modules":      "Modules",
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

	cobraCmd.Flags().Int64Var(&describe.ApplicationID, "application-id", 0, msg.DescribeFlagApplicationID)
	cobraCmd.Flags().Int64Var(&describe.CacheSettingID, "cache-setting-id", 0, msg.FlagCacheSettingID)
	cobraCmd.Flags().BoolP("help", "h", false, msg.DescribeHelpFlag)

	return cobraCmd
}

func NewCmd(f *cmdutil.Factory) *cobra.Command {
	return NewCobraCmd(NewDescribeCmd(f), f)
}
