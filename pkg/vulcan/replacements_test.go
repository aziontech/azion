package vulcan

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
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
	got, err := ConfigReplaceArgsForSH(map[string]string{"it's": "a\u2019b"}, "azion.O'Brien.ts")
	if err != nil {
		t.Fatalf("ConfigReplaceArgsForSH() error = %v", err)
	}
	want := ` --replacements '{"it'\''s":"a` + "\u2019" + `b"}' --config-file 'azion.O'\''Brien.ts'`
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

// TestPresetArgReachesTheShellAsOneArgument runs the option through the real
// sh -c: the preset can come from azion.json.
func TestPresetArgReachesTheShellAsOneArgument(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("sh -c is not the shell used on Windows")
	}
	if got := PresetArg(""); got != "" {
		t.Errorf("PresetArg(\"\") = %q, want an empty string", got)
	}
	for _, value := range hostileValues {
		t.Run(value, func(t *testing.T) {
			dir := t.TempDir()
			cmd := exec.Command("/bin/sh", "-c", `printf '%s\0' build`+PresetArg(value)+" --only-generate-config")
			cmd.Dir = dir
			out, err := cmd.Output()
			if err != nil {
				t.Fatalf("sh -c failed: %v", err)
			}
			args := strings.Split(strings.TrimSuffix(string(out), "\x00"), "\x00")
			want := []string{"build", "--preset", value, "--only-generate-config"}
			if strings.Join(args, "\x00") != strings.Join(want, "\x00") {
				t.Errorf("shell saw %q, want %q", args, want)
			}
			if _, err := os.Stat(filepath.Join(dir, "INJECTED")); err == nil {
				t.Error("a command inside the preset was executed")
			}
		})
	}
}

// TestBuildPresetArg checks that a plain preset name keeps the form the build
// output always showed, and that anything else is quoted.
func TestBuildPresetArg(t *testing.T) {
	for _, preset := range []string{"javascript", "next", "Vue", "my-preset", "my_preset2"} {
		if got, want := BuildPresetArg(preset), " --preset "+preset; got != want {
			t.Errorf("BuildPresetArg(%q) = %s, want %s", preset, got, want)
		}
	}
	notPlain := append([]string{"", "-rf", "2fast", "a b", "a.b", "a/b", "a;id", "a$(id)", "a`id`", "a|b", "a&b", "a\nb", "a\u2019b", "é"}, hostileValues[1:]...)
	for _, preset := range notPlain {
		if got, want := BuildPresetArg(preset), PresetArg(preset); got != want {
			t.Errorf("BuildPresetArg(%q) = %s, want the quoted %s", preset, got, want)
		}
	}
}
