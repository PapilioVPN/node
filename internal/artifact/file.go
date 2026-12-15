// Package artifact verifies installation files while copying them to private staging.
package artifact

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"syscall"
)

func Open(path string) (*os.File, int64, error) {
	file, err := os.OpenFile(path, os.O_RDONLY|syscall.O_NONBLOCK, 0)
	if err != nil {
		return nil, 0, err
	}
	info, err := file.Stat()
	if err == nil && info.Mode().IsRegular() {
		return file, info.Size(), nil
	}
	_ = file.Close()
	if err != nil {
		return nil, 0, err
	}
	return nil, 0, errors.New("expected a regular artifact file")
}

func Copy(ctx context.Context, path string, source io.Reader, size int64, digest string) error {
	out, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	complete := false
	defer func() {
		if !complete {
			_ = os.Remove(path)
		}
	}()
	sum := sha256.New()
	n, copyErr := io.Copy(io.MultiWriter(out, sum), io.LimitReader(source, size+1))
	closeErr := out.Close()
	if copyErr != nil {
		return copyErr
	}
	if closeErr != nil {
		return closeErr
	}
	if n < size {
		return io.ErrUnexpectedEOF
	}
	if n != size || hex.EncodeToString(sum.Sum(nil)) != digest {
		return errors.New("asset does not match the pinned release or supplied digest")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	complete = true
	return nil
}
