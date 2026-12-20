package finder

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"

	"github.com/raulviigipuu/dupl/internal/logx"
)

// Find recursively walks through the directory tree starting at rootDirectoryPath
// and returns a DuplicateFilesMap grouping regular files by name and size.
func Find(rootDirectoryPath string) (DuplicateFilesMap, error) {
	info, err := os.Stat(rootDirectoryPath)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("path is not a directory: %s", rootDirectoryPath)
	}

	duplicateFilesMap := make(DuplicateFilesMap)
	if err := checkDirectory(rootDirectoryPath, duplicateFilesMap, true); err != nil {
		return nil, err
	}

	for key := range duplicateFilesMap {
		slices.Sort(duplicateFilesMap[key])
	}

	return duplicateFilesMap, nil
}

// checkDirectory visits regular files in currentPath and updates duplicateFilesMap.
// Errors on unreadable subdirectories or entries are logged and skipped instead of
// aborting the entire scan; errors on the root directory itself are returned.
func checkDirectory(currentPath string, duplicateFilesMap DuplicateFilesMap, isRoot bool) error {
	entries, err := os.ReadDir(currentPath)
	if err != nil {
		if isRoot {
			return err
		}
		logx.Error(fmt.Sprintf("Skipping unreadable directory %s: %v", currentPath, err))
		return nil
	}

	for _, entry := range entries {
		fullPath := filepath.Join(currentPath, entry.Name())

		if entry.IsDir() {
			_ = checkDirectory(fullPath, duplicateFilesMap, false)
			continue
		}

		// Skip symlinks and other non-regular files.
		if !entry.Type().IsRegular() {
			continue
		}

		info, err := entry.Info()
		if err != nil {
			logx.Error(fmt.Sprintf("Skipping unreadable file %s: %v", fullPath, err))
			continue
		}

		fileData := FileData{
			Name: info.Name(),
			Size: info.Size(),
		}
		duplicateFilesMap[fileData] = append(duplicateFilesMap[fileData], fullPath)
	}

	return nil
}
