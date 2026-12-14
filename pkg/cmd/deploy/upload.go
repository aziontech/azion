package deploy

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	msg "github.com/aziontech/azion-cli/messages/deploy"
	"github.com/aziontech/azion-cli/pkg/api/s3"
	"github.com/aziontech/azion-cli/pkg/cmdutil"
	"github.com/aziontech/azion-cli/pkg/contracts"
	"github.com/aziontech/azion-cli/pkg/logger"
	"github.com/aziontech/azion-cli/pkg/token"
	"github.com/aziontech/azion-cli/pkg/workers"
	"github.com/schollz/progressbar/v3"
	"github.com/zRedShift/mimemagic"
	"go.uber.org/zap"
)

var (
	Retries int64
)

// isGitMetadata reports whether path is a ".git" entry: the repository
// directory, or the ".git" file a worktree or submodule uses to point at it.
// The name is matched exactly, so ".github" and ".gitignore" are kept.
func isGitMetadata(path string) bool {
	return filepath.Base(path) == ".git"
}

// FileInfo represents a file's metadata without the file handle
type FileInfo struct {
	Path         string
	AbsolutePath string
	MimeType     string
	Size         int64
}

// CollectFileInfos walks the directory and collects file metadata without opening files
func CollectFileInfos(pathStatic string, cmd *DeployCmd) ([]FileInfo, error) {
	var fileInfos []FileInfo

	if err := cmd.FilepathWalk(pathStatic, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// Handle symlinks and resolve actual path type
		resolvedInfo, statErr := os.Stat(path)
		if statErr != nil {
			logger.Debug("Error resolving path", zap.String("path", path), zap.Error(statErr))
			return statErr
		}

		// Skip directories like node_modules
		if resolvedInfo.IsDir() && strings.Contains(path, "node_modules") {
			logger.Debug("Skipping directory: " + path)
			return filepath.SkipDir
		}

		// Never ship the git metadata: it holds the project's history, remotes
		// and possibly credentials, none of which the workload serves.
		if isGitMetadata(path) {
			logger.Debug("Skipping git metadata: " + path)
			// Use the walked entry, not the resolved one: SkipDir on a symlink
			// (a non-directory to Walk) would skip the rest of its parent.
			if info.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}

		// Process files only
		if !resolvedInfo.IsDir() {
			fileString := strings.TrimPrefix(path, pathStatic)
			mimeType, err := mimemagic.MatchFilePath(path, -1)
			if err != nil {
				logger.Debug("Error while matching file path", zap.Error(err))
				return err
			}

			fileInfos = append(fileInfos, FileInfo{
				Path:         fileString,
				AbsolutePath: path,
				MimeType:     mimeType.MediaType(),
				Size:         resolvedInfo.Size(),
			})
		}

		return nil
	}); err != nil {
		logger.Debug("Error while reading files", zap.Error(err))
		return nil, err
	}

	return fileInfos, nil
}

// ReadAllFiles is kept for backward compatibility but now processes files in batches
func ReadAllFiles(pathStatic string, cmd *DeployCmd) ([]contracts.FileOps, error) {
	var listFiles []contracts.FileOps

	if err := cmd.FilepathWalk(pathStatic, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// Handle symlinks and resolve actual path type
		resolvedInfo, statErr := os.Stat(path)
		if statErr != nil {
			logger.Debug("Error resolving path", zap.String("path", path), zap.Error(statErr))
			return statErr
		}

		// Process files
		if !resolvedInfo.IsDir() {
			fileContent, err := cmd.Open(path)
			if err != nil {
				logger.Debug("Error while trying to read file <"+path+"> about to be uploaded", zap.Error(err))
				return err
			}

			fileString := strings.TrimPrefix(path, pathStatic)
			mimeType, err := mimemagic.MatchFilePath(path, -1)
			if err != nil {
				logger.Debug("Error while matching file path", zap.Error(err))
				return err
			}

			fileOptions := contracts.FileOps{
				Path:        fileString,
				MimeType:    mimeType.MediaType(),
				FileContent: fileContent,
			}

			listFiles = append(listFiles, fileOptions)
		}

		return nil
	}); err != nil {
		logger.Debug("Error while reading files", zap.Error(err))
		return nil, err
	}

	return listFiles, nil
}

func uploadFiles(f *cmdutil.Factory, conf *contracts.AzionApplicationOptions, msgs *[]string, pathStatic, bucket string, cmd *DeployCmd, settings token.Settings) error {
	cfg, err := s3.New(settings.S3AccessKey, settings.S3SecretKey)
	if err != nil {
		return errors.New(msg.ErrorUnableSDKConfig + err.Error())
	}

	logger.FInfoFlags(cmd.F.IOStreams.Out, msg.UploadStart, f.Format, f.Out)
	*msgs = append(*msgs, msg.UploadStart)

	// Collect file information without opening files (avoids "too many open files" error)
	fileInfos, err := CollectFileInfos(pathStatic, cmd)
	if err != nil {
		return err
	}

	// Create zip files in batches, opening and closing files as needed
	createdZipPaths, err := CreateZipsFromFileInfos(fileInfos)
	if err != nil {
		return err
	}

	defer func() {
		if cleanupErr := CleanupZipFiles(); cleanupErr != nil {
			logger.Debug("Failed to cleanup temporary zip files", zap.Error(cleanupErr))
		}
	}()

	// Open the created zip files
	listZip := make([]contracts.FileOps, 0, len(createdZipPaths))
	tempDir := os.TempDir()
	for _, zipPath := range createdZipPaths {
		f, err := os.Open(zipPath)
		if err != nil {
			logger.Debug("Error opening ZIP "+zipPath, zap.Error(err))
			continue
		}

		fileString := strings.TrimPrefix(zipPath, tempDir)
		fileOptions := contracts.FileOps{
			Path:        fileString,
			FileContent: f,
		}
		listZip = append(listZip, fileOptions)
	}

	numFiles := len(listZip)

	noOfWorkers := workers.CalculateOptimal(cmd.Workers)
	logger.Debug("Using workers for upload", zap.Int("worker_count", noOfWorkers))

	var currentFile int64
	results := make(chan error, noOfWorkers)
	Jobs := make(chan contracts.FileOps, numFiles)

	// Create worker goroutines
	for i := 1; i <= noOfWorkers; i++ {
		go Worker(Jobs, results, &currentFile, cfg, bucket, conf.Prefix)
	}

	bar := progressbar.NewOptions(
		numFiles,
		progressbar.OptionSetDescription("Uploading files"),
		progressbar.OptionShowCount(),
		progressbar.OptionSetWriter(cmd.F.IOStreams.Out),
		progressbar.OptionClearOnFinish(),
	)

	if f.Silent {
		bar = nil
	}

	for _, f := range listZip {
		Jobs <- f
	}

	close(Jobs)

	// Check for errors from workers
	for a := 1; a <= numFiles; a++ {
		result := <-results
		if result != nil {
			return result
		}

		if bar != nil {
			err := bar.Set(int(currentFile))
			if err != nil {
				return err
			}
		}
	}

	// All jobs are processed, no more values will be sent on results:
	close(results)
	logger.FInfoFlags(cmd.F.IOStreams.Out, msg.UploadSuccessful, f.Format, f.Out)
	*msgs = append(*msgs, msg.UploadSuccessful)

	return nil
}

// worker reads the range of jobs and uploads the file, if there is an error during upload, we returning it through the results channel
func Worker(jobs <-chan contracts.FileOps, results chan<- error, currentFile *int64, clientUpload aws.Config, bucket, prefix string) {
	for job := range jobs {
		// Once ENG-27343 is completed, we might be able to remove this piece of code
		fileInfo, err := job.FileContent.Stat()
		if err != nil {
			logger.Debug("Error while worker tried to read file stats", zap.Error(err))
			results <- err
			return
		}

		// Check if the file size is zero
		if fileInfo.Size() == 0 {
			logger.Debug("\nSkipping upload of empty file: " + job.Path)
			results <- nil
			atomic.AddInt64(currentFile, 1)
			return
		}

		if err := s3.UploadFile(context.Background(), clientUpload, &job, bucket, prefix); err != nil {
			logger.Debug("Error while worker tried to upload file: <"+job.Path+"> to storage api", zap.Error(err))
			for Retries < 20 {
				atomic.AddInt64(&Retries, 1)

				time.Sleep(time.Second * time.Duration(Retries))

				_, err := job.FileContent.Seek(0, 0)
				if err != nil {
					logger.Debug("An error occurred while seeking fileContent", zap.Error(err))
					break
				}

				logger.Debug("Retrying to upload the following file: <"+job.Path+"> to storage api", zap.Error(err))
				err = s3.UploadFile(context.Background(), clientUpload, &job, bucket, prefix)
				if err != nil {
					continue
				}
				break
			}

			if Retries >= 20 {
				logger.Debug("There have been 20 retries already, quitting upload")
				results <- err
				return
			}
		}

		atomic.AddInt64(currentFile, 1)
		results <- nil
	}
}
