package api

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/vpn-kongtrol/kongtrol/internal/config"
	"github.com/vpn-kongtrol/kongtrol/internal/profileimport"
)

// Profile containers end to end (ADR-0150, ADR-0151, ADR-0152): the routes
// behind secureHandler, so the body ceilings and the audit are the real ones.

const (
	wgText   = "[Interface]\nPrivateKey = aaaa\nAddress = 10.0.0.2/32\n\n[Peer]\nPublicKey = bbbb\nAllowedIPs = 10.0.0.0/24\nEndpoint = vpn.example.com:51820\n"
	hookText = "[Interface]\nPrivateKey = aaaa\nPostUp = calc.exe\n"
	ovpnText = "client\ndev tun\nremote vpn.example.com 1194\n<ca>\nx\n</ca>\n"
)

// containerServer wires the container, QR and session routes, with an
// in-memory audit log and an import folder of its own.
func containerServer(t *testing.T) (*Server, http.Handler, string, *auditSink) {
	t.Helper()
	s := &Server{bind: "127.0.0.1", port: 9741, apiToken: "file-token"}
	sink := &auditSink{}
	s.SetAuditLog(sink.add)
	dir := filepath.Join(t.TempDir(), "configs")
	s.SetImportDir(dir)
	mux := http.NewServeMux()
	mux.HandleFunc("POST "+sessionNoncePath, s.handleSessionNonce)
	mux.HandleFunc("POST "+sessionPath, s.handleSessionCreate)
	mux.HandleFunc("POST "+containerUploadPath, s.handleImportContainerUpload)
	mux.HandleFunc("POST "+containerCheckPath, s.handleImportContainerCheck)
	mux.HandleFunc("POST "+containerSavePath, s.handleImportContainerSave)
	mux.HandleFunc("DELETE /api/v1/vpns/import/container/{id}", s.handleImportContainerCancel)
	mux.HandleFunc("POST "+qrImportPath, s.handleImportQR)
	return s, s.secureHandler(mux), dir, sink
}

// sendBody is send() for any content type and body; mod adds a browser
// session or changes headers.
func sendBody(h http.Handler, method, target, contentType string, body io.Reader, mod func(*http.Request)) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, testOrigin+target, body)
	req.Host = "127.0.0.1:9741"
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	req.Header.Set("X-Kongtrol-Token", "file-token")
	req.Header.Set("X-Kongtrol-Lang", "es")
	if mod != nil {
		mod(req)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

// hiddenLength is a body without a Content-Length (chunked, as a browser
// streams a folder).
type hiddenLength struct{ io.Reader }

type containerAnswer struct {
	SessionID   string                    `json:"session_id"`
	Candidates  []profileimport.Candidate `json:"candidates"`
	Note        bool                      `json:"note"`
	Status      string                    `json:"status"`
	Results     []profileimport.BatchItem `json:"results"`
	ErrorKey    string                    `json:"error_key"`
	Error       string                    `json:"error"`
	Hint        string                    `json:"hint"`
	Path        string                    `json:"path"`
	File        string                    `json:"file"`
	Type        string                    `json:"type"`
	Exists      bool                      `json:"exists"`
	Overwritten bool                      `json:"overwritten"`
}

func answer(t *testing.T, rec *httptest.ResponseRecorder) containerAnswer {
	t.Helper()
	var out containerAnswer
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("%d %q: %v", rec.Code, rec.Body.String(), err)
	}
	return out
}

func errKey(err error) string {
	var ve *config.ValidationError
	if errors.As(err, &ve) {
		return ve.Key
	}
	return ""
}

func zipBytes(t *testing.T, files map[string]string) []byte {
	t.Helper()
	var out bytes.Buffer
	w := zip.NewWriter(&out)
	names := make([]string, 0, len(files))
	for name := range files {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		entry, err := w.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := entry.Write([]byte(files[name])); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

func uploadZIP(t *testing.T, h http.Handler, files map[string]string) containerAnswer {
	t.Helper()
	rec := sendBody(h, http.MethodPost, containerUploadPath, "application/zip", bytes.NewReader(zipBytes(t, files)), nil)
	out := answer(t, rec)
	if rec.Code != http.StatusOK || len(out.SessionID) != 32 {
		t.Fatalf("upload: %d %+v", rec.Code, out)
	}
	return out
}

func selectBody(sessionID string, selected []string, names map[string]string, overwrite bool) string {
	b, _ := json.Marshal(containerSelectionRequest{SessionID: sessionID, Select: selected, Names: names, Overwrite: overwrite})
	return string(b)
}

// allOf selects every candidate of an upload, by path (several candidates
// are never selected implicitly).
func allOf(upload containerAnswer) []string {
	paths := make([]string, 0, len(upload.Candidates))
	for _, candidate := range upload.Candidates {
		paths = append(paths, candidate.Path)
	}
	return paths
}

func select_(t *testing.T, h http.Handler, save bool, body string) (*httptest.ResponseRecorder, containerAnswer) {
	t.Helper()
	target := containerCheckPath
	if save {
		target = containerSavePath
	}
	rec := sendBody(h, http.MethodPost, target, "application/json", strings.NewReader(body), nil)
	return rec, answer(t, rec)
}

func resultsByPath(items []profileimport.BatchItem) map[string]profileimport.BatchItem {
	out := map[string]profileimport.BatchItem{}
	for _, item := range items {
		out[item.Path] = item
	}
	return out
}

func dirNames(t *testing.T, dir string) []string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	names := []string{}
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	return names
}

// Upload, check, save: the check answers what saving would do and writes
// nothing; the save stores the selection, announces one change and discards
// the session.
func TestContainer_UploadCheckSave(t *testing.T) {
	s, h, dir, _ := containerServer(t)
	upload := uploadZIP(t, h, map[string]string{"home.conf": wgText, "office.ovpn": ovpnText, "README": "ignore"})
	if len(upload.Candidates) != 2 || upload.Note || upload.Candidates[0].Path != "home.conf" || upload.Candidates[0].Type != "wireguard" || upload.Candidates[1].Type != "openvpn" {
		t.Fatalf("candidates = %+v", upload.Candidates)
	}

	rec, checked := select_(t, h, false, selectBody(upload.SessionID, allOf(upload), nil, false))
	if rec.Code != http.StatusOK || checked.Status != "checked" || len(checked.Results) != 2 {
		t.Fatalf("check: %d %+v", rec.Code, checked)
	}
	for _, item := range checked.Results {
		if !item.OK || item.StoredPath != "" || item.Exists || item.ErrorKey != "" || item.Error != "" {
			t.Fatalf("checked item = %+v", item)
		}
	}
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Fatalf("a check created the import folder: %v", err)
	}
	if rev := s.changes.revision(); rev != 0 {
		t.Fatalf("a check announced a change (revision %d)", rev)
	}

	// One of them, by path, with a name of the client's choosing (names go by
	// candidate ID).
	home := upload.Candidates[0].ID
	if upload.Candidates[0].Path != "home.conf" {
		home = upload.Candidates[1].ID
	}
	rec, saved := select_(t, h, true, selectBody(upload.SessionID, []string{"home.conf"}, map[string]string{home: "casa"}, false))
	if rec.Code != http.StatusOK || saved.Status != "imported" || len(saved.Results) != 1 || !saved.Results[0].OK || filepath.Base(saved.Results[0].StoredPath) != "casa.conf" || saved.Results[0].Name != "casa" {
		t.Fatalf("save: %d %+v", rec.Code, saved)
	}
	if names := dirNames(t, dir); len(names) != 1 || names[0] != "casa.conf" {
		t.Fatalf("stored %v", names)
	}
	if rev := s.changes.revision(); rev != 1 {
		t.Fatalf("revision %d after a save, want 1", rev)
	}
	rec, gone := select_(t, h, false, selectBody(upload.SessionID, allOf(upload), nil, false))
	if rec.Code != http.StatusGone || gone.ErrorKey != "api.err.import_session_expired" || gone.Hint == "" {
		t.Fatalf("after a save: %d %+v", rec.Code, gone)
	}
}

// Every refusal of a candidate comes back on its row, localized with its
// "what to do" line, and blocks the whole save: nothing is written and no
// change is announced.
func TestContainer_CheckReportsEachRowAndBlocksInvalidSaves(t *testing.T) {
	s, h, dir, _ := containerServer(t)
	upload := uploadZIP(t, h, map[string]string{"good.conf": wgText, "bad.conf": hookText})
	rec, checked := select_(t, h, false, selectBody(upload.SessionID, allOf(upload), nil, false))
	if rec.Code != http.StatusOK {
		t.Fatalf("check: %d %+v", rec.Code, checked)
	}
	byPath := resultsByPath(checked.Results)
	if item := byPath["good.conf"]; !item.OK || item.File != "good.conf" {
		t.Fatalf("good: %+v", item)
	}
	if item := byPath["bad.conf"]; item.OK || item.ErrorKey != "api.err.import_hook" || !strings.Contains(item.Error, "PostUp") || item.Hint == "" || item.StoredPath != "" {
		t.Fatalf("bad: %+v", item)
	}
	rec, saved := select_(t, h, true, selectBody(upload.SessionID, allOf(upload), nil, false))
	byPath = resultsByPath(saved.Results)
	if rec.Code != http.StatusBadRequest || len(saved.Results) != 2 || resultsByPath(saved.Results)["bad.conf"].ErrorKey != "api.err.import_hook" || byPath["good.conf"].OK || byPath["good.conf"].ErrorKey != "api.err.import_batch_blocked" || byPath["good.conf"].StoredPath != "" {
		t.Fatalf("save: %d %+v", rec.Code, saved)
	}
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Fatalf("a refused save wrote %v", dirNames(t, dir))
	}
	if rev := s.changes.revision(); rev != 0 {
		t.Fatalf("a refused save announced a change (revision %d)", rev)
	}
	// Nothing was stored, so the session is still there for a corrected selection.
	rec, _ = select_(t, h, true, selectBody(upload.SessionID, []string{"good.conf"}, nil, false))
	if rec.Code != http.StatusOK {
		t.Fatalf("the corrected selection: %d %s", rec.Code, rec.Body.String())
	}
}

// A taken name is a field of the check and a refusal of the whole save,
// until the client asks to replace it.
func TestContainer_TakenName(t *testing.T) {
	_, h, dir, _ := containerServer(t)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "a.conf"), []byte("# the one already imported"), 0o600); err != nil {
		t.Fatal(err)
	}
	upload := uploadZIP(t, h, map[string]string{"a.conf": wgText, "b.conf": wgText})
	rec, checked := select_(t, h, false, selectBody(upload.SessionID, allOf(upload), nil, false))
	byPath := resultsByPath(checked.Results)
	if rec.Code != http.StatusOK || !byPath["a.conf"].OK || !byPath["a.conf"].Exists || byPath["a.conf"].File != "a.conf" || byPath["b.conf"].Exists {
		t.Fatalf("check: %d %+v", rec.Code, checked.Results)
	}

	rec, saved := select_(t, h, true, selectBody(upload.SessionID, allOf(upload), nil, false))
	byPath = resultsByPath(saved.Results)
	if rec.Code != http.StatusBadRequest || byPath["a.conf"].OK || byPath["a.conf"].ErrorKey != "api.err.import_exists" || byPath["b.conf"].OK || byPath["b.conf"].ErrorKey != "api.err.import_batch_blocked" || byPath["b.conf"].StoredPath != "" {
		t.Fatalf("save without overwrite: %d %+v", rec.Code, saved.Results)
	}
	if names := dirNames(t, dir); len(names) != 1 {
		t.Fatalf("the valid one was written next to the taken name: %v", names)
	}

	rec, saved = select_(t, h, true, selectBody(upload.SessionID, allOf(upload), nil, true))
	byPath = resultsByPath(saved.Results)
	if rec.Code != http.StatusOK || !byPath["a.conf"].OK || !byPath["a.conf"].Overwritten || !byPath["b.conf"].OK || byPath["b.conf"].Overwritten {
		t.Fatalf("save with overwrite: %d %+v", rec.Code, saved.Results)
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "a.conf")); string(b) != wgText {
		t.Fatalf("a.conf = %q", b)
	}
}

// A disk failure while storing is reported per profile; when nothing could
// be stored the answer is 400 and still says each one.
func TestContainer_SaveReportsEachItemWhenNothingCanBeStored(t *testing.T) {
	s, h, _, _ := containerServer(t)
	blocker := filepath.Join(t.TempDir(), "not-a-folder")
	if err := os.WriteFile(blocker, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	s.SetImportDir(filepath.Join(blocker, "configs"))
	upload := uploadZIP(t, h, map[string]string{"a.conf": wgText, "b.conf": wgText})
	rec, saved := select_(t, h, true, selectBody(upload.SessionID, allOf(upload), nil, false))
	if rec.Code != http.StatusBadRequest || saved.Status != "imported" || len(saved.Results) != 2 || saved.Results[0].OK || saved.Results[1].OK || saved.Results[0].Error == "" {
		t.Fatalf("save: %d %+v", rec.Code, saved)
	}
	if rev := s.changes.revision(); rev != 0 {
		t.Fatalf("a failed save announced a change (revision %d)", rev)
	}
}

// The commit is not atomic (ADR-0150): when one profile cannot be stored
// after another was, the answer is 200 with one result per profile. The
// failure is injected by holding the second target open, which only Windows
// refuses to replace; elsewhere profileimport's own test covers it.
func TestContainer_PartialSaveSaysWhich(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("needs Windows: an open file cannot be replaced only there")
	}
	_, h, dir, _ := containerServer(t)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	held := filepath.Join(dir, "b.conf")
	if err := os.WriteFile(held, []byte("# old"), 0o600); err != nil {
		t.Fatal(err)
	}
	keep, err := os.Open(held)
	if err != nil {
		t.Fatal(err)
	}
	defer keep.Close()
	upload := uploadZIP(t, h, map[string]string{"a.conf": wgText, "b.conf": wgText})
	rec, saved := select_(t, h, true, selectBody(upload.SessionID, allOf(upload), nil, true))
	byPath := resultsByPath(saved.Results)
	if rec.Code != http.StatusOK || !byPath["a.conf"].OK || byPath["a.conf"].StoredPath == "" || byPath["b.conf"].OK || byPath["b.conf"].StoredPath != "" || byPath["b.conf"].Error == "" {
		t.Fatalf("save: %d %+v", rec.Code, saved.Results)
	}
	if names := dirNames(t, dir); len(names) != 2 {
		t.Fatalf("stored %v", names)
	}
}

// Sessions belong to the client that uploaded, live ten idle minutes, are
// replaced by a new upload from the same client, are capped at two, and one
// operation runs at a time (ADR-0150).
func TestContainer_Sessions(t *testing.T) {
	s, h, _, _ := containerServer(t)
	now := time.Date(2026, 12, 27, 12, 0, 0, 0, time.UTC)
	s.importContainers.now = func() time.Time { return now }
	as := func(c *http.Cookie, tok string) func(*http.Request) {
		return func(r *http.Request) {
			r.Header.Del("X-Kongtrol-Token")
			r.AddCookie(c)
			r.Header.Set(sessionHeader, tok)
			r.Header.Set("Origin", testOrigin)
		}
	}
	check := func(session string, mod func(*http.Request)) int {
		rec := sendBody(h, http.MethodPost, containerCheckPath, "application/json", strings.NewReader(selectBody(session, nil, nil, false)), mod)
		return rec.Code
	}

	// Owner-bound: a session is its uploader's only.
	upload := uploadZIP(t, h, map[string]string{"a.conf": wgText}) // the native client
	mineCookie, mineToken := sessionFrom(t, exchangeNonce(h, mintNonce(t, h)))
	theirsCookie, theirsToken := sessionFrom(t, exchangeNonce(h, mintNonce(t, h)))
	if code := check(upload.SessionID, as(mineCookie, mineToken)); code != http.StatusGone {
		t.Fatalf("a browser session selected the native client's upload: %d", code)
	}
	rec := sendBody(h, http.MethodPost, containerUploadPath, "application/zip", bytes.NewReader(zipBytes(t, map[string]string{"b.conf": wgText})), as(mineCookie, mineToken))
	browser := answer(t, rec)
	if rec.Code != http.StatusOK {
		t.Fatalf("browser upload: %d %+v", rec.Code, browser)
	}
	if code := check(browser.SessionID, nil); code != http.StatusGone {
		t.Fatalf("the native client selected a browser session: %d", code)
	}
	if code := check(browser.SessionID, as(theirsCookie, theirsToken)); code != http.StatusGone {
		t.Fatalf("another browser session selected it: %d", code)
	}
	if code := check(browser.SessionID, as(mineCookie, mineToken)); code != http.StatusOK {
		t.Fatalf("its own session: %d", code)
	}

	// Ten idle minutes: a look keeps it alive, then it is gone.
	now = now.Add(9 * time.Minute)
	if code := check(upload.SessionID, nil); code != http.StatusOK {
		t.Fatalf("after 9 minutes: %d", code)
	}
	now = now.Add(9 * time.Minute)
	if code := check(upload.SessionID, nil); code != http.StatusOK {
		t.Fatalf("after 18 minutes with a look in between: %d", code)
	}
	now = now.Add(10*time.Minute + time.Second)
	if code := check(upload.SessionID, nil); code != http.StatusGone {
		t.Fatalf("after ten idle minutes: %d", code)
	}

	// A new upload from the same client replaces its previous session.
	first := uploadZIP(t, h, map[string]string{"a.conf": wgText})
	second := uploadZIP(t, h, map[string]string{"c.conf": wgText})
	if code := check(first.SessionID, nil); code != http.StatusGone {
		t.Fatalf("the replaced session still answers: %d", code)
	}

	// One operation at a time: while the turn is held everything is busy,
	// and nothing is read meanwhile.
	if err := s.importContainers.acquire(); err != nil {
		t.Fatal(err)
	}
	rec = sendBody(h, http.MethodPost, containerUploadPath, "application/zip", bytes.NewReader(zipBytes(t, map[string]string{"d.conf": wgText})), nil)
	if out := answer(t, rec); rec.Code != http.StatusConflict || out.ErrorKey != "api.err.import_container_busy" || out.Hint == "" {
		t.Fatalf("busy upload: %d %+v", rec.Code, out)
	}
	if code := check(second.SessionID, nil); code != http.StatusConflict {
		t.Fatalf("busy check: %d", code)
	}
	s.importContainers.release()
	if code := check(second.SessionID, nil); code != http.StatusOK {
		t.Fatalf("after the turn was released: %d", code)
	}

	// At most two sessions exist, and another owner can neither use nor
	// cancel one.
	m := &containerSessions{}
	one, err := m.put("a", &profileimport.Container{})
	if err != nil {
		t.Fatal(err)
	}
	two, err := m.put("b", &profileimport.Container{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := m.put("c", &profileimport.Container{}); err == nil || errKey(err) != "api.err.import_container_busy" {
		t.Fatalf("third session: %v", err)
	}
	if _, err := m.get("b", one); errKey(err) != "api.err.import_session_expired" {
		t.Fatalf("another owner's session: %v", err)
	}
	m.remove("b", one)
	if _, err := m.get("a", one); err != nil {
		t.Fatalf("another owner's cancel removed it: %v", err)
	}
	if _, err := m.put("a", &profileimport.Container{}); err != nil {
		t.Fatal(err)
	}
	if _, err := m.get("a", one); errKey(err) != "api.err.import_session_expired" {
		t.Fatalf("the replaced session still answers: %v", err)
	}
	if _, err := m.get("b", two); err != nil {
		t.Fatalf("the other owner's session was dropped: %v", err)
	}
}

// A session nobody asks for is dropped by its own timer, so a client that
// goes away without cancelling does not keep its archive in the daemon's
// memory. A look keeps it alive, and the timer of a session that was
// replaced never touches the new one.
func TestContainer_SessionDroppedByTimeAlone(t *testing.T) {
	m := &containerSessions{ttl: 40 * time.Millisecond}
	id, err := m.put("a", &profileimport.Container{})
	if err != nil {
		t.Fatal(err)
	}
	count := func() int {
		m.mu.Lock()
		defer m.mu.Unlock()
		return len(m.sessions)
	}
	// Used before each span runs out: it stays, well past one span.
	for range 4 {
		time.Sleep(m.ttl / 2)
		if _, err := m.get("a", id); err != nil {
			t.Fatalf("a session that was being used: %v", err)
		}
	}
	if count() != 1 {
		t.Fatal("a session that was being used was dropped")
	}
	// Left alone, it goes with no request for it.
	deadline := time.Now().Add(5 * time.Second)
	for count() != 0 {
		if time.Now().After(deadline) {
			t.Fatal("an idle session stayed in memory")
		}
		time.Sleep(5 * time.Millisecond)
	}

	// The timer of a replaced session changes nothing; one that fires while
	// the session is still fresh only waits again.
	m.ttl = 0
	first, err := m.put("a", &profileimport.Container{})
	if err != nil {
		t.Fatal(err)
	}
	m.mu.Lock()
	stale := m.sessions[first]
	m.mu.Unlock()
	second, err := m.put("a", &profileimport.Container{})
	if err != nil {
		t.Fatal(err)
	}
	m.reap(first, stale)
	if _, err := m.get("a", second); err != nil {
		t.Fatalf("the replaced session's timer dropped the new one: %v", err)
	}
	m.mu.Lock()
	fresh := m.sessions[second]
	m.mu.Unlock()
	m.reap(second, fresh)
	if _, err := m.get("a", second); err != nil {
		t.Fatalf("a fresh session was dropped by its timer: %v", err)
	}
	m.remove("a", second)
	if count() != 0 {
		t.Fatal("cancel left the session")
	}
}

// Cancel drops the session of the client that owns it and is idempotent.
func TestContainer_Cancel(t *testing.T) {
	_, h, _, sink := containerServer(t)
	upload := uploadZIP(t, h, map[string]string{"a.conf": wgText})
	path := "/api/v1/vpns/import/container/" + upload.SessionID
	if rec := sendBody(h, http.MethodDelete, path, "", nil, nil); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "cancelled") {
		t.Fatalf("cancel: %d %s", rec.Code, rec.Body.String())
	}
	if rec, _ := select_(t, h, false, selectBody(upload.SessionID, allOf(upload), nil, false)); rec.Code != http.StatusGone {
		t.Fatalf("a cancelled session still answers: %d", rec.Code)
	}
	if rec := sendBody(h, http.MethodDelete, path, "", nil, nil); rec.Code != http.StatusOK {
		t.Fatalf("cancelling twice: %d", rec.Code)
	}
	// The audit: upload, cancel, the refused check, cancel again.
	records := sink.all()
	if len(records) != 4 || records[0].Action != "config.profile.import_container" || records[0].Level != "INFO" ||
		records[1].Action != "config.profile.import_container_cancel" || records[1].Level != "INFO" ||
		records[2].Action != "config.profile.import_container_check" || records[2].Status != http.StatusGone ||
		records[3].Action != "config.profile.import_container_cancel" || records[3].Level != "INFO" {
		t.Fatalf("audit: %+v", records)
	}
}

// The audit says who did what and how it went, never the archive, a key or
// the session id.
func TestContainer_AuditNeverHoldsTheArchive(t *testing.T) {
	_, h, _, sink := containerServer(t)
	upload := uploadZIP(t, h, map[string]string{"a.conf": strings.Replace(wgText, "aaaa", "SUPERSECRETKEY123", 1)})
	select_(t, h, false, selectBody(upload.SessionID, allOf(upload), nil, false))
	select_(t, h, true, selectBody(upload.SessionID, allOf(upload), nil, false))
	actions := []string{}
	for _, r := range sink.all() {
		text := fmt.Sprintf("%+v", r)
		if strings.Contains(text, "SUPERSECRETKEY123") || strings.Contains(text, upload.SessionID) {
			t.Fatalf("the audit holds the archive or the session id: %s", text)
		}
		actions = append(actions, r.Action+":"+r.Level)
	}
	if got, want := strings.Join(actions, " "), "config.profile.import_container:INFO config.profile.import_container_check:INFO config.profile.import:SECURITY"; got != want {
		t.Fatalf("audit actions = %q, want %q", got, want)
	}
}
