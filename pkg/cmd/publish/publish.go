package publish

import (
	"github.com/MakeNowJust/heredoc"
	msg "github.com/aziontech/azion-cli/messages/publish"
	"github.com/aziontech/azion-cli/pkg/apiversion"
	v6Application "github.com/aziontech/azion-cli/pkg/cmd/publish/v6/application"
	v6Connector "github.com/aziontech/azion-cli/pkg/cmd/publish/v6/connector"
	v6Function "github.com/aziontech/azion-cli/pkg/cmd/publish/v6/function"
	"github.com/aziontech/azion-cli/pkg/cmdregistry"
	"github.com/aziontech/azion-cli/pkg/cmdutil"
	"github.com/spf13/cobra"
)

// NewCmd builds the `azion publish` dispatcher. Publishing is the build of a
// draft version, which only API v6 has, so every sub-command is v6 only; the
// sub-commands and examples are read from the tables below like the CRUD
// verbs do.
func NewCmd(f *cmdutil.Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:     msg.Usage,
		Short:   msg.ShortDescription,
		Long:    msg.LongDescription,
		Example: heredoc.Doc(cmdregistry.Example(examples, f)),
		RunE: func(cmd *cobra.Command, args []string) error {
			return cmd.Help()
		},
	}

	cmd.AddCommand(cmdregistry.Children(children, f)...)

	cmd.Flags().BoolP("help", "h", false, msg.FlagHelp)
	return cmd
}

// children lists every resource `azion publish` can build: the versioned
// resources (version.Versioned) that have a v6 command tree. Custom pages,
// firewalls, network lists and WAFs have a versioned client too, and join
// here once they have their v6 commands.
var children = []cmdregistry.Entry{
	cmdregistry.V6Only(v6Application.NewCmd),
	cmdregistry.V6Only(v6Connector.NewCmd),
	cmdregistry.V6Only(v6Function.NewCmd),
}

var examples = map[apiversion.Version]string{
	apiversion.V6: `
		$ azion publish --help
		$ azion publish application -h
		$ azion publish connector -h
		$ azion publish function -h
        `,
}
