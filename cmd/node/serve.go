package main

import (
	"errors"
	"os"
	"os/signal"
	"syscall"

	httpbridge "github.com/PapilioVPN/node/internal/bridge/http"
	"github.com/PapilioVPN/node/internal/settings"
	"github.com/spf13/cobra"
)

func serveCommand() *cobra.Command {
	var path string
	cmd := &cobra.Command{
		Use:   "serve",
		Short: "Serve the local Node liveness endpoint",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			cfg, err := settings.Load(path)
			if err != nil {
				return err
			}
			if !cfg.HTTP.Listen.IsValid() {
				return errors.New("http.listen is required for serve")
			}
			ctx, stop := signal.NotifyContext(cmd.Context(), os.Interrupt, syscall.SIGTERM)
			defer stop()
			return httpbridge.Serve(ctx, cfg.HTTP.Listen)
		},
	}
	cmd.Flags().StringVar(&path, "config", settings.DefaultPath, "Path to the Node configuration file")
	return cmd
}
