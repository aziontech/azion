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
	var args []string
	if tokenFlag != "" {
		args = []string{"--token", tokenFlag}
	}

	require.NoError(t, fact.persistentPreRunE(parseLikeCLI(t, fact, args...), nil))
	return f, seenBySchedules
}

// parseLikeCLI reads args the way an invocation does: the early pass for the
// global flags first, then Cobra, on a command that also has a subcommand
// flag (--object-key) taking a value.
func parseLikeCLI(t *testing.T, fact *factoryRoot, args ...string) *cobra.Command {
	t.Helper()
	cmd := &cobra.Command{}
	fact.setFlags(cmd)
	cmd.Flags().String("object-key", "", "")
	fact.preParseGlobalFlags(args)
	require.NoError(t, cmd.ParseFlags(args))
	return cmd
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

// A flag-shaped value of another flag is a global flag to the early pass only.
// The invocation stops instead of using a token nothing validated, or the
// account of a folder Cobra did not read as --config.
func TestGlobalFlagReadAsAnotherFlagsValueStops(t *testing.T) {
	for name, args := range map[string][]string{
		"--token":  {"--object-key", "--token=unvalidated"},
		"-t":       {"--object-key", "-tunvalidated"},
		"--config": {"--object-key", "--config=/other/settings.toml"},
	} {
		t.Run(name, func(t *testing.T) {
			rec := &authRecorder{api: &v6test.API{}}
			cfg := viper.New()
			cfg.Set("token", "stored-token")
			f := &cmdutil.Factory{
				HttpClient: &http.Client{Transport: rec},
				IOStreams:  &iostreams.IOStreams{Out: &bytes.Buffer{}, Err: &bytes.Buffer{}},
				Config:     cfg,
			}
			checked, scheduled := false, false
			fact := &factoryRoot{
				factory:           f,
				doPreCommandCheck: func(*cobra.Command, *factoryRoot) error { checked = true; return nil },
				execSchedules:     func(*cmdutil.Factory) { scheduled = true },
			}

			err := fact.persistentPreRunE(parseLikeCLI(t, fact, args...), nil)

			require.Error(t, err)
			assert.Contains(t, err.Error(), "could not be read unambiguously")
			assert.False(t, checked || scheduled, "nothing runs")
			assert.Equal(t, "stored-token", f.Config.GetString("token"), "no override is installed")
		})
	}
}

// The same flags before the subcommand flag, or with its value given, are
// read the same way by both passes.
func TestGlobalFlagReadTheSameWayRuns(t *testing.T) {
	for _, args := range [][]string{
		{"--token", "flag-token", "--object-key", "a.txt"},
		{"--object-key", "a.txt", "--token=flag-token"},
		{"--object-key=--token=x", "--token", "flag-token"},
	} {
		cfg := viper.New()
		cfg.Set("token", "stored-token")
		f := &cmdutil.Factory{Config: cfg, IOStreams: &iostreams.IOStreams{Out: &bytes.Buffer{}, Err: &bytes.Buffer{}}}
		fact := &factoryRoot{
			factory:           f,
			doPreCommandCheck: func(*cobra.Command, *factoryRoot) error { return nil },
			execSchedules:     func(*cmdutil.Factory) {},
		}

		require.NoError(t, fact.persistentPreRunE(parseLikeCLI(t, fact, args...), nil), "%v", args)
		assert.Equal(t, "flag-token", f.Config.GetString("token"), "%v", args)
	}
}

// The schedules run first with the account read at startup, then, when
// --token names another one, with that one: each job only ever reaches the
// account that scheduled it.
func TestSchedulesRunPerAccountAroundTheTokenFlag(t *testing.T) {
	for name, tc := range map[string]struct {
		args []string
		want []string
	}{
		"no --token":            {nil, []string{"stored-token"}},
		"--token of another":    {[]string{"--token", "flag-token"}, []string{"stored-token", "flag-token"}},
		"--token already saved": {[]string{"--token", "stored-token"}, []string{"stored-token"}},
	} {
		t.Run(name, func(t *testing.T) {
			cfg := viper.New()
			cfg.Set("token", "stored-token")
			f := &cmdutil.Factory{Config: cfg, IOStreams: &iostreams.IOStreams{Out: &bytes.Buffer{}, Err: &bytes.Buffer{}}}
			var ran []string
			fact := &factoryRoot{
				factory:           f,
				doPreCommandCheck: func(*cobra.Command, *factoryRoot) error { return nil },
				execSchedules:     func(sf *cmdutil.Factory) { ran = append(ran, sf.Config.GetString("token")) },
			}

			require.NoError(t, fact.persistentPreRunE(parseLikeCLI(t, fact, tc.args...), nil))
			assert.Equal(t, tc.want, ran)
		})
	}
}

// A value of another flag that the early pass reads as --log-level is not the
// level: it may be a secret, so it is neither applied nor reported as invalid.
func TestLogLevelReadFromAnotherFlagsValueIsIgnored(t *testing.T) {
	for _, args := range [][]string{
		{"--object-key", "-lsup3rsecret"},
		{"--object-key", "--log-level=sup3rsecret"},
	} {
		f := &cmdutil.Factory{Config: viper.New(), IOStreams: &iostreams.IOStreams{Out: &bytes.Buffer{}, Err: &bytes.Buffer{}}}
		fact := &factoryRoot{
			factory:           f,
			doPreCommandCheck: func(*cobra.Command, *factoryRoot) error { return nil },
			execSchedules:     func(*cmdutil.Factory) {},
		}

		require.NoError(t, fact.persistentPreRunE(parseLikeCLI(t, fact, args...), nil), "%v", args)
		assert.Equal(t, "info", f.LogLevel, "%v", args)
	}
}

func TestLogLevelFlag(t *testing.T) {
	for level, valid := range map[string]bool{"debug": true, "info": true, "error": true, "": true, "warn": false, "DEBUG": false} {
		f := &cmdutil.Factory{Config: viper.New(), IOStreams: &iostreams.IOStreams{Out: &bytes.Buffer{}, Err: &bytes.Buffer{}}}
		fact := &factoryRoot{
			factory:           f,
			doPreCommandCheck: func(*cobra.Command, *factoryRoot) error { return nil },
			execSchedules:     func(*cmdutil.Factory) {},
		}

		err := fact.persistentPreRunE(parseLikeCLI(t, fact, "--log-level="+level), nil)
		if valid {
			require.NoError(t, err, "%q", level)
			continue
		}
		require.Error(t, err, "%q", level)
		assert.Contains(t, err.Error(), "Invalid --log-level")
	}
}
