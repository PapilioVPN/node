package engines

const (
	DefaultDir = "/opt"
	version    = "1.0.0"
)

type release struct {
	name      string
	installer asset
	archive   asset
}

type asset struct {
	size   int64
	sha256 string
}

// Digests and exact sizes are from the v1.0.0 GitHub release assets.
var releases = []release{
	{"xray",
		asset{16639, "e5f220f530d57f6ba622f3832bdce0aaef8ff34accdac83646dacb3fd582d644"},
		asset{62702932, "33f878151aec5814f30f10311841a8f157889ca13815fdacaac2fcbf306b6bed"}},
	{"wireguard",
		asset{17734, "344f80f07e955ddace262f8dfd76680dc19254368be77809c78b93e0226e80d7"},
		asset{26088034, "a3548fe38533e3240f917446948d142b3754a715beb14ba1751e9294e420a82c"}},
	{"openvpn",
		asset{18191, "c6091848d3c3a0c9b60d47c428af7e90c4752b4856ea8c796528f699e6545de1"},
		asset{25730525, "5c87fc10ba8d413183afba4c2f608f4860922732ca5f5b64182ece49798f0a87"}},
}

func (r release) stem() string { return r.name + "-node-" + version + "-linux-amd64" }
