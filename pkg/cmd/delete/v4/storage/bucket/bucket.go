package bucket

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/MakeNowJust/heredoc"
	msg "github.com/aziontech/azion-cli/messages/storage"
	api "github.com/aziontech/azion-cli/pkg/api/storage"
	"github.com/aziontech/azion-cli/pkg/cmdutil"
	"github.com/aziontech/azion-cli/pkg/contracts"
	"github.com/aziontech/azion-cli/pkg/iostreams"
	"github.com/aziontech/azion-cli/pkg/logger"
	"github.com/aziontech/azion-cli/pkg/output"
	"github.com/aziontech/azion-cli/pkg/registry"
	"github.com/aziontech/azion-cli/pkg/schedule"
	"github.com/aziontech/azion-cli/utils"
	sdk "github.com/aziontech/azionapi-v4-go-sdk-dev/azion-api"
	"github.com/spf13/cobra"
	"go.uber.org/zap"
)

type DeleteBucketCmd struct {
	Io            *iostreams.IOStreams
	ReadInput     func(string) (string, error)
	DeleteBucket  func(context.Context, string) error
	AskInput      func(string) (string, error)
	DeleteAll     func(*api.Client, context.Context, string, string) error
	ConfirmDelete func(bool, string, bool) bool
	PrintOutput   func(*output.GeneralOutput) error
	// ReferenceKind says what a resource that still uses the bucket is, or
	// "" when it cannot tell. It is only called when the delete fails for
	// that reason.
	ReferenceKind func(context.Context, string, api.BucketReference) string
	BucketName    string
	ForceDelete   bool
}

func NewDeleteBucketCmd(f *cmdutil.Factory) *DeleteBucketCmd {
	return &DeleteBucketCmd{
		Io: f.IOStreams,
		ReadInput: func(prompt string) (string, error) {
			return utils.AskInput(prompt)
		},
		DeleteBucket: func(ctx context.Context, bucketName string) error {
			client := registry.Storage(f)
			return client.DeleteBucket(ctx, bucketName)
		},
		AskInput:      utils.AskInput,
		DeleteAll:     deleteAllObjects,
		ConfirmDelete: utils.Confirm,
		PrintOutput: func(out *output.GeneralOutput) error {
			return output.Print(out)
		},
		ReferenceKind: func(ctx context.Context, bucket string, ref api.BucketReference) string {
			return referenceKind(ctx, registry.Connector(f), bucket, ref)
		},
	}
}

func NewBucketCmd(delete *DeleteBucketCmd, f *cmdutil.Factory) *cobra.Command {
	cobraCmd := &cobra.Command{
		Use:           msg.USAGE_BUCKET,
		Short:         msg.SHORT_DESCRIPTION_DELETE_BUCKET,
		Long:          msg.LONG_DESCRIPTION_DELETE_BUCKET,
		SilenceUsage:  true,
		SilenceErrors: true,
		Example:       heredoc.Doc(msg.EXAMPLE_DELETE_BUCKET),
		RunE: func(cmd *cobra.Command, args []string) error {
			var err error

			if !cmd.Flags().Changed("name") {
				answer, err := delete.AskInput(msg.ASK_NAME_DELETE_BUCKET)
				if err != nil {
					return err
				}
				delete.BucketName = answer
			}

			client := registry.Storage(f)

			ctx := context.Background()

			err = client.DeleteBucket(ctx, delete.BucketName)
			if err != nil {
				if isBucketNotEmpty(err) {
					if !delete.ForceDelete {
						if !delete.ConfirmDelete(f.GlobalFlagAll, msg.ASK_NOT_EMPTY_BUCKET, false) {
							return nil
						}
					}
					logger.FInfo(f.IOStreams.Out, "Delete all objects from bucket\n")
					logger.FInfo(f.IOStreams.Out, "Deleting objects...\n")
					if err := delete.DeleteAll(client, ctx, delete.BucketName, ""); err != nil {
						return err
					}
					err := client.DeleteBucket(ctx, delete.BucketName)
					if err != nil {
						if isBucketNotEmpty(err) {
							logger.FInfo(f.IOStreams.Out, "Bucket deletion was scheduled successfully\n")
							return schedule.NewSchedule(nil, f, delete.BucketName, schedule.DELETE_BUCKET)
						} else {
							return delete.bucketError(ctx, err)
						}
					}
					return nil
				}
				return delete.bucketError(ctx, err)
			}

			deleteOut := output.GeneralOutput{
				Msg:   fmt.Sprintf(msg.OUTPUT_DELETE_BUCKET, delete.BucketName),
				Out:   f.IOStreams.Out,
				Flags: f.Flags,
			}
			return delete.PrintOutput(&deleteOut)
		},
	}

	cobraCmd.Flags().StringVar(&delete.BucketName, "name", "", msg.FLAG_NAME_BUCKET)
	cobraCmd.Flags().BoolVar(&delete.ForceDelete, "force", false, msg.FLAG_FORCE)
	cobraCmd.Flags().BoolP("help", "h", false, msg.FLAG_HELP_DELETE_BUCKET)

	return cobraCmd
}

// isBucketNotEmpty reports whether the API refused the delete because the
// bucket still holds objects. A bucket still used by other resources is never
// that, whatever its references' names say: emptying it would not help.
func isBucketNotEmpty(err error) bool {
	var referenced *api.BucketReferencedError
	return !errors.As(err, &referenced) && strings.Contains(err.Error(), msg.ERROR_NO_EMPTY_BUCKET)
}

// referenceLookupBudget caps the time spent finding out what each reference
// is, all lookups together. The delete has already failed and the error is
// useful without the kinds, so it must not wait for the HTTP timeout once per
// reference. A connector lookup takes about 1.5s, so this covers one or two.
var referenceLookupBudget = 5 * time.Second

// bucketError wraps an API error in the generic delete message, except when
// the bucket is still used by other resources: that message already says
// what went wrong and what to do, and gets each resource's kind added.
func (d *DeleteBucketCmd) bucketError(ctx context.Context, err error) error {
	var refErr *api.BucketReferencedError
	if errors.As(err, &refErr) {
		lookupCtx, cancel := context.WithTimeout(ctx, referenceLookupBudget)
		defer cancel()
		for i, ref := range refErr.References {
			if lookupCtx.Err() != nil {
				break
			}
			refErr.References[i].Kind = d.ReferenceKind(lookupCtx, refErr.Bucket, ref)
		}
		return refErr
	}
	return fmt.Errorf(msg.ERROR_DELETE_BUCKET, err.Error())
}

// connectorGetter is the part of the v4 connector client referenceKind uses.
type connectorGetter interface {
	Get(ctx context.Context, id int64) (sdk.Connector, error)
}

// referenceKind returns "connector" when ref is a storage connector pointing
// at bucket. The API names references without saying what they are, and
// storage connectors are what uses a bucket; anything else, or a failed
// lookup, gives "" and the reference is shown by name and id only.
func referenceKind(ctx context.Context, c connectorGetter, bucket string, ref api.BucketReference) string {
	conn, err := c.Get(ctx, ref.ID)
	if err != nil {
		logger.Debug("Could not tell what uses the bucket", zap.Any("reference-id", ref.ID), zap.Error(err))
		return ""
	}
	if conn.ConnectorStorage == nil || conn.ConnectorStorage.Attributes.Bucket != bucket {
		return ""
	}
	return "connector"
}

func NewBucket(f *cmdutil.Factory) *cobra.Command {
	return NewBucketCmd(NewDeleteBucketCmd(f), f)
}

func deleteAllObjects(client *api.Client, ctx context.Context, name, continuationToken string) error {
	for {
		objects, err := client.ListObject(ctx, name, &contracts.ListOptions{ContinuationToken: continuationToken})
		if err != nil {
			return err
		}
		for _, obj := range objects.Results {
			logger.Debug("Deleting object", zap.Any("object-key", obj.GetKey()))
			err := client.DeleteObject(ctx, name, obj.GetKey())
			if err != nil {
				return err
			}
		}
		logger.Debug("continuing to next page", zap.Any("continuation-token", objects.GetContinuationToken()))
		if contToken, ok := objects.GetContinuationTokenOk(); contToken == nil || !ok {
			break
		}
		continuationToken = objects.GetContinuationToken()
	}
	return nil
}
