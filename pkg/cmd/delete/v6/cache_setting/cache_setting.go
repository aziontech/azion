package cachesetting

import (
	"context"
	"fmt"

	"github.com/MakeNowJust/heredoc"
	msg "github.com/aziontech/azion-cli/messages/cache_setting"
	"github.com/aziontech/azion-cli/pkg/cmdutil"
	"github.com/aziontech/azion-cli/pkg/iostreams"
	"github.com/aziontech/azion-cli/pkg/output"
	"github.com/aziontech/azion-cli/pkg/registry"
	"github.com/aziontech/azion-cli/utils"
	"github.com/spf13/cobra"
)

type DeleteCmd struct {
	Io             *iostreams.IOStreams
	AskInput       func(string) (string, error)
	DeleteCache    func(context.Context, int64, int64) error
	ApplicationID  int64
	CacheSettingID int64
}

func NewDeleteCmd(f *cmdutil.Factory) *DeleteCmd {
	return &DeleteCmd{
		Io:       f.IOStreams,
		AskInput: utils.AskInput,
		DeleteCache: func(ctx context.Context, applicationID, cacheSettingID int64) error {
			return registry.ApplicationsV6(f).DeleteAppCacheSetting(ctx, applicationID, cacheSettingID)
		},
	}
}

func NewCobraCmd(delete *DeleteCmd, f *cmdutil.Factory) *cobra.Command {
	cobraCmd := &cobra.Command{
		Use:           msg.Usage,
		Short:         msg.DeleteShortDescription,
		Long:          msg.DeleteLongDescription,
		SilenceUsage:  true,
		SilenceErrors: true,
		Example: heredoc.Doc(`
		$ azion delete cache-setting --application-id 1673635839 --cache-setting-id 107313
		`),
		RunE: func(cmd *cobra.Command, args []string) error {
			applicationID, err := cmdutil.ResolveID(cmd, "application-id", delete.ApplicationID, delete.AskInput, msg.ListAskInputApplicationID, msg.ErrorInvalidApplicationID)
			if err != nil {
				return err
			}
			cacheSettingID, err := cmdutil.ResolveID(cmd, "cache-setting-id", delete.CacheSettingID, delete.AskInput, msg.DeleteAskInputCacheID, msg.ErrorInvalidCacheSettingID)
			if err != nil {
				return err
			}

			err = delete.DeleteCache(context.Background(), applicationID, cacheSettingID)
			if err != nil {
				return fmt.Errorf(msg.ErrorFailToDelete.Error(), err)
			}

			deleteOut := output.GeneralOutput{
				Msg:   fmt.Sprintf(msg.DeleteOutputSuccess, cacheSettingID),
				Out:   f.IOStreams.Out,
				Flags: f.Flags,
			}
			return output.Print(&deleteOut)
		},
	}

	cobraCmd.Flags().Int64Var(&delete.ApplicationID, "application-id", 0, msg.DeleteFlagApplicationID)
	cobraCmd.Flags().Int64Var(&delete.CacheSettingID, "cache-setting-id", 0, msg.DeleteFlagCacheSettingsID)
	cobraCmd.Flags().BoolP("help", "h", false, msg.DeleteHelpFlag)

	return cobraCmd
}

func NewCmd(f *cmdutil.Factory) *cobra.Command {
	return NewCobraCmd(NewDeleteCmd(f), f)
}
