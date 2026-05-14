package exif

import (
	"os/exec"
	"strings"
)

func GetCreateDate(path string) (string, error) {
	cmd := exec.Command("exiftool", "-CreateDate", "-s3", path)

	out, err := cmd.Output()
	if err != nil {
		return "", err
	}

	return strings.TrimSpace(string(out)), nil
}
