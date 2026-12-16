//go:build !stage
// +build !stage

package vulcan

import (
	"fmt"
	"testing"

	"github.com/aziontech/azion-cli/pkg/apiversion"
	"github.com/aziontech/azion-cli/pkg/httpmock"
	"github.com/aziontech/azion-cli/pkg/logger"
	"github.com/aziontech/azion-cli/pkg/testutils"
	"github.com/aziontech/azion-cli/pkg/token"
	"go.uber.org/zap/zapcore"
)

func TestCommand(t *testing.T) {
	logger.New(zapcore.DebugLevel)
	type args struct {
		flags  string
		params string
	}
	tests := []struct {
		name  string
		args  args
		debug bool
		want  string
	}{
		{
			name: "no flags - debug off",
			args: args{
				params: "presets ls",
			},
			debug: false,
			want:  fmt.Sprintf("npx --yes  @aziontech/bundler%s presets ls --config-version 4", versionVulcan),
		},
		{
			name: "with flags - debug off",
			args: args{
				flags:  "--loglevel=error --no-update-notifier",
				params: "presets ls",
			},
			debug: false,
			want:  fmt.Sprintf("npx --yes --loglevel=error --no-update-notifier @aziontech/bundler%s presets ls --config-version 4", versionVulcan),
		},
		{
			name: "no params - debug off",
			args: args{
				flags: "--loglevel=error --no-update-notifier",
			},
			debug: false,
			want:  fmt.Sprintf("npx --yes --loglevel=error --no-update-notifier @aziontech/bundler%s ", versionVulcan),
		},
		{
			name: "no flags - debug on",
			args: args{
				params: "presets ls",
			},
			debug: true,
			want:  fmt.Sprintf("DEBUG=true npx --yes  @aziontech/bundler%s presets ls --config-version 4", versionVulcan),
		},
		{
			name: "with flags - debug on",
			args: args{
				flags:  "--loglevel=error --no-update-notifier",
				params: "presets ls",
			},
			debug: true,
			want:  fmt.Sprintf("DEBUG=true npx --yes --loglevel=error --no-update-notifier @aziontech/bundler%s presets ls --config-version 4", versionVulcan),
		},
		{
			name: "no params - debug on",
			args: args{
				flags: "--loglevel=error --no-update-notifier",
			},
			debug: true,
			want:  fmt.Sprintf("DEBUG=true npx --yes --loglevel=error --no-update-notifier @aziontech/bundler%s ", versionVulcan),
		},
	}
	for _, tt := range tests {
		logger.New(zapcore.DebugLevel)
		mock := &httpmock.Registry{}
		f, _, _ := testutils.NewFactory(mock)
		if tt.debug {
			f.Logger.Debug = true
		}
		vul := NewVulcan()
		t.Run(tt.name, func(t *testing.T) {
			if got := vul.Command(tt.args.flags, tt.args.params, f); got != tt.want {
				t.Errorf("Command() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestCommandConfigVersion(t *testing.T) {
	logger.New(zapcore.DebugLevel)
	tests := []struct {
		name   string
		params string
		want   string
	}{
		{name: "build", params: "build --preset react", want: "build --preset react --config-version 4"},
		{name: "build with a format verb", params: "build%s", want: "build%s --config-version 4"},
		{name: "dev", params: "dev", want: "dev --config-version 4"},
		{name: "manifest", params: "manifest transform --output %s --entry %s", want: "manifest transform --output %s --entry %s --config-version 4"},
		{name: "presets", params: "presets ls", want: "presets ls --config-version 4"},
		{name: "config does not accept config version", params: "config replace --replacements '{}'", want: "config replace --replacements '{}'"},
		{name: "store does not accept config version", params: "store init", want: "store init"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f, _, _ := testutils.NewFactory(&httpmock.Registry{})
			want := fmt.Sprintf("npx --yes  @aziontech/bundler%s %s", versionVulcan, tt.want)
			if got := NewVulcan().Command("", tt.params, f); got != want {
				t.Errorf("Command() = %v, want %v", got, want)
			}
		})
	}
}

// v3 still runs on edge-functions, which has no --config-version.
func TestCommandV3(t *testing.T) {
	logger.New(zapcore.DebugLevel)
	// NewVulcanV3 switches the package to the edge-functions version.
	saved := []any{versionVulcan, currentMajor, firstTimeExecuting}
	defer func() {
		versionVulcan, currentMajor, firstTimeExecuting = saved[0].(string), saved[1].(int), saved[2].(string)
	}()

	f, _, _ := testutils.NewFactory(&httpmock.Registry{})
	got := NewVulcanV3().Command("", "build --preset react", f)
	want := "npx --yes  edge-functions@5.3.2 build --preset react"
	if got != want {
		t.Errorf("Command() = %v, want %v", got, want)
	}
}

func TestCheckVulcanMajor(t *testing.T) {
	type args struct {
		currentVersion string
	}
	tests := []struct {
		name            string
		args            args
		lastVulcanVer   string
		expectedVersion string
		wantErr         bool
		err             string
	}{
		{
			name: "new major version without last version",
			args: args{
				currentVersion: "2.0.0",
			},
			lastVulcanVer:   "",
			expectedVersion: firstTimeExecuting,
			wantErr:         false,
		},
		{
			name: "new major version with last version",
			args: args{
				currentVersion: "2.0.0",
			},
			lastVulcanVer:   "1.4.0",
			expectedVersion: "@1.4.0",
			wantErr:         false,
		},
		{
			name: "same major version",
			args: args{
				currentVersion: "1.4.0",
			},
			lastVulcanVer:   "1.4.0",
			expectedVersion: "@1.4.0",
			wantErr:         false,
		},
		{
			name: "failed to parse bundler version",
			args: args{
				currentVersion: "invalid",
			},
			expectedVersion: firstTimeExecuting,
			wantErr:         true,
			err:             "strconv.Atoi: parsing \"invalid\": invalid syntax",
		},
		{
			name: "empty version string",
			args: args{
				currentVersion: "",
			},
			lastVulcanVer:   "0.5.0",
			expectedVersion: firstTimeExecuting,
			wantErr:         false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f, _, _ := testutils.NewFactory(nil)
			vul := NewVulcan()
			vul.ReadSettings = func(string) (token.Settings, error) {
				return token.Settings{}, nil
			}
			err := vul.CheckVulcanMajor(tt.args.currentVersion, f, vul)
			if (err != nil) != tt.wantErr {
				t.Errorf("CheckVulcanMajor() error = %v, wantErr %v", err, tt.wantErr)
			}
			if err != nil && err.Error() != tt.err {
				t.Errorf("CheckVulcanMajor() error = %v, wantErr %v", err, tt.wantErr)
			}
			if versionVulcan != tt.expectedVersion {
				t.Errorf("versionVulcan = %v, expectedVersion %v", versionVulcan, tt.expectedVersion)
			}
		})
	}
}

func TestConfigVersionFollowsTheAPIVersion(t *testing.T) {
	assert := func(v apiversion.Version, want int) {
		t.Helper()
		if got := ConfigVersion(v); got != want {
			t.Errorf("ConfigVersion(%q) = %d, want %d", v, got, want)
		}
	}
	assert(apiversion.V3, 3)
	assert(apiversion.V4, 4)
	assert(apiversion.V6, 6)
	assert("", 4)
}

// For picks the bundler, and so the --config-version, from the account's API
// generation, for every command that runs the bundler.
func TestForPicksTheBundlerOfTheAPIVersion(t *testing.T) {
	logger.New(zapcore.DebugLevel)
	saved := []any{versionVulcan, currentMajor, firstTimeExecuting}
	defer func() {
		versionVulcan, currentMajor, firstTimeExecuting = saved[0].(string), saved[1].(int), saved[2].(string)
	}()
	t.Setenv("AZIONCLI_BUNDLER_V6", "")

	tests := []struct {
		version apiversion.Version
		want    string
	}{
		{apiversion.V4, "npx --yes  @aziontech/bundler" + versionVulcan + " build --preset react --config-version 4"},
		{"", "npx --yes  @aziontech/bundler" + versionVulcan + " build --preset react --config-version 4"},
		{apiversion.V6, "npx --yes  @aziontech/bundler" + versionVulcan + " build --preset react --config-version 6"},
		// edge-functions@5.3.2 rejects --config-version, so v3 does not send it.
		{apiversion.V3, "npx --yes  edge-functions@5.3.2 build --preset react"},
	}
	for _, tt := range tests {
		t.Run(string(tt.version), func(t *testing.T) {
			f, _, _ := testutils.NewFactory(&httpmock.Registry{})
			f.APIVersion = tt.version
			if got := For(f).Command("", "build --preset react", f); got != tt.want {
				t.Errorf("Command() = %v, want %v", got, tt.want)
			}
		})
	}
}

// AZIONCLI_BUNDLER_V6 runs another bundler build for v6, still with
// --config-version 6.
func TestBundlerV6Override(t *testing.T) {
	logger.New(zapcore.DebugLevel)
	t.Setenv("AZIONCLI_BUNDLER_V6", "https://pkg.pr.new/@aziontech/bundler@700")
	f, _, _ := testutils.NewFactory(&httpmock.Registry{})

	got := NewVulcanV6().Command("", "build --preset react", f)

	if want := "npx --yes  https://pkg.pr.new/@aziontech/bundler@700 build --preset react --config-version 6"; got != want {
		t.Errorf("Command() = %v, want %v", got, want)
	}
}

// An override that is not a plain package spec is quoted, so shell syntax in
// it stays inside the package argument and runs nothing.
func TestBundlerV6OverrideIsQuoted(t *testing.T) {
	logger.New(zapcore.DebugLevel)
	t.Setenv("AZIONCLI_BUNDLER_V6", "pkg; id #")
	f, _, _ := testutils.NewFactory(&httpmock.Registry{})

	got := NewVulcanV6().Command("", "presets ls", f)

	if want := "npx --yes  'pkg; id #' presets ls --config-version 6"; got != want {
		t.Errorf("Command() = %v, want %v", got, want)
	}
}

func TestOverrideArg(t *testing.T) {
	tests := []struct{ override, want string }{
		{"@aziontech/bundler@1.4.0", "@aziontech/bundler@1.4.0"},
		{"https://pkg.pr.new/aziontech/bundler/@aziontech/bundler@main", "https://pkg.pr.new/aziontech/bundler/@aziontech/bundler@main"},
		{"https://example.com/a%20sb.tgz", "'https://example.com/a%20sb.tgz'"},
		{"-p evil", "'-p evil'"},
		{"pkg$(id)", "'pkg$(id)'"},
	}
	for _, tt := range tests {
		if got := overrideArg(tt.override); got != tt.want {
			t.Errorf("overrideArg(%q) = %q, want %q", tt.override, got, tt.want)
		}
	}
}

// A caller that runs the command with sh on every platform gets the sh debug
// prefix, and a command without the prefix is left as it is.
func TestForSH(t *testing.T) {
	tests := []struct{ goos, command, want string }{
		{"windows", "$env:DEBUG = 'true'; npx --yes  pkg config replace", "DEBUG=true npx --yes  pkg config replace"},
		{"windows", "npx --yes  pkg config replace", "npx --yes  pkg config replace"},
		{"linux", "DEBUG=true npx --yes  pkg config replace", "DEBUG=true npx --yes  pkg config replace"},
		{"linux", "npx --yes  pkg config replace", "npx --yes  pkg config replace"},
	}
	for _, tt := range tests {
		if got := forSH(tt.goos, tt.command); got != tt.want {
			t.Errorf("forSH(%s, %q) = %q, want %q", tt.goos, tt.command, got, tt.want)
		}
	}
}

func TestDebugPrefixFor(t *testing.T) {
	if got, want := debugPrefixFor("linux"), "DEBUG=true "; got != want {
		t.Errorf("debugPrefixFor(linux) = %q, want %q", got, want)
	}
	if got, want := debugPrefixFor("windows"), "$env:DEBUG = 'true'; "; got != want {
		t.Errorf("debugPrefixFor(windows) = %q, want %q", got, want)
	}
}

func TestArgsPathArg(t *testing.T) {
	tests := []struct {
		name      string
		configDir string
		want      string
	}{
		{name: "no config dir", configDir: "", want: ""},
		{name: "relative dir", configDir: "my-config", want: " --args-path 'my-config/args.json'"},
		{name: "trailing slash", configDir: "./my-config/", want: " --args-path 'my-config/args.json'"},
		{name: "quote in path", configDir: "it's", want: ` --args-path 'it'\''s/args.json'`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ArgsPathArg(tt.configDir); got != tt.want {
				t.Errorf("ArgsPathArg(%q) = %q, want %q", tt.configDir, got, tt.want)
			}
		})
	}
}
