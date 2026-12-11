//go:build linux

package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/PapilioVPN/node/internal/hoststats"
	"github.com/PapilioVPN/node/internal/httpapi"
)

const version = "0.1.0-alpha.1"

func main() {
	path := flag.String("socket", "", "absolute Unix management socket in a private directory")
	showVersion := flag.Bool("version", false, "print Node version")
	flag.Parse()
	if *showVersion {
		fmt.Println(version)
		return
	}
	if flag.NArg() != 0 {
		log.Fatal("unexpected positional arguments")
	}
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	if err := serve(ctx, *path); err != nil {
		log.Fatal(err)
	}
}

func serve(ctx context.Context, path string) error {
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
		Handler: httpapi.Handler(&sampler), ReadHeaderTimeout: 3 * time.Second,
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
