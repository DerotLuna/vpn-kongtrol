package profileimport

import (
	"bytes"
	"context"
	"errors"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"github.com/vpn-kongtrol/kongtrol/internal/config"
)

// Profile packages that are folders: a Tunnelblick .tblk (ADR-0151) and a
// Viscosity .visc (ADR-0152). Every candidate in them is an OpenVPN
// configuration; scripts, binaries, Info.plist and the apps' own settings are
// never read, stored or applied, only counted for one package-level note.

type folderCandidate struct {
	candidate Candidate
	refRoot   string
}

type folderSource struct {
	root       string
	rootInfo   os.FileInfo
	candidates map[string]folderCandidate
}

// OpenFolder opens a .tblk or .visc folder the user picked, with the user's
// own rights: the root must be a real folder (no link, no junction, no
// file), every entry inside a plain file or folder on a canonical relative
// path, at most MaxPackageEntries of them. Nothing is read here but names:
// candidates and the files they reference are read at selection time
// (folderSource.read).
func OpenFolder(root string) (*Container, error) {
	ext := strings.ToLower(filepath.Ext(root))
	switch ext {
	case ".tblk", ".visc":
	case ".visz":
		return nil, containerRefusal("api.err.import_visz", root)
	default:
		return nil, containerRefusal("api.err.import_package_root", root)
	}
	info, err := os.Lstat(root)
	if err != nil || !info.IsDir() || !plain(root, info) || !PlainDir(root) {
		return nil, containerRefusal("api.err.import_package_root", root)
	}
	paths := []string{}
	note := false
	err = filepath.WalkDir(root, func(current string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return containerRefusal("api.err.import_package_unreadable", root)
		}
		if current == root {
			return nil
		}
		rel, err := filepath.Rel(root, current)
		if err != nil {
			return containerRefusal("api.err.import_package_path", current)
		}
		rel = filepath.ToSlash(rel)
		if !validContainerPath(rel, entry.IsDir()) {
			return containerRefusal("api.err.import_package_path", rel)
		}
		if len(paths) >= MaxPackageEntries {
			return &config.ValidationError{Key: "api.err.import_package_entries", Args: []any{MaxPackageEntries}}
		}
		paths = append(paths, rel)
		info, err := os.Lstat(current)
		if err != nil || (!info.IsDir() && !info.Mode().IsRegular()) || !plain(current, info) {
			return containerRefusal("api.err.import_package_path", rel)
		}
		note = note || isPackagePreference(rel)
		if tblkDepth(rel) > 1 {
			return containerRefusal("api.err.import_tblk_nested", rel)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	candidatePaths := make([]string, 0, len(paths))
	for _, name := range paths {
		if !strings.HasSuffix(name, "/") {
			candidatePaths = append(candidatePaths, name)
		}
	}
	candidatePaths, err = packageCandidates(ext, candidatePaths, filepath.Base(root))
	if err != nil {
		return nil, err
	}
	types, sizes := map[string]string{}, map[string]int64{}
	for _, name := range candidatePaths {
		types[name] = "openvpn"
		if info, err := os.Lstat(filepath.Join(root, filepath.FromSlash(name))); err == nil {
			sizes[name] = info.Size()
		}
	}
	candidates, byID := folderCandidates(ext, root, candidatePaths, types, sizes)
	return &Container{candidates: candidates, source: &folderSource{root: root, rootInfo: info, candidates: byID}, note: note}, nil
}

// OpenFolderFiles is a package the browser read: packageName is the folder's
// name and files its files, by package-relative path. Those paths are
// hostile input (a page can send anything): each one a canonical relative
// slash path inside the package, no two the same or differing only by letter
// case, under the same ceilings as a folder on disk. The bytes stay in
// memory for the session; how many is the transport's own ceiling.
func OpenFolderFiles(packageName string, files []ContainerFile) (*Container, error) {
	ext := strings.ToLower(path.Ext(packageName))
	switch ext {
	case ".tblk", ".visc":
	case ".visz":
		return nil, containerRefusal("api.err.import_visz", packageName)
	default:
		return nil, containerRefusal("api.err.import_package_root", packageName)
	}
	if len(files) > MaxPackageEntries {
		return nil, &config.ValidationError{Key: "api.err.import_package_entries", Args: []any{MaxPackageEntries}}
	}
	entries := map[string][]byte{}
	folded := map[string]string{}
	paths := []string{}
	note := false
	for _, file := range files {
		name := file.Path
		// A folder chosen with webkitdirectory names the picked folder first.
		if parts := strings.Split(name, "/"); len(parts) > 1 && strings.EqualFold(parts[0], packageName) {
			name = strings.Join(parts[1:], "/")
		}
		if !validContainerPath(name, false) {
			return nil, containerRefusal("api.err.import_package_path", file.Path)
		}
		key := strings.ToLower(name)
		if previous, exists := folded[key]; exists {
			return nil, &config.ValidationError{Key: "api.err.import_archive_duplicate", Args: []any{previous, name}}
		}
		folded[key] = name
		if tblkDepth(name) > 1 {
			return nil, containerRefusal("api.err.import_tblk_nested", name)
		}
		entries[name] = file.Content
		paths = append(paths, name)
		note = note || isPackagePreference(name)
	}
	candidatePaths, err := packageCandidates(ext, paths, packageName)
	if err != nil {
		return nil, err
	}
	types, sizes := map[string]string{}, map[string]int64{}
	for _, name := range candidatePaths {
		types[name], sizes[name] = "openvpn", int64(len(entries[name]))
	}
	candidates, byID := folderCandidates(ext, packageName, candidatePaths, types, sizes)
	return &Container{candidates: candidates, source: &memoryFolderSource{files: entries, candidates: byID}, note: note}, nil
}

// packageCandidates lists the configurations a package holds, or refuses
// it: a .visc has exactly one root config.conf (another spelling of the name
// is refused by name, ADR-0152); a .tblk holds every .ovpn and .conf of its
// flat layout, or of Contents/Resources when the installed layout is there
// (ADR-0151). name is the package's, for the empty-package refusal.
func packageCandidates(ext string, paths []string, name string) ([]string, error) {
	if ext == ".visc" {
		return viscosityConfig(paths, name)
	}
	out := []string{}
	hasInstalled := false
	for _, other := range paths {
		if strings.HasPrefix(other, "Contents/Resources/") {
			hasInstalled = true
			break
		}
	}
	for _, candidate := range paths {
		if TypeForFile(candidate) == "" {
			continue
		}
		parts := strings.Split(candidate, "/")
		installed := len(parts) >= 3 && parts[0] == "Contents" && parts[1] == "Resources"
		if hasInstalled && !installed {
			continue
		}
		out = append(out, candidate)
	}
	if len(out) == 0 {
		return nil, containerRefusal("api.err.import_container_empty", name)
	}
	if len(out) > MaxPackageCandidates {
		return nil, &config.ValidationError{Key: "api.err.import_package_candidates", Args: []any{MaxPackageCandidates}}
	}
	sort.Strings(out)
	return out, nil
}

// viscosityConfig is the one root config.conf of a .visc.
func viscosityConfig(paths []string, name string) ([]string, error) {
	exact, variants := 0, 0
	for _, candidate := range paths {
		switch {
		case candidate == "config.conf":
			exact++
		case strings.EqualFold(candidate, "config.conf"):
			variants++
		}
	}
	if exact == 0 && variants == 0 {
		return nil, containerRefusal("api.err.import_container_empty", name)
	}
	if exact != 1 || variants > 0 {
		return nil, containerRefusal("api.err.import_visc_config", "config.conf")
	}
	return []string{"config.conf"}, nil
}

// tblkDepth is how many .tblk folders a package-relative path lies in or
// under: Tunnelblick distributes one nested level, anything deeper is
// refused (the caller's name for the refusal is the path itself).
func tblkDepth(name string) int {
	depth := 0
	for _, part := range strings.Split(name, "/") {
		if strings.EqualFold(path.Ext(part), ".tblk") {
			depth++
		}
	}
	return depth
}

// folderCandidates are the package's candidates, with the reference root of
// each: a single candidate is named after the package itself, several after
// their own file (makeCandidates).
func folderCandidates(ext, packageName string, candidatePaths []string, types map[string]string, sizes map[string]int64) ([]Candidate, map[string]folderCandidate) {
	candidates := makeCandidates(candidatePaths, types, sizes)
	if len(candidates) == 1 {
		candidates[0].Name = CleanName(packageName)
	}
	byID := make(map[string]folderCandidate, len(candidates))
	for _, candidate := range candidates {
		byID[candidate.ID] = folderCandidate{candidate: candidate, refRoot: packageReferenceRoot(ext, candidate.Path)}
	}
	return candidates, byID
}

// packageReferenceRoot is the folder a candidate's references resolve from
// and cannot leave: the bundle root for a .visc, the candidate's own folder
// for a .tblk (the Resources folder of an installed package).
func packageReferenceRoot(ext, candidate string) string {
	if ext == ".visc" {
		return "."
	}
	return path.Dir(candidate)
}

// isPackagePreference: a file that only the other app would use (its
// scripts, binaries or settings). It is never read; its presence is the
// package-level note.
func isPackagePreference(name string) bool {
	base := strings.ToLower(path.Base(name))
	if base == "info.plist" || strings.HasPrefix(base, "#viscosity") || base == "viscosity.xml" || base == "settings.xml" {
		return true
	}
	switch strings.ToLower(path.Ext(base)) {
	case ".sh", ".command", ".scpt", ".applescript", ".bat", ".cmd", ".ps1", ".exe", ".dll", ".dylib":
		return true
	}
	return false
}

func (s *folderSource) read(ctx context.Context, candidate Candidate, budget *readBudget) (Request, error) {
	item, ok := s.candidates[candidate.ID]
	if !ok {
		return Request{}, containerRefusal("api.err.import_selection_unknown", candidate.Path)
	}
	content, err := s.readFile(ctx, candidate.Path, MaxSize, budget)
	if err != nil {
		return Request{}, err
	}
	req := Request{Type: "openvpn", Content: content, Refs: &Refs{Files: map[string][]byte{}}}
	req.Refs.readRef = func(reference, base string) ([]byte, error) {
		rel, ok := folderReference(candidate.Path, item.refRoot, reference)
		if !ok {
			return nil, errRefMissing
		}
		b, err := s.readFile(ctx, rel, MaxReferenceSize, budget)
		if err != nil {
			return nil, refReadError(err, base)
		}
		return b, nil
	}
	return req, nil
}

// refReadError is a referenced file's read failure as the user sees it: one
// past its own ceiling names that file, one Kongtrol may not open says so by
// its name; a missing file stays missing and the selection's own refusals
// (its byte budget, a cancellation) pass as they are.
func refReadError(err error, base string) error {
	if errors.Is(err, errRefMissing) || errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return err
	}
	var ve *config.ValidationError
	if !errors.As(err, &ve) {
		return &config.ValidationError{Key: ErrKeyRefUnreadable, Args: []any{base}}
	}
	switch ve.Key {
	case "api.err.import_too_big":
		return &config.ValidationError{Key: ErrKeyRefTooBig, Args: []any{base, MaxReferenceSize >> 10}}
	case "api.err.import_package_unreadable":
		return &config.ValidationError{Key: ErrKeyRefUnreadable, Args: []any{base}}
	}
	return err
}

// folderReference maps a reference as written in a candidate to its path
// inside the package, relative to the package root; false for what is never
// opened: empty, NUL, absolute, a drive or stream (C:ca.crt), or a path that
// leaves the candidate's reference root.
func folderReference(candidate, refRoot, reference string) (string, bool) {
	ref := strings.TrimSpace(strings.ReplaceAll(reference, `\`, "/"))
	if ref == "" || strings.HasPrefix(ref, "/") || strings.ContainsRune(ref, 0) || strings.Contains(ref, ":") {
		return "", false
	}
	joined := path.Clean(path.Join(path.Dir(candidate), ref))
	root := refRoot
	if root == "." {
		root = ""
	}
	if joined == ".." || strings.HasPrefix(joined, "../") || (root != "" && joined != root && !strings.HasPrefix(joined, root+"/")) {
		return "", false
	}
	if !validContainerPath(joined, false) {
		return "", false
	}
	return joined, true
}

// readFile reads name, a regular file of the package, with the anchored
// reads of refs_disk.go: the root is opened and checked against the folder
// that was listed, every folder on the way must be a real one, the file is
// stat'ed, opened without following a link and checked again (no swap), and
// at most limit bytes come back, counted against the selection's budget. A
// path that is not there is errRefMissing (the file an .ovpn names and the
// package lacks); anything else wrong with it refuses the read.
func (s *folderSource) readFile(ctx context.Context, name string, limit int, budget *readBudget) ([]byte, error) {
	root, err := os.OpenRoot(s.root)
	if err != nil {
		return nil, containerRefusal("api.err.import_package_unreadable", s.root)
	}
	defer root.Close()
	info, err := root.Stat(".")
	if err != nil || !os.SameFile(s.rootInfo, info) {
		return nil, containerRefusal("api.err.import_package_unreadable", s.root)
	}
	current := root
	opened := []*os.Root{}
	closeCurrent := func() {
		for _, item := range opened {
			_ = item.Close()
		}
	}
	defer closeCurrent()
	parts := strings.Split(name, "/")
	for _, part := range parts[:len(parts)-1] {
		next, err := openRefDirectory(current, part)
		switch {
		case errors.Is(err, fs.ErrNotExist):
			return nil, errRefMissing
		case err != nil:
			return nil, containerRefusal("api.err.import_package_unreadable", name)
		}
		opened = append(opened, next)
		current = next
	}
	fileName := parts[len(parts)-1]
	before, err := current.Lstat(fileName)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return nil, errRefMissing
	case err != nil || !before.Mode().IsRegular() || !plain(filepath.Join(current.Name(), fileName), before):
		return nil, containerRefusal("api.err.import_package_unreadable", name)
	}
	if before.Size() > int64(limit) {
		return nil, TooBig()
	}
	file, err := openRootNoFollow(current, fileName)
	if err != nil {
		return nil, containerRefusal("api.err.import_package_unreadable", name)
	}
	defer file.Close()
	after, err := file.Stat()
	if err != nil || !after.Mode().IsRegular() || !os.SameFile(before, after) {
		return nil, containerRefusal("api.err.import_package_unreadable", name)
	}
	return readBounded(ctx, file, limit, budget)
}

// memoryFolderSource is a package the browser read, held in memory for the
// session.
type memoryFolderSource struct {
	files      map[string][]byte
	candidates map[string]folderCandidate
}

func (s *memoryFolderSource) read(ctx context.Context, candidate Candidate, budget *readBudget) (Request, error) {
	item, ok := s.candidates[candidate.ID]
	if !ok {
		return Request{}, containerRefusal("api.err.import_selection_unknown", candidate.Path)
	}
	content, err := memoryRead(ctx, s.files[candidate.Path], MaxSize, budget)
	if err != nil {
		return Request{}, err
	}
	req := Request{Type: "openvpn", Content: content, Refs: &Refs{Files: map[string][]byte{}}}
	req.Refs.readRef = func(reference, base string) ([]byte, error) {
		name, ok := folderReference(candidate.Path, item.refRoot, reference)
		if !ok {
			return nil, errRefMissing
		}
		// Exact first, then by letter case (Windows and macOS file names).
		content, exists := s.files[name]
		if !exists {
			for actual, value := range s.files {
				if strings.EqualFold(actual, name) {
					content, exists = value, true
					break
				}
			}
		}
		if !exists {
			return nil, errRefMissing
		}
		b, err := memoryRead(ctx, content, MaxReferenceSize, budget)
		if err != nil {
			return nil, refReadError(err, base)
		}
		return b, nil
	}
	return req, nil
}

func memoryRead(ctx context.Context, content []byte, limit int, budget *readBudget) ([]byte, error) {
	return readBounded(ctx, bytes.NewReader(content), limit, budget)
}
