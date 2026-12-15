package purge

import (
	"strings"

	"github.com/AlecAivazis/survey/v2"
	msg "github.com/aziontech/azion-cli/messages/purge"
	api "github.com/aziontech/azion-cli/pkg/api/v6/purge"
)

// purgeTypeOptions is what the prompt shows, in this order.
var purgeTypeOptions = []string{"URL", "Wildcard", "Cache Key"}

// purgeTypes maps what the prompt shows to the purge type the API expects.
var purgeTypes = map[string]string{
	"URL":       api.TypeURL,
	"Wildcard":  api.TypeWildcard,
	"Cache Key": api.TypeCacheKey,
}

func getPurgeType() (string, error) {
	answer := ""
	prompt := &survey.Select{
		Message: msg.AskPurgeType,
		Options: purgeTypeOptions,
	}
	if err := survey.AskOne(prompt, &answer); err != nil {
		return "", err
	}
	return purgeTypes[answer], nil
}

func askForInput() ([]string, error) {
	var userInput string
	prompt := &survey.Input{
		Message: msg.AskForInput,
	}
	if err := survey.AskOne(prompt, &userInput, survey.WithKeepFilter(true)); err != nil {
		return []string{}, err
	}
	return splitItems(userInput), nil
}

// splitItems reads a comma-separated list, dropping the spaces around each
// item. An empty item is kept, so that Run refuses the list: dropping it would
// purge the rest and report the whole list as done.
func splitItems(list string) []string {
	if strings.TrimSpace(list) == "" {
		return []string{}
	}
	items := strings.Split(list, ",")
	for i := range items {
		items[i] = strings.TrimSpace(items[i])
	}
	return items
}
