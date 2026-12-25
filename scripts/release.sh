#!/usr/bin/env bash
# Builds the release archives into dist/. The web interface must be built.
#
#   scripts/release.sh <version> [arch...]
set -euo pipefail
cd "$(dirname "$0")/.."

version=${1:?version is missing}
shift
[[ $# -gt 0 ]] || set -- amd64 arm64
[[ -f web/dist/index.html ]] || {
  echo "Run npm ci && npm run build in web/ first." >&2
  exit 1
}

rm -rf dist
for arch in "$@"; do
  stage=dist/$arch
  mkdir -p "$stage"
  CGO_ENABLED=0 GOOS=linux GOARCH=$arch go build -trimpath \
    -ldflags "-s -w -X main.version=$version" -o "$stage/verbrauchstracker" ./cmd/verbrauchstracker
  install -m 755 deploy/proxmox/container.sh "$stage/"
  cp LICENSE THIRD_PARTY_LICENSES.txt "$stage/"
  tar -czf "dist/verbrauchstracker_linux_$arch.tar.gz" --owner=0 --group=0 -C "$stage" \
    verbrauchstracker container.sh LICENSE THIRD_PARTY_LICENSES.txt
  rm -r "$stage"
done
cd dist && sha256sum ./*.tar.gz | sed 's# \./# #' >SHA256SUMS
