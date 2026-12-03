//go:build brandgen

package main

import (
	"image"
	"image/color"
	"math"
	"path/filepath"
	"testing"

	"github.com/lucasb-eyer/go-colorful"
	"golang.org/x/image/draw"
)

func TestClearExterior(t *testing.T) {
	t.Parallel()
	img := image.NewNRGBA(image.Rect(0, 0, 7, 7))
	for y := range 7 {
		for x := range 7 {
			img.SetNRGBA(x, y, color.NRGBA{R: 210, G: 213, B: 215, A: 255})
		}
	}
	for y := 2; y <= 4; y++ {
		for x := 2; x <= 4; x++ {
			img.SetNRGBA(x, y, color.NRGBA{R: 11, G: 37, B: 56, A: 255})
		}
	}
	face := color.NRGBA{R: 244, G: 247, B: 245, A: 255}
	img.SetNRGBA(3, 3, face)
	clearExterior(img)
	if img.NRGBAAt(0, 0).A != 0 || img.NRGBAAt(6, 6).A != 0 {
		t.Fatal("off-white exterior remains opaque")
	}
	if img.NRGBAAt(3, 3) != face || img.NRGBAAt(2, 2).A != 255 {
		t.Fatal("removing the exterior changed the enclosed face")
	}
}
func TestPreparePrimary(t *testing.T) {
	t.Parallel()
	src := image.NewNRGBA(image.Rect(0, 0, 31, 31))
	for y := range 31 {
		for x := range 31 {
			src.SetNRGBA(x, y, color.NRGBA{R: 253, G: 253, B: 253, A: 255})
		}

	}
	for y := 10; y <= 25; y++ {
		for x := 8; x <= 22; x++ {
			src.SetNRGBA(x, y, color.NRGBA{R: 5, G: 25, B: 70, A: 255})
		}
	}
	for y := 14; y <= 21; y++ {
		for x := 11; x <= 19; x++ {
			src.SetNRGBA(x, y, color.NRGBA{R: 240, G: 242, B: 244, A: 255})
		}
	}
	eye := color.NRGBA{R: 10, G: 12, B: 14, A: 255}
	src.SetNRGBA(14, 17, eye)
	src.SetNRGBA(16, 17, eye)
	img := preparePrimary(src)
	cases := []struct {
		name string
		x, y int
		want color.NRGBA
	}{
		{name: "left eye retained", x: 14, y: 17, want: eye},
		{name: "right eye retained", x: 16, y: 17, want: eye},
		{name: "light face not treated as background", x: 15, y: 17, want: src.NRGBAAt(15, 17)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := img.NRGBAAt(tc.x, tc.y); got != tc.want {
				t.Fatalf("pixel = %v, want %v", got, tc.want)
			}
		})
	}
	if img.NRGBAAt(0, 0).A != 0 {
		t.Fatal("exterior is not transparent")
	}
	if img.NRGBAAt(9, 12).A != 255 || img.NRGBAAt(9, 12) == src.NRGBAAt(9, 12) {
		t.Fatal("petroleum recoloring changed opaque coverage or kept the old navy")
	}
}

func TestCompactMark(t *testing.T) {
	t.Parallel()
	src := image.NewNRGBA(image.Rect(0, 0, 100, 100))
	green := color.NRGBA{R: 10, G: 160, B: 130, A: 255}
	face := color.NRGBA{R: 244, G: 247, B: 245, A: 255}
	src.SetNRGBA(20, 30, green)
	src.SetNRGBA(79, 69, face)
	out := compactMark(src)
	if out.Bounds().Dx() >= src.Bounds().Dx() || out.Bounds().Dx() != out.Bounds().Dy() {
		t.Fatal("transparent margin was not reduced to a square")
	}
	var foundGreen, foundFace bool
	for y := range out.Bounds().Dy() {
		for x := range out.Bounds().Dx() {
			p := out.NRGBAAt(x, y)
			foundGreen = foundGreen || p == green
			foundFace = foundFace || p == face
		}
	}
	if !foundGreen || !foundFace {
		t.Fatal("compacting the mark clipped or changed its colors")
	}
}

func TestSocialCard(t *testing.T) {
	t.Parallel()
	banner := image.NewNRGBA(image.Rect(0, 0, 120, 35))
	ink := color.NRGBA{R: 100, G: 200, B: 180, A: 255}
	draw.Draw(banner, banner.Bounds(), image.NewUniform(ink), image.Point{}, draw.Src)
	// A headline glyph in the text-safe area.
	copyPaths := []seg{
		{op: 'M', p: []pt{{x: 100, y: 380}}},
		{op: 'L', p: []pt{{x: 120, y: 380}}},
		{op: 'L', p: []pt{{x: 120, y: 400}}},
		{op: 'L', p: []pt{{x: 100, y: 400}}},
		{op: 'Z'},
	}
	img := socialCard(banner, copyPaths)
	if got := img.NRGBAAt(600, 80); got.G < 180 {
		t.Fatalf("the banner was obscured above the text area: %v", got)
	}
	if got := img.NRGBAAt(600, 390); got != appInk {
		t.Fatalf("the headline background is not clear petroleum: %v", got)
	}
	if got := img.NRGBAAt(110, 390); got != appBone {
		t.Fatalf("the headline is not composited above the banner: %v", got)
	}
}

func TestTrimBannerFrame(t *testing.T) {
	t.Parallel()
	src, err := load(filepath.Join("source", "network-banner.png"))
	if err != nil {
		t.Fatal(err)
	}
	img := trimBannerFrame(src)
	b := img.Bounds()
	for y := range b.Dy() {
		for x := range b.Dx() {
			if x != 0 && y != 0 && x != b.Max.X-1 && y != b.Max.Y-1 {
				continue
			}
			p := img.NRGBAAt(x, y)
			paleMatte := min(p.R, p.G, p.B) > 100 && max(p.R, p.G, p.B)-min(p.R, p.G, p.B) < 35
			if p.A != 255 || paleMatte {
				t.Fatalf("the straight banner edge retains a pale rim or cut-out at (%d,%d): %v", x, y, p)
			}
		}
	}
}

func TestRecolorIllustration(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		in   color.NRGBA
	}{
		{name: "petroleum shadow", in: color.NRGBA{R: 0, G: 20, B: 80, A: 255}},
		{name: "blue aura", in: color.NRGBA{R: 0, G: 130, B: 255, A: 255}},
		{name: "cyan rim", in: color.NRGBA{R: 0, G: 230, B: 255, A: 255}},
		{name: "green connection", in: color.NRGBA{R: 0, G: 255, B: 150, A: 255}},
		{name: "white node", in: color.NRGBA{R: 255, G: 255, B: 255, A: 255}},
		{name: "translucent light", in: color.NRGBA{R: 80, G: 200, B: 255, A: 128}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			out := recolorIllustration(tc.in)
			before, _ := colorful.MakeColor(tc.in)
			after, _ := colorful.MakeColor(out)
			l1, _, _ := before.OkLab()
			l2, _, _ := after.OkLab()
			if math.Abs(l1-l2) > 0.004 {
				t.Fatalf("perceptual lightness changed: %.4f -> %.4f (%v -> %v)", l1, l2, tc.in, out)
			}
			if out.A != tc.in.A {
				t.Fatalf("alpha changed: %d -> %d", tc.in.A, out.A)
			}
		})
	}
}

func TestRecolorIllustrationGlowRamp(t *testing.T) {
	t.Parallel()
	levels := map[color.NRGBA]bool{}
	previous := recolorIllustration(color.NRGBA{R: 10, G: 100, B: 40, A: 255})
	for blue := 41; blue <= 255; blue++ {
		out := recolorIllustration(color.NRGBA{R: 10, G: 100, B: byte(blue), A: 255})
		jump := max(
			abs(int(out.R)-int(previous.R)),
			abs(int(out.G)-int(previous.G)),
			abs(int(out.B)-int(previous.B)),
		)
		if jump > 6 {
			t.Fatalf("hard edge in the glow at blue=%d: %v -> %v", blue, previous, out)
		}
		levels[out] = true
		previous = out
	}
	if len(levels) < 128 {
		t.Fatalf("glow gradient collapsed into %d distinct colors", len(levels))
	}
}

func TestWizardArtworkRetainsGuardianAspect(t *testing.T) {
	t.Parallel()
	guardian := image.NewNRGBA(image.Rect(0, 0, 60, 20))
	jade := color.NRGBA{R: 10, G: 160, B: 120, A: 255}
	draw.Draw(guardian, guardian.Bounds(), image.NewUniform(jade), image.Point{}, draw.Src)
	word := []seg{
		{op: 'M', p: []pt{{x: 0, y: 0}}},
		{op: 'L', p: []pt{{x: 60, y: 0}}},
		{op: 'L', p: []pt{{x: 60, y: 8}}},
		{op: 'L', p: []pt{{x: 0, y: 8}}},
		{op: 'Z'},
	}
	cases := []struct {
		name string
		img  *image.NRGBA
	}{
		{name: "side panel", img: wizardImage(guardian, word, 202, 386)},
		{name: "header", img: wizardSmallImage(guardian, 58)},
		{name: "high DPI header", img: wizardSmallImage(guardian, 159)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			visible := image.Rectangle{}
			for y := range tc.img.Bounds().Dy() {
				for x := range tc.img.Bounds().Dx() {
					if tc.img.NRGBAAt(x, y) == jade {
						visible = visible.Union(image.Rect(x, y, x+1, y+1))
					}
				}
			}
			if visible.Empty() {
				t.Fatal("the supplied guardian was not drawn")
			}
			if aspect := float64(visible.Dx()) / float64(visible.Dy()); math.Abs(aspect-3) > 0.1 {
				t.Fatalf("the guardian was stretched or cropped: bounds=%v aspect=%.3f", visible, aspect)
			}
		})
	}
}
