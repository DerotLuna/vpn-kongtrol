package api

import (
	"bytes"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/makiuchi-d/gozxing"
	"github.com/makiuchi-d/gozxing/qrcode"
)

func qrCodePNG(t *testing.T, text string) []byte {
	t.Helper()
	matrix, err := qrcode.NewQRCodeWriter().Encode(text, gozxing.BarcodeFormat_QR_CODE, 320, 320, nil)
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := png.Encode(&out, matrix); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

// finderSheetPNG is a grid of per×per QR finder patterns (a code's corner
// marker), 4 px per module: no code, and the picture that costs the
// decoder the most.
func finderSheetPNG(t *testing.T, per int) []byte {
	t.Helper()
	const tile = 36 // 9 modules
	side := per * tile
	img := image.NewGray(image.Rect(0, 0, side, side))
	for y := 0; y < side; y++ {
		for x := 0; x < side; x++ {
			mx, my := (x%tile)/4, (y%tile)/4
			ring := mx == 0 || mx == 6 || my == 0 || my == 6
			core := mx >= 2 && mx <= 4 && my >= 2 && my <= 4
			value := uint8(255)
			if (ring || core) && mx < 7 && my < 7 {
				value = 0
			}
			img.SetGray(x, y, color.Gray{Y: value})
		}
	}
	var out bytes.Buffer
	if err := png.Encode(&out, img); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

func sendQR(t *testing.T, h http.Handler, query string, body []byte) (*httptest.ResponseRecorder, containerAnswer) {
	t.Helper()
	rec := sendBody(h, http.MethodPost, qrImportPath+query, "application/octet-stream", bytes.NewReader(body), nil)
	return rec, answer(t, rec)
}

// A QR image sent by the browser is decoded on the machine and follows the
// ordinary single-profile path: the check writes nothing, the save stores
// the decoded configuration as a plain .conf (ADR-0153).
func TestImportQR_Image(t *testing.T) {
	s, h, dir, sink := containerServer(t)
	picture := qrCodePNG(t, wgText)

	rec, out := sendQR(t, h, "?check=true&name=phone", picture)
	if rec.Code != http.StatusOK || out.Status != "checked" || out.File != "phone.conf" || out.Type != "wireguard" || out.Path != "" || out.Exists {
		t.Fatalf("check: %d %+v", rec.Code, out)
	}
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Fatalf("a check created the import folder: %v", err)
	}
	if rev := s.changes.revision(); rev != 0 {
		t.Fatalf("a check announced a change (revision %d)", rev)
	}

	rec, out = sendQR(t, h, "?name=phone", picture)
	if rec.Code != http.StatusCreated || out.Path != filepath.Join(dir, "phone.conf") || out.Type != "wireguard" {
		t.Fatalf("save: %d %+v", rec.Code, out)
	}
	if b, err := os.ReadFile(out.Path); err != nil || string(b) != wgText {
		t.Fatalf("stored %q %v", b, err)
	}
	if rev := s.changes.revision(); rev != 1 {
		t.Fatalf("revision %d after a save, want 1", rev)
	}
	// An image body has no name of its own: the default one is used.
	rec, out = sendQR(t, h, "", picture)
	if rec.Code != http.StatusCreated || filepath.Base(out.Path) != "wireguard-qr.conf" {
		t.Fatalf("default name: %d %+v", rec.Code, out)
	}
	// A taken name is not replaced unless asked.
	if rec, out = sendQR(t, h, "?name=phone", picture); rec.Code != http.StatusConflict || out.ErrorKey != "api.err.import_exists" {
		t.Fatalf("taken name: %d %+v", rec.Code, out)
	}
	if rec, out = sendQR(t, h, "?name=phone&overwrite=true", picture); rec.Code != http.StatusCreated || !out.Overwritten {
		t.Fatalf("overwrite: %d %+v", rec.Code, out)
	}

	// What is not one WireGuard QR is refused by name, with its "what to do"
	// line, and never with an excerpt of what was decoded.
	for _, tc := range []struct {
		name string
		data []byte
		key  string
	}{
		{"no code", blankPNG(t), "api.err.import_qr_none"},
		{"another kind of code", qrCodePNG(t, "a loyalty card number 4815162342"), "api.err.import_qr_invalid"},
		{"a configuration with a hook", qrCodePNG(t, hookText), "api.err.import_qr_invalid"},
		{"not an image", []byte("<svg xmlns='http://www.w3.org/2000/svg'/>"), "api.err.import_qr_format"},
		{"truncated PNG", picture[:len(picture)/2], "api.err.import_qr_format"},
		// 400 patterns: refused before a search that grew with their cube.
		{"a sheet of finder patterns", finderSheetPNG(t, 20), "api.err.import_qr_too_many"},
	} {
		rec, out = sendQR(t, h, "?name=x", tc.data)
		if rec.Code != http.StatusBadRequest || out.ErrorKey != tc.key || out.Hint == "" {
			t.Errorf("%s: %d %+v", tc.name, rec.Code, out)
		}
		if strings.Contains(rec.Body.String(), "loyalty") || strings.Contains(rec.Body.String(), "calc.exe") || strings.Contains(rec.Body.String(), "PrivateKey") {
			t.Errorf("%s: the answer holds what was decoded: %s", tc.name, rec.Body.String())
		}
	}
	// Over 10 MiB of image is refused by the body ceiling.
	rec, out = sendQR(t, h, "?name=big", make([]byte, (10<<20)+2))
	if rec.Code != http.StatusRequestEntityTooLarge || out.ErrorKey != "api.err.import_qr_image_size" {
		t.Fatalf("over 10 MiB: %d %+v", rec.Code, out)
	}

	// The audit says the actions and how they went, never the payload.
	checks, stored := 0, 0
	for _, r := range sink.all() {
		text := r.Path + r.Name + r.Profile + r.Action
		if strings.Contains(text, "PrivateKey") {
			t.Fatalf("the audit holds the payload: %+v", r)
		}
		switch {
		case r.Action == "config.profile.import_qr_check" && r.Status == http.StatusOK:
			checks++
		case r.Action == "config.profile.import_qr" && r.Status == http.StatusCreated && r.Level == "SECURITY":
			stored++
		}
	}
	if checks != 1 || stored != 3 {
		t.Fatalf("audit: %d checks, %d stored; want 1 and 3 (%+v)", checks, stored, sink.all())
	}
}

func blankPNG(t *testing.T) []byte {
	t.Helper()
	var out bytes.Buffer
	if err := png.Encode(&out, image.NewGray(image.Rect(0, 0, 96, 96))); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

// A QR image the user picked with the OS's own dialog is read by path, by
// the same reader the CLI uses, with the same refusals.
func TestImportQR_Path(t *testing.T) {
	_, h, dir, _ := containerServer(t)
	base := t.TempDir()
	picture := filepath.Join(base, "phone.png")
	if err := os.WriteFile(picture, qrCodePNG(t, wgText), 0o600); err != nil {
		t.Fatal(err)
	}
	body := func(p string, check bool) string {
		b, _ := json.Marshal(qrImportRequest{Path: p, Name: "phone", Check: check})
		return string(b)
	}
	rec := sendBody(h, http.MethodPost, qrImportPath, "application/json", strings.NewReader(body(picture, true)), nil)
	if out := answer(t, rec); rec.Code != http.StatusOK || out.Status != "checked" || out.File != "phone.conf" {
		t.Fatalf("check by path: %d %+v", rec.Code, out)
	}
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Fatalf("a check created the import folder: %v", err)
	}
	rec = sendBody(h, http.MethodPost, qrImportPath, "application/json", strings.NewReader(body(picture, false)), nil)
	if out := answer(t, rec); rec.Code != http.StatusCreated || out.Path != filepath.Join(dir, "phone.conf") {
		t.Fatalf("save by path: %d %+v", rec.Code, out)
	}
	for _, tc := range []struct{ path, key string }{
		{"phone.png", "api.err.import_protected_path"},
		{filepath.Join(base, "missing.png"), "api.err.import_qr_unreadable"},
		{strings.TrimSuffix(picture, ".png") + ".webp", "api.err.import_qr_format"},
	} {
		rec := sendBody(h, http.MethodPost, qrImportPath, "application/json", strings.NewReader(body(tc.path, true)), nil)
		if out := answer(t, rec); rec.Code != http.StatusBadRequest || out.ErrorKey != tc.key {
			t.Errorf("%s: %d %+v", tc.path, rec.Code, out)
		}
	}
}
