//go:build linux

package engines

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"syscall"
	"time"

	"github.com/PapilioVPN/node/v2/internal/host"
	"github.com/PapilioVPN/node/v2/internal/xraymaint"
)

type Selection struct {
	Engines   []string
	BundleDir string
	Replace   bool
}

type Result struct {
	Status  host.Engine `json:"engine"`
	Outcome string      `json:"outcome"`
	Error   string      `json:"error,omitempty"`
	LogPath string      `json:"log_path,omitempty"`
}

// Install applies each explicitly selected engine independently in input order.
func (m *Manager) Install(ctx context.Context, selection Selection, progress io.Writer) ([]Result, error) {
	selected, err := m.selectTargets(selection.Engines)
	if err != nil {
		return nil, err
	}
	if selection.BundleDir != "" && !filepath.IsAbs(selection.BundleDir) {
		return nil, errors.New("bundle directory must be absolute")
	}
	if runtime.GOARCH != "amd64" {
		return nil, errors.New("published engine installer packages require linux/amd64")
	}
	if err := os.MkdirAll(m.dir, 0755); err != nil {
		return nil, err
	}
	lock, err := lockDir(m.dir)
	if err != nil {
		return nil, err
	}
	defer lock.Close()

	client := &http.Client{Timeout: 5 * time.Minute}
	defer client.CloseIdleConnections()
	results := make([]Result, 0, len(selected))
	for _, t := range selected {
		if ctx.Err() != nil {
			results = append(results, Result{
				Status: host.Engine{Name: t.name, SupportedVersion: version}, Outcome: "cancelled", Error: ctx.Err().Error(),
			})
			continue
		}
		results = append(results, t.install(ctx, client, selection, progress))
	}
	return results, nil
}

func lockDir(dir string) (*os.File, error) {
	lock, err := os.Open(dir)
	if err != nil {
		return nil, err
	}
	if err := syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		_ = lock.Close()
		return nil, fmt.Errorf("lock engine directory: %w", err)
	}
	return lock, nil
}

func (m *Manager) selectTargets(names []string) ([]target, error) {
	if len(names) == 0 {
		return nil, errors.New("select at least one of xray, wireguard, openvpn")
	}
	selected := make([]target, 0, len(names))
	seen := make(map[string]bool)
	for _, name := range names {
		if seen[name] {
			return nil, fmt.Errorf("engine %q was selected more than once", name)
		}
		found := false
		for _, t := range m.targets {
			if t.name == name {
				selected = append(selected, t)
				found = true
				break
			}
		}
		if !found {
			return nil, fmt.Errorf("unsupported engine %q", name)
		}
		seen[name] = true
	}
	return selected, nil
}

func (t target) install(ctx context.Context, client *http.Client, selection Selection, progress io.Writer) Result {
	state := t.status(ctx)
	result := Result{Status: state, Outcome: "failed"}
	switch {
	case state.Reachable && state.NodeVersion == version && state.InstalledVersion == version:
		deadline, cancel := context.WithTimeout(ctx, time.Minute)
		defer cancel()
		if err := t.restoreXray(deadline, progress); err != nil {
			result.Error = err.Error()
			return result
		}
		result.Status = t.status(ctx)
		result.Outcome = "already_current"
		return result
	case state.Reachable && state.NodeVersion != state.InstalledVersion:
		result.Error = "the live version does not match the installation record"
		return result
	case state.InstalledVersion != "" && state.InstalledVersion != version && !selection.Replace:
		result.Error = "a different release is present; use --replace to apply the supported release"
		return result
	}
	deadline, cancel := context.WithTimeout(ctx, 20*time.Minute)
	defer cancel()
	err := t.runInstaller(deadline, client, selection.BundleDir, progress)
	if err == nil {
		err = t.restoreXray(deadline, progress)
	}
	result.Status = t.status(ctx)
	logPath := filepath.Join(t.dir, "install.log")
	if _, err := os.Stat(logPath); err == nil {
		result.LogPath = logPath
	}
	if err != nil {
		result.Error = err.Error()
		if ctx.Err() != nil {
			result.Outcome = "cancelled"
		}
		return result
	}
	if !result.Status.Reachable || result.Status.NodeVersion != version || result.Status.InstalledVersion != version {
		result.Error = "installer exited successfully but the installed release could not be verified"
		return result
	}
	switch state.InstalledVersion {
	case "":
		result.Outcome = "installed"
	case version:
		result.Outcome = "repaired"
	default:
		result.Outcome = "replaced"
	}
	return result
}

func (t target) restoreXray(ctx context.Context, progress io.Writer) error {
	if t.name != "xray" {
		return nil
	}
	return xraymaint.Restore(ctx, t.dir, progress)
}

func (t target) runInstaller(ctx context.Context, client *http.Client, bundles string, progress io.Writer) error {
	work, err := os.MkdirTemp("", "papiliovpn-engine-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(work)
	installer, archive, err := t.fetch(ctx, client, work, bundles)
	if err != nil {
		return err
	}
	cmd := exec.CommandContext(ctx, "/bin/bash", installer, "--yes", "--directory", t.dir, "--archive", archive)
	cmd.Dir, cmd.Stdout, cmd.Stderr = work, progress, progress
	cmd.Cancel = func() error { return cmd.Process.Signal(syscall.SIGTERM) }
	cmd.WaitDelay = 15 * time.Second
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("engine installer: %w", err)
	}
	return nil
}
