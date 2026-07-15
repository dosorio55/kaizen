package main

import (
	"context"
	"fmt"
	"os"

	"kaizen/internal/cli"
)

func main() {
	if err := cli.Run(context.Background(), os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "kaizen:", err)
		os.Exit(1)
	}
}
