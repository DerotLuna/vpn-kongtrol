package profileimport

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"testing"
	"time"

	"github.com/makiuchi-d/gozxing"
	multidetector "github.com/makiuchi-d/gozxing/multi/qrcode/detector"
)

// finderGrid is a per×per grid of QR finder patterns (the marker of a code's
// three corners), 4 px per module with two modules of quiet zone around
// each. Same-size patterns on a regular grid are what costs gozxing the
// most: its two finders weigh every group of three, and many of these
// groups form a right angle. Measured before the bound existed: 36
// patterns 55 ms, 144 two seconds, 225 nine, 324 half a minute — from a
// PNG of 3.5 KB.
func finderGrid(per int) image.Image {
	const scale, tile = 4, 36 // 9 modules
	side := per * tile
	img := image.NewGray(image.Rect(0, 0, side, side))
	for y := 0; y < side; y++ {
		for x := 0; x < side; x++ {
			mx, my := (x%tile)/scale, (y%tile)/scale
			ring := mx == 0 || mx == 6 || my == 0 || my == 6
			core := mx >= 2 && mx <= 4 && my >= 2 && my <= 4
			value := uint8(255)
			if (ring || core) && mx < 7 && my < 7 {
				value = 0
			}
			img.SetGray(x, y, color.Gray{Y: value})
		}
	}
	return img
}

func decodeQRImage(t *testing.T, img image.Image) error {
	t.Helper()
	_, err := DecodeQR(context.Background(), encodePNG(t, img))
	return err
}

// A picture with more finder-like patterns than maxFinderPatterns is refused
// before any search starts: this one held the decoder for over twenty
// seconds (a minute at this size, hours with more) and held the one decode
// turn with it. Within the bound the decoder still runs.
func TestDecodeQRRefusesTooManyPatterns(t *testing.T) {
	start := time.Now()
	if err := decodeQRImage(t, finderGrid(20)); key(t, err) != "api.err.import_qr_too_many" {
		t.Fatalf("400 patterns: %v", err)
	}
	if elapsed := time.Since(start); elapsed > 2*time.Second {
		t.Fatalf("a refused picture took %s", elapsed)
	}
	if content, err := DecodeQR(context.Background(), encodePNG(t, finderGrid(7))); err == nil || key(t, err) != "api.err.import_qr_too_many" || content != nil {
		t.Fatalf("49 patterns: %q %v", content, err)
	}
	start = time.Now()
	if err := decodeQRImage(t, finderGrid(6)); key(t, err) != "api.err.import_qr_none" {
		t.Fatalf("36 patterns are no code: %v", err)
	}
	if elapsed := time.Since(start); elapsed > 5*time.Second {
		t.Fatalf("a picture within the bound took %s", elapsed)
	}
	// One code has three patterns; two, six: both still go through.
	picture := qrPNG(t, wgConf)
	if content, err := DecodeQR(context.Background(), picture); err != nil || string(content) != wgConf {
		t.Fatalf("one code: %q %v", content, err)
	}
	if content, err := DecodeQR(context.Background(), encodePNG(t, qrSheet(t, wgConf, wgConf))); err != nil || string(content) != wgConf {
		t.Fatalf("two identical codes: %q %v", content, err)
	}
}

// The census is gozxing's own: the same rows and the same tests, so it
// counts exactly what its finders then weigh.
func TestFinderPatternsCountsWhatGozxingCounts(t *testing.T) {
	for _, tt := range []struct {
		name string
		img  image.Image
		want int
	}{
		{name: "one code", img: decodePNG(t, qrPNG(t, wgConf)), want: 3},
		{name: "two codes", img: qrSheet(t, wgConf, wgConf), want: 6},
		{name: "36 finder patterns", img: finderGrid(6), want: 36},
	} {
		t.Run(tt.name, func(t *testing.T) {
			picture, err := qrBitmap(tt.img)
			if err != nil {
				t.Fatal(err)
			}
			if got := finderPatterns(picture, maxFinderPatterns); got != tt.want {
				t.Fatalf("census = %d, want %d", got, tt.want)
			}
			matrix, err := picture.GetBlackMatrix()
			if err != nil {
				t.Fatal(err)
			}
			finder := multidetector.NewMultiFinderPatternFinder(matrix, nil)
			_, _ = finder.FindMulti(map[gozxing.DecodeHintType]interface{}{gozxing.DecodeHintType_TRY_HARDER: true})
			goZxing := len(finder.GetPossibleCenters())
			if got := finderPatterns(picture, 10_000); got != goZxing {
				t.Fatalf("census = %d, gozxing's own finder = %d", got, goZxing)
			}
		})
	}
	// It stops at the bound instead of reading on.
	if got := finderPatterns(mustBitmap(t, finderGrid(30)), maxFinderPatterns); got != maxFinderPatterns+1 {
		t.Fatalf("a picture far over the bound counted %d", got)
	}
}

func decodePNG(t *testing.T, data []byte) image.Image {
	t.Helper()
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	return img
}

func mustBitmap(t *testing.T, img image.Image) *gozxing.BinaryBitmap {
	t.Helper()
	picture, err := qrBitmap(img)
	if err != nil {
		t.Fatal(err)
	}
	return picture
}
