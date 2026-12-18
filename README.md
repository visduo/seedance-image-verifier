---
translations:
  zh-CN: README.zh-CN.md
---
# Seedance Image Verifier

Checks remote image URLs for Seedance reference images and returns the width, height, aspect ratio, MIME type and byte size. It reads only the image header, so it does not download whole images.

## What it does

- Accepts a batch of up to 30 image URLs in one request.
- Resolves the host, rejects private and loopback addresses, then connects to the resolved public IP.
- Sends `Range: bytes=0-262143` and decodes only the header of JPEG, PNG, GIF, WebP, BMP and TIFF files.
- Rejects redirects, unsupported formats, images that cannot be read, and images whose size cannot be determined.
- Checks width, height, aspect ratio and byte size against configurable limits.
- Caches successful results in memory for 5 minutes.
- Needs no database and no third-party Go module.

The service never decodes full pixels and never stores images on disk.

## API

### Health

    GET /healthz

    {"status":"ok"}

### Verify

    POST /verify
    Content-Type: application/json
    X-Verify-Key: YOUR_SHARED_SECRET

    {"urls":["https://cdn.example.com/a.jpg","https://cdn.example.com/b.png"]}

The response keeps the request order in `i`:

    {
      "results": [
        {"i":0,"ok":true,"width":1024,"height":768,"ratio":1.3333,"mime":"image/jpeg","format":"jpeg","bytes":123456},
        {"i":1,"ok":false,"code":"image.width","message":"width 260 is below the minimum 300"}
      ]
    }

The service does not echo the image URL in the response.

## Errors

| Code | Meaning |
| --- | --- |
| `image.url_invalid` | The URL is empty, malformed, not HTTP(S), has credentials, or uses a port other than 80/443 |
| `image.unreachable` | The host cannot be resolved, resolves to a non-public address, or the download failed |
| `image.redirect` | The image replied with a redirect |
| `image.timeout` | The request exceeded its deadline |
| `image.size_unknown` | The image did not report a usable size |
| `image.too_large` | The image exceeds `MAX_BYTES` |
| `image.type` | The file is not JPEG, PNG, GIF, WebP or BMP |
| `image.unreadable` | The image header cannot be decoded |
| `image.width` | The width is outside `MIN_WIDTH`–`MAX_WIDTH` |
| `image.height` | The height is outside `MIN_HEIGHT`–`MAX_HEIGHT` |
| `image.aspect_ratio` | `width / height` is outside `MIN_RATIO`–`MAX_RATIO` |

## Configuration

All settings are environment variables.

| Name | Default | Description |
| --- | --- | --- |
| `LISTEN` | `127.0.0.1:8787` | Listen address |
| `VERIFY_KEY` | required | Shared secret for `X-Verify-Key` |
| `MIN_WIDTH` | `300` | Minimum image width |
| `MIN_HEIGHT` | `300` | Minimum image height |
| `MAX_WIDTH` | `6000` | Maximum image width |
| `MAX_HEIGHT` | `6000` | Maximum image height |
| `MIN_RATIO` | `0.40` | Minimum `width / height` |
| `MAX_RATIO` | `2.50` | Maximum `width / height` |
| `MAX_BYTES` | `31457280` | Maximum image size in bytes |
| `HEADER_BYTES` | `262144` | Bytes read from the image header |
| `MAX_URLS` | `30` | URLs per request |
| `CONCURRENCY` | `8` | Image downloads in flight |
| `REQUEST_TIMEOUT` | `8s` | Whole batch deadline |
| `CONNECT_TIMEOUT` | `3s` | TCP and TLS connect timeout |
| `CACHE_TTL` | `5m` | Successful result cache lifetime |
| `CACHE_ENTRIES` | `4096` | Result cache size, 0 disables it |
| `ALLOW_PRIVATE_IPS` | `false` | Allow private addresses, for testing only |
| `ALLOWED_HOSTS` | empty | Optional comma-separated host allowlist |

If `ALLOWED_HOSTS` is set, only those hosts are accepted. Each entry is `host` or `host:port`.

## Build from source

On the server, with Go 1.22 or later:

    ./build.sh linux-amd64

The binary is written to `dist/seedance-image-verifier-linux-amd64`. Use `linux-arm64` on ARM servers. `./build.sh` without an argument builds Linux, macOS and Windows binaries for amd64 and arm64.

    VERSION=1.1.0 OUT_DIR=/tmp/out ./build.sh linux-amd64

`VERSION` is embedded in the startup log, `OUT_DIR` selects the output directory, and `GO` selects a different Go binary.

## Docker image

Build the Linux image and export an offline archive:

    ./docker-build.sh

The default output is `dist/seedance-image-verifier-1.1.0-amd64.tar`, tagged as `seedance-image-verifier:1.1.0` and `seedance-image-verifier:latest`.

    PLATFORM=linux/arm64 ./docker-build.sh
    VERSION=1.1.1 IMAGE=registry.example.com/seedance-image-verifier ./docker-build.sh

On the server, import the archive:

    docker load --input seedance-image-verifier-1.1.0-amd64.tar

The service reads its settings from the environment. See `.env.example` for every variable.

    docker run -d --name seedance-image-verifier \
      --restart unless-stopped \
      --env-file .env \
      -p 127.0.0.1:8787:8787 \
      --read-only \
      --tmpfs /tmp:size=16m,noexec,nosuid \
      --security-opt no-new-privileges \
      --cap-drop ALL \
      seedance-image-verifier:1.1.0

The image listens on `0.0.0.0:8787` inside the container and runs as UID `10001`.

## Run with Docker Compose

    cp .env.example .env
    docker compose up -d

`docker-compose.yml` builds the image when it is missing, keeps the port on `127.0.0.1`, drops every capability and mounts a read-only root filesystem.

## Run directly without Docker

    ./build.sh linux-amd64
    VERIFY_KEY='replace-with-a-long-random-secret' \
      ./dist/seedance-image-verifier-linux-amd64

## Run with systemd

    sudo useradd --system --no-create-home --shell /usr/sbin/nologin seedance-verify
    sudo install -m 0755 dist/seedance-image-verifier-linux-amd64 /usr/local/bin/seedance-image-verifier
    sudo install -d -m 0750 -o root -g seedance-verify /etc/seedance-image-verifier
    sudo install -m 0640 -o root -g seedance-verify .env.example /etc/seedance-image-verifier/env
    sudo install -m 0644 deploy/seedance-image-verifier.service /etc/systemd/system/
    sudo systemctl daemon-reload
    sudo systemctl enable --now seedance-image-verifier

Edit `/etc/seedance-image-verifier/env` and set a long random `VERIFY_KEY` before starting the service. The service file reads that file through `EnvironmentFile`.

## Put it behind HTTPS

The service itself speaks HTTP. Terminate TLS in nginx or another reverse proxy and keep the service on `127.0.0.1`. `deploy/nginx.conf` is a starting point.

If the New API gateway runs on another machine, bind to the private network address instead of `127.0.0.1` and restrict the port to the gateway host with a firewall.

## Security notes

- The service fetches arbitrary public URLs by design. Keep it private and require `VERIFY_KEY`.
- It refuses redirects so every download stays on the address that was checked.
- It resolves the host once and dials the resolved IP, which prevents DNS rebinding between the check and the request.
- It rejects loopback, private, link-local, carrier-grade NAT, multicast and reserved addresses.
- Set `ALLOWED_HOSTS` when all reference images come from known image hosts. This is the safest deployment.

## Limits

- Only JPEG, PNG, GIF, WebP, BMP and TIFF are accepted. SVG, HEIC, HEIF and other formats are rejected.
- The byte size comes from `Content-Range` or `Content-Length`. An image that reports neither is rejected with `image.size_unknown`.
- Animated GIF files are checked by their first frame header.
- The cache key is the URL. A short `CACHE_TTL` bounds staleness when an image is replaced at the same URL.
