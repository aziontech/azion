package storagev6

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, errors.New("closed") }

func TestConfirmOn(t *testing.T) {
	for name, tc := range map[string]struct {
		input      string
		defaultYes bool
		want       bool
		asked      int
	}{
		"y":                       {"y\n", false, true, 1},
		"Y":                       {"Y\n", false, true, 1},
		"n":                       {"n\n", true, false, 1},
		"empty takes the default": {"\n", false, false, 1},
		"empty, default yes":      {"\n", true, true, 1},
		"yes is not y":            {"yes\nn\n", false, false, 2},
		"asks again after junk":   {"maybe\ny\n", false, true, 2},
		"end of input":            {"", true, false, 1},
		"end after junk":          {"maybe\n", true, false, 2},
	} {
		t.Run(name, func(t *testing.T) {
			out := &bytes.Buffer{}

			got := ConfirmOn(strings.NewReader(tc.input), out)(false, "Empty it?", tc.defaultYes)

			assert.Equal(t, tc.want, got)
			assert.Equal(t, tc.asked, strings.Count(out.String(), "Empty it?"))
		})
	}
}

func TestConfirmOnYesSkipsTheQuestion(t *testing.T) {
	out := &bytes.Buffer{}
	assert.True(t, ConfirmOn(strings.NewReader(""), out)(true, "Empty it?", false))
	assert.Empty(t, out.String())
}

func TestConfirmOnUnwritableOutputDoesNotConfirm(t *testing.T) {
	assert.False(t, ConfirmOn(strings.NewReader("y\n"), failingWriter{})(false, "Empty it?", true))
}
