// Package storage is `azion describe storage` for v6 accounts. It keeps the
// v4 command's shape and flags, calls the v6 storage API and adds `bucket`,
// which v4 did not have.
package storage

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/MakeNowJust/heredoc"
	"github.com/spf13/cobra"

	msg "github.com/aziontech/azion-cli/messages/storage"
	"github.com/aziontech/azion-cli/pkg/cmd/storagev6"
	"github.com/aziontech/azion-cli/pkg/cmdutil"
	"github.com/aziontech/azion-cli/pkg/logger"
	"github.com/aziontech/azion-cli/pkg/output"
	"github.com/aziontech/azion-cli/pkg/registry"
	sdk "github.com/aziontech/azionapi-v6-go-sdk/azion-api"
)

func NewCmd(f *cmdutil.Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:           msg.USAGE,
		Short:         msg.SHORT_DESCRIPTION_DESCRIBE,
		Long:          msg.LONG_DESCRIPTION_DESCRIBE,
		SilenceUsage:  true,
		SilenceErrors: true,
		Example:       msg.EXAMPLE_DESCRIBE_V6,
		RunE: func(cmd *cobra.Command, args []string) error {
			return cmd.Help()
		},
	}

	cmd.AddCommand(NewBucketCmd(NewBucket(f)))
	cmd.AddCommand(NewObjectCmd(NewObject(f)))
	cmd.Flags().BoolP("help", "h", false, msg.FLAG_HELP)
	return cmd
}

// Bucket is `azion describe storage bucket`.
type Bucket struct {
	Name string

	factory *cmdutil.Factory
	prompts storagev6.Prompts
	// Get is the API call, swapped out in tests.
	Get func(ctx context.Context, name string) (*sdk.BucketCreate, error)
}

func NewBucket(f *cmdutil.Factory) *Bucket {
	return &Bucket{
		factory: f,
		prompts: storagev6.DefaultPrompts(),
		Get: func(ctx context.Context, name string) (*sdk.BucketCreate, error) {
			return registry.StorageV6(f).GetBucket(ctx, name)
		},
	}
}

func NewBucketCmd(b *Bucket) *cobra.Command {
	cmd := &cobra.Command{
		Use:           msg.USAGE_BUCKET,
		Short:         msg.SHORT_DESCRIPTION_DESCRIBE_BUCKET,
		Long:          msg.LONG_DESCRIPTION_DESCRIBE_BUCKET,
		SilenceUsage:  true,
		SilenceErrors: true,
		Example:       heredoc.Doc(msg.EXAMPLE_DESCRIBE_BUCKET),
		RunE:          b.RunE,
	}
	cmd.Flags().StringVar(&b.Name, "name", "", msg.FLAG_NAME_BUCKET)
	cmd.Flags().BoolP("help", "h", false, msg.FLAG_HELP_DESCRIBE_BUCKET)
	return cmd
}

// bucketView is what describe shows. The SDK model holds the state as a
// nullable wrapper, which the table output would print as a struct.
type bucketView struct {
	Name            string `json:"name"`
	WorkloadsAccess string `json:"workloads_access"`
	State           string `json:"state,omitempty"`
	ProductVersion  string `json:"product_version,omitempty"`
	LastEditor      string `json:"last_editor,omitempty"`
	LastModified    string `json:"last_modified,omitempty"`
}

func (b *Bucket) RunE(cmd *cobra.Command, args []string) error {
	if !cmd.Flags().Changed("name") {
		answer, err := b.prompts.AskInput(msg.ASK_NAME_DESCRIBE_BUCKET)
		if err != nil {
			return err
		}
		b.Name = answer
	}

	bucket, err := b.Get(context.Background(), b.Name)
	if err != nil {
		return fmt.Errorf(msg.ERROR_DESCRIBE_BUCKET, err)
	}

	view := bucketView{
		Name:            bucket.GetName(),
		WorkloadsAccess: bucket.GetWorkloadsAccess(),
		State:           bucket.GetState(),
		ProductVersion:  bucket.GetProductVersion(),
		LastEditor:      bucket.GetLastEditor(),
	}
	if t, ok := bucket.GetLastModifiedOk(); ok && t != nil {
		view.LastModified = t.Format(time.RFC3339)
	}

	return output.Print(&output.DescribeOutput{
		GeneralOutput: output.GeneralOutput{
			Out:   b.factory.IOStreams.Out,
			Flags: b.factory.Flags,
		},
		Fields: map[string]string{
			"Name":            "Name",
			"WorkloadsAccess": "Workloads Access",
			"State":           "State",
			"ProductVersion":  "Product Version",
			"LastEditor":      "Last Editor",
			"LastModified":    "Last Modified",
		},
		Values: &view,
	})
}

// Object is `azion describe storage object`: it prints the object's content,
// or saves it with --out.
type Object struct {
	BucketName string
	ObjectKey  string

	factory *cmdutil.Factory
	prompts storagev6.Prompts
	// Get is the API call, swapped out in tests. The caller closes the
	// reader.
	Get func(ctx context.Context, bucket, key string) (io.ReadCloser, error)
}

func NewObject(f *cmdutil.Factory) *Object {
	return &Object{
		factory: f,
		prompts: storagev6.DefaultPrompts(),
		Get: func(ctx context.Context, bucket, key string) (io.ReadCloser, error) {
			return registry.StorageV6(f).GetObject(ctx, bucket, key)
		},
	}
}

func NewObjectCmd(o *Object) *cobra.Command {
	cmd := &cobra.Command{
		Use:           msg.USAGE_OBJECTS,
		Short:         msg.SHORT_DESCRIPTION_DESCRIBE_OBJECT,
		Long:          msg.LONG_DESCRIPTION_DESCRIBE_OBJECT,
		SilenceUsage:  true,
		SilenceErrors: true,
		Example:       heredoc.Doc(msg.EXAMPLE_DESCRIBE_OBJECT),
		RunE:          o.RunE,
	}
	cmd.Flags().StringVar(&o.BucketName, "bucket-name", "", msg.FLAG_NAME_BUCKET)
	cmd.Flags().StringVar(&o.ObjectKey, "object-key", "", msg.FLAG_OBJECT_KEY_OBJECT)
	cmd.Flags().BoolP("help", "h", false, msg.FLAG_HELP_DESCRIBE_OBJECT)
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
		answer, err := o.prompts.AskInput(msg.ASK_OBJECT_KEY)
		if err != nil {
			return err
		}
		o.ObjectKey = answer
	}

	content, err := o.Get(context.Background(), o.BucketName, o.ObjectKey)
	if err != nil {
		return fmt.Errorf(msg.ERROR_DESCRIBE_OBJECT, err)
	}
	defer content.Close()

	// The content is copied as it is read, never held whole: an object can be
	// larger than the memory at hand.
	if path := o.factory.Out; path != "" {
		if err := writeFile(path, content); err != nil {
			return fmt.Errorf(msg.ERROR_DESCRIBE_OBJECT, err)
		}
		logger.FInfo(o.factory.IOStreams.Out, fmt.Sprintf(output.WRITE_SUCCESS, path)+"\n")
		return nil
	}
	if !logger.ShouldPrint() {
		return nil
	}
	if _, err := io.Copy(o.factory.IOStreams.Out, content); err != nil {
		return fmt.Errorf(msg.ERROR_DESCRIBE_OBJECT, err)
	}
	return nil
}

// writeFile copies content to path through a temporary file in the same
// directory, renamed into place once complete, so a failed download never
// leaves a partial file where the object should be.
func writeFile(path string, content io.Reader) error {
	if err := os.MkdirAll(filepath.Dir(path), os.ModePerm); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+".*")
	if err != nil {
		return err
	}
	committed := false
	defer func() {
		if !committed {
			_ = tmp.Close()
			_ = os.Remove(tmp.Name())
		}
	}()

	if _, err := io.Copy(tmp, content); err != nil {
		return err
	}
	// The temporary file is private (0600). A file being replaced keeps its
	// own permissions; a new one stays private, whatever the umask would allow,
	// since the content can come from a private bucket.
	if info, err := os.Stat(path); err == nil {
		if err := tmp.Chmod(info.Mode().Perm()); err != nil {
			return err
		}
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmp.Name(), path); err != nil {
		return err
	}
	committed = true
	return nil
}
