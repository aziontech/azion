package storage

// Used by both the v3 and the v4 command trees.
const (
	ERROR_CREATE_BUCKET   = "Failed to create the bucket: %s. Check your settings and try again. If the error persists, contact Azion support."
	ERROR_LIST_BUCKET     = "Failed to list your buckets: %s. Check your settings and try again. If the error persists, contact Azion support."
	ERROR_DELETE_BUCKET   = "Failed to delete the Bucket: %s. Check your settings and try again. If the error persists, contact Azion support."
	ERROR_UPDATE_BUCKET   = "Failed to update the bucket: %s. Check your settings and try again. If the error persists, contact Azion support."
	ERROR_CREATE_OBJECT   = "Failed to create the object: %s. Check your settings and try again. If the error persists, contact Azion support."
	ERROR_DELETE_OBJECT   = "Failed to delete the Object: %s. Check your settings and try again. If the error persists, contact Azion support."
	ERROR_DESCRIBE_OBJECT = "Failed to describe the object: %s. Check your settings and try again. If the error persists, contact Azion support."
	ERROR_NO_EMPTY_BUCKET = "Unable to delete a non-empty bucket. Additionally, objects deleted within the last 24 hours are also taken into consideration"

	ERROR_BUCKET_REFERENCED = "Bucket %s cannot be deleted because other resources still use it: %s. Delete or update those resources first, then try again"
)

// Used only by the v6 command tree.
const (
	ERROR_DESCRIBE_BUCKET = "Failed to describe the bucket: %s. Check your settings and try again. If the error persists, contact Azion support."
	ERROR_LIST_OBJECT     = "Failed to list the objects: %s. Check your settings and try again. If the error persists, contact Azion support."
	ERROR_UPDATE_OBJECT   = "Failed to update the object: %s. Check your settings and try again. If the error persists, contact Azion support."
	ERROR_EMPTY_BUCKET    = "Failed to empty the bucket: %s. Check your settings and try again. If the error persists, contact Azion support."
	ERROR_SCHEDULE_BUCKET = "Failed to schedule the deletion of bucket %s: %s"
)
