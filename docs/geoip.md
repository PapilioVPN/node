# GeoIP policy for VPN tunnels

Main Node can block traffic forwarded from WireGuard and OpenVPN tunnels to
destination IP addresses in a named GeoIP group. Use a V2Ray-compatible
`geoip.dat` file and a SHA-256 digest from a source you trust. Group names
are case-insensitive.

```sh
sudo papiliovpn-node geoip block --file /srv/geoip.dat --sha256 "$geoip_sha" --group private wg0 tun0
sudo papiliovpn-node geoip status wg0 tun0
sudo papiliovpn-node geoip clear tun0
```

Replace `wg0` and `tun0` with the actual tunnel interface names. Run these
commands in the Linux network namespace that contains the tunnel interfaces,
with `ip`, `nft` and permission to administer its firewall. The rule applies
to IPv4 and IPv6 packets that enter the forwarding hook from the selected
tunnels. It matches the destination IP address.

Each interface has one policy. Run `block` again with a new digest, file
or group to replace it. Main Node verifies the digest and reads the selected
group once per command, then applies all selected interface changes in one
nftables transaction. The kernel handles packet matching while the tunnels
keep running. An invalid file, missing group or unsupported interface leaves
existing policy in place. `clear` removes the policies for the named
interfaces and can be repeated.

Each command returns a JSON array with one result per selected interface.
Active entries report the group, file digest and number of unique source
prefixes in each address family. Status is read from the live ruleset.
Reapply the policy after reboot or a firewall ruleset reset.

## Bridge

The Main Node Bridge has the same block, status and clear operations on
the private HTTP and gRPC sockets. Place each approved `geoip.dat` on Main
Node first, with its lowercase SHA-256 digest as the filename.

```sh
sudo install -d -m 0700 /var/lib/papiliovpn-node /var/lib/papiliovpn-node/geoip
sudo install -m 0600 /srv/geoip.dat "/var/lib/papiliovpn-node/geoip/$geoip_sha.dat"
```

Set `-geoip-dir` to an absolute directory to override the default. The
Bridge sends the digest, group and ordered interfaces. Main Node verifies
the file against the digest before applying the policy.

```go
policies, err := client.GeoIPBlock(ctx, bridge.GeoIPRequest{
    Interfaces: []string{"wg0", "tun0"},
    Group:      "ir",
    SHA256:     digest,
})
```

Use `GeoIPStatus(ctx, "wg0", "tun0")` to observe the applied digest. Run
`GeoIPClear` with the same interface arguments to remove the policies.
After a connection failure, check the live policy before retrying an update.

See the [installation guide](install.md#update-xray-components) for native
Xray GeoIP and GeoSite updates. The tunnel firewall uses IP prefixes from the
[GeoIP format](https://github.com/v2fly/v2ray-core/blob/master/app/router/routercommon/common.proto)
and [nftables interval sets](https://netfilter.org/projects/nftables/manpage.html).
