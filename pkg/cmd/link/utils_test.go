package link

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/aziontech/azion-cli/pkg/httpmock"
	"github.com/aziontech/azion-cli/pkg/testutils"
)

// shouldFetch only decides: it must not remove the existing configuration,
// which the caller cleans after the new one is known to be valid.
func TestShouldFetchRemovesNothing(t *testing.T) {
	tests := []struct {
		name      string
		empty     bool
		info      LinkInfo
		wantFetch bool
		wantClean bool
	}{
		{name: "empty config dir", empty: true, info: LinkInfo{}, wantFetch: true, wantClean: false},
		{name: "empty config dir with --auto", empty: true, info: LinkInfo{Auto: true}, wantFetch: true, wantClean: false},
		{name: "configured project with --auto", info: LinkInfo{Auto: true}, wantFetch: true, wantClean: true},
		{name: "configured project with --yes", info: LinkInfo{GlobalFlagAll: true}, wantFetch: true, wantClean: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f, _, _ := testutils.NewFactory(&httpmock.Registry{})
			cmd := NewLinkCmd(f)
			cmd.IsDirEmpty = func(string) (bool, error) { return tt.empty, nil }
			cmd.CleanDir = func(dir string) error {
				t.Errorf("shouldFetch cleaned %q", dir)
				return nil
			}

			fetch, clean := shouldFetch(cmd, &tt.info)
			if fetch != tt.wantFetch || clean != tt.wantClean {
				t.Errorf("shouldFetch() = %v, %v, want %v, %v", fetch, clean, tt.wantFetch, tt.wantClean)
			}
		})
	}
}

func TestCheckOnlyAzionFiles(t *testing.T) {
	write := func(t *testing.T, dir string, names ...string) {
		t.Helper()
		for _, name := range names {
			if err := os.WriteFile(filepath.Join(dir, name), []byte("{}"), 0o600); err != nil {
				t.Fatal(err)
			}
		}
	}

	t.Run("a directory that does not exist", func(t *testing.T) {
		if err := checkOnlyAzionFiles(filepath.Join(t.TempDir(), "azion")); err != nil {
			t.Errorf("checkOnlyAzionFiles() error = %v, want none", err)
		}
	})

	t.Run("only files the CLI writes", func(t *testing.T) {
		dir := t.TempDir()
		write(t, dir, "azion.json", "args.json", "files.json")
		if err := checkOnlyAzionFiles(dir); err != nil {
			t.Errorf("checkOnlyAzionFiles() error = %v, want none", err)
		}
	})

	t.Run("a file of the project", func(t *testing.T) {
		dir := t.TempDir()
		write(t, dir, "azion.json", "database.yml")
		err := checkOnlyAzionFiles(dir)
		if err == nil || !strings.Contains(err.Error(), "database.yml") {
			t.Errorf("checkOnlyAzionFiles() error = %v, want one that names database.yml", err)
		}
	})

	t.Run("a subdirectory, even one named like a CLI file", func(t *testing.T) {
		for _, name := range []string{"secrets", "azion.json"} {
			dir := t.TempDir()
			if err := os.Mkdir(filepath.Join(dir, name), 0o700); err != nil {
				t.Fatal(err)
			}
			if err := checkOnlyAzionFiles(dir); err == nil {
				t.Errorf("checkOnlyAzionFiles() with the subdirectory %q returned no error", name)
			}
		}
	})
}
