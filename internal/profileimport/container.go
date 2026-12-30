package profileimport

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"path"
	"strings"
	"unicode/utf8"

	"github.com/vpn-kongtrol/kongtrol/internal/config"
)

const (
	MaxArchiveSize       = 128 << 20
	MaxContainerEntries  = 65_536
	MaxPackageEntries    = 1_024
	MaxContainerDepth    = 16
	MaxContainerPath     = 1_024
	MaxSelection         = 100
	MaxSelectionBytes    = 16 << 20
	MaxArchiveCandidates = 32_768
	MaxPackageCandidates = 64
	// A browser folder upload is multipart: its ceiling counts every byte
	// of the body, boundaries, part headers and the path list included
	// (ADR-0151, ADR-0152).
	MaxPackageUpload   = 20 << 20
	MaxViscosityUpload = 4 << 20
)

var ErrBatchValidation = errors.New("container selection failed validation")

type Candidate struct {
	ID   string `json:"id"`
	Path string `json:"path"`
	Name string `json:"name"`
	Type string `json:"type"`
	Size int64  `json:"size"`
}

type ContainerFile struct {
	Path    string
	Content []byte
}

type containerSource interface {
	read(context.Context, Candidate, *readBudget) (Request, error)
}

type Container struct {
	candidates []Candidate
	source     containerSource
	note       bool
}

func (c *Container) Candidates() []Candidate {
	return append([]Candidate(nil), c.candidates...)
}

func (c *Container) Note() bool { return c != nil && c.note }

func (c *Container) Search(query string) []Candidate {
	query = strings.ToLower(strings.TrimSpace(query))
	out := []Candidate{}
	for _, candidate := range c.candidates {
		if query == "" || strings.Contains(strings.ToLower(candidate.Path), query) || strings.Contains(strings.ToLower(candidate.Name), query) {
			out = append(out, candidate)
		}
	}
	return out
}

func (c *Container) candidate(id string) (Candidate, bool) {
	for _, candidate := range c.candidates {
		if candidate.ID == id {
			return candidate, true
		}
	}
	return Candidate{}, false
}

type readBudget struct {
	remaining int
}

func (b *readBudget) take(n int) error {
	if n < 0 || n > b.remaining {
		return &config.ValidationError{Key: "api.err.import_selection_too_big", Args: []any{MaxSelectionBytes >> 20}}
	}
	b.remaining -= n
	return nil
}

type contextReader struct {
	ctx context.Context
	r   io.Reader
}

func (r contextReader) Read(p []byte) (int, error) {
	select {
	case <-r.ctx.Done():
		return 0, r.ctx.Err()
	default:
		return r.r.Read(p)
	}
}

func readBounded(ctx context.Context, r io.Reader, limit int, budget *readBudget) ([]byte, error) {
	if budget != nil {
		if err := budget.take(limit); err != nil {
			return nil, err
		}
	}
	b, err := io.ReadAll(io.LimitReader(contextReader{ctx: ctx, r: r}, int64(limit)+1))
	if err != nil {
		return nil, err
	}
	if len(b) > limit {
		return nil, TooBig()
	}
	if budget != nil {
		budget.remaining += limit - len(b)
	}
	return b, nil
}

func candidateID(name string) string {
	sum := sha256.Sum256([]byte(name))
	return hex.EncodeToString(sum[:16])
}

func validContainerPath(name string, directory bool) bool {
	if name == "" || len(name) > MaxContainerPath || !utf8.ValidString(name) || strings.ContainsRune(name, 0) || strings.Contains(name, `\`) {
		return false
	}
	trimmed := strings.TrimSuffix(name, "/")
	if directory {
		if trimmed+"/" != name && trimmed != name {
			return false
		}
	} else if strings.HasSuffix(name, "/") {
		return false
	}
	if trimmed == "" || strings.HasPrefix(trimmed, "/") || !fs.ValidPath(trimmed) || path.Clean(trimmed) != trimmed {
		return false
	}
	parts := strings.Split(trimmed, "/")
	if len(parts) > MaxContainerDepth {
		return false
	}
	for _, part := range parts {
		if part == "" || part == "." || part == ".." || strings.Contains(part, ":") {
			return false
		}
	}
	return true
}

func containerRefusal(key, name string) error {
	args := []any{}
	if name != "" {
		args = append(args, name)
	}
	return &config.ValidationError{Key: key, Args: args}
}

func makeCandidates(paths []string, types map[string]string, sizes map[string]int64) []Candidate {
	candidates := make([]Candidate, 0, len(paths))
	baseCount := map[string]int{}
	for _, name := range paths {
		baseCount[strings.ToLower(CleanName(name))]++
	}
	used := map[string]int{}
	for _, name := range paths {
		base := CleanName(name)
		// Several candidates with one file name are told apart by where
		// they are (udp/server.conf → udp-server, tcp/server.conf →
		// tcp-server; ADR-0151), then by a number.
		if baseCount[strings.ToLower(base)] > 1 {
			base = nameFromPath(name)
		}
		key := strings.ToLower(base)
		used[key]++
		if used[key] > 1 {
			base = fmt.Sprintf("%.60s-%d", base, used[key])
		}
		candidates = append(candidates, Candidate{ID: candidateID(name), Path: name, Name: base, Type: types[name], Size: sizes[name]})
	}
	return candidates
}

// nameFromPath suggests a profile name from a candidate's whole path: every
// folder it is in and its file name, cleaned like CleanName cleans one and
// joined with dashes. "" when nothing is left.
func nameFromPath(name string) string {
	parts := strings.Split(strings.TrimSuffix(name, path.Ext(name)), "/")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		if cleaned := cleanSegment(part); cleaned != "" {
			out = append(out, cleaned)
		}
	}
	return CleanName(strings.Join(out, "-") + ".x")
}

// cleanSegment is CleanName for one path component, keeping what looks like
// an extension (a folder named v2.1 stays v2.1).
func cleanSegment(segment string) string {
	var b strings.Builder
	for _, r := range segment {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '.', r == '_', r == '-':
			b.WriteRune(r)
		default:
			b.WriteByte('-')
		}
	}
	s := b.String()
	for strings.Contains(s, "--") {
		s = strings.ReplaceAll(s, "--", "-")
	}
	return s
}

func selectCandidates(container *Container, ids []string) ([]Candidate, error) {
	if len(ids) == 0 && len(container.candidates) == 1 {
		ids = []string{container.candidates[0].ID}
	}
	if len(ids) == 0 || len(ids) > MaxSelection {
		return nil, &config.ValidationError{Key: "api.err.import_selection", Args: []any{MaxSelection}}
	}
	selected := make([]Candidate, 0, len(ids))
	seen := map[string]bool{}
	for _, id := range ids {
		if seen[id] {
			return nil, containerRefusal("api.err.import_selection_unknown", id)
		}
		seen[id] = true
		candidate, ok := container.candidate(id)
		if !ok {
			for _, item := range container.candidates {
				if item.Path == id {
					candidate, ok = item, true
					break
				}
			}
		}
		if !ok {
			return nil, containerRefusal("api.err.import_selection_unknown", id)
		}
		selected = append(selected, candidate)
	}
	return selected, nil
}

type BatchItem struct {
	ID               string   `json:"id"`
	Path             string   `json:"path"`
	Name             string   `json:"name"`
	Type             string   `json:"type,omitempty"`
	StoredPath       string   `json:"stored_path,omitempty"`
	File             string   `json:"file,omitempty"`
	Exists           bool     `json:"exists,omitempty"`
	Overwritten      bool     `json:"overwritten,omitempty"`
	Included         []string `json:"included"`
	Missing          []string `json:"missing"`
	NeedsCredentials bool     `json:"needs_credentials,omitempty"`
	Provider         string   `json:"provider,omitempty"`
	OK               bool     `json:"ok"`
	Error            string   `json:"error,omitempty"`
	ErrorKey         string   `json:"error_key,omitempty"`
	Hint             string   `json:"hint,omitempty"`
	Err              error    `json:"-"`
}

func checkBatch(ctx context.Context, dir string, container *Container, ids []string, names map[string]string) ([]BatchItem, error) {
	selected, err := selectCandidates(container, ids)
	if err != nil {
		return nil, err
	}
	budget := &readBudget{remaining: MaxSelectionBytes}
	items := make([]BatchItem, 0, len(selected))
	usedNames := map[string]bool{}
	for _, candidate := range selected {
		name := strings.TrimSpace(names[candidate.ID])
		if name == "" {
			name = candidate.Name
		}
		item := BatchItem{ID: candidate.ID, Path: candidate.Path, Name: name, Type: candidate.Type, Included: []string{}, Missing: []string{}}
		folded := strings.ToLower(name)
		if usedNames[folded] {
			item.Err = containerRefusal("api.err.import_duplicate_name", name)
		} else {
			usedNames[folded] = true
			var req Request
			req, item.Err = container.source.read(ctx, candidate, budget)
			if item.Err == nil {
				req.Name, req.Check = name, true
				var res Result
				res, item.Err = Import(dir, req)
				item.Type, item.File, item.Exists = res.Type, res.File, res.Exists
				item.Included, item.NeedsCredentials, item.Provider = nonNil(res.Included), res.NeedsCredentials, res.Provider
			}
		}
		fillBatchError(&item)
		items = append(items, item)
		if ctx.Err() != nil {
			return items, ctx.Err()
		}
	}
	return items, nil
}

func nonNil(values []string) []string {
	if values == nil {
		return []string{}
	}
	return values
}

func fillBatchError(item *BatchItem) {
	item.OK = item.Err == nil
	if item.Err == nil {
		return
	}
	var missing *MissingFilesError
	if errors.As(item.Err, &missing) {
		item.Missing = nonNil(missing.Names)
	}
	var ve *config.ValidationError
	if errors.As(item.Err, &ve) {
		item.ErrorKey = ve.Key
		item.Error = ve.Message("en")
		item.Hint = ve.Hint("en")
	} else {
		item.Error = item.Err.Error()
	}
}

func CheckBatch(ctx context.Context, dir string, container *Container, ids []string, names map[string]string) ([]BatchItem, error) {
	return checkBatch(ctx, dir, container, ids, names)
}

// ImportBatch validates the whole selection and, only when every selected
// profile passes, stores them. Any refusal blocks the entire save: nothing
// is written, and a profile that passed but was not stored because another
// one failed says so (its row is not "ok": ok means stored). A disk failure
// while writing can still leave earlier items stored; each row then says
// what became of it (the commit is not atomic, ADR-0150).
func ImportBatch(ctx context.Context, dir string, container *Container, ids []string, names map[string]string, overwrite bool) ([]BatchItem, error) {
	items, err := checkBatch(ctx, dir, container, ids, names)
	if err != nil {
		return items, err
	}
	// A name that is already taken refuses the whole save unless the client
	// asked to replace it. Deciding here, before anything is written, keeps
	// a batch from ending half stored over one taken name (ADR-0150); the
	// check alone reports it as Exists, for the client to ask (ADR-0118).
	if !overwrite {
		for i := range items {
			if items[i].OK && items[i].Exists {
				items[i].Err = &config.ValidationError{Key: "api.err.import_exists", Args: []any{items[i].File}}
				fillBatchError(&items[i])
			}
		}
	}
	blocked := false
	for i := range items {
		if !items[i].OK {
			blocked = true
			break
		}
	}
	if blocked {
		for i := range items {
			if items[i].OK {
				items[i].Err = containerRefusal("api.err.import_batch_blocked", "")
				fillBatchError(&items[i])
			}
		}
		return items, ErrBatchValidation
	}
	budget := &readBudget{remaining: MaxSelectionBytes}
	for i := range items {
		req, err := container.source.read(ctx, items[i].IDCandidate(), budget)
		if err == nil {
			req.Name, req.Overwrite = items[i].Name, overwrite
			var res Result
			res, err = Import(dir, req)
			items[i].StoredPath, items[i].Type = res.Path, res.Type
			items[i].Overwritten, items[i].Included = res.Overwritten, nonNil(res.Included)
			items[i].NeedsCredentials, items[i].Provider = res.NeedsCredentials, res.Provider
		}
		items[i].Err = err
		fillBatchError(&items[i])
	}
	return items, nil
}

func (i BatchItem) IDCandidate() Candidate {
	return Candidate{ID: i.ID, Path: i.Path, Name: i.Name, Type: i.Type}
}
