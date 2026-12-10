package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"

	"github.com/PapilioVPN/node/internal/install"
)

const version = "3.0.0-alpha.1"

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	code := run(ctx, os.Args[1:], os.Stdout, os.Stderr)
	stop()
	os.Exit(code)
}

func run(ctx context.Context, args []string, out, stderr io.Writer) int {
	if len(args) == 1 && args[0] == "--version" {
		if _, err := fmt.Fprintln(out, version); err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		return 0
	}
	const usage = "Usage: node install-xray [flags] | node --version"
	if len(args) == 1 && (args[0] == "--help" || args[0] == "-h") {
		if _, err := fmt.Fprintln(out, usage); err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		return 0
	}
	if len(args) == 0 || args[0] != "install-xray" {
		fmt.Fprintln(stderr, usage)
		return 2
	}
	return installXray(ctx, args[1:], out, stderr)
}

func installXray(ctx context.Context, args []string, out, stderr io.Writer) int {
	flags := flag.NewFlagSet("node install-xray", flag.ContinueOnError)
	flags.SetOutput(stderr)
	dest := flags.String("dest", "", "absolute path to a new install directory")
	nodePath := flags.String("xray-node", "", "absolute path to the Xray Node executable")
	nodeSHA := flags.String("xray-node-sha256", "", "trusted SHA-256 of the Xray Node executable")
	enginePath := flags.String("xray", "", "absolute path to the Xray executable")
	engineSHA := flags.String("xray-sha256", "", "trusted SHA-256 of the Xray executable")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if flags.NArg() != 0 || *dest == "" || *nodePath == "" || *enginePath == "" {
		fmt.Fprintln(stderr, "expected --dest, both binary paths and both digests, with no positional arguments")
		return 2
	}
	node, err := parseArtifact(*nodePath, *nodeSHA)
	if err != nil {
		fmt.Fprintln(stderr, "invalid --xray-node-sha256")
		return 2
	}
	engine, err := parseArtifact(*enginePath, *engineSHA)
	if err != nil {
		fmt.Fprintln(stderr, "invalid --xray-sha256")
		return 2
	}
	paths, err := install.Xray(ctx, *dest, node, engine)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	result := struct {
		Node   string `json:"xray_node"`
		Engine string `json:"xray"`
	}{Node: paths.Node, Engine: paths.Engine}
	if err := json.NewEncoder(out).Encode(result); err != nil {
		fmt.Fprintf(stderr, "binaries installed under %s, but reporting failed: %v\n", *dest, err)
		return 1
	}
	return 0
}

func parseArtifact(path, expected string) (install.Artifact, error) {
	artifact := install.Artifact{Path: path}
	if len(expected) != sha256.Size*2 {
		return install.Artifact{}, errors.New("expected 64 hexadecimal digits")
	}
	if _, err := hex.Decode(artifact.SHA256[:], []byte(expected)); err != nil {
		return install.Artifact{}, err
	}
	return artifact, nil
}
