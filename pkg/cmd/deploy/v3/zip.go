package deploy

import (
	"archive/zip"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	msg "github.com/aziontech/azion-cli/messages/deploy"
	"github.com/aziontech/azion-cli/pkg/contracts"
	"github.com/aziontech/azion-cli/pkg/logger"
	"go.uber.org/zap"
)

// CreateZipsInBatches splits files into batches of up to 1MB, writes one ZIP
// per batch keeping the directory structure, and returns the paths it wrote.
// Only these paths belong to this run: the temp directory may still hold
// batch ZIPs from an earlier, larger run or from another project.
func CreateZipsInBatches(files []contracts.FileOps) ([]string, error) {
	const maxBatchSize = 1 * 1024 * 1024 // 1MB em bytes
	var currentBatch []contracts.FileOps
	var currentSize int64 = 0
	var createdZips []string
	tempDir := os.TempDir()

	batchNumber := 1

	for _, fileOp := range files {
		info, err := fileOp.FileContent.Stat()
		if err != nil {
			return createdZips, fmt.Errorf("error getting info from file %s: %v", fileOp.Path, err)
		}
		fileSize := info.Size()

		// Check if adding this file exceeds the maximum batch size
		if currentSize+fileSize > maxBatchSize && len(currentBatch) > 0 {
			// Create ZIP for the current batch
			zipPath, err := createZip(currentBatch, tempDir, batchNumber)
			if err != nil {
				return createdZips, err
			}
			createdZips = append(createdZips, zipPath)

			batchNumber++

			// reset batch
			currentBatch = []contracts.FileOps{}
			currentSize = 0
		}

		// Add the file to the current batch
		currentBatch = append(currentBatch, fileOp)
		currentSize += fileSize
	}

	// Create ZIP for any remaining files
	if len(currentBatch) > 0 {
		zipPath, err := createZip(currentBatch, tempDir, batchNumber)
		if err != nil {
			return createdZips, err
		}
		createdZips = append(createdZips, zipPath)
	}

	return createdZips, nil
}

// createZip Helper function to create a ZIP file from a batch of FileOps while maintaining the directory structure
func createZip(batch []contracts.FileOps, destDir string, batchNumber int) (string, error) {
	zipFileName := fmt.Sprintf("batch_%d.zip", batchNumber)
	zipFilePath := filepath.Join(destDir, zipFileName)

	zipFile, err := os.Create(zipFilePath)
	if err != nil {
		return "", fmt.Errorf(msg.ErrorCreateZip, zipFilePath, err)
	}
	defer zipFile.Close()

	zipWriter := zip.NewWriter(zipFile)
	defer zipWriter.Close()

	for _, fileOp := range batch {
		relPath, err := filepath.Rel(destDir, fileOp.Path)
		if err != nil {
			return "", fmt.Errorf(msg.ErrorRelPath, fileOp.Path, err)
		}

		// Replace directory separators for ZIP compatibility
		zipPath := filepath.ToSlash(relPath)

		// Add a file to the ZIP with the relative path
		writer, err := zipWriter.Create(zipPath)
		if err != nil {
			return "", fmt.Errorf(msg.ErrorCreateZip, zipPath, err)
		}

		if _, err := fileOp.FileContent.Seek(0, io.SeekStart); err != nil {
			return "", fmt.Errorf(msg.ErrorResetPointFile, fileOp.Path, err)
		}

		_, err = io.Copy(writer, fileOp.FileContent)
		if err != nil {
			return "", fmt.Errorf(msg.ErrorCopyContentFile, fileOp.Path, err)
		}
	}

	logger.Debug("Create ZIP file", zap.String("path", zipFilePath), zap.Int("batch", len(batch)))
	return zipFilePath, nil
}

// ReadZip opens the ZIP files at zipPaths, the ones CreateZipsInBatches wrote
// in this run, and returns them as contracts.FileOps ready to upload. Any
// other batch ZIP lying in the temp directory is left out.
func ReadZip(zipPaths []string) ([]contracts.FileOps, error) {
	listZIP := make([]contracts.FileOps, 0, len(zipPaths))
	tempDir := os.TempDir()

	for _, pathZIP := range zipPaths {
		logger.Debug("Processing ZIP file " + pathZIP)

		f, err := os.Open(pathZIP)
		if err != nil {
			logger.Debug("Error opening ZIP "+pathZIP, zap.Error(err))
			continue
		}

		listZIP = append(listZIP, contracts.FileOps{
			Path:        strings.TrimPrefix(pathZIP, tempDir),
			FileContent: f,
		})
	}

	return listZIP, nil
}

// removeZips closes the opened ZIPs and deletes the files this run wrote, so
// copies of the project do not linger in the shared temp directory.
func removeZips(opened []contracts.FileOps, zipPaths []string) {
	for _, z := range opened {
		if z.FileContent != nil {
			z.FileContent.Close()
		}
	}
	for _, p := range zipPaths {
		if err := os.Remove(p); err != nil && !os.IsNotExist(err) {
			logger.Debug("Error removing ZIP file", zap.String("path", p), zap.Error(err))
		}
	}
}
