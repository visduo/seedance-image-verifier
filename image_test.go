package main

import (
	"bytes"
	"image"
	"image/gif"
	"image/jpeg"
	"image/png"
	"testing"
)

func TestDecodeImageConfig(t *testing.T) {
	tests := []struct {
		name   string
		data   []byte
		width  int
		height int
		mime   string
	}{
		{name: "png", data: encodePNG(t, 1024, 768), width: 1024, height: 768, mime: "image/png"},
		{name: "jpeg", data: encodeJPEG(t, 640, 480), width: 640, height: 480, mime: "image/jpeg"},
		{name: "gif", data: encodeGIF(t, 320, 240), width: 320, height: 240, mime: "image/gif"},
	}
	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			info, err := decodeImageConfig(testCase.data)
			if err != nil {
				t.Fatal(err)
			}
			if info.Width != testCase.width || info.Height != testCase.height || info.MIME != testCase.mime {
				t.Fatalf("unexpected info: %+v", info)
			}
		})
	}
}

func TestDecodeWebPConfig(t *testing.T) {
	header := make([]byte, 30)
	copy(header[0:4], []byte("RIFF"))
	copy(header[8:12], []byte("WEBP"))
	copy(header[12:16], []byte("VP8X"))
	width := 1023
	height := 767
	header[24] = byte(width)
	header[25] = byte(width >> 8)
	header[26] = byte(width >> 16)
	header[27] = byte(height)
	header[28] = byte(height >> 8)
	header[29] = byte(height >> 16)
	info, err := decodeImageConfig(header)
	if err != nil {
		t.Fatal(err)
	}
	if info.Width != width+1 || info.Height != height+1 || info.MIME != "image/webp" {
		t.Fatalf("unexpected info: %+v", info)
	}
}

func TestDecodeTIFFConfig(t *testing.T) {
	// Little-endian TIFF: II*, IFD at 8, 2 tags: width=1024, height=768 (LONG type=4)
	header := make([]byte, 8+2+2*12+4)
	copy(header[0:2], []byte{'I', 'I'})
	header[2], header[3] = 42, 0
	header[4], header[5], header[6], header[7] = 8, 0, 0, 0
	header[8], header[9] = 2, 0
	putTag := func(pos int, tag uint16, value uint32) {
		header[pos], header[pos+1] = byte(tag), byte(tag>>8)
		header[pos+2], header[pos+3] = 4, 0 // LONG
		header[pos+4], header[pos+5], header[pos+6], header[pos+7] = 1, 0, 0, 0
		header[pos+8], header[pos+9], header[pos+10], header[pos+11] = byte(value), byte(value>>8), byte(value>>16), byte(value>>24)
	}
	putTag(10, 256, 1024)
	putTag(22, 257, 768)
	info, err := decodeImageConfig(header)
	if err != nil {
		t.Fatal(err)
	}
	if info.Width != 1024 || info.Height != 768 || info.MIME != "image/tiff" {
		t.Fatalf("unexpected info: %+v", info)
	}
}

func TestDecodeRejectsUnknown(t *testing.T) {
	if _, err := decodeImageConfig([]byte("not an image at all")); err == nil {
		t.Fatal("expected an error")
	}
}

func TestDimensionRules(t *testing.T) {
	cfg := testConfig()
	verifier := &Verifier{cfg: cfg}
	tests := []struct {
		name   string
		width  int
		height int
		ok     bool
		code   string
	}{
		{name: "minimum passes", width: 300, height: 300, ok: true},
		{name: "maximum passes", width: 6000, height: 6000, ok: true},
		{name: "width too small", width: 299, height: 500, code: "image.width"},
		{name: "height too small", width: 500, height: 299, code: "image.height"},
		{name: "width too large", width: 6001, height: 6000, code: "image.width"},
		{name: "height too large", width: 6000, height: 6001, code: "image.height"},
		{name: "ratio minimum passes", width: 400, height: 1000, ok: true},
		{name: "ratio maximum passes", width: 2500, height: 1000, ok: true},
		{name: "ratio too low", width: 399, height: 1000, code: "image.aspect_ratio"},
		{name: "ratio too high", width: 2501, height: 1000, code: "image.aspect_ratio"},
	}
	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			result := verifier.evaluate(testCase.width, testCase.height, 1024)
			if result.OK != testCase.ok {
				t.Fatalf("expected ok=%v, got %+v", testCase.ok, result)
			}
			if !testCase.ok && result.Code != testCase.code {
				t.Fatalf("expected code %q, got %+v", testCase.code, result)
			}
		})
	}
}

func testConfig() Config {
	return Config{
		MinWidth:  300,
		MinHeight: 300,
		MaxWidth:  6000,
		MaxHeight: 6000,
		MinRatio:  0.40,
		MaxRatio:  2.50,
		MaxBytes:  30 << 20,
	}
}

func encodePNG(t *testing.T, width, height int) []byte {
	t.Helper()
	var buffer bytes.Buffer
	if err := png.Encode(&buffer, image.NewRGBA(image.Rect(0, 0, width, height))); err != nil {
		t.Fatal(err)
	}
	return buffer.Bytes()
}

func encodeJPEG(t *testing.T, width, height int) []byte {
	t.Helper()
	var buffer bytes.Buffer
	if err := jpeg.Encode(&buffer, image.NewRGBA(image.Rect(0, 0, width, height)), nil); err != nil {
		t.Fatal(err)
	}
	return buffer.Bytes()
}

func encodeGIF(t *testing.T, width, height int) []byte {
	t.Helper()
	var buffer bytes.Buffer
	if err := gif.Encode(&buffer, image.NewRGBA(image.Rect(0, 0, width, height)), nil); err != nil {
		t.Fatal(err)
	}
	return buffer.Bytes()
}
