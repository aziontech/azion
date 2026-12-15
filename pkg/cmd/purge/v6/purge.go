package purge

import (
	"context"
	"slices"
	"strings"

	"github.com/MakeNowJust/heredoc"
	msg "github.com/aziontech/azion-cli/messages/purge"
	api "github.com/aziontech/azion-cli/pkg/api/v6/purge"
	"github.com/aziontech/azion-cli/pkg/cmdutil"
	"github.com/aziontech/azion-cli/pkg/iostreams"
	"github.com/aziontech/azion-cli/pkg/logger"
	"github.com/aziontech/azion-cli/pkg/output"
	"github.com/aziontech/azion-cli/pkg/registry"
	"github.com/spf13/cobra"
	"go.uber.org/zap"
)

const defaultLayer = "cache"

type PurgeCmd struct {
	Io           *iostreams.IOStreams
	GetPurgeType func() (string, error)
	AskForInput  func() ([]string, error)
	PurgeCache   func(ctx context.Context, items []string, purgeType, layer string) error
	Layer        string
	Cachekeys    string
	Urls         string
	Wildcard     string
}

func NewPurgeCmd(f *cmdutil.Factory) *PurgeCmd {
	return &PurgeCmd{
		Layer:        defaultLayer,
		Io:           f.IOStreams,
		GetPurgeType: getPurgeType,
		AskForInput:  askForInput,
		PurgeCache: func(ctx context.Context, items []string, purgeType, layer string) error {
			return registry.PurgeV6(f).PurgeCache(ctx, items, purgeType, layer)
		},
	}
}

func NewCobraCmd(purge *PurgeCmd, f *cmdutil.Factory) *cobra.Command {
	cobraCmd := &cobra.Command{
		Use:           msg.Usage,
		Short:         msg.ShortDescription,
		Long:          msg.LongDescriptionV6,
		SilenceUsage:  true,
		SilenceErrors: true,
		Example: heredoc.Doc(`
		$ azion purge --wildcard "www.example.com/*"
		$ azion purge --urls "www.example.com,www.pudim.com"
		$ azion purge --cachekey "www.domain.com/@@cookie_name=cookie_value,www.domain.com/test.js"
		`),
		// An item left outside the flags ("--urls a b") would otherwise be
		// dropped, and the purge reported as done without it.
		Args: func(_ *cobra.Command, args []string) error {
			if len(args) != 0 {
				return msg.ErrorUnexpectedArguments
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, _ []string) error {
			return purge.Run(context.Background(), cmd, f)
		},
	}

	cobraCmd.Flags().StringVar(&purge.Urls, "urls", "", msg.FlagUrls)
	cobraCmd.Flags().StringVar(&purge.Wildcard, "wildcard", "", msg.FlagWildcard)
	cobraCmd.Flags().StringVar(&purge.Cachekeys, "cachekey", "", msg.FlagCacheKeys)
	cobraCmd.Flags().StringVar(&purge.Layer, "layer", defaultLayer, msg.FlagLayerV6)
	cobraCmd.Flags().BoolP("help", "h", false, msg.FlagHelp)

	return cobraCmd
}

func (purge *PurgeCmd) Run(ctx context.Context, cmd *cobra.Command, f *cmdutil.Factory) error {
	// An empty --layer is refused: the client would leave it out and the API
	// would purge its default layer, which is not what was asked for.
	if strings.TrimSpace(purge.Layer) == "" {
		return msg.ErrorEmptyLayer
	}

	// One request per purge type asked for, in this order.
	type request struct {
		purgeType string
		items     []string
	}
	var requests []request
	if cmd.Flags().Changed("urls") {
		requests = append(requests, request{api.TypeURL, splitItems(purge.Urls)})
	}
	if cmd.Flags().Changed("wildcard") {
		requests = append(requests, request{api.TypeWildcard, splitItems(purge.Wildcard)})
	}
	if cmd.Flags().Changed("cachekey") {
		requests = append(requests, request{api.TypeCacheKey, splitItems(purge.Cachekeys)})
	}

	// None of the flags were sent: ask what to purge.
	if len(requests) == 0 {
		purgeType, err := purge.GetPurgeType()
		if err != nil {
			return err
		}
		items, err := purge.AskForInput()
		if err != nil {
			return err
		}
		requests = append(requests, request{purgeType, items})
	}

	// Everything is checked before the first request, so that a bad flag
	// never leaves the purge half done.
	for _, r := range requests {
		if len(r.items) == 0 {
			return msg.ErrorNoItems
		}
		if slices.Contains(r.items, "") {
			return msg.ErrorEmptyItem
		}
		if r.purgeType == api.TypeWildcard && len(r.items) > 1 {
			logger.Debug("More than one URL for wildcard", zap.Int("Amount of URLs", len(r.items)))
			return msg.ErrorTooManyUrls
		}
	}

	for _, r := range requests {
		if err := purge.PurgeCache(ctx, r.items, r.purgeType, purge.Layer); err != nil {
			logger.Debug("Error while purging cache", zap.String("purge type", r.purgeType), zap.Error(err))
			return err
		}
	}

	purgeOut := output.GeneralOutput{
		Msg:   msg.PurgeSuccessful,
		Out:   f.IOStreams.Out,
		Flags: f.Flags,
	}
	return output.Print(&purgeOut)
}

func NewCmd(f *cmdutil.Factory) *cobra.Command {
	return NewCobraCmd(NewPurgeCmd(f), f)
}
