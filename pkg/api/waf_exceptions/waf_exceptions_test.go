package wafexceptions

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/aziontech/azion-cli/pkg/logger"
	sdk "github.com/aziontech/azionapi-v4-go-sdk-dev/azion-api"
	"go.uber.org/zap/zapcore"
)

const (
	testWafID       int64 = 50965
	testExceptionID int64 = 777
	wantPath              = "/workspace/wafs/50965/exceptions/777"
)

// newPathCheckingClient returns a client whose server records the method and
// path of the request it receives and answers with an empty WAF rule.
func newPathCheckingClient(t *testing.T, status int, body string) (*Client, *string, *string) {
	t.Helper()
	logger.New(zapcore.DebugLevel)

	var gotMethod, gotPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod, gotPath = r.Method, r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)

	return NewClient(srv.Client(), srv.URL, "token"), &gotMethod, &gotPath
}

const ruleBody = `{"data":{"id":777,"name":"E1","conditions":[{"match":"any_url"}],"active":true}}`

func TestRequestsUseWafAndExceptionIDsInTheRightPlaces(t *testing.T) {
	ctx := context.Background()

	t.Run("get", func(t *testing.T) {
		c, method, path := newPathCheckingClient(t, http.StatusOK, ruleBody)
		_, _ = c.Get(ctx, testWafID, testExceptionID)
		if *method != http.MethodGet || *path != wantPath {
			t.Fatalf("got %s %s, want GET %s", *method, *path, wantPath)
		}
	})

	t.Run("update", func(t *testing.T) {
		c, method, path := newPathCheckingClient(t, http.StatusAccepted, ruleBody)
		var req sdk.PatchedWAFRuleRequest
		req.SetName("E1")
		_, _ = c.Update(ctx, testWafID, testExceptionID, req)
		if *method != http.MethodPatch || *path != wantPath {
			t.Fatalf("got %s %s, want PATCH %s", *method, *path, wantPath)
		}
	})

	t.Run("delete", func(t *testing.T) {
		c, method, path := newPathCheckingClient(t, http.StatusAccepted, `{"state":"executed"}`)
		_ = c.Delete(ctx, testWafID, testExceptionID)
		if *method != http.MethodDelete || *path != wantPath {
			t.Fatalf("got %s %s, want DELETE %s", *method, *path, wantPath)
		}
	})
}
