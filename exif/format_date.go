package exif

import "strings"

func ToFolderDate(exifDate string) string {
	// split "2026:04:30 16:03:09"
	parts := strings.Split(exifDate, " ")
	date := strings.ReplaceAll(parts[0], ":", "_")
	return date
}
