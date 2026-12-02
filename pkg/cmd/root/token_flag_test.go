package root

import (
	"bytes"
	"context"
	"net/http"
	"testing"

	"github.com/aziontech/azion-cli/pkg/api/v6/v6test"
	"github.com/aziontech/azion-cli/pkg/cmdutil"
	"github.com/aziontech/azion-cli/pkg/iostreams"
	"github.com/aziontech/azion-cli/pkg/registry"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// authRecorder answers through the v6 fake and records the Authorization
// header of each request.
type authRecorder struct {
	api  *v6test.API
	auth []string
}

func (r *authRecorder) RoundTrip(req *http.Request) (*http.Response, error) {
	r.auth = append(r.auth, req.Header.Get("Authorization"))
	return r.api.RoundTrip(req)
}

func preRun(t *testing.T, tokenFlag string, rec *authRecorder) (*cmdutil.Factory, *cmdutil.Factory) {
	t.Helper()
	cfg := viper.New()
	cfg.Set("token", "stored-token")
	cfg.Set("storage_v6_url", v6test.URL)
	f := &cmdutil.Factory{
		HttpClient: &http.Client{Transport: rec},
		IOStreams:  &iostreams.IOStreams{Out: &bytes.Buffer{}, Err: &bytes.Buffer{}},
		Config:     cfg,
	}
	var seenBySchedules *cmdutil.Factory
	fact := &factoryRoot{
		factory:           f,
		doPreCommandCheck: func(*cobra.Command, *factoryRoot) error { return nil },
		execSchedules:     func(sf *cmdutil.Factory) { seenBySchedules = sf },
	}
	fact.tokenFlag = tokenFlag

	require.NoError(t, fact.persistentPreRunE(&cobra.Command{}, nil))
	return f, seenBySchedules
}

// --token is validated and saved by the pre-command check; the requests of
// the same invocation must use it, not the credential read at startup.
func TestTokenFlagIsUsedByTheInvocation(t *testing.T) {
	rec := &authRecorder{api: (&v6test.API{}).On("DELETE", "/workspace/storage/buckets/site/objects/a.txt",
		v6test.Status(200, v6test.Data(map[string]any{"object_key": "a.txt"})))}

	f, scheduled := preRun(t, "flag-token", rec)

	require.NoError(t, registry.StorageV6(f).DeleteObject(context.Background(), "site", "a.txt"))
	assert.Equal(t, []string{"token flag-token"}, rec.auth)
	assert.Equal(t, "flag-token", scheduled.Config.GetString("token"), "scheduled jobs run with the validated token too")
	assert.Equal(t, v6test.URL, f.Config.GetString("storage_v6_url"), "other keys are left as they were")
}

func TestWithoutTokenFlagTheStoredTokenIsUsed(t *testing.T) {
	rec := &authRecorder{api: (&v6test.API{}).On("DELETE", "/workspace/storage/buckets/site/objects/a.txt",
		v6test.Status(200, v6test.Data(map[string]any{"object_key": "a.txt"})))}

	f, _ := preRun(t, "", rec)

	require.NoError(t, registry.StorageV6(f).DeleteObject(context.Background(), "site", "a.txt"))
	assert.Equal(t, []string{"token stored-token"}, rec.auth)
}
