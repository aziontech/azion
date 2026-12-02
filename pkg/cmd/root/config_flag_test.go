package root

import (
	"bytes"
	"context"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"github.com/aziontech/azion-cli/pkg/api/v6/v6test"
	"github.com/aziontech/azion-cli/pkg/cmdutil"
	"github.com/aziontech/azion-cli/pkg/config"
	"github.com/aziontech/azion-cli/pkg/iostreams"
	"github.com/aziontech/azion-cli/pkg/registry"
	"github.com/aziontech/azion-cli/pkg/token"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// configFolder writes a --config folder whose active profile is profile, with
// tok saved in it, and returns the path to give --config. The CLI's folder is
// put back afterwards.
func configFolder(t *testing.T, profile, tok string) string {
	t.Helper()
	t.Setenv("HOME", t.TempDir())
	t.Cleanup(func() { _ = config.SetPath(filepath.Join(config.DEFAULT_DIR, config.DEFAULT_SETTINGS)) })

	path := filepath.Join(t.TempDir(), "settings.toml")
	require.NoError(t, config.SetPath(path))
	if profile != "" {
		require.NoError(t, token.WriteProfiles(token.Profile{Name: profile}))
		require.NoError(t, token.WriteSettings(token.Settings{Token: tok}, profile))
	}
	require.NoError(t, config.SetPath(filepath.Join(config.DEFAULT_DIR, config.DEFAULT_SETTINGS)))
	return path
}

// defaultAccount is the factory main builds: the default folder's profile and
// token, read at startup.
func defaultAccount(rec *authRecorder) (*factoryRoot, *cmdutil.Factory) {
	cfg := viper.New()
	cfg.Set("token", "default-token")
	cfg.Set("active_profile", "/home/me/.azion/profiles.json/default")
	cfg.Set("storage_v6_url", v6test.URL)
	f := &cmdutil.Factory{
		HttpClient: &http.Client{Transport: rec},
		IOStreams:  &iostreams.IOStreams{Out: &bytes.Buffer{}, Err: &bytes.Buffer{}},
		Config:     cfg,
	}
	return &factoryRoot{
		factory:           f,
		doPreCommandCheck: func(*cobra.Command, *factoryRoot) error { return nil },
		execSchedules:     func(*cmdutil.Factory) {},
	}, f
}

func deleteRecorder() *authRecorder {
	return &authRecorder{api: (&v6test.API{}).On("DELETE", "/workspace/storage/buckets/site",
		v6test.Status(204))}
}

// --config selects another folder; its account, not the default one, is the
// one the requests act on.
func TestConfigFlagUsesTheFolderAccount(t *testing.T) {
	path := configFolder(t, "other", "other-token")
	rec := deleteRecorder()
	fact, f := defaultAccount(rec)
	cmd := parseLikeCLI(t, fact, "--config", path)

	fact.applyConfigFlag()
	require.NoError(t, fact.persistentPreRunE(cmd, nil))

	assert.Equal(t, "other", f.GetActiveProfile())
	require.NoError(t, registry.StorageV6(f).DeleteBucket(context.Background(), "site"))
	assert.Equal(t, []string{"token other-token"}, rec.auth)
}

// A folder with no saved profile uses its own "default" profile, never the
// default folder's account.
func TestConfigFlagWithoutProfilesUsesItsDefault(t *testing.T) {
	path := configFolder(t, "", "")
	fact, f := defaultAccount(deleteRecorder())
	fact.configFlag = path

	fact.applyConfigFlag()

	require.NoError(t, fact.configErr)
	assert.Equal(t, "default", f.GetActiveProfile())
	assert.Empty(t, f.Config.GetString("token"), "the folder has no credential, so there is none")
}

func TestConfigFlagKeepsEnvironmentPrecedence(t *testing.T) {
	path := configFolder(t, "other", "other-token")
	t.Setenv("AZIONCLI_TOKEN", "env-token")
	fact, f := defaultAccount(deleteRecorder())
	f.Config.(*viper.Viper).Set("token", "env-token")
	fact.configFlag = path

	fact.applyConfigFlag()

	assert.Equal(t, "env-token", f.Config.GetString("token"))
	assert.Equal(t, "other", f.GetActiveProfile())
}

func TestTokenFlagWinsOverConfigFlag(t *testing.T) {
	path := configFolder(t, "other", "other-token")
	rec := deleteRecorder()
	fact, f := defaultAccount(rec)
	cmd := parseLikeCLI(t, fact, "--config", path, "--token", "flag-token")

	fact.applyConfigFlag()
	require.NoError(t, fact.persistentPreRunE(cmd, nil))

	require.NoError(t, registry.StorageV6(f).DeleteBucket(context.Background(), "site"))
	assert.Equal(t, []string{"token flag-token"}, rec.auth)
}

// A folder that cannot be read stops the invocation, and nothing in between
// falls back to the default account.
func TestConfigFlagUnreadableFolderFailsWithoutTheDefaultAccount(t *testing.T) {
	for name, path := range map[string]func(t *testing.T) string{
		"not a toml file": func(t *testing.T) string { return filepath.Join(t.TempDir(), "settings.json") },
		"corrupt profiles": func(t *testing.T) string {
			path := configFolder(t, "", "")
			require.NoError(t, os.WriteFile(filepath.Join(filepath.Dir(path), config.DEFAULT_PROFILES), []byte("{not toml"), 0o600))
			return path
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Setenv("HOME", t.TempDir())
			t.Cleanup(func() { _ = config.SetPath(filepath.Join(config.DEFAULT_DIR, config.DEFAULT_SETTINGS)) })
			fact, f := defaultAccount(deleteRecorder())
			fact.configFlag = path(t)

			fact.applyConfigFlag()

			require.Error(t, fact.configErr)
			assert.Empty(t, f.Config.GetString("token"), "the default account must not be used")
			require.Error(t, fact.persistentPreRunE(&cobra.Command{}, nil))
		})
	}
}

// A profile name in the folder's profiles.json that leaves the folder is
// refused: no credential outside it is read, and nothing is created there.
func TestConfigFlagRefusesProfileNamesOutsideTheFolder(t *testing.T) {
	for _, name := range []string{"../victim", "../../victim", "a/b", "/abs/victim", "..", "."} {
		t.Run(name, func(t *testing.T) {
			path := configFolder(t, "", "")
			dir := filepath.Dir(path)
			// Another profile's credentials, next to the folder.
			victim := filepath.Join(filepath.Dir(dir), "victim")
			require.NoError(t, os.MkdirAll(victim, 0o700))
			require.NoError(t, os.WriteFile(filepath.Join(victim, config.DEFAULT_SETTINGS), []byte(`token = "victim-token"`), 0o600))
			require.NoError(t, config.SetPath(path))
			require.NoError(t, token.WriteProfiles(token.Profile{Name: name}))
			require.NoError(t, config.SetPath(filepath.Join(config.DEFAULT_DIR, config.DEFAULT_SETTINGS)))
			before, err := os.ReadDir(filepath.Dir(dir))
			require.NoError(t, err)

			fact, f := defaultAccount(deleteRecorder())
			fact.configFlag = path
			fact.applyConfigFlag()

			require.Error(t, fact.configErr)
			assert.Contains(t, fact.configErr.Error(), "not a valid profile name")
			assert.Empty(t, f.Config.GetString("token"))
			after, err := os.ReadDir(filepath.Dir(dir))
			require.NoError(t, err)
			assert.Len(t, after, len(before), "nothing is created outside the folder")
		})
	}
}

func TestValidProfileName(t *testing.T) {
	for name, want := range map[string]bool{
		"default": true, "Prod-V6": true, "my.profile": true,
		"": false, ".": false, "..": false, "../x": false, "a/b": false, "/x": false, "x/..": false,
	} {
		assert.Equal(t, want, validProfileName(name), "%q", name)
	}
}

// An empty AZIONCLI_TOKEN is unset to Viper, which then answers with the
// default folder's token: the folder's token must be installed anyway.
func TestConfigFlagEmptyTokenVariableIsUnset(t *testing.T) {
	path := configFolder(t, "other", "other-token")
	t.Setenv("AZIONCLI_TOKEN", "")
	rec := deleteRecorder()
	fact, f := defaultAccount(rec)
	fact.configFlag = path

	fact.applyConfigFlag()

	require.NoError(t, fact.configErr)
	require.NoError(t, registry.StorageV6(f).DeleteBucket(context.Background(), "site"))
	assert.Equal(t, []string{"token other-token"}, rec.auth)
}

// AZIONCLI_ACTIVE_PROFILE picks one of the folder's profiles, and the token
// is that profile's, not the one profiles.json names.
func TestConfigFlagProfileVariablePicksTheToken(t *testing.T) {
	path := configFolder(t, "other", "other-token")
	require.NoError(t, config.SetPath(path))
	require.NoError(t, token.WriteSettings(token.Settings{Token: "second-token"}, "second"))
	require.NoError(t, config.SetPath(filepath.Join(config.DEFAULT_DIR, config.DEFAULT_SETTINGS)))
	t.Setenv("AZIONCLI_ACTIVE_PROFILE", "second")
	rec := deleteRecorder()
	fact, f := defaultAccount(rec)
	f.Config.(*viper.Viper).Set("active_profile", "second")
	fact.configFlag = path

	fact.applyConfigFlag()

	require.NoError(t, fact.configErr)
	assert.Equal(t, "second", f.GetActiveProfile())
	require.NoError(t, registry.StorageV6(f).DeleteBucket(context.Background(), "site"))
	assert.Equal(t, []string{"token second-token"}, rec.auth)
}

// An empty AZIONCLI_ACTIVE_PROFILE is unset: profiles.json picks the profile.
func TestConfigFlagEmptyProfileVariableIsUnset(t *testing.T) {
	path := configFolder(t, "other", "other-token")
	t.Setenv("AZIONCLI_ACTIVE_PROFILE", "")
	fact, f := defaultAccount(deleteRecorder())
	fact.configFlag = path

	fact.applyConfigFlag()

	require.NoError(t, fact.configErr)
	assert.Equal(t, "other", f.GetActiveProfile())
	assert.Equal(t, "other-token", f.Config.GetString("token"))
}

// A profile folder or settings file that is a link is refused: the link
// could lead to another account's credentials outside the folder.
func TestConfigFlagRefusesLinkedProfiles(t *testing.T) {
	for name, link := range map[string]func(t *testing.T, dir, victim string){
		"linked profile folder": func(t *testing.T, dir, victim string) {
			require.NoError(t, os.Symlink(victim, filepath.Join(dir, "other")))
		},
		"linked settings file": func(t *testing.T, dir, victim string) {
			require.NoError(t, os.MkdirAll(filepath.Join(dir, "other"), 0o700))
			require.NoError(t, os.Symlink(filepath.Join(victim, config.DEFAULT_SETTINGS), filepath.Join(dir, "other", config.DEFAULT_SETTINGS)))
		},
	} {
		t.Run(name, func(t *testing.T) {
			path := configFolder(t, "", "")
			dir := filepath.Dir(path)
			victim := filepath.Join(t.TempDir(), "victim")
			require.NoError(t, os.MkdirAll(victim, 0o700))
			require.NoError(t, os.WriteFile(filepath.Join(victim, config.DEFAULT_SETTINGS), []byte(`token = "victim-token"`), 0o600))
			require.NoError(t, config.SetPath(path))
			require.NoError(t, token.WriteProfiles(token.Profile{Name: "other"}))
			require.NoError(t, config.SetPath(filepath.Join(config.DEFAULT_DIR, config.DEFAULT_SETTINGS)))
			link(t, dir, victim)

			fact, f := defaultAccount(deleteRecorder())
			fact.configFlag = path
			fact.applyConfigFlag()

			require.Error(t, fact.configErr)
			assert.Contains(t, fact.configErr.Error(), "link or a special file")
			assert.Empty(t, f.Config.GetString("token"))
		})
	}
}

// With an unusable --config folder, the API version is not looked up or
// cached in any profile, even with --token.
func TestConfigErrorSkipsTheVersionCache(t *testing.T) {
	path := configFolder(t, "", "")
	require.NoError(t, os.WriteFile(filepath.Join(filepath.Dir(path), config.DEFAULT_PROFILES), []byte("{not toml"), 0o600))
	rec := &authRecorder{api: &v6test.API{}}
	fact, _ := defaultAccount(rec)
	fact.configFlag = path
	fact.tokenFlag = "flag-token"
	fact.applyConfigFlag()
	require.Error(t, fact.configErr)

	fact.resolveAPIVersion()

	assert.Empty(t, rec.auth, "no lookup is made")
	_, err := os.Stat(filepath.Join(filepath.Dir(path), "default", config.DEFAULT_SETTINGS))
	assert.ErrorIs(t, err, os.ErrNotExist, "nothing is cached in the folder")
}
