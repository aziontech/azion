package s3

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"path"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	msg "github.com/aziontech/azion-cli/messages/deploy"
	"github.com/aziontech/azion-cli/pkg/constants"
	"github.com/aziontech/azion-cli/pkg/contracts"
	"github.com/aziontech/azion-cli/pkg/logger"

	"go.uber.org/zap"
)

type CustomEndpointResolver struct {
	URL           string
	SigningRegion string
}

// ResolveEndpoint is the method that defines the custom endpoint
func (e *CustomEndpointResolver) ResolveEndpoint(service, region string) (aws.Endpoint, error) { // nolint
	return aws.Endpoint{ //nolint
		URL:           e.URL,
		SigningRegion: e.SigningRegion,
	}, nil
}

// isValidEndpoint reports whether endpoint is an HTTPS URL with a host and
// no embedded credentials, so signed uploads are never sent in plaintext.
func isValidEndpoint(endpoint string) bool {
	u, err := url.Parse(endpoint)
	if err != nil {
		return false
	}
	return u.Scheme == "https" && u.Hostname() != "" && u.User == nil
}

func New(s3AccessKey, s3SecretKey string) (aws.Config, error) {
	if constants.S3Region == "" || constants.S3Endpoint == "" {
		return aws.Config{}, msg.ErrorS3ConfigMissing
	}
	if !isValidEndpoint(constants.S3Endpoint) {
		return aws.Config{}, msg.ErrorS3EndpointInvalid
	}

	endpointResolver := &CustomEndpointResolver{
		URL:           constants.S3Endpoint,
		SigningRegion: constants.S3Region,
	}

	cfg, err := config.LoadDefaultConfig(context.TODO(),
		config.WithRegion(constants.S3Region),
		config.WithCredentialsProvider(credentials.NewStaticCredentialsProvider(s3AccessKey, s3SecretKey, "")),
		config.WithEndpointResolver(endpointResolver), // nolint
	)
	if err != nil {
		return aws.Config{}, errors.New(msg.ErrorUnableSDKConfig + err.Error())

	}
	return cfg, nil
}

func UploadFile(ctx context.Context, cfg aws.Config, fileOps *contracts.FileOps, bucketName, prefix string) error {
	file := fileOps.Path
	if prefix != "" {
		file = path.Join(prefix, fileOps.Path)
	}

	s3Client := s3.NewFromConfig(cfg)

	logger.Debug("Object_key: " + file)
	uploadInput := &s3.PutObjectInput{
		Bucket:      aws.String(bucketName),
		Key:         aws.String(file), // Name of the file in the bucket
		Body:        fileOps.FileContent,
		ContentType: &fileOps.MimeType,
	}

	_, err := s3Client.PutObject(ctx, uploadInput)
	if err != nil {
		logger.Debug("Error while uploading file <"+fileOps.Path+"> to storage api", zap.Error(err))
		return fmt.Errorf(msg.ErrorUploadFileBucket, bucketName, err)
	}

	return nil
}
