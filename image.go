package main

import (
	"bytes"
	"encoding/binary"
	"errors"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
)

type ImageInfo struct {
	Width  int
	Height int
	MIME   string
	Format string
}

var errUnsupportedImage = errors.New("unsupported image format")

func decodeImageConfig(header []byte) (ImageInfo, error) {
	if len(header) < 12 {
		return ImageInfo{}, errors.New("image header is too short")
	}
	mime := sniffImageMIME(header)
	if mime == "" {
		return ImageInfo{}, errUnsupportedImage
	}
	if mime == "image/bmp" {
		info, err := decodeBMPConfig(header)
		if err != nil {
			return ImageInfo{}, err
		}
		info.MIME = mime
		return info, nil
	}
	if mime == "image/webp" {
		info, err := decodeWebPConfig(header)
		if err != nil {
			return ImageInfo{}, err
		}
		info.MIME = mime
		return info, nil
	}
	if mime == "image/tiff" {
		info, err := decodeTIFFConfig(header)
		if err != nil {
			return ImageInfo{}, err
		}
		info.MIME = mime
		return info, nil
	}
	if mime == "image/heic" || mime == "image/avif" {
		return ImageInfo{}, errors.New("image header cannot be decoded")
	}
	config, format, err := image.DecodeConfig(bytes.NewReader(header))
	if err != nil {
		return ImageInfo{}, errors.New("image header cannot be decoded")
	}
	if config.Width <= 0 || config.Height <= 0 {
		return ImageInfo{}, errors.New("image dimensions are invalid")
	}
	return ImageInfo{Width: config.Width, Height: config.Height, MIME: mime, Format: format}, nil
}

func sniffImageMIME(data []byte) string {
	if len(data) >= 3 && data[0] == 0xff && data[1] == 0xd8 && data[2] == 0xff {
		return "image/jpeg"
	}
	if len(data) >= 8 && bytes.Equal(data[:8], []byte{0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a}) {
		return "image/png"
	}
	if len(data) >= 6 && (bytes.Equal(data[:6], []byte("GIF87a")) || bytes.Equal(data[:6], []byte("GIF89a"))) {
		return "image/gif"
	}
	if len(data) >= 12 && bytes.Equal(data[:4], []byte("RIFF")) && bytes.Equal(data[8:12], []byte("WEBP")) {
		return "image/webp"
	}
	if len(data) >= 2 && data[0] == 'B' && data[1] == 'M' {
		return "image/bmp"
	}
	if len(data) >= 4 && ((data[0] == 0x49 && data[1] == 0x49 && data[2] == 0x2a && data[3] == 0x00) ||
		(data[0] == 0x4d && data[1] == 0x4d && data[2] == 0x00 && data[3] == 0x2a)) {
		return "image/tiff"
	}
	if len(data) >= 12 && bytes.Equal(data[4:8], []byte("ftyp")) &&
		(bytes.Equal(data[8:12], []byte("heic")) || bytes.Equal(data[8:12], []byte("heix")) ||
			bytes.Equal(data[8:12], []byte("hevc")) || bytes.Equal(data[8:12], []byte("hevx")) ||
			bytes.Equal(data[8:12], []byte("heim")) || bytes.Equal(data[8:12], []byte("heis")) ||
			bytes.Equal(data[8:12], []byte("mif1")) || bytes.Equal(data[8:12], []byte("msf1"))) {
		return "image/heic"
	}
	if len(data) >= 12 && bytes.Equal(data[4:8], []byte("ftyp")) && bytes.Equal(data[8:12], []byte("avif")) {
		return "image/avif"
	}
	return ""
}

func decodeWebPConfig(data []byte) (ImageInfo, error) {
	if len(data) < 30 {
		return ImageInfo{}, errors.New("webp header is too short")
	}
	chunk := string(data[12:16])
	switch chunk {
	case "VP8X":
		if len(data) < 30 {
			return ImageInfo{}, errors.New("webp header is too short")
		}
		width := int(uint32(data[24]) | uint32(data[25])<<8 | uint32(data[26])<<16)
		height := int(uint32(data[27]) | uint32(data[28])<<8 | uint32(data[29])<<16)
		return checkedInfo(width+1, height+1)
	case "VP8L":
		if len(data) < 25 || data[20] != 0x2f {
			return ImageInfo{}, errors.New("webp lossless header is invalid")
		}
		bits := binary.LittleEndian.Uint32(data[21:25])
		width := int(bits&0x3fff) + 1
		height := int((bits>>14)&0x3fff) + 1
		return checkedInfo(width, height)
	case "VP8 ":
		if len(data) < 30 {
			return ImageInfo{}, errors.New("webp lossy header is too short")
		}
		if !bytes.Equal(data[23:26], []byte{0x9d, 0x01, 0x2a}) {
			return ImageInfo{}, errors.New("webp lossy header is invalid")
		}
		width := int(binary.LittleEndian.Uint16(data[26:28]) & 0x3fff)
		height := int(binary.LittleEndian.Uint16(data[28:30]) & 0x3fff)
		return checkedInfo(width, height)
	default:
		return ImageInfo{}, errors.New("webp chunk is unsupported")
	}
}

func decodeBMPConfig(data []byte) (ImageInfo, error) {
	if len(data) < 18 {
		return ImageInfo{}, errors.New("bmp header is too short")
	}
	headerSize := binary.LittleEndian.Uint32(data[14:18])
	var width, height int
	switch {
	case headerSize >= 40:
		if len(data) < 26 {
			return ImageInfo{}, errors.New("bmp header is too short")
		}
		width = int(int32(binary.LittleEndian.Uint32(data[18:22])))
		height = int(int32(binary.LittleEndian.Uint32(data[22:26])))
		if height < 0 {
			height = -height
		}
	case headerSize == 12:
		if len(data) < 22 {
			return ImageInfo{}, errors.New("bmp header is too short")
		}
		width = int(binary.LittleEndian.Uint16(data[18:20]))
		height = int(binary.LittleEndian.Uint16(data[20:22]))
	default:
		return ImageInfo{}, errors.New("bmp header is unsupported")
	}
	return checkedInfo(width, height)
}

func decodeTIFFConfig(data []byte) (ImageInfo, error) {
	if len(data) < 8 {
		return ImageInfo{}, errors.New("tiff header is too short")
	}
	var order binary.ByteOrder
	if data[0] == 0x49 && data[1] == 0x49 {
		order = binary.LittleEndian
	} else if data[0] == 0x4d && data[1] == 0x4d {
		order = binary.BigEndian
	} else {
		return ImageInfo{}, errors.New("tiff byte order is invalid")
	}
	if order.Uint16(data[2:4]) != 42 {
		return ImageInfo{}, errors.New("tiff magic is invalid")
	}
	offset := int(order.Uint32(data[4:8]))
	if offset < 8 || offset+2 > len(data) {
		return ImageInfo{}, errors.New("tiff IFD offset is invalid")
	}
	count := int(order.Uint16(data[offset : offset+2]))
	pos := offset + 2
	width, height := 0, 0
	for i := 0; i < count; i++ {
		if pos+12 > len(data) {
			return ImageInfo{}, errors.New("tiff IFD is truncated")
		}
		tag := order.Uint16(data[pos : pos+2])
		fieldType := order.Uint16(data[pos+2 : pos+4])
		value := int(order.Uint32(data[pos+8 : pos+12]))
		if (tag == 256 || tag == 257) && fieldType == 4 {
			if tag == 256 {
				width = value
			} else {
				height = value
			}
		}
		pos += 12
	}
	if width <= 0 || height <= 0 {
		return ImageInfo{}, errors.New("tiff dimensions are missing")
	}
	return checkedInfo(width, height)
}

func checkedInfo(width, height int) (ImageInfo, error) {
	if width <= 0 || height <= 0 {
		return ImageInfo{}, errors.New("image dimensions are invalid")
	}
	return ImageInfo{Width: width, Height: height}, nil
}

func readLimited(reader io.Reader, limit int64) ([]byte, error) {
	limited := io.LimitReader(reader, limit)
	return io.ReadAll(limited)
}
