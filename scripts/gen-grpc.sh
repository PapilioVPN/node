#!/usr/bin/env bash
set -euo pipefail

cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.."
schema=internal/grpcapi/nodev1
protoc -I "$schema" --go_out="paths=source_relative:$schema" \
  --go-grpc_out="paths=source_relative:$schema" "$schema/host.proto" "$schema/maint.proto"
