package cmdutil

import (
	"strconv"
	"strings"

	"github.com/aziontech/azion-cli/pkg/logger"
	"github.com/spf13/cobra"
	"go.uber.org/zap"
)

// ResolveID returns the ID a command works on: value when the flag was given,
// otherwise the answer to prompt. An answer that is not an integer, and an ID
// that is not positive from either source, is refused with invalid.
func ResolveID(cmd *cobra.Command, flag string, value int64, ask func(string) (string, error), prompt string, invalid error) (int64, error) {
	if !cmd.Flags().Changed(flag) {
		answer, err := ask(prompt)
		if err != nil {
			return 0, err
		}

		value, err = strconv.ParseInt(strings.TrimSpace(answer), 10, 64)
		if err != nil {
			logger.Debug("Error while converting answer to int64", zap.Error(err))
			return 0, invalid
		}
	}

	if value <= 0 {
		return 0, invalid
	}
	return value, nil
}
