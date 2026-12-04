package constants

// These variables have their values set at link time through the Makefile
var (
	ApiURL        string
	ApiV4URL      string
	ApiV6URL      string
	AuthURL       string
	StorageApiURL string
	// StorageApiV6URL is the storage API of v6 accounts; StorageApiURL serves
	// v3 and v4.
	StorageApiV6URL string
	// S3Region and S3Endpoint configure the Object Storage S3-compatible API
	S3Region   string
	S3Endpoint string
)

const (
	FORMAT_DATE = "2006-01-02 15:04:05 -0700 MST"
)
