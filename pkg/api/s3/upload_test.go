package s3

import (
	"testing"

	msg "github.com/aziontech/azion-cli/messages/deploy"
	"github.com/aziontech/azion-cli/pkg/constants"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setS3Config(t *testing.T, region, endpoint string) {
	t.Helper()
	oldRegion, oldEndpoint := constants.S3Region, constants.S3Endpoint
	constants.S3Region, constants.S3Endpoint = region, endpoint
	t.Cleanup(func() {
		constants.S3Region, constants.S3Endpoint = oldRegion, oldEndpoint
	})
}

func TestNew(t *testing.T) {
	const (
		region   = "test-region"
		endpoint = "https://s3.test.example.com"
	)

	t.Run("uses the configured region and endpoint", func(t *testing.T) {
		setS3Config(t, region, endpoint)

		cfg, err := New("access", "secret")
		require.NoError(t, err)
		assert.Equal(t, region, cfg.Region)

		require.NotNil(t, cfg.EndpointResolver)                       //nolint
		ep, err := cfg.EndpointResolver.ResolveEndpoint("S3", region) //nolint
		require.NoError(t, err)
		assert.Equal(t, endpoint, ep.URL)
		assert.Equal(t, region, ep.SigningRegion)
	})

	t.Run("uses the given credentials", func(t *testing.T) {
		setS3Config(t, region, endpoint)

		cfg, err := New("access", "secret")
		require.NoError(t, err)

		creds, err := cfg.Credentials.Retrieve(t.Context())
		require.NoError(t, err)
		assert.Equal(t, "access", creds.AccessKeyID)
		assert.Equal(t, "secret", creds.SecretAccessKey)
	})

	missing := []struct {
		name     string
		region   string
		endpoint string
	}{
		{"missing region", "", endpoint},
		{"missing endpoint", region, ""},
		{"missing both", "", ""},
	}
	for _, tt := range missing {
		t.Run(tt.name, func(t *testing.T) {
			setS3Config(t, tt.region, tt.endpoint)

			_, err := New("access", "secret")
			assert.ErrorIs(t, err, msg.ErrorS3ConfigMissing)
		})
	}

	invalidEndpoints := []struct {
		name     string
		endpoint string
	}{
		{"plain http", "http://s3.test.example.com"},
		{"https without host", "https://"},
		{"https with port only", "https://:443"},
		{"embedded credentials", "https://user:pass@s3.test.example.com"},
		{"embedded username", "https://user@s3.test.example.com"},
		{"no scheme", "s3.test.example.com"},
		{"unparsable", "https://s3.test.example.com/%zz"},
	}
	for _, tt := range invalidEndpoints {
		t.Run("rejects endpoint: "+tt.name, func(t *testing.T) {
			setS3Config(t, region, tt.endpoint)

			_, err := New("access", "secret")
			assert.ErrorIs(t, err, msg.ErrorS3EndpointInvalid)
		})
	}

	t.Run("accepts endpoint with port and path", func(t *testing.T) {
		setS3Config(t, region, "https://s3.test.example.com:8443/base")

		_, err := New("access", "secret")
		require.NoError(t, err)
	})
}
