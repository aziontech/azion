package cachesetting

import (
	"bytes"
	"testing"

	msg "github.com/aziontech/azion-cli/messages/cache_setting"
	api "github.com/aziontech/azion-cli/pkg/api/cache_setting"
	"github.com/spf13/cobra"
	"github.com/stretchr/testify/require"
)

// --browser-cache-behavior is the name create cache-setting uses; the former
// --browser-cache-settings must keep setting the same field.
func TestBrowserCacheBehaviorFlag(t *testing.T) {
	tests := []struct {
		name     string
		args     []string
		behavior string
		maxAge   int64
		wantErr  error
	}{
		{name: "current name", args: []string{"--browser-cache-behavior", "override", "--browser-cache-max-age", "60"}, behavior: "override", maxAge: 60},
		{name: "former name", args: []string{"--browser-cache-settings", "override", "--browser-cache-max-age", "60"}, behavior: "override", maxAge: 60},
		{name: "current name, override without max age", args: []string{"--browser-cache-behavior", "override"}, wantErr: msg.ErrorBrowserMaximumTtlNotSent},
		{name: "former name, override without max age", args: []string{"--browser-cache-settings", "override"}, wantErr: msg.ErrorBrowserMaximumTtlNotSent},
		{name: "max age without a behavior", args: []string{"--browser-cache-max-age", "60"}, wantErr: msg.ErrorBrowserMaxAgeWithoutBehavior},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fields := &Fields{}
			cmd := &cobra.Command{}
			addFlags(cmd.Flags(), fields)
			require.NoError(t, cmd.ParseFlags(tt.args))

			request := api.RequestUpdate{}
			err := createRequestFromFlags(cmd, fields, &request)
			if tt.wantErr != nil {
				require.ErrorIs(t, err, tt.wantErr)
				return
			}
			require.NoError(t, err)
			browserCache := request.GetBrowserCache()
			require.Equal(t, tt.behavior, browserCache.GetBehavior())
			require.Equal(t, tt.maxAge, browserCache.GetMaxAge())
		})
	}
}

func TestBrowserCacheNotSentWhenFlagAbsent(t *testing.T) {
	fields := &Fields{}
	cmd := &cobra.Command{}
	addFlags(cmd.Flags(), fields)
	require.NoError(t, cmd.ParseFlags([]string{"--name", "x"}))

	request := api.RequestUpdate{}
	require.NoError(t, createRequestFromFlags(cmd, fields, &request))
	require.False(t, request.HasBrowserCache())
}

// Scripts that still use the former name read stdout as JSON: Cobra's
// deprecation notice, which goes to stdout, must not be printed for it.
func TestFormerFlagNamePrintsNothing(t *testing.T) {
	var out bytes.Buffer
	cmd := &cobra.Command{RunE: func(*cobra.Command, []string) error { return nil }}
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	addFlags(cmd.Flags(), &Fields{})
	cmd.SetArgs([]string{"--browser-cache-settings", "honor"})

	require.NoError(t, cmd.Execute())
	require.Empty(t, out.String())
}
