package assets

import (
	"bytes"
	"encoding/binary"
	"strconv"
	"testing"
)

func TestTrayMarkTransparentAndColored(t *testing.T) {
	t.Parallel()
	for _, s := range TraySizes {
		t.Run(strconv.Itoa(s), func(t *testing.T) {
			img, err := TrayMark(s, BadgeNone)
			if err != nil {
				t.Fatal(err)
			}
			for _, p := range [][2]int{{0, 0}, {s - 1, 0}, {0, s - 1}, {s - 1, s - 1}} {
				if a := img.RGBAAt(p[0], p[1]).A; a != 0 {
					t.Fatalf("corner %v alpha = %d, want transparent", p, a)
				}
			}
			var jade, face bool
			for y := range s {
				for x := range s {
					p := img.RGBAAt(x, y)
					jade = jade || int(p.G)-int(p.R) > 30
					face = face || min(p.R, p.G, p.B) > 150
				}
			}
			if !jade || !face {
				t.Fatalf("the primary colors were flattened: jade=%v light face=%v", jade, face)
			}
		})
	}
}

func TestTrayICO(t *testing.T) {
	t.Parallel()
	ico, err := TrayICO(BadgeLive)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(ico, []byte{0, 0, 1, 0}) || int(binary.LittleEndian.Uint16(ico[4:])) != len(TraySizes) {
		t.Fatalf("bad ICONDIR header % x", ico[:6])
	}
	for i, s := range TraySizes {
		e := ico[6+16*i:]
		if int(e[0]) != s {
			t.Fatalf("entry %d width = %d, want %d", i, e[0], s)
		}
		off := binary.LittleEndian.Uint32(e[12:])
		if !bytes.HasPrefix(ico[off:], []byte("\x89PNG")) {
			t.Fatalf("entry %d is not a PNG frame", i)
		}
	}
}
