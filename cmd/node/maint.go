//go:build linux

package main

import (
	"context"
	"errors"
	"flag"
	"io"

	"github.com/PapilioVPN/node/v2/internal/engines"
	"github.com/PapilioVPN/node/v2/internal/maint"
)

func maintenance(ctx context.Context, args []string, progress io.Writer) error {
	flags := flag.NewFlagSet("node maint", flag.ContinueOnError)
	flags.SetOutput(progress)
	dir := flags.String("dir", maint.Dir, "absolute maintenance state and asset directory")
	engineDir := flags.String("engine-dir", engines.DefaultDir, "parent directory for managed engines")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() != 1 {
		return errors.New("use node maint [flags] prepare|run")
	}
	switch flags.Arg(0) {
	case "prepare":
		return maint.Prepare(*dir)
	case "run":
		store, err := maint.Open(*dir)
		if err != nil {
			return err
		}
		return store.Run(ctx, *engineDir, progress)
	default:
		return errors.New("unknown maintenance command")
	}
}
