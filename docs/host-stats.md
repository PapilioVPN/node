# Host statistics

On Linux, `GET /v1/host/stats` reads the last completed host sample from the
Main Node's Unix socket. It does not need an engine process and does not start
a sample on demand. A caller can use `sampled_at` to determine how old the
retained sample is.

| Field | Meaning |
| --- | --- |
| `sample_available` | False before the first completed sample. |
| `sampled_at` | UTC timestamp of the last completed sample, omitted during warm-up. |
| `mem_total`, `mem_used` | Host memory in bytes. |
| `cpu_cores` | Logical host CPU count. |
| `cpu_usage` | Percent busy over one second, including I/O wait and steal. |
| `incoming_bandwidth_speed`, `outgoing_bandwidth_speed` | Byte deltas over the one-second window, excluding the loopback interface. |

Memory and network byte values are decimal strings, so JSON consumers can
preserve their full integer range. Engine uptime is an engine measurement
and is not part of this response.

## Host inventory

`GET /v1/host/info` reads the Node version, hostname, distribution, kernel,
architecture, boot time and uptime, CPU model and logical count, load, memory,
swap, root filesystem capacity, mounted filesystems and network interfaces. Capacity values are decimal
strings in bytes. An omitted section or an entry in `unavailable` identifies
a source that could not be read. Docker CLI and TUN device fields report
whether those prerequisites are present on the host.

`GET /v1/host/engines` records the installed release marker and probes the
management socket for each supported engine. `reachable` describes the
management process. `started` describes the tunnel runtime and is omitted
when the runtime could not be observed. When the runtime reports its version
or execution ID, the endpoint includes those values.

`GET /v1/host/health` reads sampler readiness without performing host I/O.
It returns 200 with a sample no more than five seconds old and 503 during
warm-up or when the last sample becomes stale.

See [PasarGuard coverage](pasarguard.md) for the separation between
host measurements and engine observations.
