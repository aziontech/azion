// Package storagev6 holds what the v6 `storage` commands of every verb share:
// the interactive prompts, the workloads access values and reading the file to
// upload. The commands themselves live under pkg/cmd/<verb>/v6/storage, next
// to their v4 counterparts.
package storagev6

import (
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
