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
		// Deprecated alias, kept until the next major release.
		{name: "cells resolves to function", args: []string{"cells"}, want: "function"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sub, _, err := cmd.Find(tt.args)
			require.NoError(t, err)
			assert.Equal(t, tt.want, sub.Name())
		})
	}
}
