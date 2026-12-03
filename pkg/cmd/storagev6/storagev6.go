// Package storagev6 holds what the v6 `storage` commands of every verb share:
// the interactive prompts, the workloads access values and reading the file to
// upload. The commands themselves live under pkg/cmd/<verb>/v6/storage, next
// to their v4 counterparts.
package storagev6

import (
	"bufio"
	"fmt"
	"io"
	"os"

	"github.com/zRedShift/mimemagic"

	"github.com/aziontech/azion-cli/utils"
)

// WorkloadsAccess is what a bucket's workloads access can be.
var WorkloadsAccess = []string{"read_only", "read_write", "restricted"}

// Prompts are the interactive questions, swapped out in tests.
type Prompts struct {
	AskInput func(prompt string) (string, error)
	Select   func(label string, items []string) (string, error)
	// Confirm asks a yes/no question; all is the global --yes flag.
	Confirm func(all bool, prompt string, defaultYes bool) bool
}

// DefaultPrompts asks on the terminal.
func DefaultPrompts() Prompts {
	return Prompts{
		AskInput: utils.AskInput,
		Select: func(label string, items []string) (string, error) {
			return utils.Select(utils.NewSelectPrompter(label, items))
		},
		Confirm: utils.Confirm,
	}
}

// ConfirmOn asks yes/no questions on in, writing them to out. Commands pass
// their stderr, so the question never lands in the result on stdout (--format
// json). all (--yes) confirms without asking. Only y or Y confirms, an empty
// answer takes defaultYes, and an input that ends or fails never confirms.
func ConfirmOn(in io.Reader, out io.Writer) func(all bool, question string, defaultYes bool) bool {
	return func(all bool, question string, defaultYes bool) bool {
		if all {
			return true
		}
		scanner := bufio.NewScanner(in)
		for {
			if _, err := fmt.Fprintf(out, "🤔 \x1b[32m%s \x1b[0m", question); err != nil || !scanner.Scan() {
				return false
			}
			switch scanner.Text() {
			case "y", "Y":
				return true
			case "n", "N":
				return false
			case "":
				return defaultYes
			}
			if _, err := fmt.Fprint(out, "\x1b[33m⚠️ Invalid input. Please enter 'y' or 'n'.\x1b[0m\n"); err != nil {
				return false
			}
		}
	}
}

// OpenSource opens the file to upload and detects its MIME type.
func OpenSource(path string) (*os.File, string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, "", err
	}
	mime, err := mimemagic.MatchFilePath(path, -1)
	if err != nil {
		_ = file.Close()
		return nil, "", err
	}
	return file, mime.MediaType(), nil
}
