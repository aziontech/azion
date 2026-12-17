package publish

// Used only by the v6 command tree: v3 and v4 resources have no build step.
var (
	Usage            = "publish <subcommand> [flags]"
	ShortDescription = "Publishes a resource by building its draft version"
	LongDescription  = `Publishes a resource by building its draft version.

In API v6, creating or updating a resource saves a draft version, which is not used until it is built.
This command runs that build and waits for it: queued, then building, then ready. Once ready, the version can be used.
It is named publish, not build, because 'azion build' builds your local project.`
	FlagHelp = "Displays more information about the publish command"

	// Shared by every publish subcommand.
	FlagVersionID = "Version to build. Defaults to the resource's current version"
	FlagTimeout   = "How long to wait for the build, for example 90s or 5m"

	// Progress, written while the build runs.
	OutputBuildStarted  = "Building %s %d version %s (draft): this is what publishing does\n"
	OutputBuildRunning  = "%s %d version %s is already %s, waiting for its build to finish\n"
	OutputBuildProgress = "%s %d version %s: %s -> %s (%s)\n"

	// Results.
	OutputPublished        = "%s %d was published: version %s was built and is ready (%s)"
	OutputAlreadyPublished = "%s %d version %s is already ready: nothing to build"
)
