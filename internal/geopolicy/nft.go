// Package geopolicy applies host-side destination policies to VPN interfaces.
package geopolicy

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/netip"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
)

type Request struct {
	Interfaces []string
	File       string
	SHA256     string
	Group      string
}

type Status struct {
	Interface string `json:"interface"`
	Active    bool   `json:"active"`
	Group     string `json:"group,omitempty"`
	SHA256    string `json:"sha256,omitempty"`
	IPv4      int    `json:"ipv4_prefixes"`
	IPv6      int    `json:"ipv6_prefixes"`
}

const (
	tablePrefix = "papiliovpn_geo_"
	owner       = "papiliovpn-geoip-v1"
)

var (
	ifacePattern = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._-]{0,14}$`)
	groupPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]*$`)
)

type table struct {
	Status
	name   string
	handle uint64
}

func nameFor(iface string) string {
	sum := sha256.Sum256([]byte(iface))
	return tablePrefix + hex.EncodeToString(sum[:8])
}

func Block(ctx context.Context, request Request) ([]Status, error) {
	if err := validInterfaces(request.Interfaces); err != nil {
		return nil, err
	}
	group := strings.ToLower(strings.TrimSpace(request.Group))
	if !groupPattern.MatchString(group) {
		return nil, fmt.Errorf("%w: provide a GeoIP group name", ErrInvalidRequest)
	}
	prefixes, err := readGroup(ctx, request.File, request.SHA256, group)
	if err != nil {
		return nil, err
	}
	if err := checkTunnels(ctx, request.Interfaces); err != nil {
		return nil, err
	}
	tables, err := readTables(ctx, request.Interfaces)
	if err != nil {
		return nil, err
	}

	var ipv4, ipv6 []netip.Prefix
	for _, prefix := range prefixes {
		if prefix.Addr().Is4() {
			ipv4 = append(ipv4, prefix)
		} else {
			ipv6 = append(ipv6, prefix)
		}
	}
	var script bytes.Buffer
	want := make([]Status, 0, len(tables))
	for _, current := range tables {
		next := Status{
			Interface: current.Interface, Active: true, Group: group,
			SHA256: strings.ToLower(request.SHA256), IPv4: len(ipv4), IPv6: len(ipv6),
		}
		want = append(want, next)
		if next == current.Status {
			continue
		}
		comment, err := tableComment(next)
		if err != nil {
			return nil, err
		}
		removeTable(&script, current)
		fmt.Fprintf(&script, "create table inet %s { comment %q; }\n", current.name, comment)
		fmt.Fprintf(&script, "add chain inet %s vpn_forward { type filter hook forward priority -5; policy accept; }\n", current.name)
		if len(ipv4) > 0 {
			addSet(&script, current.name, current.Interface, "ipv4_addr", "ip", ipv4)
		}
		if len(ipv6) > 0 {
			addSet(&script, current.name, current.Interface, "ipv6_addr", "ip6", ipv6)
		}
	}
	return apply(ctx, request.Interfaces, &script, want)
}

func List(ctx context.Context, interfaces []string) ([]Status, error) {
	if err := validInterfaces(interfaces); err != nil {
		return nil, err
	}
	tables, err := readTables(ctx, interfaces)
	if err != nil {
		return nil, err
	}
	result := make([]Status, 0, len(tables))
	for _, current := range tables {
		result = append(result, current.Status)
	}
	return result, nil
}

func Clear(ctx context.Context, interfaces []string) ([]Status, error) {
	if err := validInterfaces(interfaces); err != nil {
		return nil, err
	}
	tables, err := readTables(ctx, interfaces)
	if err != nil {
		return nil, err
	}
	var script bytes.Buffer
	want := make([]Status, 0, len(tables))
	for _, current := range tables {
		removeTable(&script, current)
		want = append(want, Status{Interface: current.Interface})
	}
	return apply(ctx, interfaces, &script, want)
}

func validInterfaces(interfaces []string) error {
	if len(interfaces) == 0 {
		return fmt.Errorf("%w: select at least one tunnel interface", ErrInvalidRequest)
	}
	seen := make(map[string]bool, len(interfaces))
	for _, name := range interfaces {
		if !ifacePattern.MatchString(name) || seen[name] {
			return fmt.Errorf("%w: invalid or duplicate tunnel interface %q", ErrInvalidRequest, name)
		}
		seen[name] = true
	}
	return nil
}

func checkTunnels(ctx context.Context, interfaces []string) error {
	output, err := exec.CommandContext(ctx, "ip", "-json", "-details", "link", "show").Output()
	if err != nil {
		return fmt.Errorf("inspect Linux interfaces: %w", err)
	}
	var links []struct {
		Name string `json:"ifname"`
		Info struct {
			Kind string `json:"info_kind"`
			Data struct {
				Type string `json:"type"`
			} `json:"info_data"`
		} `json:"linkinfo"`
	}
	if err := json.Unmarshal(output, &links); err != nil {
		return err
	}
	tunnels := make(map[string]bool, len(links))
	for _, link := range links {
		switch link.Info.Kind {
		case "wireguard", "ovpn", "ovpn-dco":
			tunnels[link.Name] = true
		case "tun":
			tunnels[link.Name] = link.Info.Data.Type == "tun"
		}
	}
	for _, name := range interfaces {
		if !tunnels[name] {
			return fmt.Errorf("interface %q must be an existing WireGuard, OpenVPN DCO or TUN interface", name)
		}
	}
	return nil
}

func readTables(ctx context.Context, interfaces []string) ([]table, error) {
	output, err := exec.CommandContext(ctx, "nft", "-json", "list", "tables").Output()
	if err != nil {
		return nil, nftError(err)
	}
	var state struct {
		Objects []struct {
			Table *struct {
				Family  string `json:"family"`
				Name    string `json:"name"`
				Handle  uint64 `json:"handle"`
				Comment string `json:"comment"`
			} `json:"table"`
		} `json:"nftables"`
	}
	if err := json.Unmarshal(output, &state); err != nil {
		return nil, err
	}
	result := make([]table, len(interfaces))
	selected := make(map[string]int, len(interfaces))
	for i, name := range interfaces {
		result[i] = table{Status: Status{Interface: name}, name: nameFor(name)}
		selected[result[i].name] = i
	}
	for _, object := range state.Objects {
		t := object.Table
		if t == nil || t.Family != "inet" {
			continue
		}
		i, ok := selected[t.Name]
		if !ok {
			continue
		}
		current := &result[i]
		status, ok := readComment(t.Comment, current.Interface)
		if !ok || t.Handle == 0 {
			return nil, fmt.Errorf("nftables table %q is not a recognized Main Node policy for %q", t.Name, current.Interface)
		}
		current.Status, current.handle = status, t.Handle
	}
	return result, nil
}

func tableComment(status Status) (string, error) {
	digest, err := hex.DecodeString(status.SHA256)
	if err != nil {
		return "", err
	}
	comment := fmt.Sprintf("%s %s %s %s %d %d", owner, status.Interface, status.Group,
		base64.RawURLEncoding.EncodeToString(digest), status.IPv4, status.IPv6)
	if len(comment) > 127 {
		return "", errors.New("the GeoIP group label is too long for the nftables policy record")
	}
	return comment, nil
}

func readComment(comment, iface string) (Status, bool) {
	fields := strings.Fields(comment)
	if len(fields) != 6 || fields[0] != owner || fields[1] != iface || !groupPattern.MatchString(fields[2]) {
		return Status{}, false
	}
	digest, digestErr := base64.RawURLEncoding.DecodeString(fields[3])
	ipv4, err4 := strconv.Atoi(fields[4])
	ipv6, err6 := strconv.Atoi(fields[5])
	if digestErr != nil || len(digest) != sha256.Size || err4 != nil || err6 != nil || ipv4 < 0 || ipv6 < 0 || (ipv4 == 0 && ipv6 == 0) {
		return Status{}, false
	}
	return Status{Interface: iface, Active: true, Group: fields[2], SHA256: hex.EncodeToString(digest), IPv4: ipv4, IPv6: ipv6}, true
}

func addSet(script *bytes.Buffer, table, iface, addrType, protocol string, prefixes []netip.Prefix) {
	set := "geo_" + protocol
	fmt.Fprintf(script, "add set inet %s %s { type %s; flags interval; auto-merge; }\n", table, set, addrType)
	fmt.Fprintf(script, "add element inet %s %s {\n", table, set)
	for i, prefix := range prefixes {
		if i > 0 {
			script.WriteString(",\n")
		}
		script.WriteString(prefix.String())
	}
	script.WriteString("\n}\n")
	fmt.Fprintf(script, "add rule inet %s vpn_forward iifname %q %s daddr @%s counter drop\n", table, iface, protocol, set)
}

func removeTable(script *bytes.Buffer, current table) {
	if current.handle != 0 {
		fmt.Fprintf(script, "delete table inet handle %d\n", current.handle)
	}
}

func apply(ctx context.Context, interfaces []string, script *bytes.Buffer, want []Status) ([]Status, error) {
	if script.Len() == 0 {
		return want, nil
	}
	cmd := exec.CommandContext(ctx, "nft", "-f", "-")
	cmd.Stdin = script
	if _, err := cmd.Output(); err != nil {
		return nil, nftError(err)
	}
	got, err := List(ctx, interfaces)
	if err != nil {
		return nil, fmt.Errorf("policy applied but readback failed: %w", err)
	}
	for i, status := range got {
		if status != want[i] {
			return nil, fmt.Errorf("observed policy for %q differs from the requested state", status.Interface)
		}
	}
	return got, nil
}

func nftError(err error) error {
	var status *exec.ExitError
	if errors.As(err, &status) {
		return fmt.Errorf("nftables: %w: %s", err, strings.TrimSpace(string(status.Stderr)))
	}
	return fmt.Errorf("nftables: %w", err)
}
