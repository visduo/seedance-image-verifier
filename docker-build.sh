#!/usr/bin/env sh
set -eu

cd "$(dirname "$0")"

IMAGE="${IMAGE:-seedance-image-verifier}"
VERSION="${VERSION:-1.0.0}"
PLATFORM="${PLATFORM:-linux/amd64}"
OUT_DIR="${OUT_DIR:-dist}"
ARCHIVE="${ARCHIVE:-$OUT_DIR/seedance-image-verifier-${VERSION}-${PLATFORM##*/}.tar}"

if ! command -v docker >/dev/null 2>&1; then
  echo "docker is not installed or not in PATH" >&2
  exit 1
fi
if ! docker info >/dev/null 2>&1; then
  echo "docker daemon is not running" >&2
  exit 1
fi

mkdir -p "$OUT_DIR"

echo "building $IMAGE:$VERSION for $PLATFORM"
docker buildx build \
  --platform "$PLATFORM" \
  --build-arg "VERSION=$VERSION" \
  --tag "$IMAGE:$VERSION" \
  --tag "$IMAGE:latest" \
  --load \
  .

echo "saving $ARCHIVE"
docker save --output "$ARCHIVE" "$IMAGE:$VERSION" "$IMAGE:latest"
chmod 0644 "$ARCHIVE"

echo "done: $ARCHIVE"
