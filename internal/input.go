package internal

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/urfave/cli/v3"
)

type ParsedArgs struct {
	URLs    []string
	Workers int
	Timeout time.Duration
}

func ParseArgs(cmd *cli.Command) (ParsedArgs, error) {
	path := cmd.String("file")
	hasPath := path != ""
	hasArgs := cmd.NArg() > 0
	args := ParsedArgs{}
	args.Workers = cmd.Int("workers")
	args.Timeout = cmd.Duration("timeout")

	if hasPath && hasArgs {
		return args, errors.New("cannot use positional URLs and --file together")
	}
	if !hasPath && !hasArgs {
		return args, cli.ShowRootCommandHelp(cmd)
	}

	if hasPath {
		data, err := os.ReadFile(path)
		if err != nil {
			return args, fmt.Errorf("failed to read file %q\n%w", path, err)
		}
		lines := strings.Split(string(data), "\n")
		urls := make([]string, 0, len(lines))

		for _, line := range lines {
			line = strings.TrimSpace(line)
			if line == "" {
				continue
			}
			urls = append(urls, line)
		}

		if len(urls) == 0 {
			return args, fmt.Errorf("file %q does not contain any URLs", path)
		}
		args.URLs = urls
		return args, nil
	}
	args.URLs = cmd.Args().Slice()
	return args, nil
}
