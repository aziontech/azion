package bucket

import (
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap/zapcore"

	msg "github.com/aziontech/azion-cli/messages/storage"
	"github.com/aziontech/azion-cli/pkg/httpmock"
	"github.com/aziontech/azion-cli/pkg/logger"
	"github.com/aziontech/azion-cli/pkg/testutils"
)

const referencedBody = `{"errors":[{"code":"17016","title":"Cannot Delete Referenced Bucket","detail":"Cannot delete a bucket referenced by another resource. References: arthur-morgan (id: 240240)","status":"409","source":{"pointer":"/data"},"meta":{"references":"arthur-morgan (id: 240240)"}}]}`

func connectorBody(typ, attributes string) string {
	return fmt.Sprintf(`{"data":{"id":240240,"name":"arthur-morgan","type":%q,"active":true,"attributes":%s}}`, typ, attributes)
}

func jsonResponse(status int, body string) httpmock.Responder {
	return httpmock.WithHeader(httpmock.StatusStringResponse(status, body), "Content-Type", "application/json")
}

func method(m, suffix string) httpmock.Matcher {
	return func(req *http.Request) bool {
		return req.Method == m && strings.HasSuffix(req.URL.Path, suffix)
	}
}

// A bucket still used by other resources is reported as such, naming what
// each resource is when the CLI can tell. Deleting those resources is up to
// the user, --force included: nothing but the lookup is sent.
func TestDeleteReferencedBucket(t *testing.T) {
	logger.New(zapcore.DebugLevel)
	asConnector := fmt.Sprintf(msg.ERROR_BUCKET_REFERENCED, "arthur-morgan", "connector arthur-morgan (id: 240240)")
	unknown := fmt.Sprintf(msg.ERROR_BUCKET_REFERENCED, "arthur-morgan", "arthur-morgan (id: 240240)")

	tests := []struct {
		name      string
		args      []string
		connector httpmock.Responder
		want      string
	}{
		{
			name:      "storage connector for the bucket",
			args:      []string{"--name", "arthur-morgan"},
			connector: jsonResponse(http.StatusOK, connectorBody("storage", `{"bucket":"arthur-morgan"}`)),
			want:      asConnector,
		},
		{
			name:      "--force does not delete it",
			args:      []string{"--name", "arthur-morgan", "--force"},
			connector: jsonResponse(http.StatusOK, connectorBody("storage", `{"bucket":"arthur-morgan"}`)),
			want:      asConnector,
		},
		{
			name:      "storage connector for another bucket",
			args:      []string{"--name", "arthur-morgan"},
			connector: jsonResponse(http.StatusOK, connectorBody("storage", `{"bucket":"other"}`)),
			want:      unknown,
		},
		{
			name:      "id is not a connector",
			args:      []string{"--name", "arthur-morgan"},
			connector: jsonResponse(http.StatusNotFound, `{"errors":[{"status":"404","title":"Not Found"}]}`),
			want:      unknown,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mock := &httpmock.Registry{}
			mock.Register(method(http.MethodDelete, "/workspace/storage/buckets/arthur-morgan"), jsonResponse(http.StatusConflict, referencedBody))
			mock.Register(method(http.MethodGet, "/workspace/connectors/240240"), tt.connector)

			f, _, _ := testutils.NewFactory(mock)
			cmd := NewBucketCmd(NewDeleteBucketCmd(f), f)
			cmd.SetArgs(tt.args)

			err := cmd.Execute()
			require.Error(t, err)
			assert.Equal(t, tt.want, err.Error())
			mock.Verify(t)
			assert.Len(t, mock.Requests, 2, "only the delete and the lookup are sent")
		})
	}
}
