// Package main is the entrypoint of the gomtg application.
package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/asphaltbuffet/gomtg/cmd"
)

func main() {
	// The first Ctrl-C lets the command clean up; a second one ends it at once.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	context.AfterFunc(ctx, stop)

	err := cmd.Execute(ctx)
	stop()

	if err != nil {
		os.Exit(1)
	}
}
