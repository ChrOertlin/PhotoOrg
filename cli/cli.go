package cli

import (
	"context"
	"log"
	"os"

	"github.com/urfave/cli/v3"
)

type Args struct {
	SourceDir string
	TargetDir string
}

func ParseArgs() (Args, error) {
	var sourceDir string
	var targetDir string

	cmd := &cli.Command{
		Arguments: []cli.Argument{
			&cli.StringArg{
				Name:        "sourceDir",
				Destination: &sourceDir,
			},
			&cli.StringArg{
				Name:        "targetDir",
				Destination: &targetDir,
			},
		},
		Action: func(ctx context.Context, cmd *cli.Command) error {
			return nil
		},
	}
	if err := cmd.Run(context.Background(), os.Args); err != nil {
		log.Fatal(err)
		return Args{}, err
	}
	return Args{
		SourceDir: sourceDir,
		TargetDir: targetDir,
	}, nil
}
