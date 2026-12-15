package xraymaint

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
)

type deployment struct {
	dir     string
	release string
	slot    string
	project string
	state   string
	env     []string
}

type componentMount struct {
	Type     string `json:"type"`
	Source   string `json:"source"`
	Target   string `json:"target"`
	ReadOnly bool   `json:"read_only"`
}

type componentService struct {
	Volumes []componentMount `json:"volumes"`
}

type composeFiles struct {
	Services map[string]componentService `json:"services"`
}

func openDeployment(dir string) (deployment, error) {
	marker, err := os.ReadFile(filepath.Join(dir, "current"))
	if err != nil {
		return deployment{}, err
	}
	slot := strings.TrimSpace(string(marker))
	if filepath.Base(slot) != slot || len(slot) < 3 || !strings.HasPrefix(slot, "v") {
		return deployment{}, errors.New("invalid Xray release marker")
	}
	release := filepath.Join(dir, "releases", slot)
	id, err := os.ReadFile(filepath.Join(release, "image-id"))
	if err != nil {
		return deployment{}, err
	}
	image := strings.TrimSpace(string(id))
	hash, ok := strings.CutPrefix(image, "sha256:")
	if value, err := hex.DecodeString(hash); !ok || err != nil || len(value) != 32 {
		return deployment{}, errors.New("invalid installed Xray image ID")
	}
	runtime := filepath.Join(dir, "run")
	info, err := os.Lstat(runtime)
	if err != nil {
		return deployment{}, err
	}
	user, ok := info.Sys().(*syscall.Stat_t)
	if !ok || !info.IsDir() || info.Mode().Perm() != 0700 {
		return deployment{}, errors.New("invalid Xray runtime directory")
	}
	project := "papiliovpn-xray-node"
	if dir != filepath.Join("/opt", project) {
		sum := sha256.Sum256([]byte(dir))
		project += "-" + hex.EncodeToString(sum[:6])
	}
	return deployment{
		dir: dir, release: release, slot: slot, project: project,
		state: filepath.Join(dir, "components", "compose.json"),
		env: append(os.Environ(),
			"XRAY_NODE_IMAGE="+image, "XRAY_NODE_RUN_DIR="+runtime,
			"XRAY_NODE_UID="+strconv.FormatUint(uint64(user.Uid), 10),
			"XRAY_NODE_GID="+strconv.FormatUint(uint64(user.Gid), 10)),
	}, nil
}

func (d deployment) matches(version string) bool {
	return version != "" && strings.HasPrefix(d.slot, "v"+version+".")
}

func (d deployment) command(ctx context.Context, args ...string) *exec.Cmd {
	options := []string{"--host", "unix:///var/run/docker.sock", "compose",
		"--project-name", d.project, "--project-directory", d.dir, "--env-file", "/dev/null",
		"--file", filepath.Join(d.release, "compose.yml"),
	}
	for _, path := range []string{filepath.Join(d.dir, "compose.override.yml"), d.state} {
		if _, err := os.Lstat(path); !errors.Is(err, os.ErrNotExist) {
			options = append(options, "--file", path)
		}
	}
	cmd := exec.CommandContext(ctx, "docker", append(options, args...)...)
	cmd.Env = d.env
	return cmd
}

func (d deployment) run(ctx context.Context, progress io.Writer) error {
	cmd := d.command(ctx, "up", "-d", "--no-deps", "--pull", "never", "xray-node")
	cmd.Stderr, cmd.Stdout = progress, progress
	return cmd.Run()
}

func (d deployment) verify(ctx context.Context, files componentFiles) (string, error) {
	rawID, err := d.command(ctx, "ps", "--quiet", "xray-node").Output()
	if err != nil {
		return "", err
	}
	id := strings.TrimSpace(string(rawID))
	if len(id) != 64 {
		return "", errors.New("Xray container identity unavailable")
	}
	raw, err := exec.CommandContext(ctx, "docker", "--host", "unix:///var/run/docker.sock",
		"inspect", id).Output()
	if err != nil {
		return "", err
	}
	var containers []struct {
		Config struct{ Cmd []string }
		Mounts []struct {
			Source      string
			Destination string
			RW          bool
		}
	}
	if err := json.Unmarshal(raw, &containers); err != nil {
		return "", err
	}
	if len(containers) != 1 {
		return "", errors.New("Xray container details unavailable")
	}
	container := containers[0]
	if !hasOption(container.Config.Cmd, "-xray", xrayBinary) || !hasOption(container.Config.Cmd, "-assets", xrayAssets) {
		return "", errors.New("Xray container uses different binary or asset paths")
	}
	for _, expected := range files.mounts() {
		found := false
		for _, mounted := range container.Mounts {
			if mounted.Source == expected.Source && mounted.Destination == expected.Target && !mounted.RW {
				found = true
				break
			}
		}
		if !found {
			return "", fmt.Errorf("expected read-only mount missing at %s", expected.Target)
		}
	}
	output, err := d.command(ctx, "exec", "-T", "xray-node", xrayBinary, "version").Output()
	if err != nil {
		return "", err
	}
	fields := strings.Fields(string(output))
	if len(fields) < 2 || fields[0] != "Xray" {
		return "", errors.New("unexpected Xray version response")
	}
	return fields[1], nil
}

func hasOption(args []string, name, value string) bool {
	var actual string
	for index := 0; index < len(args); index++ {
		arg := strings.TrimPrefix(args[index], "-")
		key, supplied, inline := strings.Cut(arg, "=")
		if strings.TrimPrefix(key, "-") != strings.TrimPrefix(name, "-") {
			continue
		}
		if inline {
			actual = supplied
		} else if index+1 < len(args) {
			index++
			actual = args[index]
		}
	}
	return actual == value
}

func (files componentFiles) mounts() []componentMount {
	var mounts []componentMount
	for _, entry := range [][2]string{{files.Core, xrayBinary}, {files.GeoIP, xrayAssets + "/geoip.dat"}, {files.GeoSite, xrayAssets + "/geosite.dat"}} {
		if entry[0] != "" {
			mounts = append(mounts, componentMount{Type: "bind", Source: entry[0], Target: entry[1], ReadOnly: true})
		}
	}
	return mounts
}

func readFiles(path string) (componentFiles, error) {
	var files componentFiles
	file, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		return files, nil
	}
	if err != nil {
		return files, err
	}
	defer file.Close()
	var config composeFiles
	if err := json.NewDecoder(io.LimitReader(file, 64<<10)).Decode(&config); err != nil {
		return files, err
	}
	for _, mount := range config.Services["xray-node"].Volumes {
		switch mount.Target {
		case xrayBinary:
			files.Core = mount.Source
		case xrayAssets + "/geoip.dat":
			files.GeoIP = mount.Source
		case xrayAssets + "/geosite.dat":
			files.GeoSite = mount.Source
		}
	}
	return files, nil
}

func (d deployment) write(files componentFiles) error {
	if files == (componentFiles{}) {
		err := os.Remove(d.state)
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}
	temp, err := os.CreateTemp(filepath.Dir(d.state), ".compose-")
	if err != nil {
		return err
	}
	defer os.Remove(temp.Name())
	data := composeFiles{Services: map[string]componentService{"xray-node": {Volumes: files.mounts()}}}
	err = json.NewEncoder(temp).Encode(data)
	if closeErr := temp.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	return os.Rename(temp.Name(), d.state)
}
