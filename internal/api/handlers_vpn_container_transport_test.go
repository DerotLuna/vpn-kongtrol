package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/vpn-kongtrol/kongtrol/internal/profileimport"
)

// formPart is one part of a hand-built multipart body, so a test controls
// the order and the fields exactly (the panel sends package_name, paths and
// then the files; a hostile page may send anything).
type formPart struct {
	name     string
	filename string // "" = a plain field
	value    []byte
}

func multipartOf(parts []formPart) (string, *bytes.Buffer) {
	const boundary = "kongtroltestboundary"
	var buf bytes.Buffer
	for _, p := range parts {
		buf.WriteString("--" + boundary + "\r\n")
		if p.filename != "" {
			fmt.Fprintf(&buf, "Content-Disposition: form-data; name=%q; filename=%q\r\nContent-Type: application/octet-stream\r\n\r\n", p.name, p.filename)
		} else {
			fmt.Fprintf(&buf, "Content-Disposition: form-data; name=%q\r\n\r\n", p.name)
		}
		buf.Write(p.value)
		buf.WriteString("\r\n")
	}
	buf.WriteString("--" + boundary + "--\r\n")
	return "multipart/form-data; boundary=" + boundary, &buf
}

type namedBytes struct {
	name  string
	value []byte
}

func pathsJSON(files []namedBytes) []byte {
	names := make([]string, 0, len(files))
	for _, f := range files {
		names = append(names, f.name)
	}
	b, _ := json.Marshal(names)
	return b
}

// folderUpload is a browser folder upload in the panel's order.
func folderUpload(packageName string, files ...namedBytes) []formPart {
	parts := []formPart{{name: "package_name", value: []byte(packageName)}, {name: "paths", value: pathsJSON(files)}}
	for _, f := range files {
		parts = append(parts, formPart{name: "files", filename: filepath.Base(f.name), value: f.value})
	}
	return parts
}

func filler(count, each int) []namedBytes {
	out := make([]namedBytes, 0, count)
	for i := 0; i < count; i++ {
		out = append(out, namedBytes{fmt.Sprintf("filler/f%03d.dat", i), bytes.Repeat([]byte("f"), each)})
	}
	return out
}

func sendFolder(h http.Handler, parts []formPart, chunked bool) *httptest.ResponseRecorder {
	contentType, body := multipartOf(parts)
	if chunked {
		return sendBody(h, http.MethodPost, containerUploadPath, contentType, hiddenLength{bytes.NewReader(body.Bytes())}, nil)
	}
	return sendBody(h, http.MethodPost, containerUploadPath, contentType, bytes.NewReader(body.Bytes()), nil)
}

// A folder upload is bounded while it is read, every byte of the request
// counted: 4 MiB for a .visc, 20 MiB for a .tblk, metadata included. The
// tighter ceiling holds even when a client sends the package name last
// (ADR-0151, ADR-0152).
func TestContainer_FolderUploadSizeCeilings(t *testing.T) {
	_, h, _, _ := containerServer(t)
	half := 512 << 10

	visc := func(files ...namedBytes) []formPart {
		return folderUpload("office.visc", files...)
	}
	config := namedBytes{"config.conf", []byte(ovpnText)}

	// 4 MiB less 32 KiB of a .visc is fine.
	rec := sendFolder(h, visc(config, namedBytes{"certs/big.dat", bytes.Repeat([]byte("c"), 8*half-32<<10)}), false)
	if out := answer(t, rec); rec.Code != http.StatusOK || len(out.Candidates) != 1 || out.Candidates[0].Path != "config.conf" {
		t.Fatalf("a .visc under 4 MiB: %d %+v", rec.Code, out)
	}
	// 4 MiB plus 128 KiB is over, with the name first.
	rec = sendFolder(h, visc(config, namedBytes{"certs/big.dat", bytes.Repeat([]byte("c"), 8*half+128<<10)}), false)
	if out := answer(t, rec); rec.Code != http.StatusRequestEntityTooLarge || out.ErrorKey != "api.err.import_package_too_big" || !strings.Contains(out.Error, "4 MiB") {
		t.Fatalf("a .visc over 4 MiB: %d %+v", rec.Code, out)
	}
	// With the name last: 6 MiB are read (no more than the 20 MiB a folder
	// may weigh), then the name refuses them.
	files := []namedBytes{config, namedBytes{"certs/big.dat", bytes.Repeat([]byte("c"), 12*half)}}
	contentType, body := multipartOf([]formPart{{name: "paths", value: pathsJSON(files)}, {name: "files", filename: "config.conf", value: config.value}, {name: "files", filename: "big.dat", value: files[1].value}, {name: "package_name", value: []byte("office.visc")}})
	rec = sendBody(h, http.MethodPost, containerUploadPath, contentType, bytes.NewReader(body.Bytes()), nil)
	if out := answer(t, rec); rec.Code != http.StatusRequestEntityTooLarge || out.ErrorKey != "api.err.import_package_too_big" || !strings.Contains(out.Error, "4 MiB") {
		t.Fatalf("a .visc named last: %d %+v", rec.Code, out)
	}

	// A .tblk just under 20 MiB is fine, streamed or not.
	candidate := namedBytes{"a.ovpn", []byte(ovpnText)}
	under := append([]namedBytes{candidate}, filler(39, half)...)
	for _, chunked := range []bool{false, true} {
		rec = sendFolder(h, folderUpload("pack.tblk", under...), chunked)
		if out := answer(t, rec); rec.Code != http.StatusOK || len(out.Candidates) != 1 {
			t.Fatalf("a .tblk under 20 MiB (chunked %v): %d %+v", chunked, rec.Code, out)
		}
	}
	// 40 × 512 KiB is exactly 20 MiB of files: the metadata tips it over.
	over := append([]namedBytes{candidate}, filler(40, half)...)
	rec = sendFolder(h, folderUpload("pack.tblk", over...), true)
	if out := answer(t, rec); rec.Code != http.StatusRequestEntityTooLarge || out.ErrorKey != "api.err.import_package_too_big" || !strings.Contains(out.Error, "20 MiB") {
		t.Fatalf("a .tblk over 20 MiB: %d %+v", rec.Code, out)
	}
}

// What a hostile page may put in a folder upload is refused by name: too
// many files, paths that do not match the files, a field sent twice, unsafe
// or colliding paths, a nested package, a package that is not one.
func TestContainer_FolderUploadHostileFields(t *testing.T) {
	_, h, _, _ := containerServer(t)
	good := namedBytes{"a.ovpn", []byte(ovpnText)}

	parts := folderUpload("pack.tblk", good)
	crowded := folderUpload("pack.tblk", append([]namedBytes{good}, filler(profileimport.MaxPackageEntries, 16)...)...)
	mismatch := append([]formPart{}, parts[:2]...) // package_name and paths, then no file
	doubleName := append([]formPart{{name: "package_name", value: []byte("pack.tblk")}}, parts...)
	badPaths := []formPart{{name: "package_name", value: []byte("pack.tblk")}, {name: "paths", value: []byte(`{"a.ovpn":1}`)}, {name: "files", filename: "a", value: good.value}}
	nestedPaths := []formPart{{name: "package_name", value: []byte("pack.tblk")}, {name: "paths", value: []byte(`[["a.ovpn"]]`)}, {name: "files", filename: "a", value: good.value}}
	longPaths := []formPart{{name: "package_name", value: []byte("pack.tblk")}, {name: "paths", value: pathsJSON(filler(profileimport.MaxPackageEntries+1, 1))}}

	for _, tc := range []struct {
		name    string
		parts   []formPart
		status  int
		wantKey string
	}{
		{"too many files", crowded, http.StatusRequestEntityTooLarge, "api.err.import_package_entries"},
		{"paths without their files", mismatch, http.StatusBadRequest, "api.err.import_content"},
		{"package_name twice", doubleName, http.StatusBadRequest, "api.err.import_content"},
		{"paths not strings", badPaths, http.StatusBadRequest, "api.err.invalid_json"},
		{"paths nested", nestedPaths, http.StatusBadRequest, "api.err.invalid_json"},
		{"more paths than entries", longPaths, http.StatusRequestEntityTooLarge, "api.err.import_package_entries"},
	} {
		rec := sendFolder(h, tc.parts, false)
		if out := answer(t, rec); rec.Code != tc.status || out.ErrorKey != tc.wantKey {
			t.Errorf("%s: %d %+v", tc.name, rec.Code, out)
		}
	}
	for _, tc := range []struct {
		name    string
		pkg     string
		files   []namedBytes
		wantKey string
	}{
		{"traversal", "pack.tblk", []namedBytes{{"../a.ovpn", good.value}}, "api.err.import_package_path"},
		{"absolute", "pack.tblk", []namedBytes{{"/etc/a.ovpn", good.value}}, "api.err.import_package_path"},
		{"backslash", "pack.tblk", []namedBytes{{`sub\a.ovpn`, good.value}}, "api.err.import_package_path"},
		{"letter case collision", "pack.tblk", []namedBytes{{"a.ovpn", good.value}, {"A.OVPN", good.value}}, "api.err.import_archive_duplicate"},
		{"nested twice", "pack.tblk", []namedBytes{{"one.tblk/two.tblk/a.ovpn", good.value}}, "api.err.import_tblk_nested"},
		{"no configuration", "pack.tblk", []namedBytes{{"Info.plist", []byte("x")}}, "api.err.import_container_empty"},
		{"not a package", "notes.zip", []namedBytes{{"a.ovpn", good.value}}, "api.err.import_package_root"},
		{"a .visz", "bundle.visz", []namedBytes{{"a.ovpn", good.value}}, "api.err.import_visz"},
		{"a .visc without its config", "office.visc", []namedBytes{{"office.conf", good.value}}, "api.err.import_container_empty"},
	} {
		rec := sendFolder(h, folderUpload(tc.pkg, tc.files...), false)
		if out := answer(t, rec); rec.Code != http.StatusBadRequest || out.ErrorKey != tc.wantKey {
			t.Errorf("%s: %d %+v", tc.name, rec.Code, out)
		}
	}
	// One nested level is a distributed Tunnelblick collection.
	rec := sendFolder(h, folderUpload("pack.tblk", namedBytes{"one.ovpn", good.value}, namedBytes{"inner.tblk/two.ovpn", good.value}), false)
	if rec.Code != http.StatusOK {
		t.Fatalf("nested once: %d %s", rec.Code, rec.Body.String())
	}
}

// The other ways a container arrives: the ZIP bytes themselves, and the path
// of one the user picked with the OS's own dialog.
func TestContainer_OtherTransports(t *testing.T) {
	_, h, _, _ := containerServer(t)

	for _, contentType := range []string{"application/zip", "application/octet-stream"} {
		rec := sendBody(h, http.MethodPost, containerUploadPath, contentType, bytes.NewReader(zipBytes(t, map[string]string{"a.conf": wgText})), nil)
		if out := answer(t, rec); rec.Code != http.StatusOK || len(out.Candidates) != 1 {
			t.Fatalf("%s: %d %+v", contentType, rec.Code, out)
		}
	}
	rec := sendBody(h, http.MethodPost, containerUploadPath, "application/zip", bytes.NewReader([]byte("not a zip at all")), nil)
	if out := answer(t, rec); rec.Code != http.StatusBadRequest || out.ErrorKey != "api.err.import_archive_invalid" || out.Hint == "" {
		t.Fatalf("not a zip: %d %+v", rec.Code, out)
	}

	// A native pick: an absolute local path the daemon opens itself.
	base := t.TempDir()
	archive := filepath.Join(base, "nord.zip")
	if err := os.WriteFile(archive, zipBytes(t, map[string]string{"us1.conf": wgText}), 0o600); err != nil {
		t.Fatal(err)
	}
	rec = sendBody(h, http.MethodPost, containerUploadPath, "application/json", strings.NewReader(`{"path":`+fmt.Sprintf("%q", filepath.ToSlash(archive))+`}`), nil)
	if out := answer(t, rec); rec.Code != http.StatusOK || len(out.Candidates) != 1 || out.Candidates[0].Path != "us1.conf" {
		t.Fatalf("a picked archive: %d %+v", rec.Code, out)
	}
	notes := filepath.Join(base, "notes.txt")
	if err := os.WriteFile(notes, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	rec = sendBody(h, http.MethodPost, containerUploadPath, "application/json", strings.NewReader(`{"path":`+fmt.Sprintf("%q", filepath.ToSlash(notes))+`}`), nil)
	if out := answer(t, rec); rec.Code != http.StatusBadRequest || out.ErrorKey != "api.err.import_container_type" {
		t.Fatalf("a picked text file: %d %+v", rec.Code, out)
	}
	rec = sendBody(h, http.MethodPost, containerUploadPath, "application/json", strings.NewReader(`{"path":"relative.zip"}`), nil)
	if out := answer(t, rec); rec.Code != http.StatusBadRequest || out.ErrorKey != profileimport.ErrKeyProtectedPath {
		t.Fatalf("a relative path: %d %+v", rec.Code, out)
	}
	rec = sendBody(h, http.MethodPost, containerUploadPath, "application/json", strings.NewReader(`{"path":""}`), nil)
	if out := answer(t, rec); rec.Code != http.StatusBadRequest || out.ErrorKey != profileimport.ErrKeyProtectedPath {
		t.Fatalf("no path: %d %+v", rec.Code, out)
	}
	// Only JSON, a ZIP and multipart are taken.
	rec = sendBody(h, http.MethodPost, containerUploadPath, "text/plain", strings.NewReader("PK"), nil)
	if rec.Code != http.StatusUnsupportedMediaType {
		t.Fatalf("text/plain: %d %s", rec.Code, rec.Body.String())
	}
	rec = sendBody(h, http.MethodPost, containerUploadPath, "application/json", strings.NewReader(`{"path":`+fmt.Sprintf("%q", filepath.ToSlash(archive))+`}`), func(r *http.Request) { r.Header.Del("X-Kongtrol-Token") })
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("without a credential: %d", rec.Code)
	}
}

// The body ceiling of every mutation (secureHandler's uploadLimit).
func TestUploadLimit(t *testing.T) {
	jsonBody := strings.NewReader("{}")
	for _, tc := range []struct {
		target      string
		contentType string
		limit       int64
		ok          bool
	}{
		{importPath, "application/json", importBodyLimit, true},
		{"/api/v1/vpns", "application/json", 1 << 20, true},
		{"/api/v1/vpns", "application/json; charset=utf-8", 1 << 20, true},
		{"/api/v1/vpns", "text/plain", 0, false},
		{containerUploadPath, "application/json", 1 << 20, true},
		{containerUploadPath, "application/zip", profileimport.MaxArchiveSize + 1, true},
		{containerUploadPath, "Application/ZIP", profileimport.MaxArchiveSize + 1, true},
		{containerUploadPath, "application/octet-stream", profileimport.MaxArchiveSize + 1, true},
		{containerUploadPath, "multipart/form-data; boundary=x", profileimport.MaxPackageUpload, true},
		{containerUploadPath, "text/plain", 0, false},
		{qrImportPath, "application/json", 1 << 20, true},
		{qrImportPath, "application/octet-stream", profileimport.MaxQRImageSize + 1, true},
		{qrImportPath, "image/png", profileimport.MaxQRImageSize + 1, true},
	} {
		req := httptest.NewRequest(http.MethodPost, "http://127.0.0.1:9741"+tc.target, jsonBody)
		req.Header.Set("Content-Type", tc.contentType)
		limit, ok := uploadLimit(req)
		if ok != tc.ok || limit != tc.limit {
			t.Errorf("%s %q: limit %d ok %v, want %d %v", tc.target, tc.contentType, limit, ok, tc.limit, tc.ok)
		}
	}
}
