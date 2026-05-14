package pio

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func GetPhotoFiles(sourceDir string) ([]string, error) {
	var files []string
	err := filepath.Walk(sourceDir, func(path string, info os.FileInfo, err error) error {
		if !info.IsDir() && strings.EqualFold(filepath.Ext(info.Name()), ".NEF") {
			fmt.Printf("Found the following photo: %s", info.Name())
			files = append(files, path)
		}
		return nil
	})
	return files, err
}
