package settings

import (
	"errors"
	"net/netip"

	"go.yaml.in/yaml/v3"
)

// HTTP describes the listener. An invalid zero Listen means HTTP was not configured.
type HTTP struct {
	Listen netip.AddrPort
}

type httpFile struct {
	Listen yaml.Node `yaml:"listen"`
}

func (f *httpFile) settings() (HTTP, error) {
	if f == nil {
		return HTTP{}, nil
	}
	if f.Listen.Kind != yaml.ScalarNode || f.Listen.ShortTag() != "!!str" {
		return HTTP{}, errors.New("http.listen must be an IP and port")
	}
	addr, err := netip.ParseAddrPort(f.Listen.Value)
	if err != nil || addr.Port() == 0 {
		return HTTP{}, errors.New("http.listen must be an IP and a nonzero port")
	}
	if !addr.Addr().IsLoopback() || addr.Addr().Zone() != "" {
		return HTTP{}, errors.New("http.listen must be a loopback address without a zone")
	}
	return HTTP{Listen: addr}, nil
}
