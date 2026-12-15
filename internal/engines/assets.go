package engines

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/PapilioVPN/node/v2/internal/artifact"
)

func (r release) fetch(ctx context.Context, client *http.Client, dir, bundles string) (string, string, error) {
	stem := r.stem()
	installer := stem + "-install.sh"
	archive := stem + ".tar.gz"
	base := "https://github.com/PapilioVPN/" + r.name + "-node/releases/download/v" + version + "/"
	for _, file := range []struct {
		name string
		asset
	}{{installer, r.installer}, {archive, r.archive}} {
		if err := file.asset.fetch(ctx, client, dir, bundles, base, file.name); err != nil {
			return "", "", fmt.Errorf("%s: %w", file.name, err)
		}
	}
	archivePath := filepath.Join(dir, archive)
	if err := os.WriteFile(archivePath+".sha256", []byte(r.archive.sha256+"  "+archive+"\n"), 0600); err != nil {
		return "", "", err
	}
	return filepath.Join(dir, installer), archivePath, nil
}

var errRetryDownload = errors.New("temporary download failure")

func (a asset) fetch(ctx context.Context, client *http.Client, dir, bundles, base, name string) error {
	for attempt := 1; ; attempt++ {
		err := a.copy(ctx, client, dir, bundles, base, name)
		var networkError net.Error
		retry := errors.Is(err, errRetryDownload) || errors.Is(err, io.ErrUnexpectedEOF) || errors.As(err, &networkError)
		if bundles != "" || !retry || attempt == 3 || ctx.Err() != nil {
			return err
		}
		timer := time.NewTimer(time.Duration(attempt) * 500 * time.Millisecond)
		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
		}
	}
}

func (a asset) copy(ctx context.Context, client *http.Client, dir, bundles, base, name string) error {
	var source io.ReadCloser
	if bundles != "" {
		file, size, err := artifact.Open(filepath.Join(bundles, name))
		if err != nil {
			return err
		}
		if size != a.size {
			_ = file.Close()
			return fmt.Errorf("bundle asset must be %d bytes", a.size)
		}
		source = file
	} else {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+name, nil)
		if err != nil {
			return err
		}
		response, err := client.Do(req)
		if err != nil {
			return err
		}
		source = response.Body
		if response.StatusCode != http.StatusOK {
			_ = source.Close()
			if response.StatusCode == http.StatusTooManyRequests || response.StatusCode >= 500 {
				return fmt.Errorf("%w: HTTP %d", errRetryDownload, response.StatusCode)
			}
			return fmt.Errorf("download returned HTTP %d", response.StatusCode)
		}
	}
	defer source.Close()

	return artifact.Copy(ctx, filepath.Join(dir, name), source, a.size, a.sha256)
}
