package bucket

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap/zapcore"

	msg "github.com/aziontech/azion-cli/messages/storage"
	api "github.com/aziontech/azion-cli/pkg/api/storage"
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

// A reference whose name contains the non-empty-bucket message must not send
// --force down the path that empties the bucket.
func TestDeleteReferencedBucketNeverEmpties(t *testing.T) {
	logger.New(zapcore.DebugLevel)

	name := msg.ERROR_NO_EMPTY_BUCKET
	body := fmt.Sprintf(`{"errors":[{"code":"17016","status":"409","meta":{"references":%q}}]}`, name+" (id: 240240)")

	mock := &httpmock.Registry{}
	mock.Register(method(http.MethodDelete, "/workspace/storage/buckets/arthur-morgan"), jsonResponse(http.StatusConflict, body))
	mock.Register(method(http.MethodGet, "/workspace/connectors/240240"), jsonResponse(http.StatusNotFound, `{"errors":[{"status":"404"}]}`))

	f, _, _ := testutils.NewFactory(mock)
	deleteCmd := NewDeleteBucketCmd(f)
	deleteCmd.DeleteAll = func(*api.Client, context.Context, string, string) error {
		t.Fatal("DeleteAll must not run for a bucket still used by other resources")
		return nil
	}
	cmd := NewBucketCmd(deleteCmd, f)
	cmd.SetArgs([]string{"--name", "arthur-morgan", "--force"})

	err := cmd.Execute()
	require.Error(t, err)
	var refErr *api.BucketReferencedError
	assert.ErrorAs(t, err, &refErr)
	mock.Verify(t)
	assert.Len(t, mock.Requests, 2, "only the delete and the lookup are sent")
}

// A lookup that hangs must not hold back the error: all lookups share one
// budget, and references left when it runs out are shown by name and id.
func TestDeleteReferencedBucketLookupBudget(t *testing.T) {
	logger.New(zapcore.DebugLevel)

	budget := referenceLookupBudget
	referenceLookupBudget = 50 * time.Millisecond
	t.Cleanup(func() { referenceLookupBudget = budget })

	body := `{"errors":[{"code":"17016","status":"409","meta":{"references":"conn-a (id: 1), conn-b (id: 2)"}}]}`
	mock := &httpmock.Registry{}
	mock.Register(method(http.MethodDelete, "/workspace/storage/buckets/arthur-morgan"), jsonResponse(http.StatusConflict, body))

	f, _, _ := testutils.NewFactory(mock)
	deleteCmd := NewDeleteBucketCmd(f)
	calls := 0
	deleteCmd.ReferenceKind = func(ctx context.Context, _ string, _ api.BucketReference) string {
		calls++
		<-ctx.Done() // the connectors API never answers
		return ""
	}
	cmd := NewBucketCmd(deleteCmd, f)
	cmd.SetArgs([]string{"--name", "arthur-morgan"})

	start := time.Now()
	err := cmd.Execute()
	elapsed := time.Since(start)

	require.Error(t, err)
	assert.Equal(t, fmt.Sprintf(msg.ERROR_BUCKET_REFERENCED, "arthur-morgan", "conn-a (id: 1), conn-b (id: 2)"), err.Error())
	assert.Equal(t, 1, calls, "the second lookup is skipped once the budget is spent")
	assert.Less(t, elapsed, time.Second)
	mock.Verify(t)
}
