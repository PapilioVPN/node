// Package xraymaint manages independently installed Xray binaries and geodata.
package xraymaint

import (
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/PapilioVPN/node/v2/internal/artifact"
	xray "github.com/PapilioVPN/xray-node-bridge/bridge"
)

type File struct {
	Path   string
	SHA256 string
}

type UpdateRequest struct {
	Core    File
	GeoIP   File
	GeoSite File
}

type Result struct {
	NodeVersion string            `json:"node_version"`
	CoreVersion string            `json:"core_version"`
	SHA256      map[string]string `json:"sha256"`
}

var ErrRollback = errors.New("Xray rollback could not be verified")

const (
	xrayBinary = "/bin/xray"
	xrayAssets = "/usr/local/share/xray"
)

type componentFiles struct {
	Core    string
	GeoIP   string
	GeoSite string
}

func Update(ctx context.Context, dir string, update UpdateRequest, progress io.Writer) (Result, error) {
	core := update.Core.Path != ""
	geo := update.GeoIP.Path != "" && update.GeoSite.Path != ""
	if (core && (update.GeoIP.Path != "" || update.GeoSite.Path != "")) || (!core && !geo) {
		return Result{}, errors.New("select the Xray binary or both geodata files")
	}

	if !filepath.IsAbs(dir) {
		return Result{}, errors.New("engine installation directory must be absolute")
	}
	lock, err := lockDir(dir)
	if err != nil {
		return Result{}, err
	}
	defer lock.Close()

	deployment, err := openDeployment(dir)
	if err != nil {
		return Result{}, err
	}
	client, err := xray.New(filepath.Join(dir, "run", "node.sock"))
	if err != nil {
		return Result{}, err
	}
	defer client.CloseIdleConnections()
	observed, err := client.Info(ctx)
	if err != nil {
		return Result{}, err
	}
	if !deployment.matches(observed.NodeVersion) {
		return Result{}, errors.New("the running Xray management service does not match the installed release")
	}
	if observed.Started {
		return Result{}, errors.New("stop the Xray runtime before updating its files")
	}

	previous, err := readFiles(deployment.state)
	if err != nil {
		return Result{}, err
	}
	next := previous
	type component struct {
		source File
		name   string
		path   *string
	}
	files := []component{{update.GeoIP, "geoip.dat", &next.GeoIP}, {update.GeoSite, "geosite.dat", &next.GeoSite}}
	if core {
		files = []component{{update.Core, "xray", &next.Core}}
	}
	digests := make(map[string]string, len(files))
	for _, item := range files {
		path, err := storeComponent(ctx, filepath.Dir(deployment.state), item.name, item.source)
		if err != nil {
			return Result{}, fmt.Errorf("%s: %w", item.name, err)
		}
		*item.path = path
		digests[item.name] = strings.ToLower(item.source.SHA256)
	}

	if latest, err := client.Info(ctx); err != nil || latest.NodeVersion != observed.NodeVersion || latest.Started {
		return Result{}, errors.New("Xray state changed while preparing the update")
	}
	if err := deployment.write(next); err != nil {
		return Result{}, err
	}

	deadline, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()
	version, err := deployment.apply(deadline, client, next, progress)
	if err != nil {
		recoverCtx, stop := context.WithTimeout(context.WithoutCancel(ctx), time.Minute)
		defer stop()
		if restoreErr := deployment.write(previous); restoreErr != nil {
			return Result{}, errors.Join(err, ErrRollback, fmt.Errorf("restore previous file selection: %w", restoreErr))
		}
		if _, restoreErr := deployment.apply(recoverCtx, client, previous, progress); restoreErr != nil {
			return Result{}, errors.Join(err, ErrRollback, fmt.Errorf("restore previous deployment: %w", restoreErr))
		}
		return Result{}, fmt.Errorf("previous Xray deployment restored: %w", err)
	}
	return Result{NodeVersion: observed.NodeVersion, CoreVersion: version, SHA256: digests}, nil
}

func storeComponent(ctx context.Context, root, name string, file File) (string, error) {
	sum := strings.ToLower(file.SHA256)
	if data, err := hex.DecodeString(sum); err != nil || len(data) != 32 || !filepath.IsAbs(file.Path) {
		return "", errors.New("provide an absolute file path and a SHA-256 digest")
	}
	source, size, err := artifact.Open(file.Path)
	if err != nil {
		return "", err
	}
	defer source.Close()
	if size == 0 || size > 128<<20 {
		return "", errors.New("unsupported component file size or type")
	}
	dir := filepath.Join(root, "assets", sum)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", err
	}
	work, err := os.MkdirTemp(dir, ".staging-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(work)
	staged := filepath.Join(work, name)
	if err := artifact.Copy(ctx, staged, source, size, sum); err != nil {
		return "", err
	}
	mode := os.FileMode(0644)
	if name == "xray" {
		mode = 0755
	}
	path := filepath.Join(dir, name)
	if err := os.Chmod(staged, mode); err != nil {
		return "", err
	}
	return path, os.Rename(staged, path)
}

func (d deployment) apply(ctx context.Context, client *xray.Client, files componentFiles, progress io.Writer) (string, error) {
	if err := d.run(ctx, progress); err != nil {
		return "", err
	}
	client.CloseIdleConnections()
	tick := time.NewTicker(250 * time.Millisecond)
	defer tick.Stop()
	for {
		current, err := client.Info(ctx)
		if err == nil && d.matches(current.NodeVersion) {
			break
		}
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		case <-tick.C:
		}
	}
	version, err := d.verify(ctx, files)
	if err != nil {
		return "", err
	}
	config, err := validationConfig(files)
	if err != nil {
		return "", err
	}
	check, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	if err := client.ValidateConfig(check, xray.StartRequest{Config: config}); err != nil {
		return "", fmt.Errorf("Xray config validation: %w", err)
	}
	return version, nil
}

// Restore reapplies a recorded selection after package installation or repair.
func Restore(ctx context.Context, dir string, progress io.Writer) error {
	files, err := readFiles(filepath.Join(dir, "components", "compose.json"))
	if err != nil || files == (componentFiles{}) {
		return err
	}
	lock, err := lockDir(dir)
	if err != nil {
		return err
	}
	defer lock.Close()
	deployment, err := openDeployment(dir)
	if err != nil {
		return err
	}
	if _, err := deployment.verify(ctx, files); err == nil {
		return nil
	}
	client, err := xray.New(filepath.Join(dir, "run", "node.sock"))
	if err != nil {
		return err
	}
	defer client.CloseIdleConnections()
	current, err := client.Info(ctx)
	if err != nil {
		return err
	}
	if current.Started {
		return errors.New("stop the Xray runtime to restore its component files")
	}
	_, err = deployment.apply(ctx, client, files, progress)
	return err
}

func lockDir(dir string) (*os.File, error) {
	lock, err := os.Open(dir)
	if err != nil {
		return nil, err
	}
	if err := syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		_ = lock.Close()
		return nil, fmt.Errorf("lock Xray installation: %w", err)
	}
	return lock, nil
}
