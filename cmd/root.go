package cmd

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/DasKaroWow/urlcheck/internal"
	"github.com/urfave/cli/v3"
)

var RootCMD = &cli.Command{
	Name:      "urlcheck",
	Usage:     "check URLs concurrently",
	ArgsUsage: "[url ...]",
	Flags: []cli.Flag{
		&cli.StringFlag{
			Name:  "file",
			Usage: "read URLs from file (mutually exclusive with positional URL arguments)",
		},
		&cli.IntFlag{
			Name:    "workers",
			Usage:   "number of concurrent URL checks",
			Value:   10,
			Aliases: []string{"w"},
			Validator: func(value int) error {
				if value <= 0 {
					return errors.New("workers must be greater than 0")
				}
				return nil
			},
			ValidateDefaults: true,
		},
		&cli.DurationFlag{
			Name:    "timeout",
			Usage:   "timeout for a single request",
			Value:   5 * time.Second,
			Aliases: []string{"t"},
			Validator: func(value time.Duration) error {
				if value <= 0 {
					return errors.New("timeout must be greater than 0")
				}
				return nil
			},
			ValidateDefaults: true,
		},
	},
	HideHelpCommand: true,
	Action: func(ctx context.Context, cmd *cli.Command) error {
		args, err := internal.ParseArgs(cmd)
		if err != nil {
			return err
		}
		client := internal.SetupClient(args.Timeout)
		results := internal.BeginProcess(client, args)
		for result := range results {
			output := internal.FormatResult(result)
			fmt.Print(output)
		}

		return nil
	},
}
