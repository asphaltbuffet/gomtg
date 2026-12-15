// Package main is the entrypoint of the gomtg application.
package main

import (
	"context"
	"os"

	"github.com/asphaltbuffet/gomtg/cmd"
)

func main() {
	ctx := context.Background()

	if err := cmd.Execute(ctx); err != nil {
		os.Exit(1)
	}
}
