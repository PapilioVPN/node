# Main Node Bridge

Main Node serves the same operations over private HTTP and gRPC Unix
sockets. When starting manually, pass `-socket /absolute/private/host.sock`
for HTTP and optionally `-grpc-socket /absolute/private/host-grpc.sock`.
Each socket parent must belong to the daemon user and have mode 0700.

Go clients install the independently versioned
[`github.com/PapilioVPN/node-bridge/bridge`](https://github.com/PapilioVPN/node-bridge).
Both constructors return the same client with `Health`, `Stats`, `Info`,
`Engines`, `GeoIPBlock`, `GeoIPStatus` and `GeoIPClear`. Calls take a
context. A health reply can report a sampler warming up or a stale sample.
An unknown engine runtime leaves `Started` absent.

```go
httpClient, err := bridge.New("/run/papiliovpn-node/host.sock")
if err != nil {
	return err
}
defer httpClient.CloseIdleConnections()

stats, err := httpClient.Stats(ctx)
if err != nil {
	return err
}
fmt.Println(stats.SampledAt, stats.MemTotal)
```

For gRPC, the application owns the connection and closes it when finished.

```go
conn, err := grpc.NewClient("unix:///run/papiliovpn-node/host-grpc.sock",
	grpc.WithTransportCredentials(insecure.NewCredentials()))
if err != nil {
	return err
}
defer conn.Close()

client, err := bridge.NewGRPC(conn)
if err != nil {
	return err
}
info, err := client.Info(ctx)
```

The example credentials apply to a local socket protected by its directory.
Use the caller's authenticated transport when dialing through a remote
connector. The management listeners also apply and clear
[tunnel GeoIP policies](geoip.md#bridge). Host installation and Xray
component maintenance run through the local CLI.

For a remote Worker, use the [health connector](install.md#install-the-health-connector).
Pass a gRPC connection configured with the connector CA and Worker client
certificate into `bridge.NewGRPC`. The connector forwards `Health`, `Info`
and `Stats` over mTLS to the private gRPC socket. `Info` includes host
capacities, interfaces with addresses, and mounted filesystems. `Stats`
reads the latest one-second CPU, memory, and network sample.

The Maintenance service accepts an immutable request ID and exposes its
saved outcome. It is available on the private sockets with a prepared
maintenance directory. A connector additionally requires the explicitly
configured Worker leaf certificate. See [remote maintenance](install.md#enable-remote-maintenance).
Repeating an ID with the same request returns its existing record. An
interrupted execution is recorded for reconciliation.

The wire schema is [papiliovpn.host.v1](../internal/grpcapi/nodev1/host.proto)
and ships in the Linux package as `host.proto`.
Regenerate with protoc 32.1, protoc-gen-go 1.36.12 and
protoc-gen-go-grpc 1.6.1 using `./scripts/gen-grpc.sh`.
