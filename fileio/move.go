package fileio

import (
	"os"
	"path/filepath"
)

func MoveFile(src, targetRoot, dateFolder string) error {
	destDir := filepath.Join(targetRoot, dateFolder)

	err := os.MkdirAll(destDir, 0o755)
	if err != nil {
		return err
	}

	destPath := filepath.Join(destDir, filepath.Base(src))

	return os.Rename(src, destPath)
}
