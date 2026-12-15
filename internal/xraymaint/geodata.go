package xraymaint

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"

	"google.golang.org/protobuf/encoding/protowire"
)

func validationConfig(files componentFiles) (string, error) {
	ip, err := firstGeoCode(files.GeoIP, "private")
	if err != nil {
		return "", fmt.Errorf("geoip: %w", err)
	}
	domain, err := firstGeoCode(files.GeoSite, "cn")
	if err != nil {
		return "", fmt.Errorf("geosite: %w", err)
	}
	config, err := json.Marshal(map[string]any{
		"outbounds": []map[string]string{{"protocol": "freedom", "tag": "direct"}},
		"routing": map[string]any{"rules": []map[string]any{
			{"type": "field", "ip": []string{"geoip:" + ip}, "outboundTag": "direct"},
			{"type": "field", "domain": []string{"geosite:" + domain}, "outboundTag": "direct"},
		}},
	})
	if err != nil {
		return "", err
	}
	return string(config), nil
}

// Both native lists store entries in field 1 and each entry stores its code
// in field 1. Xray checks the selected entries with its own validators.
func firstGeoCode(path, fallback string) (string, error) {
	if path == "" {
		return fallback, nil
	}
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, 128<<20))
	if err != nil {
		return "", err
	}
	var code string
	for len(data) > 0 {
		num, typ, size := protowire.ConsumeField(data)
		if size < 0 {
			return "", protowire.ParseError(size)
		}
		if code == "" && num == 1 && typ == protowire.BytesType {
			_, _, tagSize := protowire.ConsumeTag(data)
			entry, _ := protowire.ConsumeBytes(data[tagSize:size])
			code, err = geoCode(entry)
			if err != nil {
				return "", err
			}
		}
		data = data[size:]
	}
	if code == "" {
		return "", errors.New("no geodata entry with a code")
	}
	return code, nil
}

func geoCode(entry []byte) (string, error) {
	for len(entry) > 0 {
		num, typ, size := protowire.ConsumeField(entry)
		if size < 0 {
			return "", protowire.ParseError(size)
		}
		if num == 1 && typ == protowire.BytesType {
			_, _, tagSize := protowire.ConsumeTag(entry)
			code, _ := protowire.ConsumeString(entry[tagSize:size])
			return code, nil
		}
		entry = entry[size:]
	}
	return "", nil
}
