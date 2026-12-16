package deploy

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	msgVulcan "github.com/aziontech/azion-cli/messages/vulcan"
	"github.com/aziontech/azion-cli/pkg/cmd/build"
	"github.com/aziontech/azion-cli/pkg/cmdutil"
	"github.com/aziontech/azion-cli/pkg/contracts"
	"github.com/aziontech/azion-cli/pkg/httpmock"
	"github.com/aziontech/azion-cli/pkg/logger"
	"github.com/aziontech/azion-cli/pkg/testutils"
	"go.uber.org/zap/zapcore"
)

// Every bundler call made by the local deploy must target the --config-file,
// otherwise the build and the azion.config rewrites would use different files.
func TestLocalDeployForwardsConfigFile(t *testing.T) {
	logger.New(zapcore.DebugLevel)
	configFile := filepath.Join(t.TempDir(), "azion.staging.config.ts")
	if err := os.WriteFile(configFile, []byte("export default {}"), 0o644); err != nil {
		t.Fatal(err)
	}

	newState := func(commands *[]string) *DeployState {
		f, _, _ := testutils.NewFactory(&httpmock.Registry{})
		record := func(_ *cmdutil.Factory, comm string) error {
			*commands = append(*commands, comm)
			return nil
		}
		cmd := NewDeployCmd(f)
		cmd.ConfigFile = configFile
		cmd.commandRunInteractive = record
		cmd.commandRunnerOutput = func(*cmdutil.Factory, string, []string) (string, error) { return "", nil }
		cmd.BuildCmd = func(f *cmdutil.Factory) *build.BuildCmd {
			b := build.NewBuildCmd(f)
			b.GetAzionJsonContent = func(string) (*contracts.AzionApplicationOptions, error) {
				return &contracts.AzionApplicationOptions{Preset: "javascript"}, nil
			}
			b.WriteAzionJsonContent = func(*contracts.AzionApplicationOptions, string) error { return nil }
			b.CommandRunner = func(*cmdutil.Factory, string, []string) (string, error) { return "", nil }
			b.CommandRunInteractive = record
			return b
		}
		return &DeployState{
			Cmd: cmd, F: f, Msgs: &[]string{},
			Conf:      &contracts.AzionApplicationOptions{Name: "app", Preset: "javascript"},
			OldPrefix: "old", NewPrefix: "new",
		}
	}

	assertAll := func(t *testing.T, commands []string, want int) {
		t.Helper()
		if len(commands) != want {
			t.Fatalf("got %d bundler commands, want %d: %q", len(commands), want, commands)
		}
		for _, c := range commands {
			if !strings.Contains(c, "--config-file '"+configFile+"'") {
				t.Errorf("command %q does not forward --config-file", c)
			}
		}
	}

	t.Run("build step: prefix rotation and build", func(t *testing.T) {
		var commands []string
		if err := newState(&commands).build(); err != nil {
			t.Fatalf("build() error = %v", err)
		}
		assertAll(t, commands, 2)
	})

	t.Run("build step with --skip-framework-build: prefix still rotates", func(t *testing.T) {
		var commands []string
		s := newState(&commands)
		s.Cmd.SkipFramework = true
		if err := s.build(); err != nil {
			t.Fatalf("build() error = %v", err)
		}
		assertAll(t, commands, 2)
		if !strings.Contains(commands[0], "config replace") {
			t.Errorf("first command %q does not rotate the prefix", commands[0])
		}
		if !strings.Contains(commands[1], "--skip-framework-build") {
			t.Errorf("build command %q does not forward --skip-framework-build", commands[1])
		}
		if s.Conf.Prefix != "new" {
			t.Errorf("prefix = %q, want %q", s.Conf.Prefix, "new")
		}
	})

	t.Run("build step: a prefix with shell syntax is sent as inert JSON", func(t *testing.T) {
		var commands []string
		s := newState(&commands)
		s.OldPrefix = "x'$(id > /tmp/azion_poc)'x"
		if err := s.build(); err != nil {
			t.Fatalf("build() error = %v", err)
		}
		assertAll(t, commands, 2)
		want := `--replacements '{"x\u0027\u0024\u0028id\u0020\u003e\u0020/tmp/azion_poc\u0029\u0027x":"new"}'`
		if !strings.Contains(commands[0], want) {
			t.Errorf("command %q does not carry %s", commands[0], want)
		}
	})

	t.Run("first run: name replacement and build", func(t *testing.T) {
		var commands []string
		if err := newState(&commands).bundlerInit(); err != nil {
			t.Fatalf("bundlerInit() error = %v", err)
		}
		assertAll(t, commands, 2)
	})
}

func TestGenerateManifestCommand(t *testing.T) {
	logger.New(zapcore.DebugLevel)
	var commands []string
	f, _, _ := testutils.NewFactory(&httpmock.Registry{})
	cmd := NewDeployCmd(f)
	cmd.ConfigFile = "azion.staging.config.ts"
	cmd.AliasEnv = true
	cmd.commandRunInteractive = func(_ *cmdutil.Factory, comm string) error {
		commands = append(commands, comm)
		return nil
	}
	s := &DeployState{Cmd: cmd, F: f, Msgs: &[]string{}, Conf: &contracts.AzionApplicationOptions{Preset: "nuxt"}}

	if err := s.generateManifest(); err != nil {
		t.Fatalf("generateManifest() error = %v", err)
	}
	want := "build --preset 'nuxt' --only-generate-config --alias-env --config-file 'azion.staging.config.ts' --config-version 4"
	if len(commands) != 1 || !strings.HasSuffix(commands[0], want) {
		t.Fatalf("commands = %q, want one ending in %q", commands, want)
	}
}

func TestGenerateManifestRefusesAnInvalidPreset(t *testing.T) {
	logger.New(zapcore.DebugLevel)
	var commands []string
	f, _, _ := testutils.NewFactory(&httpmock.Registry{})
	cmd := NewDeployCmd(f)
	cmd.commandRunInteractive = func(_ *cmdutil.Factory, comm string) error {
		commands = append(commands, comm)
		return nil
	}
	s := &DeployState{Cmd: cmd, F: f, Msgs: &[]string{}, Conf: &contracts.AzionApplicationOptions{Preset: "x'$(id)'x"}}

	if err := s.generateManifest(); !errors.Is(err, msgVulcan.ErrInvalidPreset) {
		t.Fatalf("generateManifest() error = %v, want ErrInvalidPreset", err)
	}
	if len(commands) != 0 {
		t.Fatalf("a command was run with the invalid preset: %q", commands)
	}
}
