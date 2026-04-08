package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"

	"github.com/DasKaroWow/urlcheck/cmd"
)

func main() {
	Test()
	os.Exit(0)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	err := cmd.RootCMD.Run(ctx, os.Args)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
