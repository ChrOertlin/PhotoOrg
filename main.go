package main

import (
	"fmt"
	"log"

	"pio/cli"
	"pio/fileio"
)

func main() {
	args, err := cli.ParseArgs()
	if err != nil {
		log.Fatal(err)
	}
	files, err := fileio.GetPhotoFiles(args.SourceDir)
	fmt.Printf("files %s", files)
	if err != nil {
		log.Fatal(err)
	}
}
