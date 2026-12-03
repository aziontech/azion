package storage

import (
	"context"
	"fmt"

	"github.com/MakeNowJust/heredoc"
	"github.com/spf13/cobra"
	"go.uber.org/zap"

	msg "github.com/aziontech/azion-cli/messages/storage"
	"github.com/aziontech/azion-cli/pkg/cmd/storagev6"
	"github.com/aziontech/azion-cli/pkg/cmdutil"
	"github.com/aziontech/azion-cli/pkg/logger"
	"github.com/aziontech/azion-cli/pkg/output"
	"github.com/aziontech/azion-cli/pkg/registry"
	"github.com/aziontech/azion-cli/utils"
)

// Bucket is `azion create storage bucket`.
type Bucket struct {
	Name            string `json:"name"`
	WorkloadsAccess string `json:"workloads_access"`
	fileJSON        string

	factory *cmdutil.Factory
	prompts storagev6.Prompts
	// Create is the API call, swapped out in tests.
	Create func(ctx context.Context, name, workloadsAccess string) error
}

func NewBucket(f *cmdutil.Factory) *Bucket {
	return &Bucket{
		factory: f,
		prompts: storagev6.DefaultPrompts(),
		Create: func(ctx context.Context, name, workloadsAccess string) error {
			return registry.StorageV6(f).CreateBucket(ctx, name, workloadsAccess)
		},
	}
}

func NewBucketCmd(b *Bucket) *cobra.Command {
	cmd := &cobra.Command{
		Use:           msg.USAGE_BUCKET,
		Short:         msg.SHORT_DESCRIPTION_CREATE_BUCKET,
		Long:          msg.LONG_DESCRIPTION_CREATE_BUCKET,
		SilenceUsage:  true,
		SilenceErrors: true,
		Example:       heredoc.Doc(msg.EXAMPLE_CREATE_BUCKET),
		RunE:          b.RunE,
	}

	flags := cmd.Flags()
	flags.StringVar(&b.Name, "name", "", msg.FLAG_NAME_BUCKET)
	flags.StringVar(&b.WorkloadsAccess, "workloads-access", "", msg.FLAG_WORKLOADS_ACCESS_CREATE_BUCKET)
	flags.StringVar(&b.fileJSON, "file", "", msg.FLAG_FILE_JSON_CREATE_BUCKET)
	flags.BoolP("help", "h", false, msg.FLAG_HELP_CREATE_BUCKET)
	return cmd
}

func (b *Bucket) RunE(cmd *cobra.Command, args []string) error {
	if cmd.Flags().Changed("file") {
		if err := utils.FlagFileUnmarshalJSON(b.fileJSON, b); err != nil {
			return utils.ErrorUnmarshalReader
		}
	} else if err := b.askMissing(cmd); err != nil {
		return err
	}

	if err := b.Create(context.Background(), b.Name, b.WorkloadsAccess); err != nil {
		return fmt.Errorf(msg.ERROR_CREATE_BUCKET, err)
	}

	return output.Print(&output.GeneralOutput{
		Msg:   msg.OUTPUT_CREATE_BUCKET,
		Out:   b.factory.IOStreams.Out,
		Flags: b.factory.Flags,
	})
}

func (b *Bucket) askMissing(cmd *cobra.Command) error {
	if !cmd.Flags().Changed("name") {
		answer, err := b.prompts.AskInput(msg.ASK_NAME_CREATE_BUCKET)
		if err != nil {
			logger.Debug("Error while parsing answer", zap.Error(err))
			return utils.ErrorParseResponse
		}
		b.Name = answer
	}
	if !cmd.Flags().Changed("workloads-access") {
		answer, err := b.prompts.Select(msg.ASK_WORKLOADS_ACCESS_CREATE_BUCKET, storagev6.WorkloadsAccess)
		if err != nil {
			logger.Debug("Error while parsing answer", zap.Error(err))
			return utils.ErrorParseResponse
		}
		b.WorkloadsAccess = answer
	}
	return nil
}
