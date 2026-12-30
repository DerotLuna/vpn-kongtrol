package profileimport

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"io"
	"path"
	"sort"
	"strings"

	"github.com/vpn-kongtrol/kongtrol/internal/config"
)

type zipSource struct {
	reader  *zip.Reader
	entries map[string]*zip.File
}

func OpenZIP(data []byte) (*Container, error) {
	if len(data) == 0 {
		return nil, containerRefusal("api.err.import_archive_invalid", "")
	}
	if len(data) > MaxArchiveSize {
		return nil, &config.ValidationError{Key: "api.err.import_archive_too_big", Args: []any{MaxArchiveSize >> 20}}
	}
	reader, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, containerRefusal("api.err.import_archive_invalid", "")
	}
	if len(reader.File) > MaxContainerEntries {
		return nil, &config.ValidationError{Key: "api.err.import_archive_entries", Args: []any{MaxContainerEntries}}
	}
	source := &zipSource{reader: reader, entries: map[string]*zip.File{}}
	folded := map[string]string{}
	paths, types, sizes := []string{}, map[string]string{}, map[string]int64{}
	for _, entry := range reader.File {
		directory := entry.FileInfo().IsDir()
		if !validContainerPath(entry.Name, directory) {
			return nil, containerRefusal("api.err.import_archive_path", entry.Name)
		}
		name := strings.TrimSuffix(entry.Name, "/")
		key := strings.ToLower(name)
		if previous, exists := folded[key]; exists {
			return nil, &config.ValidationError{Key: "api.err.import_archive_duplicate", Args: []any{previous, entry.Name}}
		}
		folded[key] = entry.Name
		if directory {
			continue
		}
		if !entry.Mode().IsRegular() {
			return nil, containerRefusal("api.err.import_archive_path", entry.Name)
		}
		if entry.Flags&0x1 != 0 || (entry.Method != zip.Store && entry.Method != zip.Deflate) {
			return nil, containerRefusal("api.err.import_archive_method", entry.Name)
		}
		if strings.EqualFold(path.Ext(name), ".zip") {
			return nil, containerRefusal("api.err.import_archive_nested", entry.Name)
		}
		source.entries[name] = entry
		typ := TypeForFile(name)
		if typ == "" {
			continue
		}
		if len(paths) >= MaxArchiveCandidates {
			return nil, &config.ValidationError{Key: "api.err.import_archive_candidates", Args: []any{MaxArchiveCandidates}}
		}
		paths = append(paths, name)
		types[name], sizes[name] = typ, int64(entry.UncompressedSize64)
	}
	if len(paths) == 0 {
		return nil, containerRefusal("api.err.import_container_empty", "ZIP")
	}
	sort.Strings(paths)
	return &Container{candidates: makeCandidates(paths, types, sizes), source: source}, nil
}

func (s *zipSource) read(ctx context.Context, candidate Candidate, budget *readBudget) (Request, error) {
	entry, ok := s.entries[candidate.Path]
	if !ok {
		return Request{}, containerRefusal("api.err.import_selection_unknown", candidate.Path)
	}
	r, err := entry.Open()
	if err != nil {
		return Request{}, containerRefusal("api.err.import_archive_read", candidate.Path)
	}
	defer r.Close()
	content, err := readBounded(ctx, r, MaxSize, budget)
	if err != nil {
		if errors.Is(err, zip.ErrChecksum) || errors.Is(err, io.ErrUnexpectedEOF) || errors.Is(err, zip.ErrFormat) {
			return Request{}, containerRefusal("api.err.import_archive_read", candidate.Path)
		}
		return Request{}, err
	}
	typ := TypeForContent(candidate.Path, content)
	req := Request{Type: typ, Content: content}
	if typ == "openvpn" {
		req.Refs = &Refs{Files: map[string][]byte{}}
		req.Refs.readRef = func(reference, base string) ([]byte, error) {
			name, ok := archiveReference(candidate.Path, reference)
			if !ok {
				return nil, errRefMissing
			}
			ref := s.entries[name]
			if ref == nil {
				return nil, errRefMissing
			}
			opened, err := ref.Open()
			if err != nil {
				return nil, &config.ValidationError{Key: ErrKeyRefUnreadable, Args: []any{base}}
			}
			defer opened.Close()
			b, err := readBounded(ctx, opened, MaxReferenceSize, budget)
			if err != nil {
				return nil, refReadError(err, base)
			}
			return b, nil
		}
	}
	return req, nil
}

func archiveReference(configPath, reference string) (string, bool) {
	ref := strings.TrimSpace(strings.ReplaceAll(reference, `\`, "/"))
	if ref == "" || strings.HasPrefix(ref, "/") || strings.ContainsRune(ref, 0) || strings.Contains(ref, ":") {
		return "", false
	}
	base := path.Dir(configPath)
	joined := path.Clean(path.Join(base, ref))
	if joined == base || joined == ".." || strings.HasPrefix(joined, "../") {
		return "", false
	}
	inside := base == "." || strings.HasPrefix(joined, base+"/")
	if !inside || !validContainerPath(joined, false) {
		return "", false
	}
	return joined, true
}
