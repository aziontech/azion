package link

import (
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
