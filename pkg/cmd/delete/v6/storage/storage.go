// Package storage is `azion delete storage` for v6 accounts. It keeps the v4
// command's shape and flags and calls the v6 storage API.
package storage

import (
	"context"
	"fmt"

	"github.com/MakeNowJust/heredoc"
	"github.com/spf13/cobra"

	msg "github.com/aziontech/azion-cli/messages/storage"
	api "github.com/aziontech/azion-cli/pkg/api/v6/storage"
	"github.com/aziontech/azion-cli/pkg/cmd/storagev6"
	"github.com/aziontech/azion-cli/pkg/cmdutil"
	"github.com/aziontech/azion-cli/pkg/logger"
	"github.com/aziontech/azion-cli/pkg/output"
	"github.com/aziontech/azion-cli/pkg/registry"
	"github.com/aziontech/azion-cli/pkg/schedule"
)

func NewCmd(f *cmdutil.Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:           msg.USAGE,
		Short:         msg.SHORT_DESCRIPTION_DELETE,
		Long:          msg.LONG_DESCRIPTION_DELETE,
		SilenceUsage:  true,
		SilenceErrors: true,
		Example:       msg.EXAMPLE_DELETE,
		RunE: func(cmd *cobra.Command, args []string) error {
			return cmd.Help()
		},
	}

	cmd.AddCommand(NewBucketCmd(NewBucket(f)))
	cmd.AddCommand(NewObjectCmd(NewObject(f)))
	cmd.Flags().BoolP("help", "h", false, msg.FLAG_HELP)
	return cmd
}

// Bucket is `azion delete storage bucket`. A bucket that still holds objects
// is emptied, after a confirmation that --force skips. The API keeps counting
// objects deleted in the last 24 hours, so a bucket just emptied usually
// cannot go yet: its deletion is then scheduled, and the CLI retries it on the
// first command run after 24 hours.
type Bucket struct {
	Name  string
	Force bool

	factory *cmdutil.Factory
	prompts storagev6.Prompts
	// The API calls and the schedule, swapped out in tests.
	Delete   func(ctx context.Context, name string) error
	Empty    func(ctx context.Context, name string) (int, error)
	Schedule func(name string) error
}

func NewBucket(f *cmdutil.Factory) *Bucket {
	// The confirmation goes to stderr: stdout carries the result, which
	// --format json must leave parsable.
	prompts := storagev6.DefaultPrompts()
	prompts.Confirm = storagev6.ConfirmOn(f.IOStreams.In, f.IOStreams.Err)
	return &Bucket{
		factory: f,
		prompts: prompts,
		Delete: func(ctx context.Context, name string) error {
			return registry.StorageV6(f).DeleteBucket(ctx, name)
		},
		Empty: func(ctx context.Context, name string) (int, error) {
			return registry.StorageV6(f).DeleteAllObjects(ctx, name)
		},
		Schedule: func(name string) error {
			return schedule.NewSchedule(nil, f, name, schedule.DELETE_BUCKET_V6)
		},
	}
}

func NewBucketCmd(b *Bucket) *cobra.Command {
	cmd := &cobra.Command{
		Use:           msg.USAGE_BUCKET,
		Short:         msg.SHORT_DESCRIPTION_DELETE_BUCKET,
		Long:          msg.LONG_DESCRIPTION_DELETE_BUCKET,
		SilenceUsage:  true,
		SilenceErrors: true,
		Example:       heredoc.Doc(msg.EXAMPLE_DELETE_BUCKET_V6),
		RunE:          b.RunE,
	}
	cmd.Flags().StringVar(&b.Name, "name", "", msg.FLAG_NAME_BUCKET)
	cmd.Flags().BoolVar(&b.Force, "force", false, msg.FLAG_FORCE)
	cmd.Flags().BoolP("help", "h", false, msg.FLAG_HELP_DELETE_BUCKET)
	return cmd
}

func (b *Bucket) RunE(cmd *cobra.Command, args []string) error {
	if !cmd.Flags().Changed("name") {
		answer, err := b.prompts.AskInput(msg.ASK_NAME_DELETE_BUCKET)
		if err != nil {
			return err
		}
		b.Name = answer
	}

	ctx := context.Background()
	out := b.factory.IOStreams.Out

	err := b.Delete(ctx, b.Name)
	if err == nil {
		return b.deleted()
	}
	if !api.IsBucketNotEmpty(err) {
		return fmt.Errorf(msg.ERROR_DELETE_BUCKET, err)
	}

	if !b.Force && !b.prompts.Confirm(b.factory.GlobalFlagAll, msg.ASK_NOT_EMPTY_BUCKET, false) {
		return nil
	}

	// Progress is for people: with --format or --out the stream must hold
	// the result alone, or scripts cannot parse it.
	logger.FInfoFlags(out, "Deleting objects...\n", b.factory.Format, b.factory.Out)
	n, err := b.Empty(ctx, b.Name)
	if err != nil {
		return fmt.Errorf(msg.ERROR_EMPTY_BUCKET, err)
	}
	logger.FInfoFlags(out, fmt.Sprintf(msg.OUTPUT_DELETE_OBJECTS_COUNT, n, b.Name), b.factory.Format, b.factory.Out)

	err = b.Delete(ctx, b.Name)
	switch {
	case err == nil:
		return b.deleted()
	case api.IsBucketNotEmpty(err):
		if err := b.Schedule(b.Name); err != nil {
			return fmt.Errorf(msg.ERROR_SCHEDULE_BUCKET, b.Name, err)
		}
		return output.Print(&output.GeneralOutput{
			Msg:   fmt.Sprintf(msg.OUTPUT_DELETE_BUCKET_SCHEDULED, b.Name),
			Out:   out,
			Flags: b.factory.Flags,
		})
	default:
		return fmt.Errorf(msg.ERROR_DELETE_BUCKET, err)
	}
}

func (b *Bucket) deleted() error {
	return output.Print(&output.GeneralOutput{
		Msg:   fmt.Sprintf(msg.OUTPUT_DELETE_BUCKET, b.Name),
		Out:   b.factory.IOStreams.Out,
		Flags: b.factory.Flags,
	})
}

// Object is `azion delete storage object`.
type Object struct {
	BucketName string
	ObjectKey  string

	factory *cmdutil.Factory
	prompts storagev6.Prompts
	// Delete is the API call, swapped out in tests.
	Delete func(ctx context.Context, bucket, key string) error
}

func NewObject(f *cmdutil.Factory) *Object {
	return &Object{
		factory: f,
		prompts: storagev6.DefaultPrompts(),
		Delete: func(ctx context.Context, bucket, key string) error {
			return registry.StorageV6(f).DeleteObject(ctx, bucket, key)
		},
	}
}

func NewObjectCmd(o *Object) *cobra.Command {
	cmd := &cobra.Command{
		Use:           msg.USAGE_OBJECTS,
		Short:         msg.SHORT_DESCRIPTION_DELETE_OBJECTS,
		Long:          msg.LONG_DESCRIPTION_DELETE_OBJECTS,
		SilenceUsage:  true,
		SilenceErrors: true,
		Example:       heredoc.Doc(msg.EXAMPLE_DELETE_OBJECTS),
		RunE:          o.RunE,
	}
	cmd.Flags().StringVar(&o.BucketName, "bucket-name", "", msg.FLAG_NAME_BUCKET)
	cmd.Flags().StringVar(&o.ObjectKey, "object-key", "", msg.FLAG_OBJECT_KEY_OBJECT)
	cmd.Flags().BoolP("help", "h", false, msg.FLAG_HELP_DELETE_OBJECT)
	return cmd
}

func (o *Object) RunE(cmd *cobra.Command, args []string) error {
	if !cmd.Flags().Changed("bucket-name") {
		answer, err := o.prompts.AskInput(msg.ASK_NAME_CREATE_BUCKET)
		if err != nil {
			return err
		}
		o.BucketName = answer
	}
	if !cmd.Flags().Changed("object-key") {
		answer, err := o.prompts.AskInput(msg.ASK_OBJECT_DELETE_OBJECT)
		if err != nil {
			return err
		}
		o.ObjectKey = answer
	}

	if err := o.Delete(context.Background(), o.BucketName, o.ObjectKey); err != nil {
		return fmt.Errorf(msg.ERROR_DELETE_OBJECT, err)
	}

	return output.Print(&output.GeneralOutput{
		Msg:   fmt.Sprintf(msg.OUTPUT_DELETE_OBJECT, o.ObjectKey),
		Out:   o.factory.IOStreams.Out,
		Flags: o.factory.Flags,
	})
}
