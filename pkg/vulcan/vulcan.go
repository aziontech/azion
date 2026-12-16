package vulcan

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"unicode/utf16"

	msg "github.com/aziontech/azion-cli/messages/vulcan"
	"github.com/aziontech/azion-cli/pkg/apiversion"
	"github.com/aziontech/azion-cli/pkg/cmdutil"
	"github.com/aziontech/azion-cli/pkg/logger"
	"github.com/aziontech/azion-cli/pkg/token"
	"go.uber.org/zap"
)

var (
	currentMajor       = 1
	installBundler     = "npx --yes %s @aziontech/bundler%s %s"
	installVulcanV3    = "npx --yes %s edge-functions%s %s"
	firstTimeExecuting = "@1.4.0"
	versionVulcan      = "@1.4.0"
	releaseChannel     = ""
	StagePkgURL        = "https://pkg.pr.new/aziontech/bundler/@aziontech/bundler@main"
)

// The --config-version sent to the bundler for each API generation. The value
// is the generation's number: the bundler writes and reads the azion.config of
// that generation.
const (
	ConfigVersionV3 = 3
	ConfigVersionV4 = 4
	ConfigVersionV6 = 6
)

// ConfigVersion is the --config-version of an API generation. An unknown or
// unresolved generation gets v4's, the CLI's default generation.
func ConfigVersion(v apiversion.Version) int {
	switch v {
	case apiversion.V3:
		return ConfigVersionV3
	case apiversion.V6:
		return ConfigVersionV6
	default:
		return ConfigVersionV4
	}
}

// For returns the bundler for the account's API generation, with the matching
// --config-version: v3 runs edge-functions, and v4 and v6 the published
// bundler. Every command that runs the bundler gets it from here, so
// the config version always follows the account.
func For(f *cmdutil.Factory) *VulcanPkg {
	var v apiversion.Version
	if f != nil {
		v = f.APIVersion
	}
	switch v {
	case apiversion.V3:
		return NewVulcanV3()
	case apiversion.V6:
		return NewVulcanV6()
	default:
		return NewVulcan()
	}
}

// v3SendsConfigVersion is false while the v3 bundler (edge-functions@5.3.2)
// has no --config-version option.
const v3SendsConfigVersion = false

// configVersionCommands are the bundler subcommands that accept --config-version.
var configVersionCommands = map[string]bool{
	"build":    true,
	"dev":      true,
	"presets":  true,
	"manifest": true,
}

type VulcanPkg struct {
	Command          func(flags, params string, f *cmdutil.Factory) string
	CheckVulcanMajor func(currentVersion string, f *cmdutil.Factory, vulcan *VulcanPkg) error
	ReadSettings     func(string) (token.Settings, error)
}

func NewVulcan() *VulcanPkg {
	return newVulcan(ConfigVersionV4)
}

// NewVulcanV6 runs the bundler for an API v6 project: the same published
// bundler as v4 (versionVulcan), with --config-version 6.
//
// Setting AZIONCLI_BUNDLER_V6 to a package spec (for example a pkg.pr.new
// build) runs that instead, to try a bundler change before it is published.
// The value is not a constant, so it goes through overrideArg: the shell reads
// it as the one package argument of npx, whatever it contains.
func NewVulcanV6() *VulcanPkg {
	override := os.Getenv("AZIONCLI_BUNDLER_V6")
	if override == "" {
		return newVulcan(ConfigVersionV6)
	}
	return &VulcanPkg{
		Command: func(flags, params string, f *cmdutil.Factory) string {
			cmd := fmt.Sprintf("npx --yes %s %s %s", flags, overrideArg(override), withConfigVersion(params, ConfigVersionV6))
			if f.Logger.Debug {
				cmd = debugPrefix() + cmd
			}
			return cmd
		},
		CheckVulcanMajor: checkVulcanMajor,
		ReadSettings:     token.ReadSettings,
	}
}

// bareOverride matches the package specs that no shell reads as anything but a
// plain word (a name with a scope and a version, a pkg.pr.new URL), so they
// are safe to pass without quotes.
var bareOverride = regexp.MustCompile(`^[A-Za-z0-9@][A-Za-z0-9@._:/+-]*$`)

// overrideArg returns the AZIONCLI_BUNDLER_V6 package spec as one argument.
// The build command is shown to the user and copied to the structured output,
// so a plain spec is left as it always was shown, without quotes, like
// BuildPresetArg does for a preset; any other value is quoted.
func overrideArg(override string) string {
	if bareOverride.MatchString(override) {
		return override
	}
	return shellQuote(override)
}

// NewVulcanV3 runs edge-functions for API v3 projects. Its config version is
// ConfigVersionV3, but edge-functions@5.3.2 rejects --config-version ("unknown
// option"), so the flag is not sent; v3SendsConfigVersion turns it on once a
// v3 package accepts it.
func NewVulcanV3() *VulcanPkg {
	versionVulcan = "@5.3.2"
	currentMajor = 5
	firstTimeExecuting = "@5.3.2"
	return &VulcanPkg{
		Command: func(flags, params string, f *cmdutil.Factory) string {
			if v3SendsConfigVersion {
				params = withConfigVersion(params, ConfigVersionV3)
			}
			return commandV3(flags, params, f)
		},
		CheckVulcanMajor: checkVulcanMajor,
		ReadSettings:     token.ReadSettings,
	}
}

func newVulcan(configVersion int) *VulcanPkg {
	return &VulcanPkg{
		Command: func(flags, params string, f *cmdutil.Factory) string {
			return command(flags, withConfigVersion(params, configVersion), f)
		},
		CheckVulcanMajor: checkVulcanMajor,
		ReadSettings:     token.ReadSettings,
	}
}

// withConfigVersion appends --config-version to the subcommands that support it
func withConfigVersion(params string, configVersion int) string {
	// Callers may pass format verbs glued to the subcommand (e.g. "build%s")
	subcommand := strings.TrimLeft(params, " ")
	if i := strings.IndexFunc(subcommand, func(r rune) bool { return r < 'a' || r > 'z' }); i >= 0 {
		subcommand = subcommand[:i]
	}
	if !configVersionCommands[subcommand] {
		return params
	}
	return fmt.Sprintf("%s --config-version %d", params, configVersion)
}

// debugPrefix sets DEBUG=true for the bundler, in the syntax of the shell that
// pkg/command runs commands with: sh -c, or powershell -Command on Windows.
func debugPrefix() string {
	return debugPrefixFor(runtime.GOOS)
}

// debugPrefixFor is debugPrefix for the shell of the given GOOS. PowerShell
// has no VAR=value prefix: it would run "DEBUG=true" as a command and fail.
func debugPrefixFor(goos string) string {
	if goos == "windows" {
		return "$env:DEBUG = 'true'; "
	}
	return "DEBUG=true "
}

// ForSH rewrites a command built by VulcanPkg.Command for a caller that runs
// it with sh -c on every platform, and not with the shell pkg/command picks:
// on Windows the PowerShell debug prefix becomes the sh one.
func ForSH(command string) string {
	return forSH(runtime.GOOS, command)
}

func forSH(goos, command string) string {
	if rest, ok := strings.CutPrefix(command, debugPrefixFor(goos)); ok {
		return debugPrefixFor("") + rest
	}
	return command
}

func command(flags, params string, f *cmdutil.Factory) string {
	if releaseChannel == "stage" {
		stageCmd := "npx --yes %s " + StagePkgURL + " %s"
		if f.Logger.Debug {
			stageCmd = debugPrefix() + stageCmd
		}
		return fmt.Sprintf(stageCmd, flags, params)
	}

	selectedVersion := versionVulcan
	if f.Logger.Debug {
		installDebug := debugPrefix() + installBundler
		return fmt.Sprintf(installDebug, flags, selectedVersion, params)
	}
	return fmt.Sprintf(installBundler, flags, selectedVersion, params)
}

// commandV3 uses edge-functions for V3 compatibility
func commandV3(flags, params string, f *cmdutil.Factory) string {
	if releaseChannel == "stage" {
		stageCmd := "npx --yes %s " + StagePkgURL + " %s"
		if f.Logger.Debug {
			stageCmd = debugPrefix() + stageCmd
		}
		return fmt.Sprintf(stageCmd, flags, params)
	}

	// V3 uses edge-functions package
	selectedVersion := versionVulcan
	if f.Logger.Debug {
		installDebug := debugPrefix() + installVulcanV3
		return fmt.Sprintf(installDebug, flags, selectedVersion, params)
	}
	return fmt.Sprintf(installVulcanV3, flags, selectedVersion, params)
}

func checkVulcanMajor(currentVersion string, f *cmdutil.Factory, vulcan *VulcanPkg) error {
	activeProfile := f.GetActiveProfile()
	parts := strings.Split(currentVersion, ".")
	// strings.Split will always return at least one element, so parts will always be len>0
	// to avoid this, I am checking if version is empty. If so, I just use an empty slice
	if currentVersion == "" {
		parts = []string{}
	}

	// Extract the first part and convert it to a number
	if len(parts) > 0 {
		firstNumber, err := strconv.Atoi(parts[0])
		if err != nil {
			return err
		}

		config, err := vulcan.ReadSettings(activeProfile)
		if err != nil {
			return err
		}

		if firstNumber > currentMajor {
			return nil
		}

		config.LastVulcanVersion = currentVersion
		err = token.WriteSettings(config, activeProfile)
		if err != nil {
			logger.Debug("Error while saving settings", zap.Error(err))
			return err
		}

	} else {
		logger.Debug("Failed to parse information on current Bundler version")
		versionVulcan = firstTimeExecuting
		return nil
	}
	return nil
}

// ConfigFileArg returns the --config-file option for the bundler, or an empty
// string when no config file was given. The path is quoted for the shell that
// pkg/command runs commands with.
func ConfigFileArg(configFile string) string {
	return configFileArg(configFile, shellQuote)
}

func configFileArg(configFile string, quote func(string) string) string {
	if configFile == "" {
		return ""
	}
	return fmt.Sprintf(" --config-file %s", quote(configFile))
}

// presetName is the allowlist for a preset: a name such as javascript, next
// or my-preset.2. Nothing in it means anything to sh, PowerShell or cmd.exe.
var presetName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*$`)

// CheckPreset fails when preset is not a preset name. The preset can come from
// azion.json or from the info.json of a cloned repository, and it is sent to
// the bundler through a shell, so any other value is refused instead of sent.
// An empty preset is valid: it means no preset was given.
func CheckPreset(preset string) error {
	if preset == "" || presetName.MatchString(preset) {
		return nil
	}
	return fmt.Errorf("%w: %q", msg.ErrInvalidPreset, preset)
}

// PresetArg returns the --preset option for the bundler, or an empty string
// when no preset was given. It fails when the preset is not a preset name (see
// CheckPreset); a valid one is still quoted for the shell that pkg/command
// runs commands with.
func PresetArg(preset string) (string, error) {
	if err := CheckPreset(preset); err != nil {
		return "", err
	}
	if preset == "" {
		return "", nil
	}
	return " --preset " + shellQuote(preset), nil
}

// barePreset matches the preset names that no shell reads as anything but a
// plain word, so they are safe to pass without quotes.
var barePreset = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_-]*$`)

// BuildPresetArg returns the --preset option for the build command, whose
// invocation is shown to the user and copied to the structured output. A
// plain preset name is left as it always was shown, without quotes; any other
// value goes through PresetArg, which quotes it or refuses it.
func BuildPresetArg(preset string) (string, error) {
	if barePreset.MatchString(preset) {
		return " --preset " + preset, nil
	}
	return PresetArg(preset)
}

// QuoteArg quotes s as one literal argument for the shell that pkg/command
// runs commands with. Any value that is not a constant goes through it before
// it is added to a command string.
func QuoteArg(s string) string {
	return shellQuote(s)
}

// ArgsPathArg returns the --args-path option for the bundler, pointing to the
// args.json inside configDir, or an empty string when no config dir was given
// (the bundler then falls back to azion/args.json). Quoted for sh -c.
func ArgsPathArg(configDir string) string {
	if configDir == "" {
		return ""
	}
	return fmt.Sprintf(" --args-path %s", shellQuote(filepath.Join(configDir, "args.json")))
}

// ReplacementsArg returns the --replacements option for the bundler's
// "config replace" command. The values come from azion.json, the manifest and
// user input. They are free text (a resource name can have any character), so
// they are not refused: the JSON is written with inertJSON, which leaves no
// character a shell acts on, and is then quoted for the shell that runs the
// command.
func ReplacementsArg(replacements map[string]string) (string, error) {
	return replacementsArg(replacements, shellQuote)
}

func replacementsArg(replacements map[string]string, quote func(string) string) (string, error) {
	replacementsJSON := inertJSON(replacements)
	if !inertArg.MatchString(replacementsJSON) {
		return "", msg.ErrUnsafeReplacements
	}
	return " --replacements " + quote(replacementsJSON), nil
}

// inertArg is the allowlist for the --replacements argument: the JSON syntax,
// the \uXXXX escapes and the characters inertJSON leaves as they are. None of
// them starts a command, a substitution or a redirection in sh, PowerShell or
// cmd.exe, so the argument stays data even where a layer drops the quoting.
var inertArg = regexp.MustCompile(`^[A-Za-z0-9._/\\{}":,-]*$`)

// inertJSON writes m as a JSON object in which every character of a key or a
// value outside [A-Za-z0-9._/-] is a \uXXXX escape. A JSON parser reads back
// the exact strings; a shell sees only letters, digits and JSON punctuation.
// Keys are sorted, like encoding/json does.
func inertJSON(m map[string]string) string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	var b strings.Builder
	b.WriteByte('{')
	for i, k := range keys {
		if i > 0 {
			b.WriteByte(',')
		}
		writeInertString(&b, k)
		b.WriteByte(':')
		writeInertString(&b, m[k])
	}
	b.WriteByte('}')
	return b.String()
}

func writeInertString(b *strings.Builder, s string) {
	b.WriteByte('"')
	// An invalid UTF-8 byte is read as U+FFFD, like encoding/json does.
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9',
			r == '.', r == '_', r == '/', r == '-':
			b.WriteRune(r)
		case r > 0xFFFF:
			hi, lo := utf16.EncodeRune(r)
			fmt.Fprintf(b, `\u%04x\u%04x`, hi, lo)
		default:
			fmt.Fprintf(b, `\u%04x`, r)
		}
	}
	b.WriteByte('"')
}

// ConfigReplaceArgsForSH returns the --replacements and --config-file options
// of "config replace" quoted for sh, for a caller that runs the command with
// sh -c on every platform instead of going through pkg/command.
func ConfigReplaceArgsForSH(replacements map[string]string, configFile string) (string, error) {
	arg, err := replacementsArg(replacements, shQuote)
	if err != nil {
		return "", err
	}
	return arg + configFileArg(configFile, shQuote), nil
}

// shellQuote single-quotes s for the shell that pkg/command runs commands
// with: sh -c, or powershell -Command on Windows.
func shellQuote(s string) string {
	return quoteFor(runtime.GOOS, s)
}

// quoteFor single-quotes s so that the shell of the given GOOS reads it as one
// literal argument, whatever it contains.
func quoteFor(goos, s string) string {
	if goos == "windows" {
		return powershellQuote(s)
	}
	return shQuote(s)
}

// shQuote single-quotes s for sh, escaping any single quote inside it.
func shQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

// powershellQuote single-quotes s for PowerShell, where a quote is escaped by
// doubling it. PowerShell also reads the typographic quotes U+2018 to U+201B
// as single quotes, so those are doubled as well.
func powershellQuote(s string) string {
	var b strings.Builder
	b.WriteByte('\'')
	for _, r := range s {
		switch r {
		case '\'', '\u2018', '\u2019', '\u201a', '\u201b':
			b.WriteRune(r)
		}
		b.WriteRune(r)
	}
	b.WriteByte('\'')
	return b.String()
}

// CheckConfigFile fails early when the given azion.config file does not exist,
// before any command changes local or remote state. An empty path is valid.
func CheckConfigFile(configFile string) error {
	if configFile == "" {
		return nil
	}
	info, err := os.Stat(configFile)
	if err != nil || !info.Mode().IsRegular() {
		return fmt.Errorf("%w: %s", msg.ErrConfigFileNotFound, configFile)
	}
	logger.Debug(fmt.Sprintf("Using %s config file", configFile))
	return nil
}
