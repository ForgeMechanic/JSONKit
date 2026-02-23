package main

import (
	"errors"
	"fmt"
	"os"

	"github.com/forgemechanic/jsonkit/cmd/jsonkit/commands"
	"github.com/forgemechanic/jsonkit/cmd/jsonkit/internal/cli"
)

func main() {
	if err := commands.Execute(); err != nil {
		var exitErr *cli.ExitError
		if errors.As(err, &exitErr) {
			os.Exit(exitErr.Code)
		}
		fmt.Fprintf(os.Stderr, "jsonkit: %v\n", err)
		os.Exit(1)
	}
}
