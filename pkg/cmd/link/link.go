package link

import (
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/MakeNowJust/heredoc"
	msg "github.com/aziontech/azion-cli/messages/link"
	"github.com/aziontech/azion-cli/pkg/cmd/build"
	"github.com/aziontech/azion-cli/pkg/cmd/deploy"
	"github.com/aziontech/azion-cli/pkg/cmd/dev"
	"github.com/aziontech/azion-cli/pkg/cmdutil"
	"github.com/aziontech/azion-cli/pkg/command"
	"github.com/aziontech/azion-cli/pkg/contracts"
	"github.com/aziontech/azion-cli/pkg/github"
	"github.com/aziontech/azion-cli/pkg/iostreams"
	"github.com/aziontech/azion-cli/pkg/logger"
	"github.com/aziontech/azion-cli/pkg/node"
	"github.com/aziontech/azion-cli/pkg/output"
	vulcanPkg "github.com/aziontech/azion-cli/pkg/vulcan"
	"github.com/aziontech/azion-cli/utils"
	thoth "github.com/aziontech/go-thoth"
	gitlib "github.com/go-git/go-git/v5"
	"github.com/spf13/cobra"
	"github.com/tidwall/gjson"
	"go.uber.org/zap"
)

type LinkInfo struct {
	Name           string
	Preset         string
	packageManager string
	PathWorkingDir string
	GlobalFlagAll  bool
	remote         string
	Auto           bool
	projectPath    string
	Sync           bool
	SkipFramework  bool
	Local          bool
	AliasEnv       bool
}

type LinkCmd struct {
	Io                    *iostreams.IOStreams
	GetWorkDir            func() (string, error)
	FileReader            func(path string) ([]byte, error)
	LookPath              func(bin string) (string, error)
	IsDirEmpty            func(dirpath string) (bool, error)
	CleanDir              func(dirpath string) error
	WriteFile             func(filename string, data []byte, perm fs.FileMode) error
	OpenFile              func(name string) (*os.File, error)
	RemoveAll             func(path string) error
	Rename                func(oldpath string, newpath string) error
	EnvLoader             func(path string) ([]string, error)
	Stat                  func(path string) (fs.FileInfo, error)
	Mkdir                 func(path string, perm os.FileMode) error
	CommandRunner         func(f *cmdutil.Factory, comm string, envVars []string) (string, error)
	CommandRunInteractive func(f *cmdutil.Factory, comm string) error
	ShouldConfigure       func(info *LinkInfo) bool
	ShouldDevDeploy       func(info *LinkInfo, msg string, defaultYes bool) bool
	DeployCmd             func(f *cmdutil.Factory) deploy.ExternalDeployer
	DevCmd                func(f *cmdutil.Factory) *dev.DevCmd
	BuildCmd              func(f *cmdutil.Factory) *build.BuildCmd
	F                     *cmdutil.Factory
}

func NewLinkCmd(f *cmdutil.Factory) *LinkCmd {
	return &LinkCmd{
		Io:              f.IOStreams,
		F:               f,
		GetWorkDir:      utils.GetWorkingDir,
		FileReader:      os.ReadFile,
		LookPath:        exec.LookPath,
		IsDirEmpty:      utils.IsDirEmpty,
		CleanDir:        utils.CleanDirectory,
		WriteFile:       os.WriteFile,
		OpenFile:        os.Open,
		RemoveAll:       os.RemoveAll,
		Rename:          os.Rename,
		EnvLoader:       utils.LoadEnvVarsFromFile,
		Stat:            os.Stat,
		Mkdir:           os.MkdirAll,
		ShouldConfigure: shouldConfigure,
		ShouldDevDeploy: shouldDevDeploy,
		DevCmd:          dev.NewDevCmd,
		DeployCmd:       deploy.NewExternalDeployer,
		BuildCmd:        build.NewBuildCmd,
		CommandRunner: func(f *cmdutil.Factory, comm string, envVars []string) (string, error) {
			return command.CommandRunInteractiveWithOutput(f, comm, envVars)
		},
		CommandRunInteractive: func(f *cmdutil.Factory, comm string) error {
			return command.CommandRunInteractive(f, comm)
		},
	}
}

func NewCobraCmd(link *LinkCmd, f *cmdutil.Factory) *cobra.Command {
	info := &LinkInfo{}
	cobraCmd := &cobra.Command{
		Use:           msg.EdgeApplicationsLinkUsage,
		Short:         msg.EdgeApplicationsLinkShortDescription,
		Long:          msg.EdgeApplicationsLinkLongDescription,
		SilenceUsage:  true,
		SilenceErrors: true,
		Example: heredoc.Doc(`
		$ azion link
		$ azion link --help
		$ azion link --name "thisisatest" --preset hexo
		$ azion link --preset astro
		$ azion link --name "thisisatest" --preset eleventy
		`),
		RunE: func(cmd *cobra.Command, args []string) error {
			info.GlobalFlagAll = f.GlobalFlagAll
			return link.run(cmd, info)
		},
	}

	cobraCmd.Flags().StringVar(&info.Name, "name", "", msg.EdgeApplicationsLinkFlagName)
	cobraCmd.Flags().StringVar(&info.Preset, "preset", "", msg.EdgeApplicationsLinkFlagTemplate)
	cobraCmd.Flags().StringVar(&info.packageManager, "package-manager", "", msg.FLAG_PACKAGE_MANAGE)
	cobraCmd.Flags().BoolVar(&info.Auto, "auto", false, msg.LinkFlagAuto)
	cobraCmd.Flags().StringVar(&info.remote, "remote", "", msg.FLAG_REMOTE)
	cobraCmd.Flags().StringVar(&info.projectPath, "config-dir", "azion", msg.FLAGPATHCONF)
	cobraCmd.Flags().BoolVar(&info.Sync, "sync", false, msg.FLAG_SYNC)
	cobraCmd.Flags().BoolVar(&info.Local, "local", false, msg.FLAG_LOCAL)
	cobraCmd.Flags().BoolVar(&info.SkipFramework, "skip-framework-build", false, msg.SkipFrameworkBuild)
	cobraCmd.Flags().BoolVar(&info.AliasEnv, "alias-env", false, msg.AliasEnvFlag)

	return cobraCmd
}

func NewCmd(f *cmdutil.Factory) *cobra.Command {
	return NewCobraCmd(NewLinkCmd(f), f)
}

func (cmd *LinkCmd) run(c *cobra.Command, info *LinkInfo) error {
	logger.Debug("Running link command")

	msgs := []string{}
	nodeManager := node.NewNode()
	err := nodeManager.NodeVer(nodeManager)
	if err != nil {
		return err
	}

	path, err := cmd.GetWorkDir()
	if err != nil {
		logger.Debug("Error while getting working directory", zap.Error(err))
		return err
	}
	info.PathWorkingDir = path

	git := github.NewGithub()

	if len(info.remote) > 0 {
		logger.Debug("flag remote", zap.Any("repository", info.remote))
		urlFull, _ := regexp.MatchString(`^https?://(?:www\.)?(?:github\.com|gitlab\.com)/[\w.-]+/[\w.-]+(\.git)?$`, info.remote)
		if !urlFull {
			info.remote = fmt.Sprintf("https://github.com/%s.git", info.remote)
		}
		nameRepo := git.GetNameRepo(info.remote)
		info.PathWorkingDir = filepath.Join(info.PathWorkingDir, nameRepo)
		options := &gitlib.CloneOptions{}
		err = git.Clone(options, info.remote, filepath.Join(path, nameRepo))
		if err != nil {
			logger.Debug("Error while cloning the repository", zap.Error(err))
			return err
		}
	}

	shouldLink := cmd.ShouldConfigure(info)
	if !shouldLink {
		return nil
	}

	shouldFetchTemplates, cleanConfig := shouldFetch(cmd, info)

	if shouldFetchTemplates {
		// Checks for global --yes flag and that name flag was not sent
		if (info.GlobalFlagAll || info.Auto) && info.Name == "" {
			info.Name = thoth.GenerateName()
		} else {
			// if name was not sent we ask for input, otherwise info.Name already has the value
			if info.Name == "" {
				projName, err := askForInput(msg.LinkProjectQuestion, thoth.GenerateName())
				if err != nil {
					return err
				}
				info.Name = projName
			}
		}

		if info.Preset == "" {
			infoJsonPath := filepath.Join(info.PathWorkingDir, "info.json")
			if fileContent, err := cmd.FileReader(infoJsonPath); err == nil {
				preset := gjson.Get(string(fileContent), "preset")
				if preset.Exists() && preset.String() != "" {
					info.Preset = preset.String()
					// info.json can come from a cloned repository: refuse an
					// invalid preset before it is printed to the terminal.
					if err := vulcanPkg.CheckPreset(info.Preset); err != nil {
						return err
					}
					logger.Debug("Preset loaded from info.json", zap.String("preset", info.Preset))
					logger.FInfoFlags(cmd.Io.Out, fmt.Sprintf(msg.PresetAutoDetected, info.Preset), cmd.F.Format, cmd.F.Out)
					msgs = append(msgs, fmt.Sprintf(msg.PresetAutoDetected, info.Preset))
				}
			}

			if info.Preset == "" {
				err = cmd.selectVulcanMode(info)
				if err != nil {
					return err
				}
			}
		}

		// The preset goes to the bundler through a shell: refuse an invalid one
		// before any file is written.
		if err = vulcanPkg.CheckPreset(info.Preset); err != nil {
			return err
		}

		if cleanConfig {
			if err = checkOnlyAzionFiles(info.projectPath); err != nil {
				return err
			}
			if err = cmd.CleanDir(info.projectPath); err != nil {
				logger.Debug("Error while trying to clean azion directory", zap.Error(err))
				return err
			}
		}

		if err = cmd.createTemplateAzion(info); err != nil {
			return err
		}

		logger.FInfoFlags(cmd.Io.Out, msg.WebAppLinkCmdSuccess, cmd.F.Format, cmd.F.Out)
		msgs = append(msgs, msg.WebAppLinkCmdSuccess)

		//asks if user wants to add files to .gitignore
		gitignore, err := git.CheckGitignore(info.PathWorkingDir)
		if err != nil {
			return msg.ErrorReadingGitignore
		}

		if !gitignore && utils.ConfirmOptIn(info.Auto || info.GlobalFlagAll, msg.AskGitignore) {
			if err := git.WriteGitignore(info.PathWorkingDir); err != nil {
				return msg.ErrorWritingGitignore
			}
			logger.FInfoFlags(cmd.Io.Out, msg.WrittenGitignore, cmd.F.Format, cmd.F.Out)
			msgs = append(msgs, msg.WrittenGitignore)
		}

		//asks if user wants to add GitHub Actions workflow
		workflowExists, err := git.CheckWorkflowFile(info.PathWorkingDir)
		if err != nil {
			return msg.ErrorReadingWorkflow
		}

		if !workflowExists && utils.ConfirmOptIn(info.Auto || info.GlobalFlagAll, msg.AskWorkflow) {
			if err := git.WriteWorkflowFile(info.PathWorkingDir); err != nil {
				return msg.ErrorWritingWorkflow
			}
			logger.FInfoFlags(cmd.Io.Out, msg.WrittenWorkflow, cmd.F.Format, cmd.F.Out)
			msgs = append(msgs, msg.WrittenWorkflow)
		}

		params, err := configBuildParams(info)
		if err != nil {
			return err
		}
		vul := vulcanPkg.For(cmd.F)
		command := vul.Command("", params, cmd.F)
		logger.Debug("Running the following command", zap.Any("Command", command))

		_, err = cmd.CommandRunner(cmd.F, command, []string{})
		if err != nil {
			return err
		}

		if !info.Auto && cmd.ShouldDevDeploy(info, msg.ASKPREBUILD, true) {
			if err := deps(c, cmd, info, msg.AskInstallDepsDev, &msgs); err != nil {
				return err
			}

			logger.Debug("Running build command from link command")
			buildCmd := cmd.BuildCmd(cmd.F)
			err := buildCmd.ExternalRun(&contracts.BuildInfo{Preset: strings.ToLower(info.Preset), AliasEnv: info.AliasEnv}, info.projectPath, &msgs, info.SkipFramework)
			if err != nil {
				logger.Debug("Error while running build command called by link command", zap.Error(err))
				return err
			}
		} else {
			logger.FInfoFlags(cmd.Io.Out, msg.BUILDLATER, cmd.F.Format, cmd.F.Out)
			msgs = append(msgs, msg.BUILDLATER)
		}

		if !info.Auto {
			if cmd.ShouldDevDeploy(info, msg.AskLocalDev, false) {
				if err := deps(c, cmd, info, msg.AskInstallDepsDev, &msgs); err != nil {
					return err
				}

				logger.Debug("Running dev command from link command")
				dev := cmd.DevCmd(cmd.F)
				err = dev.ExternalRun(cmd.F, info.SkipFramework)
				if err != nil {
					logger.Debug("Error while running deploy command called by link command", zap.Error(err))
					return err
				}
			} else {
				logger.FInfoFlags(cmd.Io.Out, msg.LinkDevCommand, cmd.F.Format, cmd.F.Out)
				msgs = append(msgs, msg.LinkDevCommand)
			}

			if cmd.ShouldDevDeploy(info, msg.AskDeploy, false) {
				if err := deps(c, cmd, info, msg.AskInstallDepsDeploy, &msgs); err != nil {
					return err
				}

				logger.Debug("Running deploy command from link command")
				deploy := cmd.DeployCmd(cmd.F)
				err = deploy.ExternalRun(cmd.F, info.projectPath, info.Sync, info.Local, info.SkipFramework, info.AliasEnv)
				if err != nil {
					logger.Debug("Error while running deploy command called by link command", zap.Error(err))
					return err
				}
			} else {
				logger.FInfoFlags(cmd.Io.Out, msg.LinkDeployCommand, cmd.F.Format, cmd.F.Out)
				msgs = append(msgs, msg.LinkDeployCommand)
				logger.FInfoFlags(cmd.Io.Out, fmt.Sprintf(msg.EdgeApplicationsLinkSuccessful, info.Name), cmd.F.Format, cmd.F.Out)
				msgs = append(msgs, fmt.Sprintf(msg.EdgeApplicationsLinkSuccessful, info.Name))
			}
		}

	}

	initOut := output.SliceOutput{
		GeneralOutput: output.GeneralOutput{
			Out:   cmd.F.IOStreams.Out,
			Flags: cmd.F.Flags,
		},
		Messages: msgs,
	}

	return output.Print(&initOut)
}

func deps(c *cobra.Command, cmd *LinkCmd, info *LinkInfo, m string, msgs *[]string) error {
	if !c.Flags().Changed("package-manager") {
		if !cmd.ShouldDevDeploy(info, m, true) {
			return nil
		}

		pathWorkDir, err := cmd.GetWorkDir()
		if err != nil {
			return err
		}

		info.packageManager = node.DetectPackageManager(pathWorkDir)
	}

	logger.FInfoFlags(cmd.Io.Out, msg.InstallDeps, cmd.F.Format, cmd.F.Out)
	*msgs = append(*msgs, msg.InstallDeps)

	if err := depsInstall(cmd, info.packageManager); err != nil {
		logger.Debug("Error while installing project dependencies", zap.Error(err))
		return msg.ErrorDeps
	}

	return nil
}

// configBuildParams returns the bundler parameters that generate the config
// for the linked project. The preset can come from the info.json of a cloned
// repository, so anything but a preset name is refused.
func configBuildParams(info *LinkInfo) (string, error) {
	params := "build"
	if len(info.Preset) > 0 {
		presetArg, err := vulcanPkg.PresetArg(info.Preset)
		if err != nil {
			return "", err
		}
		params += presetArg + " --only-generate-config"
	}
	if info.AliasEnv {
		params += " --alias-env"
	}
	return params, nil
}
