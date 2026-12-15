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
	"os"
	"os/signal"
	"syscall"

	"github.com/PapilioVPN/node/v2/internal/engines"
	"github.com/PapilioVPN/node/v2/internal/enroll"
	"github.com/PapilioVPN/node/v2/internal/geopolicy"
	"github.com/PapilioVPN/node/v2/internal/maint"
)

var version = "2.1.0"

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	if err := run(ctx, os.Args[1:], os.Stdout, os.Stderr); err != nil && !errors.Is(err, flag.ErrHelp) {
		log.Fatal(err)
	}
}

func run(ctx context.Context, args []string, out, progress io.Writer) error {
	if len(args) > 0 {
		switch args[0] {
		case "install":
			return install(ctx, args[1:], out, progress)
		case "update-xray":
			return updateXray(ctx, args[1:], out, progress)
		case "geoip":
			return geoIP(ctx, args[1:], out, progress)
		case "connector":
			return connector(ctx, args[1:], progress)
		case "enroll":
			return enrollNode(ctx, args[1:], progress)
		case "maint":
			return maintenance(ctx, args[1:], progress)
		}
	}
	flags := flag.NewFlagSet("node", flag.ContinueOnError)
	flags.SetOutput(progress)
	path := flags.String("socket", "", "absolute HTTP Unix socket in a private directory")
	grpcPath := flags.String("grpc-socket", "", "optional absolute gRPC Unix socket in a private directory")
	dir := flags.String("engine-dir", engines.DefaultDir, "parent directory for managed engine installations")
	geoIPDir := flags.String("geoip-dir", geopolicy.DefaultDir, "absolute directory for SHA-256-named GeoIP files")
	maintDir := flags.String("maint-dir", maint.Dir, "prepared maintenance directory (optional)")
	showVersion := flags.Bool("version", false, "print Node version")
	flags.Usage = func() {
		fmt.Fprintln(progress, "Usage: node [flags] or node install [flags] ENGINE... or node update-xray [flags] or node geoip OPERATION [flags] INTERFACE... or node connector [flags] or node enroll [flags]")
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
	var store *maint.Store
	if *maintDir != "" {
		store, err = maint.Open(*maintDir)
		if err != nil && (!errors.Is(err, os.ErrNotExist) || *maintDir != maint.Dir) {
			return err
		}
	}
	return serve(ctx, *path, *grpcPath, manager, *geoIPDir, store)
}

func enrollNode(ctx context.Context, args []string, progress io.Writer) error {
	flags := flag.NewFlagSet("node enroll", flag.ContinueOnError)
	flags.SetOutput(progress)
	var settings enroll.Settings
	flags.StringVar(&settings.URL, "api", "", "Core API HTTPS base URL")
	flags.StringVar(&settings.TokenFile, "token-file", "", "path to a private file containing the one-time token")
	flags.StringVar(&settings.APICA, "api-ca", "", "optional PEM CA bundle for Core API HTTPS")
	flags.StringVar(&settings.Destination, "connector-dir", "/etc/papiliovpn-node/connector", "new connector credentials directory")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() != 0 {
		return errors.New("node enroll requires flags")
	}
	return enroll.Run(ctx, settings)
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
