package assets

import (
	"bytes"
	"embed"
	"encoding/binary"
	"fmt"
	"image"
	"image/draw"
	"image/png"
)

// trayIconFS holds native-size color derivatives of the primary logo.
//
//go:embed brand/tray-*.png
var trayIconFS embed.FS

// TraySizes are the sizes generate.go renders (traySizes there).
var TraySizes = []int{16, 20, 24, 32, 48, 64}

// TrayMark returns the mark at size×size (size must be one of TraySizes)
// in its original colors, with the state badge in the bottom-right corner.
func TrayMark(size int, badge TrayBadge) (*image.RGBA, error) {
	b, err := trayIconFS.ReadFile(fmt.Sprintf("brand/tray-%d.png", size))
	if err != nil {
		return nil, fmt.Errorf("assets: no tray icon for %dpx: %w", size, err)
	}
	mark, err := png.Decode(bytes.NewReader(b))
	if err != nil {
		return nil, err
	}
	dst := image.NewRGBA(image.Rect(0, 0, size, size))
	draw.Draw(dst, dst.Bounds(), mark, mark.Bounds().Min, draw.Src)
	drawBadge(dst, badge)
	return dst, nil
}

// TrayPNG is TrayMark encoded as PNG (macOS, Linux and menu items).
func TrayPNG(size int, badge TrayBadge) ([]byte, error) {
	img, err := TrayMark(size, badge)
	if err != nil {
		return nil, err
	}
	return encodePNG(img), nil
}

// TrayICO renders every size in TraySizes into one .ico, so Windows picks
// a rendered frame for the current DPI instead of scaling one.
//
// The .ico container matters on Windows: systray's Windows backend loads
// icons with LoadImage(IMAGE_ICON, LR_LOADFROMFILE|LR_DEFAULTSIZE), which
// needs a real ICO; a bare PNG fails there (LoadImage returns 0 and the
// tray icon stays blank). PNG-compressed ICO frames are valid since Vista.
func TrayICO(badge TrayBadge) ([]byte, error) {
	frames := make([][]byte, 0, len(TraySizes))
	for _, s := range TraySizes {
		p, err := TrayPNG(s, badge)
		if err != nil {
			return nil, err
		}
		frames = append(frames, p)
	}
	return wrapICO(frames, TraySizes), nil
}

// wrapICO wraps square PNG images in an ICONDIR with one ICONDIRENTRY per
// frame. See https://en.wikipedia.org/wiki/ICO_(file_format).
func wrapICO(frames [][]byte, sizes []int) []byte {
	headerLen := 6 + 16*len(frames)
	total := headerLen
	for _, f := range frames {
		total += len(f)
	}
	buf := make([]byte, 0, total)
	// ICONDIR: reserved(2)=0, type(2)=1 (icon), count(2)
	buf = append(buf, 0, 0, 1, 0)
	buf = binary.LittleEndian.AppendUint16(buf, uint16(len(frames)))
	offset := headerLen
	for i, f := range frames {
		dim := byte(sizes[i])
		if sizes[i] >= 256 {
			dim = 0 // 0 means 256 in the 1-byte width/height fields
		}
		// ICONDIRENTRY: width, height, colorCount, reserved, planes(2), bitCount(2)
		buf = append(buf, dim, dim, 0, 0, 1, 0, 32, 0)
		buf = binary.LittleEndian.AppendUint32(buf, uint32(len(f)))
		buf = binary.LittleEndian.AppendUint32(buf, uint32(offset))
		offset += len(f)
	}
	for _, f := range frames {
		buf = append(buf, f...)
	}
	return buf
}
