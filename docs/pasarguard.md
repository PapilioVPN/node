# PasarGuard Node coverage

PasarGuard Node v0.5.7 at `739eab94` is the behavioral reference. PapilioVPN
uses independently installed engine Nodes. Main Node serves host observations
and owns selection and installation of engine packages.

| Reference operations | PapilioVPN owner and contract |
| --- | --- |
| `GetSystemStats` | Main Node returns CPU count and utilization, memory usage and network deltas through `GET /v1/host/stats`. Engine uptime comes from the relevant engine runtime; Main Node provides host uptime through `GET /v1/host/info`. |
| `GetBaseInfo` | Engine Nodes report their own lifecycle, runtime and versions. Main Node reads those observations through `GET /v1/host/engines` and reports its own version through `GET /v1/host/info`. |
| `Start`, `Stop`, `GetLogs`, `GetBackendStats` | The engine Node owns process or interface lifecycle, logs, and runtime measurements. Capabilities and fields vary by engine. |
| `GetStats`, `GetOutboundsLatency`, `GetUserOnlineStats`, `GetUserOnlineIpListStats` | The engine Node owns the native counters, probes and connection evidence. Core API associates those observations with product identities. |
| `SyncUser`, `SyncUsers`, `SyncUsersChunked` | The engine Node owns application of user or peer state. A full authorized replacement and bounded deltas have different effects. |
| `ListRoutingRules`, `GetBalancerInfo`, `TestRoute`, `AddRoutingRule`, `RemoveRoutingRule`, `OverrideBalancerTarget` | Xray Node owns evaluation and changes to the Xray router. |

The host sampler keeps the reference's one-second measurement window and
CPU and network counter definitions. Main Node retains the latest sample so
concurrent readers share one measurement. Warm-up and sample age are visible
in the response.

The Panel reference also exposes maintenance outside the Node RPC service.
Main Node installs a pinned engine package, repairs the same release and
explicitly replaces an installed engine package through its upstream
installer. The Main Node package has a separate service upgrade with a
readiness check and restoration on failure. The Xray binary and geodata
can be updated independently through the Main Node CLI. It verifies the
deployed mounts and validates through Xray Node before reporting success.
Dashboard enrollment and fleet operations belong to Core API.

[PasarGuard RPCs](https://github.com/PasarGuard/node/blob/739eab94a9343d9f0035baf7162796844109f4c4/common/service.proto)
· [Host sampler](https://github.com/PasarGuard/node/blob/739eab94a9343d9f0035baf7162796844109f4c4/pkg/sysstats/sys.go)
· [Panel maintenance](https://github.com/PasarGuard/panel/blob/2b75db15cb0019a00252c59f9d1c34e6082a121f/app/operation/node.py)
