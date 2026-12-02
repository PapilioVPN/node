# System statistics

Node serves the same seven system stats fields on both transports:

- gRPC `service.NodeService/GetSystemStats` with an empty request
- HTTPS `GET /stats/system` with an `application/x-protobuf` response containing
  `SystemStatsResponse`

Both routes require a verified controller certificate with the
`host.stats.read` grant. They share one sampler and one connection to the
engine. The request reads the last completed host sample from memory and
asks the engine for uptime once. Memory totals are bytes, CPU usage is a
percentage, and network values are byte deltas over a one-second window.
The sampler starts a window every 1.5 seconds.

## Connect an existing Xray process

Enable `StatsService` on a private filesystem Unix socket in Xray's JSON.
Keep the socket in a directory that only Xray, Node, and the administrator
can access, with permission for Node to connect.

```json
{
  "api": {
    "tag": "api",
    "listen": "/run/papilio/xray/stats.sock",
    "services": ["StatsService"]
  }
}
```

For a local setup with both listeners, create a private `config.yml` like
this. Supply your Node certificate, private key, and controller trust CA.
The controller's client certificate must contain the URI SAN you grant.

```yaml
http:
  listen: "127.0.0.1:8080"
grpc:
  listen: "127.0.0.1:9090"
tls:
  cert_file: node.pem
  key_file: node.key
  client_ca_file: controllers.pem
host:
  xray_socket: /run/papilio/xray/stats.sock
access:
  controllers:
    - id: spiffe://papilio/core
      allow: [host.stats.read, backend.stats.read, traffic.stats.read]
```

A relative socket path is resolved from the directory containing the Node
configuration. Use the existing `http`, `grpc`, and `tls` sections to enable
the listeners. Node does not start, stop, or modify Xray. It reconnects if
Xray restarts at the same socket path.

Without a configured backend, an authorized caller receives gRPC
`Unavailable` or HTTP 500. With a configured socket but no running stats
service, the result is gRPC `Unavailable` or HTTP 503. These responses
are distinct from the authorization failure.

## Engine runtime statistics

Use gRPC `service.NodeService/GetBackendStats` with an empty request, or
HTTPS `GET /stats/backend`. HTTP returns `BackendStatsResponse` as
`application/x-protobuf`. These routes require `backend.stats.read`
independently of `host.stats.read`.

Every request reads one Xray `GetSysStats` observation from the same
configured socket. The ten fields describe the engine's Go runtime,
including heap, allocation, GC and goroutine counters. They are not host
metrics. Memory sizes are bytes, total GC pause is nanoseconds, and
uptime is seconds. Granting only `backend.stats.read` does not start the
host sampler.

## Traffic counters

Use gRPC `service.NodeService/GetStats`, or HTTPS `GET /stats/` with a
protobuf `StatRequest` body. HTTP returns an `application/x-protobuf`
`StatResponse`. Select one or all users, inbounds, or outbounds. Single
selections require the exact email or tag. A missing counter is omitted.
A present zero is returned as zero. Values are signed 64-bit byte counters.

Use `traffic.stats.read` to observe counters and `traffic.stats.reset`
for read-and-reset. A reset returns the previous value of each counter
included in the response. A read uses one native query and filters results
by exact scope and name. Node does not sample the host or open a new
connection for these requests.

A named reset uses exact uplink and downlink keys. A group reset matches
PasarGuard's single native `QueryStats` call with reset enabled. Xray
matches `user>>>`, `inbound>>>`, or `outbound>>>` by substring before
Node filters the returned records. Avoid including those markers in
tags or user names from other scopes if you rely on group reset. Such
counters can be cleared even when they are not included in the response.

Node admits only one reset at a time. Collection responses are
limited to 4 MiB. Resets are per-counter swaps, not a group transaction
or a billing snapshot. A timeout, oversized response, or other failure
after dispatch does not imply that counters were unchanged. Node does
not retry such a request.
