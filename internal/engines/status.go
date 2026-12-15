// Package engines inspects and installs the published PapilioVPN engine Nodes.
package engines

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

type Status struct {
	Name             string `json:"name"`
	SupportedVersion string `json:"supported_version"`
	InstalledVersion string `json:"installed_version,omitempty"`
	NodeVersion      string `json:"node_version,omitempty"`
	Reachable        bool   `json:"reachable"`
	Started          *bool  `json:"started,omitempty"`
	CoreVersion      string `json:"core_version,omitempty"`
	ExecutionID      string `json:"execution_id,omitempty"`
	Issue            string `json:"issue,omitempty"`
}

type target struct {
	release
	dir    string
	client *http.Client
}

type Manager struct {
	dir     string
	targets []target
}

func New(dir string) (*Manager, error) {
	if !filepath.IsAbs(dir) {
		return nil, errors.New("engine directory must be absolute")
	}
	m := &Manager{dir: filepath.Clean(dir)}
	for _, spec := range releases {
		dir := filepath.Join(m.dir, "papiliovpn-"+spec.name+"-node")
		socket := filepath.Join(dir, "run", "node.sock")
		client := &http.Client{Timeout: 900 * time.Millisecond, Transport: &http.Transport{
			DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
				return (&net.Dialer{}).DialContext(ctx, "unix", socket)
			},
			IdleConnTimeout: 30 * time.Second,
		}, CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
			return http.ErrUseLastResponse
		}}
		m.targets = append(m.targets, target{release: spec, dir: dir, client: client})
	}
	return m, nil
}

func (m *Manager) Close() {
	for _, t := range m.targets {
		t.client.CloseIdleConnections()
	}
}

func (m *Manager) Status(ctx context.Context) []Status {
	statuses := make([]Status, 0, len(m.targets))
	for _, t := range m.targets {
		statuses = append(statuses, t.status(ctx))
	}
	return statuses
}

var releaseMarker = regexp.MustCompile(`^v([0-9]+\.[0-9]+\.[0-9]+(?:-[0-9A-Za-z]+(?:[.-][0-9A-Za-z]+)*)?)\.[0-9A-Za-z]+$`)

func (t target) status(ctx context.Context) Status {
	status := Status{Name: t.name, SupportedVersion: version}
	if marker, err := os.Open(filepath.Join(t.dir, "current")); err == nil {
		data, err := io.ReadAll(io.LimitReader(marker, 128))
		_ = marker.Close()
		if match := releaseMarker.FindStringSubmatch(strings.TrimSpace(string(data))); err == nil && len(match) == 2 {
			status.InstalledVersion = match[1]
		} else {
			status.Issue = "invalid_release_marker"
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		status.Issue = "release_marker_unavailable"
	}
	if status.InstalledVersion == "" && status.Issue == "" {
		socket := filepath.Join(t.dir, "run", "node.sock")
		if _, err := os.Stat(socket); errors.Is(err, os.ErrNotExist) {
			return status
		}
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://engine/v1/info", nil)
	if err != nil {
		status.Issue = "node_unreachable"
		return status
	}
	response, err := t.client.Do(req)
	if err != nil {
		status.Issue = "node_unreachable"
		return status
	}
	defer response.Body.Close()
	var observed struct {
		Version   string `json:"node_version"`
		Started   *bool  `json:"started"`
		Core      string `json:"core_version"`
		WG        string `json:"wireguard_tools_version"`
		OpenVPN   string `json:"openvpn_version"`
		Execution string `json:"execution_id"`
	}
	if response.StatusCode != http.StatusOK ||
		json.NewDecoder(io.LimitReader(response.Body, 64<<10)).Decode(&observed) != nil ||
		observed.Version == "" || observed.Started == nil {
		status.Issue = "invalid_node_response"
		return status
	}
	status.Reachable, status.NodeVersion, status.Started = true, observed.Version, observed.Started
	status.ExecutionID = observed.Execution
	status.CoreVersion = cmp.Or(observed.Core, observed.WG, observed.OpenVPN)
	return status
}
