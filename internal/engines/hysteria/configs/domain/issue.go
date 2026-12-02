package domain

type Issue string

const (
	InvalidYAML       Issue = "invalid_yaml"
	UnsupportedSource Issue = "unsupported_source"
	InvalidListener   Issue = "invalid_listener"
	InvalidStats      Issue = "invalid_traffic_stats"
	InvalidTLS        Issue = "invalid_tls"
	InvalidAuth       Issue = "invalid_auth"
)
