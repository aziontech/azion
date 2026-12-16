package vulcan

import (
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	msg "github.com/aziontech/azion-cli/messages/vulcan"
)

// hostileValues are values an azion.json, a manifest or a prompt can carry
// that a shell would act on if they were left unquoted.
var hostileValues = []string{
	"plain",
	"it's",
	`x'$(touch INJECTED)'x`,
	"x';touch INJECTED;'x",
	"x'`touch INJECTED`'x",
	`x' && touch INJECTED #`,
	`x'\''; touch INJECTED; '\''x`,
	`back\slash and "double"`,
	"x'\ntouch INJECTED\n'x",
	"$HOME ${PATH} $(touch INJECTED) | & ; < > * ?",
}

// TestReplacementsArgReachesTheShellAsOneArgument runs the option through the
// real sh -c and checks that the bundler would receive the exact JSON, and
// that nothing in the values was executed.
func TestReplacementsArgReachesTheShellAsOneArgument(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("sh -c is not the shell used on Windows")
	}
	for _, value := range hostileValues {
		t.Run(value, func(t *testing.T) {
			dir := t.TempDir()
			replacements := map[string]string{value: "20260101000000", "$BUCKET_PREFIX": value}
			arg, err := ReplacementsArg(replacements)
			if err != nil {
				t.Fatalf("ReplacementsArg() error = %v", err)
			}

			// printf prints each argument it receives on its own NUL-ended record.
			cmd := exec.Command("/bin/sh", "-c", `printf '%s\0' config replace`+arg+ConfigFileArg(value))
			cmd.Dir = dir
			out, err := cmd.Output()
			if err != nil {
				t.Fatalf("sh -c failed: %v", err)
			}
			args := strings.Split(strings.TrimSuffix(string(out), "\x00"), "\x00")
			if len(args) != 6 {
				t.Fatalf("shell saw %d arguments, want 6: %q", len(args), args)
			}
			if args[2] != "--replacements" || args[4] != "--config-file" || args[5] != value {
				t.Errorf("unexpected arguments: %q", args)
			}
			var got map[string]string
			if err := json.Unmarshal([]byte(args[3]), &got); err != nil {
				t.Fatalf("the --replacements value is not the JSON that was sent: %q", args[3])
			}
			if len(got) != len(replacements) || got[value] != "20260101000000" || got["$BUCKET_PREFIX"] != value {
				t.Errorf("replacements = %q, want %q", got, replacements)
			}
			if _, err := os.Stat(filepath.Join(dir, "INJECTED")); err == nil {
				t.Error("a command inside the value was executed")
			}
		})
	}
}

func TestQuoteFor(t *testing.T) {
	tests := []struct {
		name, goos, in, want string
	}{
		{"posix plain", "linux", "abc", "'abc'"},
		{"posix single quote", "darwin", "a'b", `'a'\''b'`},
		{"posix leaves the rest literal", "linux", `$(id) "x" \ ; #`, `'$(id) "x" \ ; #'`},
		{"powershell plain", "windows", "abc", "'abc'"},
		{"powershell single quote", "windows", "a'b", "'a''b'"},
		{"powershell command substitution", "windows", "x'$(calc)'x", "'x''$(calc)''x'"},
		{"powershell typographic quotes", "windows", "a‘b’c‚d‛e", "'a‘‘b’’c‚‚d‛‛e'"},
		{"powershell leaves the rest literal", "windows", "`n \"x\" ; # $env:X", "'`n \"x\" ; # $env:X'"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := quoteFor(tt.goos, tt.in); got != tt.want {
				t.Errorf("quoteFor(%q, %q) = %s, want %s", tt.goos, tt.in, got, tt.want)
			}
		})
	}
}

// TestConfigReplaceArgsForSH checks that both options are quoted for sh, the
// shell the manifest applier runs them with, whatever the platform is.
func TestConfigReplaceArgsForSH(t *testing.T) {
	got, err := ConfigReplaceArgsForSH(map[string]string{"it's": "a’b"}, "azion.O'Brien.ts")
	if err != nil {
		t.Fatalf("ConfigReplaceArgsForSH() error = %v", err)
	}
	want := ` --replacements '{"it\u0027s":"a\u2019b"}' --config-file 'azion.O'\''Brien.ts'`
	if got != want {
		t.Errorf("ConfigReplaceArgsForSH() = %s, want %s", got, want)
	}

	got, err = ConfigReplaceArgsForSH(map[string]string{"a": "b"}, "")
	if err != nil {
		t.Fatalf("ConfigReplaceArgsForSH() error = %v", err)
	}
	if want := ` --replacements '{"a":"b"}'`; got != want {
		t.Errorf("ConfigReplaceArgsForSH() without config file = %s, want %s", got, want)
	}
}

// TestInertJSON checks that the JSON sent in --replacements has only the
// characters of the allowlist, whatever the keys and values are, and that a
// JSON parser reads back the exact strings.
func TestInertJSON(t *testing.T) {
	values := append([]string{
		"", "20260101000000", "my-app_1.2/x", "$BUCKET_PREFIX", "My App (prod)",
		`" & | < > ^ % ! ; # ~ * ? [ ] ( ) = + @`, "tab\tnewline\ncr\r\x00\x7f",
		"ação", "‘’‚‛", "😀 astral", `\u0041 \n \\`,
	}, hostileValues...)

	for _, value := range values {
		in := map[string]string{value: "v", "k": value}
		got := inertJSON(in)
		if !inertArg.MatchString(got) {
			t.Errorf("inertJSON(%q) = %s, with a character outside the allowlist", value, got)
		}
		var out map[string]string
		if err := json.Unmarshal([]byte(got), &out); err != nil {
			t.Fatalf("inertJSON(%q) = %s is not valid JSON: %v", value, got, err)
		}
		if len(out) != len(in) || out["k"] != value || (value != "k" && out[value] != "v") {
			t.Errorf("inertJSON(%q) reads back as %q", value, out)
		}
	}

	if got, want := inertJSON(map[string]string{"b": "2", "a": "1"}), `{"a":"1","b":"2"}`; got != want {
		t.Errorf("inertJSON() = %s, want sorted keys: %s", got, want)
	}
	if got, want := inertJSON(nil), `{}`; got != want {
		t.Errorf("inertJSON(nil) = %s, want %s", got, want)
	}
	if got, want := inertJSON(map[string]string{"$A": "x'$(id)'x"}), `{"\u0024A":"x\u0027\u0024\u0028id\u0029\u0027x"}`; got != want {
		t.Errorf("inertJSON() = %s, want %s", got, want)
	}
	// An invalid UTF-8 byte becomes U+FFFD, like encoding/json does.
	if got, want := inertJSON(map[string]string{"k": "a\xffb"}), `{"k":"a\ufffdb"}`; got != want {
		t.Errorf("inertJSON() = %s, want %s", got, want)
	}
}

// TestReplacementsStayInertWithoutQuoting takes the quoting away and runs the
// option through the real sh -c: even then no value is executed, because the
// JSON carries no character sh acts on. This is the layer that still holds
// where a shell or cmd.exe drops the quotes.
func TestReplacementsStayInertWithoutQuoting(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("sh -c is not the shell used on Windows")
	}
	noQuoting := func(s string) string { return s }
	for _, value := range hostileValues {
		t.Run(value, func(t *testing.T) {
			dir := t.TempDir()
			arg, err := replacementsArg(map[string]string{value: value}, noQuoting)
			if err != nil {
				t.Fatalf("replacementsArg() error = %v", err)
			}
			cmd := exec.Command("/bin/sh", "-c", `printf '%s\0' config replace`+arg)
			cmd.Dir = dir
			out, err := cmd.Output()
			if err != nil {
				t.Fatalf("sh -c failed: %v", err)
			}
			if args := strings.Split(strings.TrimSuffix(string(out), "\x00"), "\x00"); len(args) != 4 {
				t.Errorf("shell saw %d arguments, want 4: %q", len(args), args)
			}
			if _, err := os.Stat(filepath.Join(dir, "INJECTED")); err == nil {
				t.Error("a command inside the value was executed")
			}
		})
	}
}

func TestCheckPreset(t *testing.T) {
	for _, preset := range []string{"", "javascript", "next", "Vue", "opennextjs", "my-preset", "my_preset2", "preset.v2", "2fast"} {
		if err := CheckPreset(preset); err != nil {
			t.Errorf("CheckPreset(%q) error = %v, want none", preset, err)
		}
	}
	invalid := append([]string{
		"-rf", ".hidden", "_x", "a b", "a/b", `a\b`, "a;id", "a$(id)", "a`id`", "a|b", "a&b", "a>b", "a<b",
		"a^b", "a%b", "a!b", `a"b`, "a'b", "a\nb", "a’b", "é", "@scope/preset", "next ", " next",
	}, hostileValues[1:]...)
	for _, preset := range invalid {
		err := CheckPreset(preset)
		if !errors.Is(err, msg.ErrInvalidPreset) {
			t.Errorf("CheckPreset(%q) error = %v, want ErrInvalidPreset", preset, err)
		}
	}
}

func TestPresetArg(t *testing.T) {
	if got, err := PresetArg(""); got != "" || err != nil {
		t.Errorf(`PresetArg("") = %q, %v, want an empty string and no error`, got, err)
	}
	want := " --preset " + shellQuote("next")
	if got, err := PresetArg("next"); got != want || err != nil {
		t.Errorf(`PresetArg("next") = %q, %v, want %q and no error`, got, err, want)
	}
	for _, preset := range hostileValues[1:] {
		got, err := PresetArg(preset)
		if got != "" || !errors.Is(err, msg.ErrInvalidPreset) {
			t.Errorf("PresetArg(%q) = %q, %v, want no option and ErrInvalidPreset", preset, got, err)
		}
	}
}

// TestBuildPresetArg checks that a plain preset name keeps the form the build
// output always showed, that another valid name is quoted, and that anything
// else is refused.
func TestBuildPresetArg(t *testing.T) {
	for _, preset := range []string{"javascript", "next", "Vue", "my-preset", "my_preset2"} {
		got, err := BuildPresetArg(preset)
		if want := " --preset " + preset; got != want || err != nil {
			t.Errorf("BuildPresetArg(%q) = %s, %v, want %s and no error", preset, got, err, want)
		}
	}
	for _, preset := range []string{"2fast", "preset.v2"} {
		got, err := BuildPresetArg(preset)
		if want := " --preset " + shellQuote(preset); got != want || err != nil {
			t.Errorf("BuildPresetArg(%q) = %s, %v, want the quoted %s and no error", preset, got, err, want)
		}
	}
	for _, preset := range append([]string{"-rf", "a b", "a/b", "a;id"}, hostileValues[1:]...) {
		got, err := BuildPresetArg(preset)
		if got != "" || !errors.Is(err, msg.ErrInvalidPreset) {
			t.Errorf("BuildPresetArg(%q) = %q, %v, want no option and ErrInvalidPreset", preset, got, err)
		}
	}
}
