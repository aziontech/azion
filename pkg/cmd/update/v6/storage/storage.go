// Package storage is `azion update storage` for v6 accounts. It keeps the v4
// command's shape and flags and calls the v6 storage API.
package storage

import (
	"context"
	"fmt"
	"os"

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

func NewCmd(f *cmdutil.Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:           msg.USAGE,
		Short:         msg.SHORT_DESCRIPTION_UPDATE,
		Long:          msg.LONG_DESCRIPTION_UPDATE,
		SilenceUsage:  true,
		SilenceErrors: true,
		Example:       msg.EXAMPLE_UPDATE,
		RunE: func(cmd *cobra.Command, args []string) error {
			return cmd.Help()
		},
	}

	cmd.AddCommand(NewBucketCmd(NewBucket(f)))
	cmd.AddCommand(NewObjectCmd(NewObject(f)))
	cmd.Flags().BoolP("help", "h", false, msg.FLAG_HELP)
	return cmd
}

// Bucket is `azion update storage bucket`.
type Bucket struct {
	Name            string `json:"name"`
	WorkloadsAccess string `json:"workloads_access"`
	fileJSON        string

	factory *cmdutil.Factory
	prompts storagev6.Prompts
	// Update is the API call, swapped out in tests.
	Update func(ctx context.Context, name, workloadsAccess string) error
}

func NewBucket(f *cmdutil.Factory) *Bucket {
	return &Bucket{
		factory: f,
		prompts: storagev6.DefaultPrompts(),
		Update: func(ctx context.Context, name, workloadsAccess string) error {
			return registry.StorageV6(f).UpdateBucket(ctx, name, workloadsAccess)
		},
	}
}

func NewBucketCmd(b *Bucket) *cobra.Command {
	cmd := &cobra.Command{
		Use:           msg.USAGE_BUCKET,
		Short:         msg.SHORT_DESCRIPTION_UPDATE_BUCKET,
		Long:          msg.LONG_DESCRIPTION_UPDATE_BUCKET,
		SilenceUsage:  true,
		SilenceErrors: true,
		Example:       heredoc.Doc(msg.EXAMPLE_UPDATE_BUCKET),
		RunE:          b.RunE,
	}

	flags := cmd.Flags()
	flags.StringVar(&b.Name, "name", "", msg.FLAG_NAME_BUCKET)
	flags.StringVar(&b.WorkloadsAccess, "workloads-access", "", msg.FLAG_WORKLOADS_ACCESS_CREATE_BUCKET)
	flags.StringVar(&b.fileJSON, "file", "", msg.FLAG_FILE_JSON_CREATE_BUCKET)
	flags.BoolP("help", "h", false, msg.FLAG_HELP_UPDATE_BUCKET)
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

	if err := b.Update(context.Background(), b.Name, b.WorkloadsAccess); err != nil {
		return fmt.Errorf(msg.ERROR_UPDATE_BUCKET, err)
	}

	return output.Print(&output.GeneralOutput{
		Msg:   msg.OUTPUT_UPDATE_BUCKET,
		Out:   b.factory.IOStreams.Out,
		Flags: b.factory.Flags,
	})
}

func (b *Bucket) askMissing(cmd *cobra.Command) error {
	if !cmd.Flags().Changed("name") {
		answer, err := b.prompts.AskInput(msg.ASK_NAME_UPDATE_BUCKET)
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

// Object is `azion update storage object`.
type Object struct {
	BucketName string `json:"bucket_name,omitempty"`
	ObjectKey  string `json:"object_key,omitempty"`
	Source     string `json:"source,omitempty"`
	fileJSON   string

	factory *cmdutil.Factory
	prompts storagev6.Prompts
	// Update is the API call, swapped out in tests.
	Update func(ctx context.Context, bucket, key, contentType string, body *os.File) error
}

func NewObject(f *cmdutil.Factory) *Object {
	return &Object{
		factory: f,
		prompts: storagev6.DefaultPrompts(),
		Update: func(ctx context.Context, bucket, key, contentType string, body *os.File) error {
			return registry.StorageV6(f).UpdateObject(ctx, bucket, key, contentType, body)
		},
	}
}

func NewObjectCmd(o *Object) *cobra.Command {
	cmd := &cobra.Command{
		Use:           msg.USAGE_OBJECTS,
		Short:         msg.SHORT_DESCRIPTION_UPDATE_OBJECT,
		Long:          msg.LONG_DESCRIPTION_UPDATE_OBJECT,
		SilenceUsage:  true,
		SilenceErrors: true,
		Example:       heredoc.Doc(msg.EXAMPLE_UPDATE_OBJECT),
		RunE:          o.RunE,
	}

	flags := cmd.Flags()
	flags.StringVar(&o.BucketName, "bucket-name", "", msg.FLAG_NAME_BUCKET)
	flags.StringVar(&o.ObjectKey, "object-key", "", msg.FLAG_NAME_OBJECT)
	flags.StringVar(&o.Source, "source", "", msg.FLAG_SOURCE_UPDATE_OBJECT)
	flags.StringVar(&o.fileJSON, "file", "", msg.FLAG_FILE_JSON_CREATE_OBJECTS)
	flags.BoolP("help", "h", false, msg.FLAG_HELP_UPDATE_OBJECT)
	return cmd
}

func (o *Object) RunE(cmd *cobra.Command, args []string) error {
	if cmd.Flags().Changed("file") {
		if err := utils.FlagFileUnmarshalJSON(o.fileJSON, o); err != nil {
			return utils.ErrorUnmarshalReader
		}
	} else if err := o.askMissing(cmd); err != nil {
		return err
	}

	file, contentType, err := storagev6.OpenSource(o.Source)
	if err != nil {
		logger.Debug("Error while reading the file to upload", zap.String("source", o.Source), zap.Error(err))
		return fmt.Errorf(msg.ERROR_UPDATE_OBJECT, err)
	}
	defer file.Close()

	if err := o.Update(context.Background(), o.BucketName, o.ObjectKey, contentType, file); err != nil {
		return fmt.Errorf(msg.ERROR_UPDATE_OBJECT, err)
	}

	return output.Print(&output.GeneralOutput{
		Msg:   msg.OUTPUT_UPDATE_OBJECT,
		Out:   o.factory.IOStreams.Out,
		Flags: o.factory.Flags,
	})
}

func (o *Object) askMissing(cmd *cobra.Command) error {
	asks := []struct {
		flag   string
		prompt string
		dst    *string
	}{
		{"bucket-name", msg.ASK_NAME_CREATE_BUCKET, &o.BucketName},
		{"object-key", msg.ASK_NAME_UPDATE_OBJECT, &o.ObjectKey},
		{"source", msg.ASK_SOURCE_CREATE_OBJECT, &o.Source},
	}
	for _, a := range asks {
		if cmd.Flags().Changed(a.flag) {
			continue
		}
		answer, err := o.prompts.AskInput(a.prompt)
		if err != nil {
			logger.Debug("Error while parsing answer", zap.Error(err))
			return utils.ErrorParseResponse
		}
		*a.dst = answer
	}
	return nil
}
