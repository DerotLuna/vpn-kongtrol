package api

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"

	"github.com/vpn-kongtrol/kongtrol/internal/config"
	"github.com/vpn-kongtrol/kongtrol/internal/i18n"
	"github.com/vpn-kongtrol/kongtrol/internal/profileimport"
)

// qrImportPath: POST /api/v1/vpns/import/qr decodes a WireGuard QR image on
// this machine (Go, never a network service) and runs the ordinary
// single-profile import on the decoded text (ADR-0153). secureHandler does
// not hold the config lock for it (the handler locks only to store the file)
// and caps a raw image body at MaxQRImageSize + 1 bytes.
const qrImportPath = "/api/v1/vpns/import/qr"

// qrImportRequest is the JSON body: a PNG/JPEG the user picked with the
// OS's own dialog (path), with the usual name / overwrite / check. A raw
// image body carries those three in the query string instead.
type qrImportRequest struct {
	Path      string `json:"path"`
	Name      string `json:"name"`
	Overwrite bool   `json:"overwrite"`
	Check     bool   `json:"check"`
}

func (s *Server) handleImportQR(w http.ResponseWriter, r *http.Request) {
	var req qrImportRequest
	var encoded []byte
	var err error
	if strings.HasPrefix(strings.ToLower(r.Header.Get("Content-Type")), "application/json") {
		if err = json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeLocalizedError(w, r, http.StatusBadRequest, errInvalidJSON)
			return
		}
		if path, ok := cleanImportPath(req.Path); ok {
			encoded, err = profileimport.ReadQRImage(path)
		} else {
			err = &config.ValidationError{Key: profileimport.ErrKeyProtectedPath, Args: []any{strings.TrimSpace(req.Path)}}
		}
	} else {
		req.Name = r.URL.Query().Get("name")
		req.Check = r.URL.Query().Get("check") == "true"
		req.Overwrite = r.URL.Query().Get("overwrite") == "true"
		encoded, err = io.ReadAll(io.LimitReader(r.Body, profileimport.MaxQRImageSize+1))
		if err != nil {
			err = &config.ValidationError{Key: "api.err.import_qr_image_size", Args: []any{profileimport.MaxQRImageSize >> 20}}
		}
	}
	if err != nil {
		writeLocalizedError(w, r, importStatus(err), err)
		return
	}
	if req.Check {
		// The same reads, nothing stored: audited as a check, announces no
		// change (ADR-0118).
		markRequest(r, "config.profile.import_qr_check", "INFO", true)
	}
	content, err := profileimport.DecodeQR(r.Context(), encoded)
	if err != nil {
		writeLocalizedError(w, r, importStatus(err), err)
		return
	}
	if strings.TrimSpace(req.Name) == "" {
		req.Name = profileimport.CleanName(req.Path)
		if req.Name == "" {
			req.Name = "wireguard-qr"
		}
	}
	dir, err := s.configsDir()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	ireq := profileimport.Request{Name: req.Name, Type: "wireguard", Content: content, Overwrite: req.Overwrite, Check: req.Check}
	var res profileimport.Result
	if req.Check {
		res, err = profileimport.Import(dir, ireq) // writes nothing: no lock
	} else {
		s.configMu.Lock() // only to store the file (name taken / overwrite)
		res, err = profileimport.Import(dir, ireq)
		s.configMu.Unlock()
	}
	if err != nil {
		writeImportError(w, r, err)
		return
	}
	if req.Check {
		writeJSON(w, http.StatusOK, map[string]any{
			"status": "checked", "type": res.Type, "file": res.File, "exists": res.Exists,
			"included": []string{}, "missing": []string{}, "needs_credentials": res.NeedsCredentials,
		})
		return
	}
	body := map[string]any{"status": "imported", "path": res.Path, "type": res.Type, "overwritten": res.Overwritten}
	if key := profileimport.HintKey(res.Provider); key != "" {
		body["provider"] = res.Provider
		body["hint_key"] = key
		body["hint"] = i18n.T(requestLang(r), key)
	}
	writeJSON(w, http.StatusCreated, body)
}
