package link

import (
	"errors"
	"testing"

	msgVulcan "github.com/aziontech/azion-cli/messages/vulcan"
)

func TestConfigBuildParams(t *testing.T) {
	tests := []struct {
		name string
		info LinkInfo
		want string
	}{
		{name: "no preset", info: LinkInfo{}, want: "build"},
		{name: "preset", info: LinkInfo{Preset: "astro"}, want: "build --preset 'astro' --only-generate-config"},
		{name: "preset and alias env", info: LinkInfo{Preset: "astro", AliasEnv: true}, want: "build --preset 'astro' --only-generate-config --alias-env"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := configBuildParams(&tt.info)
			if err != nil {
				t.Fatalf("configBuildParams() error = %v", err)
			}
			if got != tt.want {
				t.Errorf("configBuildParams() = %s, want %s", got, tt.want)
			}
		})
	}
}

// The preset can come from the info.json of a cloned repository.
func TestConfigBuildParamsRefusesAnInvalidPreset(t *testing.T) {
	for _, preset := range []string{"x'$(id)'x; id #", "astro; id", "$(id)", "a b", "../x"} {
		got, err := configBuildParams(&LinkInfo{Preset: preset})
		if got != "" || !errors.Is(err, msgVulcan.ErrInvalidPreset) {
			t.Errorf("configBuildParams(%q) = %q, %v, want no params and ErrInvalidPreset", preset, got, err)
		}
	}
}
