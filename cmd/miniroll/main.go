package main

import (
	"fmt"
	"os"

	"miniroll/internal/cli"
)

func main() {

	if err := cli.Run(os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "❌", err)

		os.Exit(1)
	}
}
