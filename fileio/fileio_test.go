package fileio

import (
	"os"
	"path/filepath"
	"testing"
)

func TestGetPhotoFiles(testSuite *testing.T) {
	tmpDir := testSuite.TempDir()

	testFiles := []string{
		"image.NEF",
		"some.txt",
		"notAnImage.bla",
	}

	for _, name := range testFiles {
		path := filepath.Join(tmpDir, name)
		err := os.WriteFile(path, []byte("test content"), 0o644)
		if err != nil {
			testSuite.Fatalf("Could not create file %s, %v", name, err)
		}
	}

	files, err := GetPhotoFiles(tmpDir)
	if err != nil {
		testSuite.Fatalf("GetPhotoFiles failed: %v", err)
	}

	expected := map[string]bool{
		filepath.Join(tmpDir, "image.NEF"): true,
	}

	for _, file := range files {
		if !expected[file] {
			testSuite.Errorf("Unexpected file returned %s", file)
		}
	}
}
