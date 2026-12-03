// Package storage is `azion create storage` for v6 accounts. It keeps the
// v4 command's shape and flags and calls the v6 storage API.
package storage

import (
	"github.com/spf13/cobra"

	msg "github.com/aziontech/azion-cli/messages/storage"
	"github.com/aziontech/azion-cli/pkg/cmdutil"
)

func NewCmd(f *cmdutil.Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:           msg.USAGE,
		Short:         msg.SHORT_DESCRIPTION_CREATE,
		Long:          msg.LONG_DESCRIPTION_CREATE,
		SilenceUsage:  true,
		SilenceErrors: true,
		Example:       msg.EXAMPLE_CREATE,
		RunE: func(cmd *cobra.Command, args []string) error {
			return cmd.Help()
		},
	}

	cmd.AddCommand(NewBucketCmd(NewBucket(f)))
	cmd.AddCommand(NewObjectCmd(NewObject(f)))
	cmd.Flags().BoolP("help", "h", false, msg.FLAG_HELP)
	return cmd
}
