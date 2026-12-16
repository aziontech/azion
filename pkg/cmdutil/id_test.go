package cmdutil

import (
	"errors"
	"testing"

	"github.com/aziontech/azion-cli/pkg/logger"
	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"go.uber.org/zap/zapcore"
)

func TestResolveID(t *testing.T) {
	logger.New(zapcore.DebugLevel)

	errInvalid := errors.New("invalid id")
	errPrompt := errors.New("prompt closed")

	tests := []struct {
		name    string
		args    []string
		answer  string
		askErr  error
		want    int64
		wantErr error
		asked   bool
	}{
		{name: "flag wins and nothing is asked", args: []string{"--thing-id", "42"}, want: 42},
		{name: "zero flag is refused", args: []string{"--thing-id", "0"}, wantErr: errInvalid},
		{name: "negative flag is refused", args: []string{"--thing-id", "-7"}, wantErr: errInvalid},
		{name: "missing flag is asked for", answer: " 42 ", want: 42, asked: true},
		{name: "answer that is not an integer", answer: "abc", wantErr: errInvalid, asked: true},
		{name: "empty answer", answer: "", wantErr: errInvalid, asked: true},
		{name: "non-positive answer", answer: "0", wantErr: errInvalid, asked: true},
		{name: "prompt error is returned as is", askErr: errPrompt, wantErr: errPrompt, asked: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var value int64
			asked := false
			ask := func(prompt string) (string, error) {
				asked = true
				assert.Equal(t, "Enter the ID:", prompt)
				return tt.answer, tt.askErr
			}

			var got int64
			var err error
			cmd := &cobra.Command{RunE: func(cmd *cobra.Command, _ []string) error {
				got, err = ResolveID(cmd, "thing-id", value, ask, "Enter the ID:", errInvalid)
				return nil
			}}
			cmd.Flags().Int64Var(&value, "thing-id", 0, "")
			cmd.SetArgs(tt.args)
			assert.NoError(t, cmd.Execute())

			assert.ErrorIs(t, err, tt.wantErr)
			assert.Equal(t, tt.want, got)
			assert.Equal(t, tt.asked, asked)
		})
	}
}
