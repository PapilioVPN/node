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
