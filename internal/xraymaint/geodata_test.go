package xraymaint

import (
	"os"
	"path/filepath"
	"testing"

	"google.golang.org/protobuf/encoding/protowire"
)

func TestGeoCodeChecksWholeListFraming(t *testing.T) {
	entry := protowire.AppendTag(nil, 1, protowire.BytesType)
	entry = protowire.AppendString(entry, "CUSTOM")
	data := protowire.AppendTag(nil, 1, protowire.BytesType)
	data = protowire.AppendBytes(data, entry)
	path := filepath.Join(t.TempDir(), "geosite.dat")
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	code, err := firstGeoCode(path, "cn")
	if err != nil || code != "CUSTOM" {
		t.Fatalf("read code: %q, %v", code, err)
	}
	if err := os.WriteFile(path, append(data, 0), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := firstGeoCode(path, "cn"); err == nil {
		t.Fatal("accepted invalid framing after the first entry")
	}
}
