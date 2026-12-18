# Changelog

## [1.1.0]

### Added

- Recognize TIFF headers in addition to JPEG, PNG, GIF, WebP and BMP.
- Align the default minimum aspect ratio with Seedance 2.6: `0.40`.

## [1.0.0]

### Added

- Verify remote JPEG, PNG, GIF, WebP and BMP images by reading only their file headers.
- Return width, height, aspect ratio, MIME type and byte size for each URL in a batch of up to 30.
- Check configurable width, height, aspect-ratio and byte-size limits.
- Reject redirects and private, loopback and reserved addresses, and dial the resolved public IP.
- Cache successful results in memory and expose a health endpoint.
