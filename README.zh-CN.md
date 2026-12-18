---
locale: zh-CN
---
# Seedance 图片校验服务

校验 Seedance 参考图的远程 URL，返回宽度、高度、宽高比、MIME 和字节数。只读取图片文件头，不下载整张图片。

## 功能

- 一次请求最多校验 30 张图片。
- 解析域名后拒绝私有地址和回环地址，并直接连接已解析的公网 IP。
- 发送 `Range: bytes=0-262143`，只解析 JPEG、PNG、GIF、WebP、BMP、TIFF 文件头。
- 拒绝重定向、不支持的格式、无法读取的图片和无法确定大小的图片。
- 按可配置的上下限检查宽度、高度、宽高比和字节数。
- 成功结果在内存中缓存 5 分钟。
- 不需要数据库，也不依赖任何第三方 Go 模块。

服务不会解码完整像素，也不会把图片保存到磁盘。

## 接口

### 健康检查

    GET /healthz

    {"status":"ok"}

### 校验

    POST /verify
    Content-Type: application/json
    X-Verify-Key: YOUR_SHARED_SECRET

    {"urls":["https://cdn.example.com/a.jpg","https://cdn.example.com/b.png"]}

响应通过 `i` 对应请求顺序：

    {
      "results": [
        {"i":0,"ok":true,"width":1024,"height":768,"ratio":1.3333,"mime":"image/jpeg","format":"jpeg","bytes":123456},
        {"i":1,"ok":false,"code":"image.width","message":"width 260 is below the minimum 300"}
      ]
    }

响应不会回显图片 URL。

## 错误码

| 错误码 | 含义 |
| --- | --- |
| `image.url_invalid` | URL 为空、格式错误、不是 HTTP(S)、带用户信息，或端口不是 80/443 |
| `image.unreachable` | 域名无法解析、解析到非公网地址，或下载失败 |
| `image.redirect` | 图片返回重定向 |
| `image.timeout` | 超过请求时限 |
| `image.size_unknown` | 无法确定图片大小 |
| `image.too_large` | 图片超过 `MAX_BYTES` |
| `image.type` | 不是 JPEG、PNG、GIF、WebP、BMP 或 TIFF |
| `image.unreadable` | 图片文件头无法解析 |
| `image.width` | 宽度不在 `MIN_WIDTH`–`MAX_WIDTH` 范围内 |
| `image.height` | 高度不在 `MIN_HEIGHT`–`MAX_HEIGHT` 范围内 |
| `image.aspect_ratio` | `宽度 / 高度` 不在 `MIN_RATIO`–`MAX_RATIO` 范围内 |

## 配置

全部通过环境变量配置。

| 名称 | 默认值 | 说明 |
| --- | --- | --- |
| `LISTEN` | `127.0.0.1:8787` | 监听地址 |
| `VERIFY_KEY` | 必填 | `X-Verify-Key` 共享密钥 |
| `MIN_WIDTH` | `300` | 最小宽度 |
| `MIN_HEIGHT` | `300` | 最小高度 |
| `MAX_WIDTH` | `6000` | 最大宽度 |
| `MAX_HEIGHT` | `6000` | 最大高度 |
| `MIN_RATIO` | `0.40` | 最小宽高比 |
| `MAX_RATIO` | `2.50` | 最大宽高比 |
| `MAX_BYTES` | `31457280` | 最大字节数 |
| `HEADER_BYTES` | `262144` | 读取的文件头字节数 |
| `MAX_URLS` | `30` | 单次请求 URL 数量 |
| `CONCURRENCY` | `8` | 并发下载数 |
| `REQUEST_TIMEOUT` | `8s` | 整批请求时限 |
| `CONNECT_TIMEOUT` | `3s` | TCP 和 TLS 连接时限 |
| `CACHE_TTL` | `5m` | 成功结果缓存时间 |
| `CACHE_ENTRIES` | `4096` | 缓存条数，0 表示关闭 |
| `ALLOW_PRIVATE_IPS` | `false` | 允许私有地址，仅用于测试 |
| `ALLOWED_HOSTS` | 空 | 可选的逗号分隔域名白名单 |

设置 `ALLOWED_HOSTS` 后只接受列表中的域名。每项为 `host` 或 `host:port`。

## 从源码编译

服务器安装 Go 1.22 或更高版本后执行：

    ./build.sh linux-amd64

二进制输出到 `dist/seedance-image-verifier-linux-amd64`。ARM 服务器使用 `linux-arm64`。不带参数执行 `./build.sh` 会编译 Linux、macOS 和 Windows 的 amd64 与 arm64 版本。

    VERSION=1.1.0 OUT_DIR=/tmp/out ./build.sh linux-amd64

`VERSION` 会写入启动日志，`OUT_DIR` 指定输出目录，`GO` 可指定其他 Go 可执行文件。

## Docker 镜像

构建 Linux 镜像并导出离线包：

    ./docker-build.sh

默认输出 `dist/seedance-image-verifier-1.1.0-amd64.tar`，同时标记 `seedance-image-verifier:1.1.0` 和 `seedance-image-verifier:latest`。

    PLATFORM=linux/arm64 ./docker-build.sh
    VERSION=1.1.1 IMAGE=registry.example.com/seedance-image-verifier ./docker-build.sh

在服务器上导入：

    docker load --input seedance-image-verifier-1.1.0-amd64.tar

服务通过环境变量读取配置，完整列表见 `.env.example`。

    docker run -d --name seedance-image-verifier \
      --restart unless-stopped \
      --env-file .env \
      -p 127.0.0.1:8787:8787 \
      --read-only \
      --tmpfs /tmp:size=16m,noexec,nosuid \
      --security-opt no-new-privileges \
      --cap-drop ALL \
      seedance-image-verifier:1.1.0

镜像在容器内监听 `0.0.0.0:8787`，以 UID `10001` 运行。

## 使用 Docker Compose

    cp .env.example .env
    docker compose up -d

`docker-compose.yml` 在镜像不存在时自动构建，端口只绑定 `127.0.0.1`，丢弃全部 capability，并启用只读根文件系统。

## 不使用 Docker 直接运行

    ./build.sh linux-amd64
    VERIFY_KEY='replace-with-a-long-random-secret' \
      ./dist/seedance-image-verifier-linux-amd64

## 使用 systemd

    sudo useradd --system --no-create-home --shell /usr/sbin/nologin seedance-verify
    sudo install -m 0755 dist/seedance-image-verifier-linux-amd64 /usr/local/bin/seedance-image-verifier
    sudo install -d -m 0750 -o root -g seedance-verify /etc/seedance-image-verifier
    sudo install -m 0640 -o root -g seedance-verify .env.example /etc/seedance-image-verifier/env
    sudo install -m 0644 deploy/seedance-image-verifier.service /etc/systemd/system/
    sudo systemctl daemon-reload
    sudo systemctl enable --now seedance-image-verifier

启动前编辑 `/etc/seedance-image-verifier/env`，设置足够长的随机 `VERIFY_KEY`。systemd 服务通过 `EnvironmentFile` 读取该文件。

## 通过 HTTPS 对外

服务本身只提供 HTTP。请在 nginx 或其他反向代理上终止 TLS，并让服务继续监听 `127.0.0.1`。`deploy/nginx.conf` 可作为起点。

如果 New API 网关在另一台机器，改为监听内网地址，并用防火墙只允许网关访问。

## 安全说明

- 服务按设计会访问任意公网 URL，必须保持私有并启用 `VERIFY_KEY`。
- 拒绝重定向，确保下载始终停留在已校验的地址。
- 先解析域名再直连解析出的 IP，避免 DNS rebinding。
- 拒绝回环、私有、链路本地、运营商级 NAT、组播和保留地址。
- 如果参考图都来自固定图床，建议设置 `ALLOWED_HOSTS`，这是最安全的部署方式。

## 限制

- 只接受 JPEG、PNG、GIF、WebP、BMP 和 TIFF；SVG、HEIC、HEIF 等其他格式会被拒绝。
- 字节数来自 `Content-Range` 或 `Content-Length`，两者都没有时返回 `image.size_unknown`。
- 动图 GIF 只检查首帧文件头。
- 缓存键是 URL。同一 URL 替换图片后，最多在 `CACHE_TTL` 内返回旧结果。
