package maint

import (
	"archive/tar"
	"compress/gzip"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/PapilioVPN/node/v2/internal/artifact"
)

func (s *Store) upgrade(ctx context.Context, request Request, log io.Writer) (string, error) {
	dir, err := os.MkdirTemp(s.dir, ".upgrade-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(dir)
	source, size, err := artifact.Open(s.file(request.Bundle).Path)
	if err != nil {
		return "", err
	}
	defer source.Close()
	if size == 0 || size > 256<<20 {
		return "", errors.New("Node bundle size is outside the supported range")
	}
	archive := filepath.Join(dir, "bundle.tar.gz")
	if err := artifact.Copy(ctx, archive, source, size, request.Bundle); err != nil {
		return "", err
	}
	if err := unpack(archive, dir); err != nil {
		return "", err
	}
	version, err := exec.CommandContext(ctx, filepath.Join(dir, "papiliovpn-node"), "-version").Output()
	if err != nil {
		return "", fmt.Errorf("read bundled Node version: %w", err)
	}
	if strings.TrimSpace(string(version)) != request.Version {
		return "", errors.New("bundled Node version does not match the request")
	}
	command := exec.CommandContext(ctx, "/bin/bash", filepath.Join(dir, "install.sh"),
		"--upgrade", "--expect-version", request.Version)
	command.Stdout, command.Stderr = log, log
	command.Cancel = func() error { return command.Process.Signal(syscall.SIGTERM) }
	command.WaitDelay = 20 * time.Second
	if err := command.Run(); err != nil {
		var activation *exec.ExitError
		if errors.As(err, &activation) && activation.ExitCode() == 70 {
			return "", errors.Join(ErrRollback, err)
		}
		return "", fmt.Errorf("activate Node bundle: %w", err)
	}
	return request.Version, nil
}

func unpack(path, dir string) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()
	stream, err := gzip.NewReader(file)
	if err != nil {
		return err
	}
	defer stream.Close()
	reader := tar.NewReader(stream)
	required := map[string]bool{
		"papiliovpn-node": false, "papiliovpn-node.service": false, "papiliovpn-node-connector.service": false,
		"install.sh": false, "maint.proto": false, "papiliovpn-maint.path": false, "papiliovpn-maint.service": false,
	}
	allowed := map[string]os.FileMode{
		"papiliovpn-node": 0700, "install.sh": 0600,
		"papiliovpn-node.service": 0600, "papiliovpn-node-connector.service": 0600,
		"papiliovpn-maint.path": 0600, "papiliovpn-maint.service": 0600,
		"host.proto": 0600, "maint.proto": 0600,
	}
	for {
		header, err := reader.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return err
		}
		mode, known := allowed[header.Name]
		if !known || header.Typeflag != tar.TypeReg || header.Size < 1 ||
			header.Size > 128<<20 || (header.Name != "papiliovpn-node" && header.Size > 1<<20) {
			return fmt.Errorf("unsupported Node bundle entry: %q", header.Name)
		}
		out, err := os.OpenFile(filepath.Join(dir, header.Name), os.O_CREATE|os.O_EXCL|os.O_WRONLY, mode)
		if err != nil {
			return err
		}
		_, err = io.Copy(out, reader)
		if err = errors.Join(err, out.Close()); err != nil {
			return err
		}
		if _, needed := required[header.Name]; needed {
			required[header.Name] = true
		}
	}
	for name, found := range required {
		if !found {
			return fmt.Errorf("Node bundle is missing %s", name)
		}
	}
	return nil
}
