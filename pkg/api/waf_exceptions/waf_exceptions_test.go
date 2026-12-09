package wafexceptions

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/aziontech/azion-cli/pkg/contracts"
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

// newStaticClient returns a client whose server always answers with the given
// status, content type and body.
func newStaticClient(t *testing.T, status int, contentType, body string) *Client {
	t.Helper()
	logger.New(zapcore.DebugLevel)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if contentType != "" {
			w.Header().Set("Content-Type", contentType)
		}
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)

	return NewClient(srv.Client(), srv.URL, "token")
}

// callAll runs every client method and returns the error each one gives.
func callAll(c *Client) map[string]error {
	ctx := context.Background()
	var patch sdk.PatchedWAFRuleRequest
	patch.SetName("E1")
	create := *sdk.NewWAFRuleRequest("E1", []sdk.WAFExceptionConditionRequest{})

	_, listErr := c.List(ctx, &contracts.ListOptions{Page: 1, PageSize: 10}, testWafID)
	_, getErr := c.Get(ctx, testWafID, testExceptionID)
	_, createErr := c.Create(ctx, testWafID, create)
	_, updateErr := c.Update(ctx, testWafID, testExceptionID, patch)
	return map[string]error{
		"list":   listErr,
		"get":    getErr,
		"create": createErr,
		"update": updateErr,
		"delete": c.Delete(ctx, testWafID, testExceptionID),
	}
}

// A status that ErrorPerStatusCodeV4 has no case for, with a body that has no
// "errors" array, used to come back as nil and be reported as a success.
func TestRejectedRequestsAreReportedAsErrors(t *testing.T) {
	c := newStaticClient(t, http.StatusTooManyRequests, "application/json", `{"detail":"Request was throttled."}`)

	for method, err := range callAll(c) {
		if err == nil {
			t.Errorf("%s: a 429 response was reported as a success", method)
		}
	}
}

// A 2xx whose body the SDK cannot decode must not be reported as a success
// with an empty result (e.g. "Updated WAF Exception with ID 0").
func TestUndecodableSuccessResponsesAreReportedAsErrors(t *testing.T) {
	errs := callAll(newStaticClient(t, http.StatusOK, "", ruleBody))

	for _, method := range []string{"list", "get", "create", "update"} {
		if err := errs[method]; err == nil {
			t.Errorf("%s: an undecodable response was reported as a success", method)
		}
	}
}
