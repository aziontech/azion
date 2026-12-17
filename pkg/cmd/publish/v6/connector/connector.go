package connector

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/MakeNowJust/heredoc"
	publishmsg "github.com/aziontech/azion-cli/messages/publish"
	msg "github.com/aziontech/azion-cli/messages/publish/connector"
	"github.com/aziontech/azion-cli/pkg/api/v6/version"
	"github.com/aziontech/azion-cli/pkg/cmd/publish/v6/publisher"
	"github.com/aziontech/azion-cli/pkg/cmdutil"
	"github.com/aziontech/azion-cli/pkg/iostreams"
	"github.com/aziontech/azion-cli/pkg/output"
	"github.com/aziontech/azion-cli/pkg/poll"
	"github.com/aziontech/azion-cli/pkg/registry"
	"github.com/aziontech/azion-cli/utils"
	"github.com/spf13/cobra"
)

type PublishCmd struct {
	Io       *iostreams.IOStreams
	AskInput func(string) (string, error)
	// Poll tunes the wait; tests replace its clock.
	Poll        poll.Options
	ConnectorID int64
	VersionID   string
	Timeout     time.Duration
}

func NewPublishCmd(f *cmdutil.Factory) *PublishCmd {
	return &PublishCmd{
		Io:       f.IOStreams,
		AskInput: utils.AskInput,
	}
}

func NewCobraCmd(publish *PublishCmd, f *cmdutil.Factory) *cobra.Command {
	cobraCmd := &cobra.Command{
		Use:           msg.Usage,
		Short:         msg.ShortDescription,
		Long:          msg.LongDescription,
		SilenceUsage:  true,
		SilenceErrors: true,
		Example: heredoc.Doc(`
		$ azion publish connector --connector-id 1234
		$ azion publish connector --connector-id 1234 --version-id A32XCE2E
		$ azion publish connector --connector-id 1234 --build-timeout 5m
		`),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := cmdutil.ResolveID(cmd, "connector-id", publish.ConnectorID, publish.AskInput, msg.AskInput, msg.ErrorInvalidConnectorID)
			if err != nil {
				return err
			}
			// An empty --version-id is refused rather than read as "the
			// current version": a script passing an unset variable would
			// otherwise build a version it never named.
			if cmd.Flags().Changed("version-id") && strings.TrimSpace(publish.VersionID) == "" {
				return publishmsg.ErrorEmptyVersionID
			}
			if publish.Timeout <= 0 {
				return publishmsg.ErrorInvalidTimeout
			}

			// Ctrl-C stops the wait, and the publisher cancels the build it
			// started.
			ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
			defer stop()

			// The client is made here, not when the command tree is built:
			// only now does the factory carry the validated --token.
			client := registry.ConnectorsV6(f)
			currentVersion := func(ctx context.Context, id int64) (string, error) {
				res, err := client.Get(ctx, id)
				if err != nil {
					return "", err
				}
				// A Connector is one of several types; each carries the version.
				if obj, ok := res.GetActualInstance().(version.Meta); ok {
					return obj.GetVersionId(), nil
				}
				return "", nil
			}

			opts := publish.Poll
			opts.Timeout = publish.Timeout
			p := &publisher.Publisher{
				Kind:           msg.Kind,
				Client:         client,
				CurrentVersion: currentVersion,
				Poll:           opts,
				Out:            f.IOStreams.Out,
				Format:         f.Flags.Format,
				OutPath:        f.Flags.Out,
			}
			res, err := p.Publish(ctx, id, publish.VersionID)
			if err != nil {
				return fmt.Errorf(msg.ErrorFailToPublish.Error(), err)
			}

			publishOut := output.GeneralOutput{
				Msg:   res.Message(msg.Kind, id),
				Out:   f.IOStreams.Out,
				Flags: f.Flags,
			}
			return output.Print(&publishOut)
		},
	}

	cobraCmd.Flags().Int64Var(&publish.ConnectorID, "connector-id", 0, msg.FlagID)
	cobraCmd.Flags().StringVar(&publish.VersionID, "version-id", "", publishmsg.FlagVersionID)
	cobraCmd.Flags().DurationVar(&publish.Timeout, "build-timeout", poll.DefaultTimeout, publishmsg.FlagTimeout)
	cobraCmd.Flags().BoolP("help", "h", false, msg.HelpFlag)

	return cobraCmd
}

func NewCmd(f *cmdutil.Factory) *cobra.Command {
	return NewCobraCmd(NewPublishCmd(f), f)
}
