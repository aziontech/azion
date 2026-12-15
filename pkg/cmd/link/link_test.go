package link

import "testing"

func TestConfigBuildParams(t *testing.T) {
	tests := []struct {
		name string
		info LinkInfo
		want string
	}{
		{name: "no preset", info: LinkInfo{}, want: "build"},
		{name: "preset", info: LinkInfo{Preset: "astro"}, want: "build --preset 'astro' --only-generate-config"},
		{name: "preset and alias env", info: LinkInfo{Preset: "astro", AliasEnv: true}, want: "build --preset 'astro' --only-generate-config --alias-env"},
		{
			name: "preset with shell syntax stays inside the quotes",
			info: LinkInfo{Preset: "x'$(id)'x; id #"},
			want: `build --preset 'x'\''$(id)'\''x; id #' --only-generate-config`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := configBuildParams(&tt.info); got != tt.want {
				t.Errorf("configBuildParams() = %s, want %s", got, tt.want)
			}
		})
	}
}
