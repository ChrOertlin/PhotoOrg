package main

import (
	"fmt"
	"log"

	"pio/cli"
	"pio/exif"
	"pio/fileio"
)

func main() {
	args, err := cli.ParseArgs()
	if err != nil {
		log.Fatal(err)
	}

	files, err := fileio.GetPhotoFiles(args.SourceDir)
	if err != nil {
		log.Fatal(err)
	}

	for _, file := range files {
		date, err := exif.GetCreateDate(file)
		if err != nil {
			fmt.Println("skip:", file, err)
			continue
		}

		folder := exif.ToFolderDate(date)

		err = fileio.MoveFile(file, args.TargetDir, folder)
		if err != nil {
			fmt.Println("move failed:", file, err)
		}
	}
}
