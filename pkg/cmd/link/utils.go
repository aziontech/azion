package link

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/AlecAivazis/survey/v2"
	msg "github.com/aziontech/azion-cli/messages/init"
	msgLink "github.com/aziontech/azion-cli/messages/link"
	"github.com/aziontech/azion-cli/pkg/logger"
	vulcanPkg "github.com/aziontech/azion-cli/pkg/vulcan"
	helpers "github.com/aziontech/azion-cli/utils"
	"go.uber.org/zap"
)

func shouldConfigure(info *LinkInfo) bool {
	if info.Auto {
		return true
	}
	msg := fmt.Sprintf("Do you want to link %s to Azion? (y/N)", info.PathWorkingDir)
	return helpers.Confirm(info.GlobalFlagAll, msg, false)
}

func shouldDevDeploy(info *LinkInfo, msg string, defaultYes bool) bool {
	return helpers.Confirm(info.GlobalFlagAll, msg, defaultYes)
}

// shouldFetch reports whether the project is to be configured and whether the
// existing configuration directory is to be cleaned first. It removes nothing:
// the caller cleans the directory once the new configuration is known to be
// valid, so a refused value does not leave the project without either.
func shouldFetch(cmd *LinkCmd, info *LinkInfo) (shouldFetchTemplates, cleanConfig bool) {
	if empty, _ := cmd.IsDirEmpty(info.projectPath); empty {
		return true, false
	}
	if info.GlobalFlagAll || info.Auto {
		return true, true
	}
	return helpers.Confirm(info.GlobalFlagAll, "This project was already configured. Do you want to override the previous configuration? (y/N)", false), false
}

// checkOnlyAzionFiles fails when dir holds anything but the files the CLI
// writes to the configuration directory. The directory is removed with all it
// holds before it is written again, and --config-dir can point to one that
// also keeps files of the project.
//
// A dir that is a symbolic link is not read: cleaning it removes the link and
// leaves its target as it is, so there is nothing to protect, and reading it
// would put the name of a file from outside the project in the error.
func checkOnlyAzionFiles(dir string) error {
	info, err := os.Lstat(dir)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}
	if info.Mode()&os.ModeSymlink != 0 {
		return nil
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}
	for _, entry := range entries {
		switch entry.Name() {
		case "azion.json", "args.json", "files.json":
			if !entry.IsDir() {
				continue
			}
		}
		return fmt.Errorf(msgLink.ErrorConfigDirNotOnlyAzion.Error(), dir, entry.Name())
	}
	return nil
}

func askForInput(msg string, defaultIn string) (string, error) {
	var userInput string
	prompt := &survey.Input{
		Message: msg,
		Default: defaultIn,
	}

	// Prompt the user for input
	err := survey.AskOne(prompt, &userInput, survey.WithKeepFilter(true), survey.WithStdio(os.Stdin, os.Stderr, os.Stdout))
	if err != nil {
		return "", err
	}
	return userInput, nil
}

func (cmd *LinkCmd) selectVulcanMode(info *LinkInfo) error {
	if info.Preset == "nextjs" {
		return nil
	}

	// checking is vulcan major is correct
	vulcanVer, err := cmd.CommandRunner(cmd.F, "npm show @aziontech/bundler version", []string{})
	if err != nil {
		return err
	}

	vul := vulcanPkg.For(cmd.F)
	err = vul.CheckVulcanMajor(vulcanVer, cmd.F, vul)
	if err != nil {
		return err
	}
	logger.FInfo(cmd.Io.Out, msg.InitGettingTemplates)

	command := vul.Command("--loglevel=error --no-update-notifier", "presets ls", cmd.F)
	output, err := cmd.CommandRunner(cmd.F, command, []string{"CLEAN_OUTPUT_MODE=true"})
	if err != nil {
		return err
	}

	// The list that comes from bundler has a blank line that we should remove.
	outputInline := strings.Split(output, "\n")
	listPresets := outputInline[:len(outputInline)-1]

	prompt := &survey.Select{
		Message:  "Choose a preset:",
		Options:  listPresets,
		PageSize: len(listPresets),
	}

	var answer string
	err = survey.AskOne(prompt, &answer)
	if err != nil {
		return err
	}

	info.Preset = answer

	return nil
}

func depsInstall(cmd *LinkCmd, packageManager string) error {
	command := fmt.Sprintf("%s install", packageManager)
	err := cmd.CommandRunInteractive(cmd.F, command)
	if err != nil {
		logger.Debug("Error while running command with simultaneous output", zap.Error(err))
		return msg.ErrorDeps
	}

	return nil
}
