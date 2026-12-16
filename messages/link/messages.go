package link

// Used by both the v3 and the v4 command trees.
const (
	FLAG_PACKAGE_MANAGE = "Specify the package manager to use (e.g., npm, yarn, pnpm)"
	FLAG_SYNC           = "Synchronizes the local azion.json file with remote resources. Use this flag when deploying your project from this command"
	FLAG_LOCAL          = "Runs the entire build and deploy process locally. Use this flag when deploying your project from this command"
	//link cmd
	EdgeApplicationsLinkUsage            = "link [flags]"
	EdgeApplicationsLinkShortDescription = "Creates configuration used to build and deploy applications on Azion"
	EdgeApplicationsLinkLongDescription  = "Defines primary parameters based on a given name and application preset to link a Project to an Azion Application.\nIt can also add the folders the Azion CLI generates to .gitignore and create a GitHub Actions workflow at .github/workflows/azion-deploy.yml. It only does so when you answer yes to the questions, which default to no"
	EdgeApplicationsLinkFlagName         = "The Application's name"
	EdgeApplicationsLinkFlagTemplate     = "The Application's template"
	WebAppLinkCmdSuccess                 = "Project successfully configured\n"
	LinkProjectQuestion                  = "(Hit enter to accept the suggested name in parenthesis) Your application's name: "
	EdgeApplicationsLinkSuccessful       = "Your application %s was linked successfully\n"
	InstallDeps                          = "Installing application dependencies\n"
	LinkDevCommand                       = "If you want to start a local development server later, run 'azion dev'\n"
	LinkDeployCommand                    = "If you want to deploy your application later, run 'azion deploy'\n"
	LinkFlagAuto                         = "If sent, the entire flow of the command will be run without interruptions. Each question takes its default answer, so .gitignore is not changed and no GitHub Actions workflow is created"
	AskDeploy                            = "Do you want to deploy your project? (y/N)"
	AskInstallDepsDev                    = "Do you want to install project dependencies? This may be required to start local development server (Y/n)"
	AskInstallDepsDeploy                 = "Do you want to install project dependencies? This may be required to deploy your project (Y/n)"
	AskLocalDev                          = "Do you want to start a local development server? (y/N)"
	AskGitignore                         = "Azion CLI creates some files during the build process for internal use. Would you like to add these to your .gitignore file? (y/N)"
	WrittenGitignore                     = "Sucessfully written to your .gitignore file\n"
	AskWorkflow                          = "Would you like to add a GitHub Actions workflow for automated deployment? (y/N)"
	WrittenWorkflow                      = "Successfully created GitHub Actions workflow file at .github/workflows/azion-deploy.yml\n"
	AliasEnvFlag                         = "If sent, the --alias-env option is forwarded to Bundler during the build phase"
	FLAG_REMOTE                          = "Clones a remote repository to be linked to an Azion Application"
	FLAGPATHCONF                         = "Relative path to where your custom azion.json and args.json files are stored"
)

// Used only by the v4 command tree.
const (
	// LinkPresetsHint and FlagPreset name 'azion list presets', a command the
	// v3 tree does not offer, so v3 keeps EdgeApplicationsLinkFlagTemplate.
	LinkPresetsHint    = "\nThe presets in the examples are not the full list: run 'azion list presets' to see every preset --preset accepts"
	FlagPreset         = "The preset to use (e.g., astro, or html for a static site). Run 'azion list presets' to see every available preset"
	SkipFrameworkBuild = "Indicates whether to bypass the framework build phase before executing 'azion build'"
	PresetAutoDetected = "Preset '%s' automatically detected from info.json\n"
	ASKPREBUILD        = "Do you allow Azion to build your project in order to generate configuration files? (Y/n)"
	BUILDLATER         = "Please, remember to run azion build --preset [preset-name], in order to generate the necessary configuration files\n"
)
