package profileimport

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/makiuchi-d/gozxing"
	"github.com/makiuchi-d/gozxing/qrcode"
)

// qrSheet lays texts side by side, each as its own QR code in a white cell
// with a wide quiet zone between codes.
func qrSheet(t *testing.T, texts ...string) *image.RGBA {
	t.Helper()
	const cell, quiet = 384, 24
	img := image.NewRGBA(image.Rect(0, 0, cell*len(texts), cell))
	draw.Draw(img, img.Bounds(), image.White, image.Point{}, draw.Src)
	for i, text := range texts {
		matrix, err := qrcode.NewQRCodeWriter().Encode(text, gozxing.BarcodeFormat_QR_CODE, cell-2*quiet, cell-2*quiet, nil)
		if err != nil {
			t.Fatal(err)
		}
		for y := 0; y < matrix.GetHeight(); y++ {
			for x := 0; x < matrix.GetWidth(); x++ {
				if matrix.Get(x, y) {
					img.Set(i*cell+quiet+x, quiet+y, color.Black)
				}
			}
		}
	}
	return img
}

func encodePNG(t *testing.T, img image.Image) []byte {
	t.Helper()
	var out bytes.Buffer
	if err := png.Encode(&out, img); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

func encodeJPEG(t *testing.T, img image.Image, quality int) []byte {
	t.Helper()
	var out bytes.Buffer
	if err := jpeg.Encode(&out, img, &jpeg.Options{Quality: quality}); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

// The transforms below stand for imperfect pictures of a QR code.

func rotateQuarter(img image.Image) image.Image {
	b := img.Bounds()
	out := image.NewRGBA(image.Rect(0, 0, b.Dy(), b.Dx()))
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			out.Set(b.Max.Y-1-y, x, img.At(x, y))
		}
	}
	return out
}

// halve averages 2×2 blocks: a smaller, softer picture.
func halve(img image.Image) image.Image {
	b := img.Bounds()
	out := image.NewRGBA(image.Rect(0, 0, b.Dx()/2, b.Dy()/2))
	for y := 0; y < out.Bounds().Dy(); y++ {
		for x := 0; x < out.Bounds().Dx(); x++ {
			var r, g, bl uint32
			for dy := 0; dy < 2; dy++ {
				for dx := 0; dx < 2; dx++ {
					pr, pg, pb, _ := img.At(2*x+dx+b.Min.X, 2*y+dy+b.Min.Y).RGBA()
					r, g, bl = r+pr/4, g+pg/4, bl+pb/4
				}
			}
			out.SetRGBA(x, y, color.RGBA{uint8(r >> 8), uint8(g >> 8), uint8(bl >> 8), 255})
		}
	}
	return out
}

// fade keeps the code but on darker paper with lighter ink.
func fade(img image.Image) image.Image {
	out := image.NewRGBA(img.Bounds())
	draw.Draw(out, out.Bounds(), img, img.Bounds().Min, draw.Src)
	for y := 0; y < out.Bounds().Dy(); y++ {
		for x := 0; x < out.Bounds().Dx(); x++ {
			r, g, b, _ := out.At(x, y).RGBA()
			if (195*r+583*g+114*b)/1000 < 1<<15 {
				out.SetRGBA(x, y, color.RGBA{0x50, 0x50, 0x50, 255})
			} else {
				out.SetRGBA(x, y, color.RGBA{0xb0, 0xb0, 0xb0, 255})
			}
		}
	}
	return out
}

// scratch paints a thin line across the code, away from its finder patterns.
func scratch(img image.Image) image.Image {
	out := image.NewRGBA(img.Bounds())
	draw.Draw(out, out.Bounds(), img, img.Bounds().Min, draw.Src)
	draw.Draw(out, image.Rect(48, 190, 336, 194), image.NewUniform(color.Black), image.Point{}, draw.Src)
	return out
}

// invert swaps ink and paper.
func invert(img image.Image) image.Image {
	out := image.NewRGBA(img.Bounds())
	draw.Draw(out, out.Bounds(), image.White, image.Point{}, draw.Src)
	for y := 0; y < out.Bounds().Dy(); y++ {
		for x := 0; x < out.Bounds().Dx(); x++ {
			r, g, b, _ := img.At(x, y).RGBA()
			if (195*r+583*g+114*b)/1000 < 1<<15 {
				out.SetRGBA(x, y, color.RGBA{0xff, 0xff, 0xff, 255})
			} else {
				out.SetRGBA(x, y, color.RGBA{0, 0, 0, 255})
			}
		}
	}
	return out
}

// shrink halves by nearest neighbour: smaller, still crisp (a module of this
// code is then about 4 pixels).
func shrink(img image.Image) image.Image {
	b := img.Bounds()
	out := image.NewRGBA(image.Rect(0, 0, b.Dx()/2, b.Dy()/2))
	for y := 0; y < out.Bounds().Dy(); y++ {
		for x := 0; x < out.Bounds().Dx(); x++ {
			out.Set(x, y, img.At(2*x+b.Min.X, 2*y+b.Min.Y))
		}
	}
	return out
}

// soften blurs one pixel around every edge, at the same size.
func soften(img image.Image) image.Image {
	b := img.Bounds()
	out := image.NewRGBA(b)
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			var r, g, bl uint32
			for _, p := range [4]image.Point{{0, 0}, {1, 0}, {0, 1}, {1, 1}} {
				pr, pg, pb, _ := img.At(min(x+p.X, b.Max.X-1), min(y+p.Y, b.Max.Y-1)).RGBA()
				r, g, bl = r+pr/4, g+pg/4, bl+pb/4
			}
			out.SetRGBA(x, y, color.RGBA{uint8(r >> 8), uint8(g >> 8), uint8(bl >> 8), 255})
		}
	}
	return out
}

var (
	otherWG = strings.Replace(wgConf, "aaaa", "cccc", 1)
	hookWG  = strings.Replace(wgConf, "Address = 10.0.0.2/32", "PostUp = secret-command", 1)
)

// One WireGuard configuration survives the ways a picture of its QR code is
// imperfect (ADR-0153): another format, a turn, a smaller or softer copy,
// faint ink, a scratch over it.
func TestDecodeQRReadsImperfectPictures(t *testing.T) {
	sheet := qrSheet(t, wgConf)
	for name, data := range map[string][]byte{
		"png":          encodePNG(t, sheet),
		"jpeg":         encodeJPEG(t, sheet, 60),
		"turned":       encodePNG(t, rotateQuarter(sheet)),
		"smaller":      encodePNG(t, shrink(sheet)),
		"soft edges":   encodePNG(t, soften(sheet)),
		"low contrast": encodePNG(t, fade(sheet)),
		"scratched":    encodePNG(t, scratch(sheet)),
	} {
		content, err := DecodeQR(context.Background(), data)
		if err != nil || string(content) != wgConf {
			t.Errorf("%s: %q %v", name, content, err)
		}
	}
}

// Not read, and said so (measured on this decoder): an inverted code, and
// copies of a sheet reduced until its module pitch is no longer a whole
// number of pixels (nearest-neighbour to under three pixels a module; averaged
// to half, with soft edges). The answer is the "no code found" refusal with
// its hint, never a wrong configuration. The pixel count is not what fails: a
// code rendered at an even one or two pixels a module is read (the shared
// corpus, scale-01 and scale-02), and zxing-wasm reads the inverted one (the
// one case where the two decoders disagree; testdata/qr/README.md).
func TestDecodeQRLimitsAreRefusals(t *testing.T) {
	sheet := qrSheet(t, wgConf)
	for name, data := range map[string][]byte{
		"inverted":                   encodePNG(t, invert(sheet)),
		"reduced to an uneven pitch": encodePNG(t, shrink(shrink(sheet))),
		"halved with soft edges":     encodePNG(t, halve(sheet)),
	} {
		if content, err := DecodeQR(context.Background(), data); err == nil || key(t, err) != "api.err.import_qr_none" {
			t.Errorf("%s: %q %v", name, content, err)
		}
	}
}

// Several codes in one picture: the same configuration twice is one, a
// configuration next to text is that configuration, two distinct
// configurations are refused as ambiguous (ADR-0153).
func TestDecodeQRSeveralCodes(t *testing.T) {
	ctx := context.Background()
	if content, err := DecodeQR(ctx, encodePNG(t, qrSheet(t, wgConf, wgConf))); err != nil || string(content) != wgConf {
		t.Fatalf("the same code twice: %q %v", content, err)
	}
	if content, err := DecodeQR(ctx, encodePNG(t, qrSheet(t, wgConf, "just a receipt"))); err != nil || string(content) != wgConf {
		t.Fatalf("a configuration next to text: %q %v", content, err)
	}
	_, err := DecodeQR(ctx, encodePNG(t, qrSheet(t, wgConf, otherWG)))
	if err == nil || key(t, err) != "api.err.import_qr_multiple" {
		t.Fatalf("two distinct configurations: %v", err)
	}
	if _, err := DecodeQR(ctx, encodePNG(t, qrSheet(t, hookWG, "just a receipt"))); err == nil || key(t, err) != "api.err.import_qr_invalid" {
		t.Fatalf("an invalid configuration next to text: %v", err)
	}
	if _, err := DecodeQR(ctx, encodePNG(t, qrSheet(t, "first", "second"))); err == nil || key(t, err) != "api.err.import_qr_invalid" {
		t.Fatalf("text only: %v", err)
	}
}

// A QR image the user picked is read like any local file: a regular file,
// no link followed, at most 10 MiB (ADR-0153).
func TestReadQRImage(t *testing.T) {
	dir := t.TempDir()
	picture := qrPNG(t, wgConf)
	write(t, filepath.Join(dir, "phone.png"), string(picture))
	write(t, filepath.Join(dir, "CAM.JPEG"), string(picture))
	for _, name := range []string{"phone.png", "CAM.JPEG"} {
		encoded, err := ReadQRImage(filepath.Join(dir, name))
		if err != nil || !bytes.Equal(encoded, picture) {
			t.Fatalf("%s: %d bytes %v", name, len(encoded), err)
		}
	}
	encoded, _ := ReadQRImage(filepath.Join(dir, "phone.png"))
	if content, err := DecodeQR(context.Background(), encoded); err != nil || string(content) != wgConf {
		t.Fatalf("decode of the file: %q %v", content, err)
	}
	write(t, filepath.Join(dir, "cam.jpg"), string(encodeJPEG(t, qrSheet(t, wgConf), 80)))
	encoded, _ = ReadQRImage(filepath.Join(dir, "cam.jpg"))
	if content, err := DecodeQR(context.Background(), encoded); err != nil || string(content) != wgConf {
		t.Fatalf("a JPEG of the code: %q %v", content, err)
	}
	for name, want := range map[string]string{"phone.webp": "api.err.import_qr_format", "phone.svg": "api.err.import_qr_format", "phone": "api.err.import_qr_format"} {
		write(t, filepath.Join(dir, name), string(picture))
		if _, err := ReadQRImage(filepath.Join(dir, name)); err == nil || key(t, err) != want {
			t.Errorf("%s: %v", name, err)
		}
	}
	// Missing, a folder and a link are "could not be read"; only size is size.
	if _, err := ReadQRImage(filepath.Join(dir, "missing.png")); err == nil || key(t, err) != "api.err.import_qr_unreadable" {
		t.Fatalf("missing: %v", err)
	}
	mkdir(t, filepath.Join(dir, "folder.png"))
	if _, err := ReadQRImage(filepath.Join(dir, "folder.png")); err == nil || key(t, err) != "api.err.import_qr_unreadable" {
		t.Fatalf("a folder: %v", err)
	}
	write(t, filepath.Join(dir, "big.png"), strings.Repeat("x", MaxQRImageSize+1))
	if _, err := ReadQRImage(filepath.Join(dir, "big.png")); err == nil || key(t, err) != "api.err.import_qr_image_size" {
		t.Fatalf("over 10 MiB: %v", err)
	}
	if err := os.Symlink(filepath.Join(dir, "phone.png"), filepath.Join(dir, "link.png")); err == nil {
		if _, err := ReadQRImage(filepath.Join(dir, "link.png")); err == nil || key(t, err) != "api.err.import_qr_unreadable" {
			t.Fatalf("a link: %v", err)
		}
	}
	if _, err := DecodeQR(context.Background(), make([]byte, MaxQRImageSize+1)); err == nil || key(t, err) != "api.err.import_qr_image_size" {
		t.Fatalf("encoded bytes over 10 MiB: %v", err)
	}
}
