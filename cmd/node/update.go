//go:build linux

package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"io"
	"path/filepath"

	"github.com/PapilioVPN/node/v2/internal/engines"
	"github.com/PapilioVPN/node/v2/internal/xraymaint"
)

func updateXray(ctx context.Context, args []string, out, progress io.Writer) error {
	flags := flag.NewFlagSet("node update-xray", flag.ContinueOnError)
	flags.SetOutput(progress)
	dir := flags.String("engine-dir", engines.DefaultDir, "parent directory for managed engine installations")
	var update xraymaint.UpdateRequest
	flags.StringVar(&update.Core.Path, "core", "", "absolute path to the Xray executable")
	flags.StringVar(&update.Core.SHA256, "core-sha256", "", "SHA-256 of the Xray executable")
	flags.StringVar(&update.GeoIP.Path, "geoip", "", "absolute path to geoip.dat")
	flags.StringVar(&update.GeoIP.SHA256, "geoip-sha256", "", "SHA-256 of geoip.dat")
	flags.StringVar(&update.GeoSite.Path, "geosite", "", "absolute path to geosite.dat")
	flags.StringVar(&update.GeoSite.SHA256, "geosite-sha256", "", "SHA-256 of geosite.dat")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() != 0 {
		return errors.New("unexpected positional arguments")
	}
	result, err := xraymaint.Update(ctx, filepath.Join(*dir, "papiliovpn-xray-node"), update, progress)
	if err != nil {
		return err
	}
	return json.NewEncoder(out).Encode(result)
}
