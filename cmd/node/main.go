package main

import (
	"fmt"
	"io"
	"os"
)

const version = "0.0.0"

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) != 1 || args[0] != "--version" {
		fmt.Fprintln(stderr, "Usage: node --version")
		return 2
	}
	if _, err := fmt.Fprintln(stdout, version); err != nil {
		fmt.Fprintf(stderr, "node: write version: %v\n", err)
		return 1
	}
	return 0
}
