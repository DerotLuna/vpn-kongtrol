package api

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"path"
	"strings"
	"sync"
	"time"

	"github.com/vpn-kongtrol/kongtrol/internal/config"
	"github.com/vpn-kongtrol/kongtrol/internal/profileimport"
)

// Profile containers (ADR-0150, ADR-0151, ADR-0152): a provider ZIP, a
// Tunnelblick .tblk or a Viscosity .visc the user chose. The daemon keeps the
// container in memory as a session, lists its candidates and inflates only
// the ones the user selects, each through the one importer
// (profileimport.Import). Nothing is extracted to disk and nothing in a
// package is ever run.

const (
	containerUploadPath = "/api/v1/vpns/import/container"
	containerCheckPath  = "/api/v1/vpns/import/container/check"
	containerSavePath   = "/api/v1/vpns/import/container/save"
	// containerSessionTTL: a session nobody looks at for this long is
	// dropped (the client then chooses the container again).
	containerSessionTTL = 10 * time.Minute
	// maxContainerSessions: raw archive storage is capped at this many
	// sessions, 128 MiB each at most.
	maxContainerSessions = 2
	// maxPackageParts of a folder upload: package_name, paths and one
	// "files" part per entry.
	maxPackageParts = profileimport.MaxPackageEntries + 2
)

type containerSession struct {
	owner     string
	container *profileimport.Container
	lastSeen  time.Time
	// reaper drops the session when this much idle time passed with no
	// request for it (reap); a look resets it.
	reaper *time.Timer
}

func (s *containerSession) stopReaper() {
	if s.reaper != nil {
		s.reaper.Stop()
	}
}

// containerSessions are the in-memory import sessions. op is the one turn
// an enumeration, an inflation, a check or a save needs: a second one is
// answered busy at once instead of queueing memory behind a running request.
type containerSessions struct {
	mu       sync.Mutex
	sessions map[string]*containerSession
	op       chan struct{}
	now      func() time.Time
	ttl      time.Duration // 0 = containerSessionTTL (tests shorten it)
}

// span is how long a session lives without a request.
func (m *containerSessions) span() time.Duration {
	if m.ttl > 0 {
		return m.ttl
	}
	return containerSessionTTL
}

func (m *containerSessions) clock() time.Time {
	if m.now != nil {
		return m.now()
	}
	return time.Now()
}

func (m *containerSessions) acquire() error {
	m.mu.Lock()
	if m.op == nil {
		m.op = make(chan struct{}, 1)
	}
	op := m.op
	m.mu.Unlock()
	select {
	case op <- struct{}{}:
		return nil
	default:
		return &config.ValidationError{Key: "api.err.import_container_busy"}
	}
}

func (m *containerSessions) release() {
	m.mu.Lock()
	op := m.op
	m.mu.Unlock()
	<-op
}

// put stores container for owner under a fresh 128-bit ID. Sessions that
// expired and the owner's previous one are dropped first (a new upload from
// the same client replaces it); with two other sessions alive the answer is
// busy.
func (m *containerSessions) put(owner string, container *profileimport.Container) (string, error) {
	raw := make([]byte, 16)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	id := hex.EncodeToString(raw)
	m.mu.Lock()
	defer m.mu.Unlock()
	now := m.clock()
	for key, session := range m.sessions {
		if now.Sub(session.lastSeen) >= m.span() || session.owner == owner {
			session.stopReaper()
			delete(m.sessions, key)
		}
	}
	if len(m.sessions) >= maxContainerSessions {
		return "", &config.ValidationError{Key: "api.err.import_container_busy"}
	}
	if m.sessions == nil {
		m.sessions = map[string]*containerSession{}
	}
	session := &containerSession{owner: owner, container: container, lastSeen: now}
	m.sessions[id] = session
	// Dropped by time alone: a client that goes away without cancelling
	// must not keep its archive in the daemon's memory.
	session.reaper = time.AfterFunc(m.span(), func() { m.reap(id, session) })
	return id, nil
}

// reap is a session's own timer. One that was replaced, removed or looked
// at in the meantime is left alone; an idle one is dropped without any
// request having to come for it.
func (m *containerSessions) reap(id string, session *containerSession) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.sessions[id] != session {
		return
	}
	if left := m.span() - m.clock().Sub(session.lastSeen); left > 0 {
		session.reaper.Reset(left)
		return
	}
	delete(m.sessions, id)
}

// get is the session's container for its own owner only. A session that
// expired is dropped here; one that belongs to another client is not
// touched by a stranger's request.
func (m *containerSessions) get(owner, id string) (*profileimport.Container, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	session := m.sessions[id]
	if session == nil {
		return nil, &config.ValidationError{Key: "api.err.import_session_expired"}
	}
	if session.owner != owner {
		return nil, &config.ValidationError{Key: "api.err.import_session_expired"}
	}
	if m.clock().Sub(session.lastSeen) >= m.span() {
		session.stopReaper()
		delete(m.sessions, id)
		return nil, &config.ValidationError{Key: "api.err.import_session_expired"}
	}
	session.lastSeen = m.clock()
	if session.reaper != nil {
		session.reaper.Reset(m.span())
	}
	return session.container, nil
}

func (m *containerSessions) remove(owner, id string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if session := m.sessions[id]; session != nil && session.owner == owner {
		session.stopReaper()
		delete(m.sessions, id)
	}
}

// importOwner is who a session belongs to: the browser session, or the
// native client's credential. Kept in memory only, never logged.
func importOwner(r *http.Request) string {
	if cookie, err := r.Cookie(sessionCookieName); err == nil {
		return "browser:" + cookie.Value
	}
	return "native:" + r.Header.Get("X-Kongtrol-Token") + r.Header.Get("Authorization")
}

// POST /api/v1/vpns/import/container enumerates a container and answers its
// session: {"session_id", "candidates", "note"}. Audited as the action
// alone (never the body: it holds keys). secureHandler lets a ZIP body, a
// multipart folder upload or JSON through and caps each (uploadLimit).
func (s *Server) handleImportContainerUpload(w http.ResponseWriter, r *http.Request) {
	markRequest(r, "config.profile.import_container", "INFO", true)
	// Nothing is read before the turn is held: one enumeration runs at a
	// time, and a request that would queue must not buffer an archive nobody
	// uses meanwhile.
	if err := s.importContainers.acquire(); err != nil {
		writeLocalizedError(w, r, http.StatusConflict, err)
		return
	}
	defer s.importContainers.release()
	container, err := readContainerUpload(r)
	if err != nil {
		writeLocalizedError(w, r, importStatus(err), err)
		return
	}
	id, err := s.importContainers.put(importOwner(r), container)
	if err != nil {
		writeLocalizedError(w, r, http.StatusConflict, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"session_id": id, "candidates": container.Candidates(), "note": container.Note()})
}

// readContainerUpload: a JSON {"path"} is a container the user picked with
// the OS's own dialog (opened with the user's rights); application/zip and
// application/octet-stream are the ZIP bytes themselves; multipart is a
// folder the browser read for us.
func readContainerUpload(r *http.Request) (*profileimport.Container, error) {
	contentType, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
	switch contentType {
	case "application/json":
		var req struct {
			Path string `json:"path"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			return nil, errInvalidJSON
		}
		picked, ok := cleanImportPath(req.Path)
		if !ok {
			return nil, &config.ValidationError{Key: profileimport.ErrKeyProtectedPath, Args: []any{strings.TrimSpace(req.Path)}}
		}
		if !profileimport.IsContainerPath(picked) {
			return nil, &config.ValidationError{Key: "api.err.import_container_type", Args: []any{path.Base(picked)}}
		}
		return profileimport.OpenPath(picked)
	case "application/zip", "application/octet-stream":
		content, err := io.ReadAll(io.LimitReader(r.Body, profileimport.MaxArchiveSize+1))
		if err != nil {
			var over *http.MaxBytesError
			if errors.As(err, &over) {
				return nil, profileimport.TooBigArchive()
			}
			return nil, &config.ValidationError{Key: "api.err.import_archive_read"}
		}
		if len(content) > profileimport.MaxArchiveSize {
			return nil, profileimport.TooBigArchive()
		}
		return profileimport.OpenZIP(content)
	case "multipart/form-data":
		return readMultipartContainer(r)
	}
	return nil, &config.ValidationError{Key: "api.err.import_container_type", Args: []any{contentType}}
}

// errPackageTooBig: the folder upload passed the ceiling it is being read
// with.
var errPackageTooBig = errors.New("folder upload past its transport ceiling")

// packageBody bounds a folder upload while it is read. It counts every byte
// of the body, boundaries, part headers and the path list included, so the
// ceiling is on the whole transport: 20 MiB for a .tblk. The package name is
// itself a form field, so the 4 MiB of a .visc applies from the moment that
// field is read; a client that sends it last, or never, still cannot read
// past the 20 MiB every multipart container upload is capped at
// (secureHandler) and is refused once its name is known (ADR-0151, ADR-0152).
type packageBody struct {
	body  io.ReadCloser
	read  int64
	limit int64 // only touched by the goroutine reading the request
}

func (b *packageBody) Read(p []byte) (int, error) {
	n, err := b.body.Read(p)
	b.read += int64(n)
	if b.read > b.limit {
		return 0, errPackageTooBig
	}
	return n, err
}

func (b *packageBody) Close() error { return b.body.Close() }

// readMultipartContainer reads a browser folder upload: package_name, paths
// (a JSON array) and one "files" part per path, in that order from the panel
// (any order is accepted; every field may come only once).
func readMultipartContainer(r *http.Request) (*profileimport.Container, error) {
	body := &packageBody{body: r.Body, limit: profileimport.MaxPackageUpload}
	r.Body = body
	reader, err := r.MultipartReader()
	if err != nil {
		return nil, &config.ValidationError{Key: "api.err.import_content"}
	}
	var packageName string
	var paths []string
	pathsSeen := false
	files := []profileimport.ContainerFile{}
	for parts := 1; ; parts++ {
		if parts > maxPackageParts {
			return nil, &config.ValidationError{Key: "api.err.import_package_entries", Args: []any{profileimport.MaxPackageEntries}}
		}
		part, err := reader.NextPart()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, multipartReadError(err, body, packageName)
		}
		content, err := io.ReadAll(io.LimitReader(part, profileimport.MaxPackageUpload+1))
		part.Close()
		if err != nil || body.read > body.limit {
			return nil, multipartReadError(err, body, packageName)
		}
		switch part.FormName() {
		case "package_name":
			if packageName != "" {
				return nil, &config.ValidationError{Key: "api.err.import_content"}
			}
			packageName = strings.TrimSpace(string(content))
			if strings.EqualFold(path.Ext(packageName), ".visc") {
				body.limit = profileimport.MaxViscosityUpload
			}
		case "paths":
			if pathsSeen {
				return nil, &config.ValidationError{Key: "api.err.import_content"}
			}
			pathsSeen = true
			if paths, err = decodePackagePaths(content); err != nil {
				return nil, err
			}
		case "files":
			files = append(files, profileimport.ContainerFile{Content: content})
		}
		if len(files) > profileimport.MaxPackageEntries {
			return nil, &config.ValidationError{Key: "api.err.import_package_entries", Args: []any{profileimport.MaxPackageEntries}}
		}
		if body.read > body.limit {
			return nil, multipartReadError(nil, body, packageName)
		}
	}
	// Bytes read before the name said .visc count too.
	if body.read > body.limit {
		return nil, packageTooBig(packageName)
	}
	if len(paths) != len(files) {
		return nil, &config.ValidationError{Key: "api.err.import_content"}
	}
	for i := range files {
		files[i].Path = paths[i]
	}
	return profileimport.OpenFolderFiles(packageName, files)
}

// multipartReadError: a read that failed past the ceiling in force is the
// size refusal (the middleware's cap included); anything else is a broken
// upload.
func multipartReadError(err error, body *packageBody, packageName string) error {
	var over *http.MaxBytesError
	if errors.Is(err, errPackageTooBig) || errors.As(err, &over) || body.read > body.limit {
		return packageTooBig(packageName)
	}
	return &config.ValidationError{Key: "api.err.import_content"}
}

func packageTooBig(packageName string) error {
	limit := profileimport.MaxPackageUpload >> 20
	if strings.EqualFold(path.Ext(packageName), ".visc") {
		limit = profileimport.MaxViscosityUpload >> 20
	}
	return &config.ValidationError{Key: "api.err.import_package_too_big", Args: []any{limit}}
}

// decodePackagePaths reads the "paths" part: a JSON array of strings, at
// most one per package entry. It is decoded one value at a time, so a long
// array is refused by count before it is ever held in memory, and anything
// that is not a string (a nested array) is refused without reading it.
func decodePackagePaths(content []byte) ([]string, error) {
	dec := json.NewDecoder(bytes.NewReader(content))
	if token, err := dec.Token(); err != nil || token != json.Delim('[') {
		return nil, errInvalidJSON
	}
	paths := []string{}
	for dec.More() {
		if len(paths) >= profileimport.MaxPackageEntries {
			return nil, &config.ValidationError{Key: "api.err.import_package_entries", Args: []any{profileimport.MaxPackageEntries}}
		}
		token, err := dec.Token()
		if err != nil {
			return nil, errInvalidJSON
		}
		text, ok := token.(string)
		if !ok {
			return nil, errInvalidJSON
		}
		paths = append(paths, text)
	}
	return paths, nil
}

type containerSelectionRequest struct {
	SessionID string            `json:"session_id"`
	Select    []string          `json:"select"`
	Names     map[string]string `json:"names"`
	Overwrite bool              `json:"overwrite"`
}

func (s *Server) handleImportContainerCheck(w http.ResponseWriter, r *http.Request) {
	markRequest(r, "config.profile.import_container_check", "INFO", true)
	s.runContainerSelection(w, r, true)
}

func (s *Server) handleImportContainerSave(w http.ResponseWriter, r *http.Request) {
	s.runContainerSelection(w, r, false)
}

// runContainerSelection checks the selection (writes nothing, 200) or
// imports it (one result per selected profile). Every refusal of the whole
// selection — an unknown candidate, a taken name without overwrite, any
// invalid candidate — comes back before anything is written; a disk failure
// while writing can still leave earlier items stored, which the per-item
// results say (the commit is not atomic, ADR-0150).
func (s *Server) runContainerSelection(w http.ResponseWriter, r *http.Request, check bool) {
	var req containerSelectionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeLocalizedError(w, r, http.StatusBadRequest, errInvalidJSON)
		return
	}
	owner := importOwner(r)
	container, err := s.importContainers.get(owner, req.SessionID)
	if err != nil {
		writeLocalizedError(w, r, http.StatusGone, err)
		return
	}
	if err := s.importContainers.acquire(); err != nil {
		writeLocalizedError(w, r, http.StatusConflict, err)
		return
	}
	defer s.importContainers.release()
	dir, err := s.configsDir()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	var items []profileimport.BatchItem
	if check {
		items, err = profileimport.CheckBatch(r.Context(), dir, container, req.Select, req.Names)
	} else {
		s.configMu.Lock() // only to store the files
		items, err = profileimport.ImportBatch(r.Context(), dir, container, req.Select, req.Names, req.Overwrite)
		s.configMu.Unlock()
	}
	if err != nil && !errors.Is(err, profileimport.ErrBatchValidation) {
		writeLocalizedError(w, r, importStatus(err), err)
		return
	}
	lang := requestLang(r)
	anyOK := false
	for i := range items {
		var ve *config.ValidationError
		if errors.As(items[i].Err, &ve) {
			items[i].Error, items[i].Hint = ve.Message(lang), ve.Hint(lang)
		}
		anyOK = anyOK || items[i].OK
	}
	if !check && anyOK {
		s.importContainers.remove(owner, req.SessionID)
	}
	status, httpStatus := "checked", http.StatusOK
	if !check {
		status = "imported"
		if !anyOK {
			httpStatus = http.StatusBadRequest
		}
	}
	writeJSON(w, httpStatus, map[string]any{"status": status, "results": items, "note": container.Note()})
}

// DELETE /api/v1/vpns/import/container/{id} drops the session of the client
// that owns it; another client's, or an unknown ID, changes nothing.
func (s *Server) handleImportContainerCancel(w http.ResponseWriter, r *http.Request) {
	markRequest(r, "config.profile.import_container_cancel", "INFO", true)
	s.importContainers.remove(importOwner(r), r.PathValue("id"))
	writeJSON(w, http.StatusOK, map[string]string{"status": "cancelled"})
}
