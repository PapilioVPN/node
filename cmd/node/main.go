package main

import (
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/spf13/cobra"
)

const version = "2.0.0-alpha.3"

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	var showVersion bool
	exitCode := 2
	cmd := cobra.Command{
		Use:          "node",
		Short:        "PapilioVPN Node",
		Args:         cobra.NoArgs,
		SilenceUsage: true,
		CompletionOptions: cobra.CompletionOptions{
			DisableDefaultCmd: true,
		},
		RunE: func(cmd *cobra.Command, _ []string) error {
			if !showVersion {
				return errors.New("use --version to print the version, serve to start Node, or --help for usage")
			}
			exitCode = 1
			_, err := fmt.Fprintln(cmd.OutOrStdout(), version)
			return err
		},
	}
	cmd.Flags().BoolVar(&showVersion, "version", false, "Print the Node version")
	for _, command := range []*cobra.Command{configCommand(), serveCommand()} {
		command.PreRun = func(*cobra.Command, []string) { exitCode = 1 }
		cmd.AddCommand(command)
	}
	cmd.SetArgs(args)
	cmd.SetOut(stdout)
	cmd.SetErr(stderr)
	if err := cmd.Execute(); err != nil {
		return exitCode
	}
	return 0
}
