package build

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	msgVulcan "github.com/aziontech/azion-cli/messages/vulcan"
	"github.com/aziontech/azion-cli/pkg/cmdutil"
	"github.com/aziontech/azion-cli/pkg/contracts"
	"github.com/aziontech/azion-cli/pkg/httpmock"
	"github.com/aziontech/azion-cli/pkg/logger"
	"github.com/aziontech/azion-cli/pkg/testutils"
	vulcanPkg "github.com/aziontech/azion-cli/pkg/vulcan"
	"go.uber.org/zap/zapcore"
)

func TestBuildConfigFile(t *testing.T) {
	logger.New(zapcore.DebugLevel)
	configFile := filepath.Join(t.TempDir(), "azion.staging.config.ts")
	if err := os.WriteFile(configFile, []byte("export default {}"), 0o644); err != nil {
		t.Fatal(err)
	}

	newBuild := func(captured *string) *BuildCmd {
		f, _, _ := testutils.NewFactory(&httpmock.Registry{})
		b := NewBuildCmd(f)
		b.GetAzionJsonContent = func(string) (*contracts.AzionApplicationOptions, error) {
			return &contracts.AzionApplicationOptions{}, nil
		}
		b.WriteAzionJsonContent = func(*contracts.AzionApplicationOptions, string) error { return nil }
		b.CommandRunner = func(*cmdutil.Factory, string, []string) (string, error) { return "", nil }
		b.CommandRunInteractive = func(_ *cmdutil.Factory, comm string) error {
			*captured = comm
			return nil
		}
		return b
	}

	t.Run("forwards --config-file to the bundler", func(t *testing.T) {
		var captured string
		err := newBuild(&captured).run(&contracts.BuildInfo{Preset: "javascript", ConfigFile: configFile}, &[]string{})
		if err != nil {
			t.Fatalf("run() error = %v", err)
		}
		if !strings.Contains(captured, "build --preset javascript --config-file '"+configFile+"'") {
			t.Errorf("command = %q, want it to forward --config-file", captured)
		}
	})

	t.Run("refuses a preset from azion.json that is not a preset name", func(t *testing.T) {
		captured := "none"
		b := newBuild(&captured)
		b.GetAzionJsonContent = func(string) (*contracts.AzionApplicationOptions, error) {
			return &contracts.AzionApplicationOptions{Preset: "x'$(id)'x"}, nil
		}
		err := b.run(&contracts.BuildInfo{}, &[]string{})
		if !errors.Is(err, msgVulcan.ErrInvalidPreset) {
			t.Fatalf("run() error = %v, want ErrInvalidPreset", err)
		}
		if captured != "none" {
			t.Errorf("a command was run with the invalid preset: %q", captured)
		}
	})

	t.Run("refuses a --preset that is not a preset name", func(t *testing.T) {
		captured := "none"
		err := newBuild(&captured).run(&contracts.BuildInfo{Preset: "javascript; id"}, &[]string{})
		if !errors.Is(err, msgVulcan.ErrInvalidPreset) {
			t.Fatalf("run() error = %v, want ErrInvalidPreset", err)
		}
		if captured != "none" {
			t.Errorf("a command was run with the invalid preset: %q", captured)
		}
	})

	t.Run("omits --config-file when not sent", func(t *testing.T) {
		var captured string
		err := newBuild(&captured).run(&contracts.BuildInfo{Preset: "javascript"}, &[]string{})
		if err != nil {
			t.Fatalf("run() error = %v", err)
		}
		if strings.Contains(captured, "--config-file") {
			t.Errorf("command = %q, want no --config-file", captured)
		}
	})

	t.Run("fails before running the bundler when the file is missing", func(t *testing.T) {
		var captured string
		err := newBuild(&captured).run(&contracts.BuildInfo{ConfigFile: "missing.config.ts"}, &[]string{})
		if !errors.Is(err, msgVulcan.ErrConfigFileNotFound) {
			t.Fatalf("run() error = %v, want ErrConfigFileNotFound", err)
		}
		if captured != "" {
			t.Errorf("bundler ran with %q, want it not to run", captured)
		}
	})
}

// The command line is not used as a format: a %s in the bundler override stays
// inside its quotes, and the preset is not pulled into them.
func TestBuildDoesNotFormatTheCommandLine(t *testing.T) {
	logger.New(zapcore.DebugLevel)
	t.Setenv("AZIONCLI_BUNDLER_V6", "https://example.com/bundler%sx.tgz")
	f, _, _ := testutils.NewFactory(&httpmock.Registry{})

	var captured string
	b := NewBuildCmd(f)
	b.NewVulcan = vulcanPkg.NewVulcanV6
	b.GetAzionJsonContent = func(string) (*contracts.AzionApplicationOptions, error) {
		return &contracts.AzionApplicationOptions{}, nil
	}
	b.WriteAzionJsonContent = func(*contracts.AzionApplicationOptions, string) error { return nil }
	b.CommandRunner = func(*cmdutil.Factory, string, []string) (string, error) { return "", nil }
	b.CommandRunInteractive = func(_ *cmdutil.Factory, comm string) error {
		captured = comm
		return nil
	}

	if err := b.run(&contracts.BuildInfo{Preset: "javascript"}, &[]string{}); err != nil {
		t.Fatalf("run() error = %v", err)
	}
	if want := "npx --yes  'https://example.com/bundler%sx.tgz' build --preset javascript --config-version 6"; captured != want {
		t.Errorf("command = %q, want %q", captured, want)
	}
}
