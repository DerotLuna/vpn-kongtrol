//go:build brandgen

// Brand assets from the supplied raster, recolored without tracing (ADR-0138).
// Run from the repository root: go run -tags brandgen assets/brand/generate.go.
// Full-color marks stay PNG: wrapping a bitmap in SVG does not make it vector.
// Only the wordmark and social-card lettering use paths.
package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"log"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/lucasb-eyer/go-colorful"
	"golang.org/x/image/draw"
	"golang.org/x/image/vector"
)

// traySizes are the tray / menu bar icon sizes: Windows small icons at
// 100–200 % scaling (16, 20, 24, 32), its large icon (32, 48), macOS
// menu bar @1x/@2x (18/36 fit in 16..48 after scaling) and Linux panels.
var traySizes = []int{16, 20, 24, 32, 48, 64}

const dir = "assets/brand"

func main() {
	if err := renderIdentity(); err != nil {
		log.Fatal(err)
	}
	if err := renderTrayIcons(); err != nil {
		log.Fatal(err)
	}
	if err := renderAppIcons(); err != nil {
		log.Fatal(err)
	}
	if err := renderInstallerImages(); err != nil {
		log.Fatal(err)
	}
}

var primaryMark, darkMark *image.NRGBA

func renderIdentity() error {
	src, err := load(filepath.Join(dir, "source", "logo-head.png"))
	if err != nil {
		return err
	}
	primaryMark = preparePrimary(src)
	darkMark = outlinePrimary(primaryMark)
	for name, img := range map[string]*image.NRGBA{
		"logo-kong.png": primaryMark, "logo-kong-on-dark.png": darkMark,
	} {
		if err := writePNG(filepath.Join(dir, name), img); err != nil {
			return err
		}
	}
	for _, px := range []int{32, 64, 512} {
		if err := writePNG(filepath.Join(dir, fmt.Sprintf("logo-kong-%d.png", px)), resizeMark(primaryMark, px)); err != nil {
			return err
		}
	}
	if err := writePNG(filepath.Join(dir, "favicon-64.png"), resizeMark(compactMark(primaryMark), 64)); err != nil {
		return err
	}
	if err := renderLockup(); err != nil {
		return err
	}
	if err := renderIllustrations(); err != nil {
		return err
	}
	return renderSocial()
}

func preparePrimary(src image.Image) *image.NRGBA {
	b := src.Bounds()
	img := image.NewNRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(img, img.Bounds(), src, b.Min, draw.Src)
	seeds := []image.Point{}
	for _, p := range [][2]float64{{0.5, 0.084}, {0.165, 0.477}, {0.83, 0.477}} {
		seeds = append(seeds, image.Pt(int(float64(b.Dx())*p[0]), int(float64(b.Dy())*p[1])))
	}
	clearLightRegions(img, seeds)
	removeWhiteMatte(img)
	for i := 0; i < len(img.Pix); i += 4 {
		if img.Pix[i+3] == 0 {
			continue
		}
		r, g, blue := float64(img.Pix[i]), float64(img.Pix[i+1]), float64(img.Pix[i+2])
		switch {
		case g > r*1.6 && g > 70 && g > blue*0.9:
			img.Pix[i], img.Pix[i+1], img.Pix[i+2] = byte(r*0.35), byte(g*0.70), byte(g*0.70*130/159)
		case blue > r*1.4 && blue > g*1.1:
			img.Pix[i], img.Pix[i+1], img.Pix[i+2] = byte(r*0.3+blue*0.08+8), byte(g*0.45+blue*0.32+20), byte(blue*0.60+28)
		}
	}
	side := max(b.Dx(), b.Dy())
	out := image.NewNRGBA(image.Rect(0, 0, side, side))
	at := image.Pt((side-b.Dx())/2, (side-b.Dy())/2)
	draw.Draw(out, img.Bounds().Add(at), img, image.Point{}, draw.Src)
	return out
}

// The supplied PNG is antialiased against white. Unmatte only exposed edge
// pixels; enclosed light facial features are never processed as background.
func removeWhiteMatte(img *image.NRGBA) {
	copy := image.NewNRGBA(img.Bounds())
	draw.Draw(copy, copy.Bounds(), img, image.Point{}, draw.Src)
	for y := range img.Bounds().Dy() {
		for x := range img.Bounds().Dx() {
			p := copy.NRGBAAt(x, y)
			if p.A == 0 {
				continue
			}
			exposed := false
			foreground := p
			for dy := -2; dy <= 2; dy++ {
				for dx := -2; dx <= 2; dx++ {
					q := copy.NRGBAAt(x+dx, y+dy)
					if abs(dx)+abs(dy) == 1 && q.A == 0 {
						exposed = true
					}
					if q.A > 0 && min(q.R, q.G, q.B) < min(foreground.R, foreground.G, foreground.B) {
						foreground = q
					}
				}
			}
			if !exposed {
				continue
			}
			a := 0.0
			for i, value := range []byte{p.R, p.G, p.B} {
				f := []byte{foreground.R, foreground.G, foreground.B}[i]
				if f < 255 {
					a = max(a, float64(255-value)/float64(255-f))
				}
			}
			if a <= 0 || a >= 1 {
				continue
			}
			channel := func(c byte) byte { return byte(math.Round(max(0, 255-(255-float64(c))/a))) }
			img.SetNRGBA(x, y, color.NRGBA{R: channel(p.R), G: channel(p.G), B: channel(p.B), A: byte(math.Round(a * 255))})
		}
	}
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func outlinePrimary(src *image.NRGBA) *image.NRGBA {
	out := image.NewNRGBA(src.Bounds())
	for y := range src.Bounds().Dy() {
		for x := range src.Bounds().Dx() {
			a := byte(0)
			for dy := -1; dy <= 1; dy++ {
				for dx := -1; dx <= 1; dx++ {
					a = max(a, src.NRGBAAt(x+dx, y+dy).A)
				}
			}
			out.SetNRGBA(x, y, color.NRGBA{R: 0x32, G: 0x67, B: 0x76, A: a})
		}
	}
	draw.Draw(out, out.Bounds(), src, image.Point{}, draw.Over)
	return out
}

func resizeMark(src image.Image, px int) *image.NRGBA {
	out := image.NewNRGBA(image.Rect(0, 0, px, px))
	draw.CatmullRom.Scale(out, out.Bounds(), src, src.Bounds(), draw.Src, nil)
	return out
}

func compactMark(src *image.NRGBA) *image.NRGBA {
	bounds := image.Rectangle{}
	for y := src.Bounds().Min.Y; y < src.Bounds().Max.Y; y++ {
		for x := src.Bounds().Min.X; x < src.Bounds().Max.X; x++ {
			if src.NRGBAAt(x, y).A != 0 {
				bounds = bounds.Union(image.Rect(x, y, x+1, y+1))
			}
		}
	}
	if bounds.Empty() {
		return src
	}
	side := max(bounds.Dx(), bounds.Dy())
	side += max(2, side/25)
	center := bounds.Min.Add(bounds.Max)
	left, top := (center.X-side)/2, (center.Y-side)/2
	crop := image.Rect(left, top, left+side, top+side)
	out := image.NewNRGBA(image.Rect(0, 0, side, side))
	draw.Draw(out, out.Bounds(), src, crop.Min, draw.Src)
	return out
}

func renderLockup() error {
	word, err := loadSVGPaths(filepath.Join(dir, "source", "wordmark.svg"))
	if err != nil {
		return err
	}
	out := image.NewNRGBA(image.Rect(0, 0, 512, 512))
	mark := resizeMark(primaryMark, 420)
	draw.Draw(out, image.Rect(46, 0, 466, 420), mark, image.Point{}, draw.Over)
	draw.Draw(out, out.Bounds(), tint(fitPaths(word, 512, 512, 256, 460, 420, 70), appInk), image.Point{}, draw.Over)
	return writePNG(filepath.Join(dir, "logo-512.png"), out)
}

func renderIllustrations() error {
	for _, name := range []string{"guardian", "network-banner"} {
		src, err := load(filepath.Join(dir, "source", name+".png"))
		if err != nil {
			return err
		}
		var img *image.NRGBA
		if name == "network-banner" {
			img = trimBannerFrame(src)
		} else {
			img = image.NewNRGBA(src.Bounds())
			draw.Draw(img, img.Bounds(), src, src.Bounds().Min, draw.Src)
			clearExterior(img)
		}
		for y := range img.Bounds().Dy() {
			for x := range img.Bounds().Dx() {
				img.SetNRGBA(x, y, recolorIllustration(img.NRGBAAt(x, y)))
			}
		}
		if err := writePNG(filepath.Join(dir, name+".png"), img); err != nil {
			return err
		}
	}
	return nil
}

func trimBannerFrame(src image.Image) *image.NRGBA {
	// Measured inside the supplied master's rounded white matte, preserving its hair tips.
	crop := image.Rect(56, 22, 1188, 326)
	out := image.NewNRGBA(image.Rect(0, 0, crop.Dx(), crop.Dy()))
	draw.Draw(out, out.Bounds(), src, crop.Min, draw.Src)
	return out
}

func recolorIllustration(p color.NRGBA) color.NRGBA {
	if p.A == 0 {
		return p
	}
	source := colorful.Color{R: float64(p.R) / 255, G: float64(p.G) / 255, B: float64(p.B) / 255}
	l, c, h := source.OkLch()
	target := illustrationHue(h)
	if c < 0.0001 || target == h {
		return p
	}
	out := colorful.OkLch(l, c, target)
	if !out.IsValid() {
		// Reduce chroma, not lightness: clipping channels flattens the glow.
		lo, hi := 0.0, c
		for range 12 {
			mid := (lo + hi) / 2
			if colorful.OkLch(l, mid, target).IsValid() {
				lo = mid
			} else {
				hi = mid
			}
		}
		out = colorful.OkLch(l, lo, target)
	}
	p.R, p.G, p.B = out.Clamped().RGB255()
	return p
}

func illustrationHue(h float64) float64 {
	stops := [][2]float64{
		{0, 0}, {120, 120}, {145, 160}, {170, 165},
		{200, 172}, {230, 190}, {265, 242}, {300, 300}, {360, 360},
	}
	for i := 1; i < len(stops); i++ {
		a, b := stops[i-1], stops[i]
		if h <= b[0] {
			t := (h - a[0]) / (b[0] - a[0])
			return a[1] + t*(b[1]-a[1])
		}
	}
	return h
}

func clearExterior(img *image.NRGBA) {
	clearLightRegions(img, nil)
}

func clearLightRegions(img *image.NRGBA, seeds []image.Point) {
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	seen := make([]bool, w*h)
	queue := []int{}
	for _, p := range seeds {
		if p.In(img.Bounds()) {
			i := p.Y*w + p.X
			seen[i] = true
			queue = append(queue, i)
		}
	}
	for i := range w * h {
		if i < w || i >= w*(h-1) || i%w == 0 || i%w == w-1 {
			seen[i] = true
			queue = append(queue, i)
		}
	}
	for q := 0; q < len(queue); q++ {
		i := queue[q]
		r, g, b := img.Pix[i*4], img.Pix[i*4+1], img.Pix[i*4+2]
		if min(r, g, b) < 200 || max(r, g, b)-min(r, g, b) > 35 {
			continue
		}
		img.Pix[i*4+3] = 0
		x, y := i%w, i/w
		for _, p := range [][2]int{{x - 1, y}, {x + 1, y}, {x, y - 1}, {x, y + 1}} {
			if p[0] < 0 || p[0] >= w || p[1] < 0 || p[1] >= h {
				continue
			}
			j := p[1]*w + p[0]
			if !seen[j] {
				seen[j] = true
				queue = append(queue, j)
			}
		}
	}
}

func renderSocial() error {
	banner, err := load(filepath.Join(dir, "network-banner.png"))
	if err != nil {
		return err
	}
	for _, lang := range []string{"es", "en"} {
		copyPaths, err := loadSVGPaths(filepath.Join(dir, "source", "social-"+lang+".svg"))
		if err != nil {
			return err
		}
		name := "og-1200x630.jpg"
		if lang == "en" {
			name = "og-1200x630.en.jpg"
		}
		if _, err := saveJPEG(filepath.Join(dir, name), socialCard(banner, copyPaths)); err != nil {
			return err
		}
	}
	return nil
}

func socialCard(banner image.Image, copyPaths []seg) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, 1200, 630))
	draw.Draw(img, img.Bounds(), image.NewUniform(appInk), image.Point{}, draw.Src)
	b := banner.Bounds()
	height := int(math.Ceil(1200 * float64(b.Dy()) / float64(b.Dx())))
	draw.CatmullRom.Scale(
		img,
		image.Rect(0, 0, 1200, height),
		banner,
		b,
		draw.Over,
		nil,
	)
	for y := range 630 {
		// Fade the artwork before the headline, without obscuring the Kong's face.
		t := math.Max(0, math.Min(1, float64(y-215)/99))
		t = t * t * (3 - 2*t)
		for x := range 1200 {
			img.SetNRGBA(x, y, mix(img.NRGBAAt(x, y), appInk, t))
		}
	}
	text := fillWH(copyPaths, 1200, 630, func(p pt) (float32, float32) {
		return float32(p.x), float32(p.y)
	})
	draw.Draw(img, img.Bounds(), tint(text, appBone), image.Point{}, draw.Over)
	return img
}

// renderTrayIcons downsamples the primary color logo without thresholding its face.
func renderTrayIcons() error {
	for _, px := range traySizes {
		out := filepath.Join(dir, fmt.Sprintf("tray-%d.png", px))
		if err := writePNG(out, resizeMark(primaryMark, px)); err != nil {
			return err
		}
	}
	return nil
}

// ── Vector wordmark and social lettering ───────────────────────────────────

type pt struct{ x, y float64 }

// seg is one path command in viewBox units: 'M', 'L', 'C' (3 points) or 'Z'.
type seg struct {
	op byte
	p  []pt
}

var (
	svgPathD     = regexp.MustCompile(`<path[^>]*\sd="([^"]+)"`)
	svgTransform = regexp.MustCompile(`translate\(([-\d.]+),([-\d.]+)\)\s*scale\(([-\d.]+),([-\d.]+)\)`)
	svgToken     = regexp.MustCompile(`[MmLlCcZz]|-?(?:\d+\.?\d*|\.\d+)(?:[eE][-+]?\d+)?`)
)

// loadSVGPaths reads a potrace SVG (one <g transform="translate() scale()">
// with M/m, L/l, C/c, Z/z paths, https://www.w3.org/TR/SVG2/paths.html) and
// returns its outlines in viewBox units. Anything else is rejected rather
// than silently drawn wrong.
func loadSVGPaths(path string) ([]seg, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	s := string(b)
	tx, ty, sx, sy := 0.0, 0.0, 1.0, 1.0
	if m := svgTransform.FindStringSubmatch(s); m != nil {
		tx, ty, sx, sy = atof(m[1]), atof(m[2]), atof(m[3]), atof(m[4])
	}
	xf := func(p pt) pt { return pt{tx + sx*p.x, ty + sy*p.y} }
	var out []seg
	for _, m := range svgPathD.FindAllStringSubmatch(s, -1) {
		toks := svgToken.FindAllString(m[1], -1)
		var cur, start pt
		var cmd byte
		i := 0
		num := func() float64 { i++; return atof(toks[i-1]) }
		for i < len(toks) {
			if c := toks[i][0]; strings.ContainsRune("MmLlCcZz", rune(c)) {
				cmd = c
				i++
				if cmd == 'Z' || cmd == 'z' {
					out = append(out, seg{op: 'Z'})
					cur = start
					continue
				}
			}
			rel := cmd >= 'a'
			at := func(x, y float64) pt {
				if rel {
					return pt{cur.x + x, cur.y + y}
				}
				return pt{x, y}
			}
			switch cmd {
			case 'M', 'm':
				cur = at(num(), num())
				start = cur
				out = append(out, seg{op: 'M', p: []pt{xf(cur)}})
				// Further pairs after a moveto are implicit linetos.
				if cmd == 'm' {
					cmd = 'l'
				} else {
					cmd = 'L'
				}
			case 'L', 'l':
				cur = at(num(), num())
				out = append(out, seg{op: 'L', p: []pt{xf(cur)}})
			case 'C', 'c':
				c1 := at(num(), num())
				c2 := at(num(), num())
				end := at(num(), num())
				cur = end
				out = append(out, seg{op: 'C', p: []pt{xf(c1), xf(c2), xf(end)}})
			default:
				return nil, fmt.Errorf("%s: unsupported path command %q", path, cmd)
			}
		}
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("%s: no paths", path)
	}
	return out, nil
}

func atof(s string) float64 {
	f, err := strconv.ParseFloat(s, 64)
	if err != nil {
		log.Fatalf("svg number %q: %v", s, err)
	}
	return f
}

// fillWH rasterizes the mapped outlines into a w×h black + alpha image.
func fillWH(paths []seg, w, h int, f func(pt) (float32, float32)) *image.NRGBA {
	r := vector.NewRasterizer(w, h)
	for _, s := range paths {
		switch s.op {
		case 'M':
			r.MoveTo(f(s.p[0]))
		case 'L':
			r.LineTo(f(s.p[0]))
		case 'C':
			x1, y1 := f(s.p[0])
			x2, y2 := f(s.p[1])
			x3, y3 := f(s.p[2])
			r.CubeTo(x1, y1, x2, y2, x3, y3)
		case 'Z':
			r.ClosePath()
		}
	}
	mask := image.NewAlpha(image.Rect(0, 0, w, h))
	r.Draw(mask, mask.Bounds(), image.Opaque, image.Point{})
	out := image.NewNRGBA(mask.Bounds())
	for i, a := range mask.Pix {
		out.Pix[i*4+3] = a // black ink, alpha = coverage
	}
	return out
}

func load(path string) (image.Image, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	img, _, err := image.Decode(f)
	return img, err
}

func saveJPEG(path string, img image.Image) (int, error) {
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: 94}); err != nil {
		return 0, err
	}
	return buf.Len(), os.WriteFile(path, buf.Bytes(), 0o644)
}

// ── App icon and installer images (ADR-0052) ────────────────────────────────
//
// The app icon is the one exception to "logos have no background"
// (DESIGN.md "Logo"): a petroleum plate with the primary multicolor face.
// The full-color face is raster, including inside large platform icons.
//
// Geometry (fractions of the square canvas; sources and what is unverified
// in docs/research/2026-11-19-app-icon.md):
//   - macOS: plate 824/1024 centered (Apple's Big Sur icon grid; the
//     transparent margin is part of the icon); the .icns is built from
//     app-icon-1024.png by packaging/macos/build-app.sh with Apple's iconutil.
//   - Windows and Linux: plate 44/48 (Fluent icons are drawn on a 48 px grid
//     and fill it); assets/logo.ico, app-icon-256/512.png.
//   - Web touch icon: full-bleed square, no transparency (iOS masks it).
//   - .ico frames up to icoPlainMax px carry the primary color mark without
//     a plate so the face has more pixels. Larger frames use the plate.

var (
	appInk  = color.NRGBA{0x0b, 0x25, 0x38, 0xff}
	appBone = color.NRGBA{0xf4, 0xf7, 0xf5, 0xff}
)

// iconGeom places the plate and the mark on a square canvas.
type iconGeom struct {
	plate  float64 // plate side / canvas side
	mark   float64 // mark's larger side / plate side
	square bool    // plain full-bleed square (the OS applies its own mask)
}

var (
	geomMac   = iconGeom{plate: 824.0 / 1024, mark: 0.84}
	geomWin   = iconGeom{plate: 44.0 / 48, mark: 0.86}
	geomTouch = iconGeom{plate: 1, mark: 0.78, square: true}
)

// icoSizes are the frames of assets/logo.ico (Explorer, taskbar, Start,
// Alt+Tab at 100–200 % scaling); up to icoPlainMax px they are plateless.
var icoSizes = []int{16, 20, 24, 32, 40, 48, 64, 256}

const icoPlainMax = 24

func renderAppIcons() error {
	frames := make([][]byte, 0, len(icoSizes))
	for _, px := range icoSizes {
		var img *image.NRGBA
		if px <= icoPlainMax {
			img = resizeMark(primaryMark, px)
		} else {
			img = appIcon(px, geomWin)
		}
		frames = append(frames, encodePNG(img))
	}
	ico := wrapICO(frames, icoSizes)
	if err := os.WriteFile(filepath.Join("assets", "logo.ico"), ico, 0o644); err != nil {
		return err
	}
	fmt.Printf("%-20s %9s %7d bytes (%v px, plateless up to %d)\n", "../logo.ico", "ico", len(ico), icoSizes, icoPlainMax)
	for _, o := range []struct {
		name string
		px   int
		g    iconGeom
	}{
		{"app-icon-1024.png", 1024, geomMac},
		{"app-icon-512.png", 512, geomWin},
		{"app-icon-256.png", 256, geomWin},
		{"app-icon-180.png", 180, geomTouch},
	} {
		if err := writePNG(filepath.Join(dir, o.name), appIcon(o.px, o.g)); err != nil {
			return err
		}
	}
	return nil
}

func appIcon(px int, g iconGeom) *image.NRGBA {
	side := float64(px) * g.plate
	off := (float64(px) - side) / 2
	var plate []uint8
	if g.square {
		plate = bytes.Repeat([]byte{0xff}, px*px)
	} else {
		plate = alphaOf(fillWH(squircle(off, off, side), px, px, func(p pt) (float32, float32) {
			return float32(p.x), float32(p.y)
		}))
	}
	out := image.NewNRGBA(image.Rect(0, 0, px, px))
	for i := range plate {
		out.Pix[i*4], out.Pix[i*4+1], out.Pix[i*4+2], out.Pix[i*4+3] = appInk.R, appInk.G, appInk.B, plate[i]
	}
	markPx := int(side * g.mark)
	colored := resizeMark(darkMark, markPx)
	pad := (px - markPx) / 2
	draw.Draw(out, image.Rect(pad, pad, pad+markPx, pad+markPx), colored, image.Point{}, draw.Over)
	return out
}

// squircle returns the superellipse |x|^5 + |y|^5 = 1 scaled to side: the
// usual approximation of Apple's continuous-corner icon plate (Apple does
// not publish the exact curve).
func squircle(x0, y0, side float64) []seg {
	const n, steps = 5.0, 720
	a := side / 2
	cx, cy := x0+a, y0+a
	pow := func(v float64) float64 { return math.Copysign(math.Pow(math.Abs(v), 2/n), v) }
	out := make([]seg, 0, steps+1)
	for i := 0; i < steps; i++ {
		t := 2 * math.Pi * float64(i) / steps
		op := byte('L')
		if i == 0 {
			op = 'M'
		}
		out = append(out, seg{op: op, p: []pt{{cx + a*pow(math.Cos(t)), cy + a*pow(math.Sin(t))}}})
	}
	return append(out, seg{op: 'Z'})
}

func bounds(paths []seg) (minX, minY, maxX, maxY float64) {
	minX, minY, maxX, maxY = math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
	for _, s := range paths {
		for _, p := range s.p {
			minX, minY = math.Min(minX, p.x), math.Min(minY, p.y)
			maxX, maxY = math.Max(maxX, p.x), math.Max(maxY, p.y)
		}
	}
	return
}

// fitTransform scales paths to fit a boxW×boxH box centered on (cx, cy):
// canvas point = p·k + (ox, oy).
func fitTransform(paths []seg, cx, cy, boxW, boxH float64) (k, ox, oy float64) {
	minX, minY, maxX, maxY := bounds(paths)
	k = math.Min(boxW/(maxX-minX), boxH/(maxY-minY))
	return k, cx - (minX+maxX)/2*k, cy - (minY+maxY)/2*k
}

// fitPaths rasterizes paths into a w×h canvas, placed as in fitTransform.
func fitPaths(paths []seg, w, h int, cx, cy, boxW, boxH float64) *image.NRGBA {
	k, ox, oy := fitTransform(paths, cx, cy, boxW, boxH)
	return fillWH(paths, w, h, func(p pt) (float32, float32) { return float32(ox + p.x*k), float32(oy + p.y*k) })
}

func alphaOf(img *image.NRGBA) []uint8 {
	a := make([]uint8, len(img.Pix)/4)
	for i := range a {
		a[i] = img.Pix[i*4+3]
	}
	return a
}

// tint colors a black + alpha mask.
func tint(img *image.NRGBA, c color.NRGBA) *image.NRGBA {
	for i := 0; i < len(img.Pix); i += 4 {
		img.Pix[i], img.Pix[i+1], img.Pix[i+2] = c.R, c.G, c.B
	}
	return img
}

// mix blends a toward b by t (coverage; only edge pixels are blended).
func mix(a, b color.NRGBA, t float64) color.NRGBA {
	l := func(x, y uint8) uint8 { return uint8(math.Round(float64(x) + (float64(y)-float64(x))*t)) }
	return color.NRGBA{l(a.R, b.R), l(a.G, b.G), l(a.B, b.B), 0xff}
}

func encodePNG(img image.Image) []byte {
	var buf bytes.Buffer
	if err := (&png.Encoder{CompressionLevel: png.BestCompression}).Encode(&buf, img); err != nil {
		log.Fatal(err)
	}
	return buf.Bytes()
}

func writePNG(path string, img image.Image) error {
	b := encodePNG(img)
	if err := os.WriteFile(path, b, 0o644); err != nil {
		return err
	}
	r := img.Bounds()
	fmt.Printf("%-20s %4dx%-4d %7d bytes\n", strings.TrimPrefix(filepath.ToSlash(path), dir+"/"), r.Dx(), r.Dy(), len(b))
	return nil
}

// wrapICO wraps square PNG frames in an ICONDIR (PNG frames are valid since
// Windows Vista; https://en.wikipedia.org/wiki/ICO_(file_format)). Same
// layout as assets.wrapICO, which builds the tray icon at run time.
func wrapICO(frames [][]byte, sizes []int) []byte {
	head := 6 + 16*len(frames)
	buf := []byte{0, 0, 1, 0}
	buf = binary.LittleEndian.AppendUint16(buf, uint16(len(frames)))
	off := head
	for i, f := range frames {
		dim := byte(sizes[i])
		if sizes[i] >= 256 {
			dim = 0 // 0 means 256
		}
		buf = append(buf, dim, dim, 0, 0, 1, 0, 32, 0)
		buf = binary.LittleEndian.AppendUint32(buf, uint32(len(f)))
		buf = binary.LittleEndian.AppendUint32(buf, uint32(off))
		off += len(f)
	}
	for _, f := range frames {
		buf = append(buf, f...)
	}
	return buf
}

// ── Installer images (Inno Setup 6.6+) ─────────────────────────────────────
//
// WizardImageFile (left panel of the welcome and finished pages, aspect
// 164:314) and WizardSmallImageFile (top-right square): one file per image
// area size Inno lists for 100/125/150/200/250 % scaling, so Setup picks a
// rendered one instead of stretching
// (https://jrsoftware.org/ishelp/topic_setup_wizardimagefile.htm,
// https://jrsoftware.org/ishelp/topic_setup_wizardsmallimagefile.htm).
// The wizard image carries no words: the installer speaks Spanish and
// English and one image cannot switch language, so the tagline is the
// welcome page's text (packaging/windows/kongtrol.iss, [Messages]).

var (
	wizardSizes      = [][2]int{{202, 386}, {269, 515}, {336, 643}, {430, 824}, {534, 1022}}
	wizardSmallSizes = []int{58, 77, 97, 124, 159}
)

func renderInstallerImages() error {
	out := filepath.Join(dir, "installer")
	if err := os.MkdirAll(out, 0o755); err != nil {
		return err
	}
	guardian, err := load(filepath.Join(dir, "guardian.png"))
	if err != nil {
		return err
	}
	word, err := loadSVGPaths(filepath.Join(dir, "source", "wordmark.svg"))
	if err != nil {
		return err
	}
	for _, s := range wizardSizes {
		img := wizardImage(guardian, word, s[0], s[1])
		if err := writePNG(filepath.Join(out, fmt.Sprintf("wizard-%dx%d.png", s[0], s[1])), img); err != nil {
			return err
		}
	}
	for _, px := range wizardSmallSizes {
		if err := writePNG(filepath.Join(out, fmt.Sprintf("wizard-small-%d.png", px)), wizardSmallImage(guardian, px)); err != nil {
			return err
		}
	}
	return nil
}

// wizardImage places the guardian and wordmark on petroleum.
func wizardImage(guardian image.Image, word []seg, w, h int) *image.NRGBA {
	fw := float64(w)
	art := guardian.Bounds()
	wx0, wy0, wx1, wy1 := bounds(word)
	markW := 0.90 * fw
	markH := markW * float64(art.Dy()) / float64(art.Dx())
	wordW := 0.60 * fw
	wordH := wordW * (wy1 - wy0) / (wx1 - wx0)
	gap := 0.10 * fw
	top := (float64(h)-(markH+gap+wordH))/2 - 0.06*float64(h)
	b := alphaOf(fitPaths(word, w, h, fw/2, top+markH+gap+wordH/2, wordW, wordH))
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for i := range b {
		c := mix(appInk, appBone, float64(b[i])/255)
		img.Pix[i*4], img.Pix[i*4+1], img.Pix[i*4+2], img.Pix[i*4+3] = c.R, c.G, c.B, 0xff
	}
	x, y := (w-int(markW))/2, int(top)
	draw.CatmullRom.Scale(
		img,
		image.Rect(x, y, x+int(markW), y+int(markH)),
		guardian,
		art,
		draw.Over,
		nil,
	)
	return img
}

func wizardSmallImage(guardian image.Image, px int) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, px, px))
	art := guardian.Bounds()
	w := px * 9 / 10
	h := int(math.Round(float64(w) * float64(art.Dy()) / float64(art.Dx())))
	x, y := (px-w)/2, (px-h)/2
	draw.CatmullRom.Scale(
		img,
		image.Rect(x, y, x+w, y+h),
		guardian,
		art,
		draw.Over,
		nil,
	)
	return img
}
