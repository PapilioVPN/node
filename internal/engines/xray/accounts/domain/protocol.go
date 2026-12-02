package domain

// Protocol selects the credential accepted by the target native inbound.
type Protocol string

const (
	VLESS       Protocol = "vless"
	VMess       Protocol = "vmess"
	Trojan      Protocol = "trojan"
	Shadowsocks Protocol = "shadowsocks"
	SS2022      Protocol = "shadowsocks2022"
	Hysteria    Protocol = "hysteria"
	MASQUE      Protocol = "masque"
	WireGuard   Protocol = "wireguard"
)
