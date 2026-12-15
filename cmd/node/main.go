//go:build linux

package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/PapilioVPN/node/internal/engines"
	"github.com/PapilioVPN/node/internal/hoststats"
	"github.com/PapilioVPN/node/internal/httpapi"
)

const version = "0.1.0-alpha.1"

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	if err := run(ctx, os.Args[1:], os.Stdout, os.Stderr); err != nil && !errors.Is(err, flag.ErrHelp) {
		log.Fatal(err)
	}
}

func run(ctx context.Context, args []string, out, progress io.Writer) error {
	if len(args) > 0 && args[0] == "install" {
		return install(ctx, args[1:], out, progress)
	}
	flags := flag.NewFlagSet("node", flag.ContinueOnError)
	flags.SetOutput(progress)
	path := flags.String("socket", "", "absolute Unix management socket in a private directory")
	dir := flags.String("engine-dir", engines.DefaultDir, "parent directory for managed engine installations")
	showVersion := flags.Bool("version", false, "print Node version")
	flags.Usage = func() {
		fmt.Fprintln(progress, "Usage: node [flags] or node install [flags] ENGINE...")
		flags.PrintDefaults()
	}
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() != 0 {
		return errors.New("unexpected positional arguments")
	}
	if *showVersion {
		_, err := fmt.Fprintln(out, version)
		return err
	}
	manager, err := engines.New(*dir)
	if err != nil {
		return err
	}
	defer manager.Close()
	return serve(ctx, *path, manager)
}

func install(ctx context.Context, args []string, out, progress io.Writer) error {
	flags := flag.NewFlagSet("node install", flag.ContinueOnError)
	flags.SetOutput(progress)
	dir := flags.String("engine-dir", engines.DefaultDir, "parent directory for managed engine installations")
	bundles := flags.String("bundle-dir", "", "absolute directory containing the pinned release installers and archives")
	replace := flags.Bool("replace", false, "replace an existing managed version with the pinned release")
	flags.Usage = func() {
		fmt.Fprintln(progress, "Usage: node install [flags] ENGINE...")
		fmt.Fprintln(progress, "Select one or more of xray, wireguard, openvpn.")
		flags.PrintDefaults()
	}
	if err := flags.Parse(args); err != nil {
		return err
	}
	manager, err := engines.New(*dir)
	if err != nil {
		return err
	}
	defer manager.Close()
	results, err := manager.Install(ctx, engines.Selection{Engines: flags.Args(), BundleDir: *bundles, Replace: *replace}, progress)
	if err != nil {
		return err
	}
	if err := json.NewEncoder(out).Encode(results); err != nil {
		return err
	}
	for _, result := range results {
		if result.Error != "" {
			return errors.New("one or more engine installations were unsuccessful")
		}
	}
	return nil
}

func serve(ctx context.Context, path string, manager *engines.Manager) error {
	if !filepath.IsAbs(path) {
		return errors.New("socket path must be absolute")
	}
	dir, err := os.Lstat(filepath.Dir(path))
	if err != nil {
		return err
	}
	st, ok := dir.Sys().(*syscall.Stat_t)
	if !ok || !dir.IsDir() || dir.Mode().Perm() != 0700 || st.Uid != uint32(os.Geteuid()) {
		return errors.New("socket parent must be an owned directory with mode 0700")
	}
	listener, err := net.ListenUnix("unix", &net.UnixAddr{Name: path, Net: "unix"})
	if err != nil {
		return err
	}
	defer listener.Close()

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	var sampler hoststats.Sampler
	sampled := make(chan struct{})
	go func() {
		defer close(sampled)
		sampler.Run(ctx)
	}()
	server := &http.Server{
		Handler: httpapi.Handler(&sampler, manager, version), ReadHeaderTimeout: 3 * time.Second,
		WriteTimeout: 5 * time.Second, IdleTimeout: 30 * time.Second,
		BaseContext: func(net.Listener) context.Context { return ctx },
	}
	done := make(chan error, 1)
	go func() { done <- server.Serve(listener) }()
	var serveErr error
	select {
	case serveErr = <-done:
	case <-ctx.Done():
	}
	cancel()
	drain, end := context.WithTimeout(context.Background(), 3*time.Second)
	defer end()
	shutdown := server.Shutdown(drain)
	if shutdown != nil {
		_ = server.Close()
	}
	if serveErr == nil {
		serveErr = <-done
	}
	<-sampled
	if errors.Is(serveErr, http.ErrServerClosed) {
		serveErr = nil
	}
	return errors.Join(serveErr, shutdown)
}
