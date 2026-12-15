package presets

import (
	"strings"

	"github.com/MakeNowJust/heredoc"
	msg "github.com/aziontech/azion-cli/messages/list/presets"
	"github.com/aziontech/azion-cli/pkg/cmdutil"
	"github.com/aziontech/azion-cli/pkg/command"
	"github.com/aziontech/azion-cli/pkg/iostreams"
	"github.com/aziontech/azion-cli/pkg/logger"
	"github.com/aziontech/azion-cli/pkg/output"
	vulcanPkg "github.com/aziontech/azion-cli/pkg/vulcan"
	"github.com/spf13/cobra"
)

type ListCmd struct {
	Io                    *iostreams.IOStreams
	F                     *cmdutil.Factory
	CommandRunner         func(f *cmdutil.Factory, comm string, envVars []string) (string, error)
	CommandRunCaptured    func(f *cmdutil.Factory, comm string, envVars []string) (string, error)
	CommandRunInteractive func(f *cmdutil.Factory, comm string) error
	Vulcan                func() *vulcanPkg.VulcanPkg
}

func NewListCmd(f *cmdutil.Factory) *ListCmd {
	return &ListCmd{
		Io: f.IOStreams,
		F:  f,
		CommandRunner: func(f *cmdutil.Factory, comm string, envVars []string) (string, error) {
			return command.CommandRunInteractiveWithOutput(f, comm, envVars)
		},
		CommandRunCaptured: func(f *cmdutil.Factory, comm string, envVars []string) (string, error) {
			return command.CommandRunCaptured(f, comm, envVars)
		},
		CommandRunInteractive: func(f *cmdutil.Factory, comm string) error {
			return command.CommandRunInteractive(f, comm)
		},
		// The bundler of the account's API generation, so that the presets are
		// listed with the matching --config-version (4 or 6).
		Vulcan: func() *vulcanPkg.VulcanPkg { return vulcanPkg.For(f) },
	}
}

func NewCobraCmd(list *ListCmd, f *cmdutil.Factory) *cobra.Command {
	cmd := &cobra.Command{
		Use:           msg.Usage,
		Short:         msg.ShortDescription,
		Long:          msg.LongDescription,
		SilenceUsage:  true,
		SilenceErrors: true,
		Example: heredoc.Doc(`
			$ azion list presets
		`),
		RunE: func(cmd *cobra.Command, args []string) error {
			return list.run()
		},
	}

	cmd.Flags().BoolP("help", "h", false, msg.HelpFlag)
	return cmd
}

func NewCmd(f *cmdutil.Factory) *cobra.Command {
	listCmd := NewListCmd(f)
	return NewCobraCmd(listCmd, f)
}

func (list *ListCmd) run() error {
	vulcanVer, err := list.CommandRunner(list.F, "npm show @aziontech/bundler version", []string{})
	if err != nil {
		return err
	}

	vul := list.Vulcan()
	if err := vul.CheckVulcanMajor(vulcanVer, list.F, vul); err != nil {
		return err
	}

	flags := list.F.Flags
	logger.FInfoFlags(list.Io.Out, msg.GettingPresets, flags.Format, flags.Out)

	command := vul.Command("--loglevel=error --no-update-notifier", "presets ls", list.F)

	// Without --format/--out the bundler writes straight to the terminal.
	if len(flags.Format) == 0 && len(flags.Out) == 0 {
		return list.CommandRunInteractive(list.F, command)
	}

	// With --format/--out the bundler's stdout is captured and rendered by the
	// output package, so the presets end up in the formatted result. It is
	// captured even under --silent, or --out would write an empty list.
	out, err := list.CommandRunCaptured(list.F, command, []string{"CLEAN_OUTPUT_MODE=true"})
	if err != nil {
		return err
	}

	listOut := output.ListOutput{}
	listOut.Columns = []string{"PRESET"}
	listOut.Out = list.Io.Out
	listOut.Flags = flags
	listOut.Lines = [][]string{}
	for _, line := range strings.Split(out, "\n") {
		if preset := strings.TrimSpace(line); preset != "" {
			listOut.Lines = append(listOut.Lines, []string{preset})
		}
	}
	return output.Print(&listOut)
}
