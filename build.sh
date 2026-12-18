#!/usr/bin/env sh
set -eu

cd "$(dirname "$0")"

VERSION="${VERSION:-1.1.0}"
OUT_DIR="${OUT_DIR:-dist}"
GO="${GO:-go}"
CGO_ENABLED="${CGO_ENABLED:-0}"
LDFLAGS="-s -w -X main.version=${VERSION}"

if ! command -v "$GO" >/dev/null 2>&1; then
  echo "go is not installed or not in PATH" >&2
  exit 1
fi

mkdir -p "$OUT_DIR"

build() {
  os="$1"
  arch="$2"
  suffix=""
  if [ "$os" = "windows" ]; then
    suffix=".exe"
  fi
  output="$OUT_DIR/seedance-image-verifier-${os}-${arch}${suffix}"
  echo "building $output"
  GOOS="$os" GOARCH="$arch" CGO_ENABLED="$CGO_ENABLED" \
    "$GO" build -trimpath -ldflags="$LDFLAGS" -o "$output" .
}

case "${1:-all}" in
  all)
    build linux amd64
    build linux arm64
    build darwin amd64
    build darwin arm64
    ;;
  linux-amd64) build linux amd64 ;;
  linux-arm64) build linux arm64 ;;
  darwin-amd64) build darwin amd64 ;;
  darwin-arm64) build darwin arm64 ;;
  windows-amd64) build windows amd64 ;;
  windows-arm64) build windows arm64 ;;
  *)
    echo "usage: $0 [all|linux-amd64|linux-arm64|darwin-amd64|darwin-arm64|windows-amd64|windows-arm64]" >&2
    exit 2
    ;;
esac

echo "done: $OUT_DIR"
