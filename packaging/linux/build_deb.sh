#!/usr/bin/env bash
set -euo pipefail

VERSION="${1:-0.2.0}"
VERSION="${VERSION#v}"
ARCH="${2:-$(go env GOARCH)}"
STAGE_DIR="$(mktemp -d)"
trap 'rm -rf "$STAGE_DIR"' EXIT

OUT_DIR="dist"
mkdir -p "$OUT_DIR"
PKG_ROOT="${STAGE_DIR}/gort_${VERSION}_linux_${ARCH}"
mkdir -p "${PKG_ROOT}/DEBIAN" "${PKG_ROOT}/usr/bin" "${PKG_ROOT}/usr/share/doc/gort"

CGO_ENABLED=0 GOOS=linux GOARCH="${ARCH}" go build -trimpath \
  -ldflags="-s -w -X main.version=${VERSION}" \
  -o "${PKG_ROOT}/usr/bin/gort" ./cmd/gort
chmod 0755 "${PKG_ROOT}/usr/bin/gort"

cp LICENSE README.md "${PKG_ROOT}/usr/share/doc/gort/"

cat > "${PKG_ROOT}/DEBIAN/control" <<EOF
Package: gort
Version: ${VERSION}
Section: utils
Priority: optional
Architecture: ${ARCH}
Maintainer: Beyazit Kelceoglu <kelceoglubeyazit@gmail.com>
Homepage: https://github.com/bkelceoglu/go-rt
Description: Enterprise AI Red Teaming & Multi-Format File IPI Security Engine
 Zero-CGO single-binary AI Red Teaming engine featuring Multi-Turn File-Based
 Crescendo, 9-format File IPI generation, OpenAPI upload discovery, and an
 embedded Web Command Center.
EOF

chmod 0755 "${PKG_ROOT}" "${PKG_ROOT}/DEBIAN" "${PKG_ROOT}/usr" "${PKG_ROOT}/usr/bin" "${PKG_ROOT}/usr/share" "${PKG_ROOT}/usr/share/doc" "${PKG_ROOT}/usr/share/doc/gort"
chmod 0644 "${PKG_ROOT}/DEBIAN/control" "${PKG_ROOT}/usr/share/doc/gort/LICENSE" "${PKG_ROOT}/usr/share/doc/gort/README.md"

dpkg-deb --build --root-owner-group "${PKG_ROOT}" "${OUT_DIR}/gort_${VERSION}_linux_${ARCH}.deb"
