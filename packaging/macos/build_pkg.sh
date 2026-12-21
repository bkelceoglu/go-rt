#!/usr/bin/env bash
set -euo pipefail

VERSION="${1:-0.2.0}"
VERSION="${VERSION#v}"
STAGE_DIR="$(mktemp -d)"
trap 'rm -rf "$STAGE_DIR"' EXIT

OUT_DIR="dist"
mkdir -p "$OUT_DIR" "${STAGE_DIR}/root/usr/local/bin"

CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 go build -trimpath \
  -ldflags="-s -w -X main.version=${VERSION}" \
  -o "${STAGE_DIR}/gort_amd64" ./cmd/gort

CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go build -trimpath \
  -ldflags="-s -w -X main.version=${VERSION}" \
  -o "${STAGE_DIR}/gort_arm64" ./cmd/gort

lipo -create -output "${STAGE_DIR}/root/usr/local/bin/gort" \
  "${STAGE_DIR}/gort_amd64" "${STAGE_DIR}/gort_arm64"
chmod 0755 "${STAGE_DIR}/root/usr/local/bin/gort"

pkgbuild \
  --root "${STAGE_DIR}/root" \
  --identifier "com.github.bkelceoglu.go-rt" \
  --version "${VERSION}" \
  --install-location "/" \
  "${OUT_DIR}/gort_${VERSION}_darwin_universal.pkg"
