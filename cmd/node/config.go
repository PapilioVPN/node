package main

import (
	"fmt"

	"github.com/PapilioVPN/node/internal/settings"
	"github.com/PapilioVPN/node/internal/shared/infra"
	"github.com/spf13/cobra"
)

func configCommand() *cobra.Command {
	var path string
	cmd := &cobra.Command{
		Use:   "check-config",
		Short: "Validate the Node configuration without starting Node",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			cfg, err := settings.Load(path)
			if err != nil {
				return err
			}
			if _, err := infra.LoadTLS(cfg.TLS); err != nil {
				return err
			}
			_, err = fmt.Fprintln(cmd.OutOrStdout(), "Configuration is valid.")
			return err
		},
	}
	cmd.Flags().StringVar(&path, "config", settings.DefaultPath, "Path to the Node configuration file")
	return cmd
}
