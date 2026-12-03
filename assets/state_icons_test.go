package assets

import (
	"bytes"
	"image/png"
	"testing"
)

func TestStateDotPNG(t *testing.T) {
	img, err := png.Decode(bytes.NewReader(StateDotPNG(ColorLive, 16, false)))
	if err != nil {
		t.Fatal(err)
	}
	r, g, b, a := img.At(8, 8).RGBA()
	wr, wg, wb, wa := ColorLive.RGBA()
	if r != wr || g != wg || b != wb || a != wa {
		t.Fatalf("center = %x %x %x %x, want the live state color", r>>8, g>>8, b>>8, a>>8)
	}
	if _, _, _, a := img.At(0, 0).RGBA(); a != 0 {
		t.Fatalf("corner alpha = %d, want transparent (no background disc)", a)
	}
	ring, err := png.Decode(bytes.NewReader(StateDotPNG(ColorDim, 16, true)))
	if err != nil {
		t.Fatal(err)
	}
	if _, _, _, a := ring.At(8, 8).RGBA(); a != 0 {
		t.Fatalf("hollow center alpha = %d, want transparent", a)
	}
}

func TestTrayBadges(t *testing.T) {
	cases := map[TrayBadge][3]uint8{
		BadgeLive:    {ColorLive.R, ColorLive.G, ColorLive.B},
		BadgeCaution: {ColorCaution.R, ColorCaution.G, ColorCaution.B},
		BadgeError:   {ColorDanger.R, ColorDanger.G, ColorDanger.B},
	}
	for badge, want := range cases {
		img, err := TrayMark(32, badge)
		if err != nil {
			t.Fatal(err)
		}
		cx, cy, _, _ := BadgeGeometry(32)
		c := img.RGBAAt(int(cx), int(cy))
		if [3]uint8{c.R, c.G, c.B} != want || c.A != 0xff {
			t.Fatalf("badge %d center = %v, want %v", badge, c, want)
		}
	}
	stopped, _ := TrayMark(32, BadgeStopped)
	cx, cy, _, _ := BadgeGeometry(32)
	if a := stopped.RGBAAt(int(cx), int(cy)).A; a != 0 {
		t.Fatalf("stopped badge center alpha = %d, want a hollow ring", a)
	}
}

func TestBadgeGeometryInsideIcon(t *testing.T) {
	for _, s := range TraySizes {
		cx, cy, r, gap := BadgeGeometry(s)
		if r < 2 || gap < 1 {
			t.Fatalf("%dpx: r=%.2f gap=%.2f, want r ≥ 2 and gap ≥ 1", s, r, gap)
		}
		if cx+r > float64(s) || cy+r > float64(s) || cx-r < float64(s)/2 || cy-r < float64(s)/2 {
			t.Fatalf("%dpx: dot (%.2f, %.2f) r=%.2f leaves the bottom-right quadrant", s, cx, cy, r)
		}
	}
}

func TestBadgeOffFace(t *testing.T) {
	t.Parallel()
	for _, s := range TraySizes {
		plain, err := TrayMark(s, BadgeNone)
		if err != nil {
			t.Fatal(err)
		}
		for _, badge := range []TrayBadge{BadgeLive, BadgeCaution, BadgeError, BadgeStopped} {
			img, err := TrayMark(s, badge)
			if err != nil {
				t.Fatal(err)
			}
			facePixels := 0
			for y := s / 3; y < s*4/5; y++ {
				for x := s / 4; x < s*3/4; x++ {
					p := plain.RGBAAt(x, y)
					lightFace := min(p.R, p.G, p.B) > 150
					if p.A < 230 || !lightFace {
						continue
					}
					facePixels++
					if got := img.RGBAAt(x, y); got != p {
						t.Fatalf("%dpx badge %d changed the face at (%d,%d): %v -> %v", s, badge, x, y, p, got)
					}
				}
			}
			if facePixels == 0 {
				t.Fatalf("%dpx: the primary logo lost its light face", s)
			}
		}
	}
}
