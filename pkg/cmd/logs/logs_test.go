package logs

import (
	"testing"

	"github.com/aziontech/azion-cli/pkg/httpmock"
	"github.com/aziontech/azion-cli/pkg/logger"
	"github.com/aziontech/azion-cli/pkg/testutils"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap/zapcore"
)

func TestNewCmdSubcommands(t *testing.T) {
	logger.New(zapcore.DebugLevel)

	f, _, _ := testutils.NewFactory(&httpmock.Registry{})
	cmd := NewCmd(f)

	tests := []struct {
		name string
		args []string
		want string
	}{
		{name: "function subcommand is registered", args: []string{"function"}, want: "function"},
		{name: "http subcommand is registered", args: []string{"http"}, want: "http"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sub, _, err := cmd.Find(tt.args)
			require.NoError(t, err)
			assert.Equal(t, tt.want, sub.Name())
			assert.Equal(t, tt.want, sub.Use)
		})
	}

	t.Run("cells subcommand no longer exists", func(t *testing.T) {
		sub, _, err := cmd.Find([]string{"cells"})
		// Cobra resolves unknown subcommands to the parent command.
		if err == nil {
			assert.Equal(t, cmd, sub)
		}
		for _, c := range cmd.Commands() {
			assert.NotEqual(t, "cells", c.Name())
			assert.NotContains(t, c.Aliases, "cells")
		}
	})
}
