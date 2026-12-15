package geopolicy

import (
	"context"
	"crypto/sha256"
	"fmt"
	"net/netip"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"google.golang.org/protobuf/encoding/protowire"
)

func TestReadGroup(t *testing.T) {
	input := geoIPEntry("other", false, cidr("192.0.2.1", 99))
	input = append(input, geoIPEntry("SELECTED", false,
		cidr("2001:db8:20::2", 64),
		cidr("198.51.100.11", 24),
		cidr("198.51.100.12", 24),
		cidr("192.0.2.1", 0),
	)...)
	path := filepath.Join(t.TempDir(), "geoip.dat")
	if err := os.WriteFile(path, input, 0600); err != nil {
		t.Fatal(err)
	}
	digest := fmt.Sprintf("%x", sha256.Sum256(input))
	got, err := readGroup(context.Background(), path, digest, "selected")
	if err != nil {
		t.Fatal(err)
	}
	want := []netip.Prefix{
		netip.MustParsePrefix("0.0.0.0/0"),
		netip.MustParsePrefix("198.51.100.0/24"),
		netip.MustParsePrefix("2001:db8:20::/64"),
	}
	if !slices.Equal(got, want) {
		t.Fatalf("readGroup = %v, want %v", got, want)
	}
	if _, err := readGroup(context.Background(), path, strings.Repeat("0", sha256.Size*2), "selected"); err == nil {
		t.Fatal("readGroup accepted a mismatched digest")
	}
}

func TestRejectInvalidGroup(t *testing.T) {
	valid := func() []byte {
		return geoIPEntry("selected", false, cidr("192.0.2.1", 32))
	}
	tests := map[string][]byte{
		"missing":     geoIPEntry("other", false, cidr("192.0.2.1", 32)),
		"empty":       geoIPEntry("selected", false),
		"inverse":     geoIPEntry("selected", true, cidr("192.0.2.1", 32)),
		"mask range":  geoIPEntry("selected", false, cidr("192.0.2.1", 33)),
		"mask wrap":   geoIPEntry("selected", false, cidr("192.0.2.1", 1<<32+32)),
		"duplicate":   append(valid(), valid()...),
		"bad message": append(valid(), 0),
	}
	for name, input := range tests {
		t.Run(name, func(t *testing.T) {
			if _, err := findGroup(input, "selected"); err == nil {
				t.Fatal("findGroup accepted invalid input")
			}
		})
	}
}

func geoIPEntry(group string, inverse bool, prefixes ...[]byte) []byte {
	entry := appendBytes(nil, 1, []byte(group))
	for _, prefix := range prefixes {
		entry = appendBytes(entry, 2, prefix)
	}
	if inverse {
		entry = protowire.AppendVarint(protowire.AppendTag(entry, 3, protowire.VarintType), 1)
	}
	return appendBytes(nil, 1, entry)
}

func cidr(addr string, bits uint64) []byte {
	value := appendBytes(nil, 1, netip.MustParseAddr(addr).AsSlice())
	if bits == 0 {
		return value
	}
	return protowire.AppendVarint(protowire.AppendTag(value, 2, protowire.VarintType), bits)
}

func appendBytes(data []byte, number protowire.Number, field []byte) []byte {
	return protowire.AppendBytes(protowire.AppendTag(data, number, protowire.BytesType), field)
}
