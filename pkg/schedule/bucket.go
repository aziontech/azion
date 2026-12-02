package schedule

import (
	"context"
	"errors"

	"github.com/aziontech/azion-cli/pkg/apiversion"
	"github.com/aziontech/azion-cli/pkg/cmdutil"

	api "github.com/aziontech/azion-cli/pkg/api/storage"
	apiV6 "github.com/aziontech/azion-cli/pkg/api/v6/storage"
	"github.com/aziontech/azion-cli/utils"
)

const DELETE_BUCKET = "DeleteBucket"

// DELETE_BUCKET_V6 is a bucket deletion retried against the v6 storage API.
// It is a kind of its own because the schedule file outlives the command that
// wrote it, so the retry cannot rely on the generation of a later invocation.
const DELETE_BUCKET_V6 = "DeleteBucketV6"

func TriggerDeleteBucket(f *cmdutil.Factory, name string) error {
	client := api.NewClient(
		f.HttpClient,
		f.Config.GetString("storage_url"),
		f.Config.GetString("token"))
	ctx := context.Background()
	return client.DeleteBucket(ctx, name)
}

func TriggerDeleteBucketV6(f *cmdutil.Factory, name string) error {
	client := apiV6.NewClient(
		f.HttpClient,
		f.Config.GetString("storage_v6_url"),
		f.Config.GetString("token"))
	err := client.DeleteBucket(context.Background(), name)
	// A bucket that is already gone, deleted through another client in the
	// meantime, is what the schedule asked for: the job is done, not failed.
	if errors.Is(err, utils.ErrorNotFound404) {
		return nil
	}
	return err
}

// triggers maps each schedule kind to what runs it once it is due.
var triggers = map[string]func(*cmdutil.Factory, string) error{
	DELETE_BUCKET:    TriggerDeleteBucket,
	DELETE_BUCKET_V6: TriggerDeleteBucketV6,
}

// v6Target identifies the storage endpoint and credential a command runs
// with, the way Schedule.Target records them: hashed, never the token itself.
func v6Target(f *cmdutil.Factory) string {
	return apiversion.TokenHash(f.Config.GetString("storage_v6_url") + "\x00" + f.Config.GetString("token"))
}
