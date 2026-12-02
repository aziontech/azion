package schedule

import (
	"context"

	"github.com/aziontech/azion-cli/pkg/cmdutil"

	api "github.com/aziontech/azion-cli/pkg/api/storage"
	apiV6 "github.com/aziontech/azion-cli/pkg/api/v6/storage"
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
	return client.DeleteBucket(context.Background(), name)
}

// triggers maps each schedule kind to what runs it once it is due.
var triggers = map[string]func(*cmdutil.Factory, string) error{
	DELETE_BUCKET:    TriggerDeleteBucket,
	DELETE_BUCKET_V6: TriggerDeleteBucketV6,
}
