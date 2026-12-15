//go:build linux

package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"

	"github.com/PapilioVPN/node/v2/internal/geopolicy"
)

func geoIP(ctx context.Context, args []string, out, progress io.Writer) error {
	if len(args) == 0 {
		return errors.New("select geoip block, status or clear")
	}
	flags := flag.NewFlagSet("node geoip "+args[0], flag.ContinueOnError)
	flags.SetOutput(progress)
	flags.Usage = func() {
		fmt.Fprintln(progress, "Usage: node geoip "+args[0]+" [flags] INTERFACE...")
		flags.PrintDefaults()
	}
	var request geopolicy.Request
	switch args[0] {
	case "block":
		flags.StringVar(&request.File, "file", "", "absolute path to geoip.dat")
		flags.StringVar(&request.SHA256, "sha256", "", "SHA-256 of geoip.dat")
		flags.StringVar(&request.Group, "group", "", "destination IP group to block")
	case "status", "clear":
	default:
		return fmt.Errorf("unknown geoip operation %q", args[0])
	}
	if err := flags.Parse(args[1:]); err != nil {
		return err
	}
	var (
		result []geopolicy.Status
		err    error
	)
	switch args[0] {
	case "block":
		request.Interfaces = flags.Args()
		result, err = geopolicy.Block(ctx, request)
	case "status":
		result, err = geopolicy.List(ctx, flags.Args())
	case "clear":
		result, err = geopolicy.Clear(ctx, flags.Args())
	}
	if err != nil {
		return err
	}
	return json.NewEncoder(out).Encode(result)
}
