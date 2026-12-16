package link

import "errors"

// Used by both the v3 and the v4 command trees.
var (
	ErrorDeps                  = errors.New("Failed to install project dependencies")
	ErrorConfigDirNotOnlyAzion = errors.New("The configuration directory %q was not cleaned because it holds %q, which is not a file written by the Azion CLI. Move it out of the directory, or inform another directory with --config-dir, and try again")
	ErrorReadingGitignore      = errors.New("Failed to read your .gitignore file")
	ErrorWritingGitignore      = errors.New("Failed to write to your .gitignore file")
	ErrorReadingWorkflow       = errors.New("Failed to check for GitHub Actions workflow file")
	ErrorWritingWorkflow       = errors.New("Failed to write GitHub Actions workflow file")
)
