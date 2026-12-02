package domain

type Usage struct {
	Name                       string
	UplinkBytes, DownlinkBytes int64
	HasUplink, HasDownlink     bool
}
