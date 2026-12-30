package profileimport

import (
	"bytes"
	"context"
	"encoding/binary"
	"hash/crc32"
	"image"
	"image/jpeg"
	"image/png"
	"strings"
	"testing"

	"github.com/makiuchi-d/gozxing"
	"github.com/makiuchi-d/gozxing/qrcode"
)

func qrPNG(t testing.TB, text string) []byte {
	t.Helper()
	matrix, err := qrcode.NewQRCodeWriter().Encode(text, gozxing.BarcodeFormat_QR_CODE, 384, 384, nil)
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := png.Encode(&out, matrix); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

func TestDecodeQRWireGuard(t *testing.T) {
	content, err := DecodeQR(context.Background(), qrPNG(t, wgConf))
	if err != nil {
		t.Fatal(err)
	}
	if string(content) != wgConf {
		t.Fatalf("decoded configuration differs: %q", content)
	}
}

func TestDecodeQRRefusalsDoNotExposePayload(t *testing.T) {
	hook := strings.Replace(wgConf, "Address = 10.0.0.2/32", "PostUp = secret-command", 1)
	tests := []struct {
		name string
		data []byte
		key  string
	}{
		{name: "ordinary text", data: qrPNG(t, "not a wireguard configuration"), key: "api.err.import_qr_invalid"},
		{name: "hook", data: qrPNG(t, hook), key: "api.err.import_qr_invalid"},
		{name: "empty input", data: []byte{}, key: "api.err.import_qr_image_size"},
		{name: "not an image", data: []byte("not an image"), key: "api.err.import_qr_format"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := DecodeQR(context.Background(), tt.data)
			if err == nil || key(t, err) != tt.key {
				t.Fatalf("error = %v", err)
			}
			if strings.Contains(err.Error(), "secret-command") || strings.Contains(err.Error(), "not a wireguard") {
				t.Fatalf("error exposes QR payload: %v", err)
			}
		})
	}
	var blank bytes.Buffer
	if err := png.Encode(&blank, image.NewGray(image.Rect(0, 0, 128, 128))); err != nil {
		t.Fatal(err)
	}
	if _, err := DecodeQR(context.Background(), blank.Bytes()); err == nil || key(t, err) != "api.err.import_qr_none" {
		t.Fatalf("blank image error = %v", err)
	}
}

func TestDecodeQRLimitsAndConcurrency(t *testing.T) {
	t.Run("dimensions", func(t *testing.T) {
		data := pngHeader(20_000, 1)
		if _, err := DecodeQR(context.Background(), data); err == nil || key(t, err) != "api.err.import_qr_dimensions" {
			t.Fatalf("error = %v", err)
		}
	})
	t.Run("busy", func(t *testing.T) {
		qrDecodeSlots <- struct{}{}
		defer func() { <-qrDecodeSlots }()
		if _, err := DecodeQR(context.Background(), qrPNG(t, wgConf)); err == nil || key(t, err) != "api.err.import_qr_busy" {
			t.Fatalf("error = %v", err)
		}
	})
	t.Run("cancelled while waiting", func(t *testing.T) {
		qrDecodeSlots <- struct{}{}
		defer func() { <-qrDecodeSlots }()
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		if _, err := DecodeQR(ctx, qrPNG(t, wgConf)); err != context.Canceled {
			t.Fatalf("error = %v", err)
		}
	})
}

func pngHeader(width, height int) []byte {
	var out bytes.Buffer
	out.Write([]byte{137, 80, 78, 71, 13, 10, 26, 10})
	var header bytes.Buffer
	header.WriteString("IHDR")
	_ = binary.Write(&header, binary.BigEndian, uint32(width))
	_ = binary.Write(&header, binary.BigEndian, uint32(height))
	header.Write([]byte{8, 0, 0, 0, 0})
	_ = binary.Write(&out, binary.BigEndian, uint32(header.Len()-4))
	out.Write(header.Bytes())
	_ = binary.Write(&out, binary.BigEndian, crc32.ChecksumIEEE(header.Bytes()))
	return out.Bytes()
}

// qrFuzzSeeds are the pictures the QR fuzzing starts from: a PNG, a JPEG,
// the same cut short, and headers with absurd dimensions, so the mutations
// reach the image decoders instead of stopping at "not an image".
func qrFuzzSeeds(t testing.TB) [][]byte {
	t.Helper()
	picture := qrPNG(t, wgConf)
	matrix, err := qrcode.NewQRCodeWriter().Encode(wgConf, gozxing.BarcodeFormat_QR_CODE, 384, 384, nil)
	if err != nil {
		t.Fatal(err)
	}
	var compressed bytes.Buffer
	if err := jpeg.Encode(&compressed, matrix, &jpeg.Options{Quality: 60}); err != nil {
		t.Fatal(err)
	}
	other := qrPNG(t, "not a wireguard configuration")
	return [][]byte{
		[]byte("not an image"),
		picture,
		compressed.Bytes(),
		other,
		picture[:33],              // signature and header, no image data
		picture[:len(picture)-12], // the closing chunk cut
		compressed.Bytes()[:2],    // the JPEG marker alone
		pngHeader(20_000, 1),
		pngHeader(65_535, 65_535), // more pixels than a 32-bit count holds
		pngHeader(-1, -1),
		pngHeader(0, 0),
	}
}

// Whatever comes out of DecodeQR has to be a valid configuration.
func FuzzDecodeQRMalformedImage(f *testing.F) {
	for _, seed := range qrFuzzSeeds(f) {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		if len(data) > MaxQRImageSize {
			t.Skip()
		}
		content, err := DecodeQR(context.Background(), data)
		if err == nil && Validate("wireguard", content) != nil {
			t.Fatalf("decoded %d bytes that are not a valid configuration", len(content))
		}
	})
}
