package geopolicy

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/netip"
	"path/filepath"
	"slices"
	"strings"

	"github.com/PapilioVPN/node/v2/internal/artifact"
	"google.golang.org/protobuf/encoding/protowire"
)

const maxGeoIPSize = 128 << 20

func readGroup(ctx context.Context, path, digest, group string) ([]netip.Prefix, error) {
	want, err := hex.DecodeString(digest)
	if err != nil || len(want) != sha256.Size || !filepath.IsAbs(path) {
		return nil, errors.New("provide an absolute GeoIP file path and a SHA-256 digest")
	}
	file, size, err := artifact.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	if size == 0 || size > maxGeoIPSize {
		return nil, errors.New("unsupported GeoIP file size")
	}
	sum := sha256.New()
	data, err := io.ReadAll(io.TeeReader(io.LimitReader(file, size+1), sum))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) != size || !slices.Equal(sum.Sum(nil), want) {
		return nil, errors.New("GeoIP file does not match the supplied digest")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return findGroup(data, group)
}

// findGroup reads the GeoIPList envelope and scans group labels before
// decoding CIDRs for the selected group.
func findGroup(data []byte, group string) ([]netip.Prefix, error) {
	var selected []byte
	for len(data) > 0 {
		num, typ, size := protowire.ConsumeField(data)
		if size < 0 {
			return nil, protowire.ParseError(size)
		}
		if num == 1 && typ == protowire.BytesType {
			entry := bytesField(data[:size])
			name, err := groupName(entry)
			if err != nil {
				return nil, err
			}
			if strings.EqualFold(name, group) {
				if selected != nil {
					return nil, fmt.Errorf("GeoIP group %q appears more than once", group)
				}
				selected = entry
			}
		}
		data = data[size:]
	}
	if selected == nil {
		return nil, fmt.Errorf("GeoIP group %q was not found", group)
	}
	prefixes, err := groupPrefixes(selected)
	if err != nil {
		return nil, fmt.Errorf("GeoIP group %q: %w", group, err)
	}
	return prefixes, nil
}

func groupName(data []byte) (string, error) {
	for len(data) > 0 {
		num, typ, n := protowire.ConsumeField(data)
		if n < 0 {
			return "", protowire.ParseError(n)
		}
		if num == 1 && typ == protowire.BytesType {
			return string(bytesField(data[:n])), nil
		}
		data = data[n:]
	}
	return "", nil
}

func groupPrefixes(data []byte) ([]netip.Prefix, error) {
	seen := map[netip.Prefix]struct{}{}
	inverse := false
	for len(data) > 0 {
		num, typ, n := protowire.ConsumeField(data)
		if n < 0 {
			return nil, protowire.ParseError(n)
		}
		switch {
		case num == 2 && typ == protowire.BytesType:
			prefix, err := decodePrefix(bytesField(data[:n]))
			if err != nil {
				return nil, err
			}
			seen[prefix] = struct{}{}
		case num == 3 && typ == protowire.VarintType:
			inverse = varintField(data[:n]) != 0
		}
		data = data[n:]
	}
	if inverse {
		return nil, errors.New("inverse GeoIP groups are unsupported")
	}
	if len(seen) == 0 {
		return nil, errors.New("the group contains no IP prefixes")
	}
	prefixes := make([]netip.Prefix, 0, len(seen))
	for prefix := range seen {
		prefixes = append(prefixes, prefix)
	}
	slices.SortFunc(prefixes, netip.Prefix.Compare)
	return prefixes, nil
}

func decodePrefix(data []byte) (netip.Prefix, error) {
	var address netip.Addr
	var bits uint64
	for len(data) > 0 {
		num, typ, n := protowire.ConsumeField(data)
		if n < 0 {
			return netip.Prefix{}, protowire.ParseError(n)
		}
		switch {
		case num == 1 && typ == protowire.BytesType:
			address, _ = netip.AddrFromSlice(bytesField(data[:n]))
		case num == 2 && typ == protowire.VarintType:
			bits = varintField(data[:n])
		}
		data = data[n:]
	}
	if !address.IsValid() || bits > uint64(address.BitLen()) {
		return netip.Prefix{}, errors.New("invalid CIDR in the GeoIP file")
	}
	return netip.PrefixFrom(address, int(bits)).Masked(), nil
}

// These helpers receive complete fields already checked by ConsumeField.
func bytesField(field []byte) []byte {
	_, _, size := protowire.ConsumeTag(field)
	value, _ := protowire.ConsumeBytes(field[size:])
	return value
}

func varintField(field []byte) uint64 {
	_, _, size := protowire.ConsumeTag(field)
	value, _ := protowire.ConsumeVarint(field[size:])
	return value
}
