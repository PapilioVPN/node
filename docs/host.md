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

Add the matching path and operation grant to the existing Node configuration:

```yaml
host:
  xray_socket: /run/papilio/xray/stats.sock
access:
  controllers:
    - id: spiffe://papilio/core
      allow: [host.stats.read]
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
