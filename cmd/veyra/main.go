// Command veyra is the CLI entry point for the Veyra engine.
package main

import (
	"context"
	"fmt"
	"os"

	"github.com/cryskram/veyra/internal/app"
)

func main() {
	err := app.Run(context.Background(), os.Args[1:], app.RunOptions{
		Stdout: os.Stdout,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "veyra: %v\n", err)
		os.Exit(1)
	}
}
