package install

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"syscall"
)

const maxArtifactSize = 128 << 20

var ErrDigestMismatch = errors.New("SHA-256 mismatch")

type Artifact struct {
	Path   string
	SHA256 [sha256.Size]byte
}

type XrayPaths struct {
	Node   string
	Engine string
}

// Xray installs the trusted local pair without replacing an existing destination.
// Both verified executables become visible at their final paths together.
func Xray(ctx context.Context, dest string, node, engine Artifact) (_ XrayPaths, err error) {
	if !filepath.IsAbs(dest) || !filepath.IsAbs(node.Path) || !filepath.IsAbs(engine.Path) {
		return XrayPaths{}, errors.New("destination and artifact paths must be absolute")
	}
	dest = filepath.Clean(dest)
	if dest == "/" {
		return XrayPaths{}, errors.New("destination must be a new directory")
	}
	if err := ctx.Err(); err != nil {
		return XrayPaths{}, err
	}
	parent, err := os.OpenRoot(filepath.Dir(dest))
	if err != nil {
		return XrayPaths{}, fmt.Errorf("open destination parent: %w", err)
	}
	defer parent.Close()
	name := filepath.Base(dest)
	if err := parent.Mkdir(name, 0700); err != nil {
		return XrayPaths{}, fmt.Errorf("reserve destination: %w", err)
	}

	published := false
	defer func() {
		if !published {
			if cleanupErr := parent.Remove(name); cleanupErr != nil {
				err = errors.Join(err, fmt.Errorf("remove reserved destination: %w", cleanupErr))
			}
		}
	}()
	root, err := parent.OpenRoot(name)
	if err != nil {
		return XrayPaths{}, fmt.Errorf("open reserved destination: %w", err)
	}
	defer root.Close()
	const staging = ".staging"
	if err := root.Mkdir(staging, 0700); err != nil {
		return XrayPaths{}, fmt.Errorf("create staging directory: %w", err)
	}
	defer func() {
		if !published {
			if cleanupErr := root.RemoveAll(staging); cleanupErr != nil {
				err = errors.Join(err, fmt.Errorf("remove staged artifacts: %w", cleanupErr))
			}
		}
	}()

	for _, item := range []struct {
		name string
		src  Artifact
	}{{"xray-node", node}, {"xray", engine}} {
		if err := copyVerified(ctx, item.src, root, filepath.Join(staging, item.name)); err != nil {
			return XrayPaths{}, fmt.Errorf("stage %s: %w", item.name, err)
		}
	}
	if err := ctx.Err(); err != nil {
		return XrayPaths{}, err
	}
	if err := root.Rename(staging, "bin"); err != nil {
		return XrayPaths{}, fmt.Errorf("publish installed binaries: %w", err)
	}
	published = true
	return XrayPaths{
		Node: filepath.Join(dest, "bin", "xray-node"), Engine: filepath.Join(dest, "bin", "xray"),
	}, nil
}

func copyVerified(ctx context.Context, artifact Artifact, root *os.Root, name string) (err error) {
	// Nonblocking open prevents an accidental FIFO input from waiting for a writer.
	in, err := os.OpenFile(artifact.Path, os.O_RDONLY|syscall.O_NONBLOCK, 0)
	if err != nil {
		return err
	}
	defer in.Close()
	info, err := in.Stat()
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return errors.New("artifact must be a regular file")
	}
	if info.Size() < 1 || info.Size() > maxArtifactSize {
		return errors.New("artifact size must be between 1 byte and 128 MiB")
	}

	out, err := root.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, out.Close()) }()
	digest := sha256.New()
	reader := contextReader{ctx: ctx, r: io.LimitReader(in, maxArtifactSize+1)}
	n, err := io.Copy(io.MultiWriter(out, digest), reader)
	if err != nil {
		return err
	}
	if n == 0 || n > maxArtifactSize {
		return errors.New("artifact size must be between 1 byte and 128 MiB")
	}
	if [sha256.Size]byte(digest.Sum(nil)) != artifact.SHA256 {
		return ErrDigestMismatch
	}
	return out.Chmod(0700)
}

type contextReader struct {
	ctx context.Context
	r   io.Reader
}

func (r contextReader) Read(p []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	return r.r.Read(p)
}
