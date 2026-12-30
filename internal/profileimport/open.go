package profileimport

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/vpn-kongtrol/kongtrol/internal/config"
)

// Opening a container or a QR image the user picked on this machine (the
// OS's own dialog, `kongtrol profile import <path>`): always with the user's
// own rights, never through the helper or an elevation prompt (ADR-0150,
// ADR-0151, ADR-0153).

func IsContainerPath(name string) bool {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".zip", ".tblk", ".visc", ".visz":
		return true
	}
	return false
}

// OpenPath opens a .zip file or a .tblk / .visc folder the user picked. A
// .visz is named as unsupported: it is a tar.gz bundle with another threat
// model, not a folder (ADR-0152).
func OpenPath(name string) (*Container, error) {
	if strings.EqualFold(filepath.Ext(name), ".visz") {
		return nil, containerRefusal("api.err.import_visz", name)
	}
	switch strings.ToLower(filepath.Ext(name)) {
	case ".tblk", ".visc", ".visz":
		return OpenFolder(name)
	case ".zip":
		return openZIPPath(name)
	}
	return nil, containerRefusal("api.err.import_container_type", filepath.Base(name))
}

func openZIPPath(name string) (*Container, error) {
	content, err := readLocalBytes(name, MaxArchiveSize)
	switch {
	case errors.Is(err, errTooBigLocal):
		return nil, TooBigArchive()
	case err != nil:
		return nil, containerRefusal("api.err.import_package_unreadable", name)
	}
	return OpenZIP(content)
}

// ReadQRImage reads a QR image the user picked (PNG or JPEG): the same
// checks as openZIPPath, at most MaxQRImageSize bytes. The CLI and the
// dashboard both read through it, so they accept the same images
// (ADR-0153); DecodeQR then decodes it.
func ReadQRImage(name string) ([]byte, error) {
	if !IsQRImagePath(name) {
		return nil, &config.ValidationError{Key: "api.err.import_qr_format"}
	}
	encoded, err := readLocalBytes(name, MaxQRImageSize)
	if errors.Is(err, errTooBigLocal) {
		return nil, containerLimitError("api.err.import_qr_image_size", MaxQRImageSize>>20)
	}
	if err != nil {
		return nil, containerRefusal("api.err.import_qr_unreadable", "")
	}
	return encoded, nil
}

// errTooBigLocal: the file is (or grew) past the ceiling it was read with.
var errTooBigLocal = errors.New("file larger than the local read limit")

// readLocalBytes reads a regular local file whole, at most limit bytes,
// through a descriptor opened without following a final link and checked
// against the first stat: a link, a device, a file swapped while it was
// being opened are refused (errNotRegular), a file past the ceiling is
// errTooBigLocal. limit+1 bytes are read, so a file that grew past the
// ceiling between the stat and the read is told from one that fits.
func readLocalBytes(name string, limit int64) ([]byte, error) {
	before, err := os.Lstat(name)
	if err != nil || !before.Mode().IsRegular() {
		return nil, errNotRegular
	}
	if before.Size() > limit {
		return nil, errTooBigLocal
	}
	file, err := openNoFollow(name)
	if err != nil {
		return nil, errNotRegular
	}
	defer file.Close()
	after, err := file.Stat()
	if err != nil || !after.Mode().IsRegular() || !os.SameFile(before, after) {
		return nil, errNotRegular
	}
	content, err := io.ReadAll(io.LimitReader(file, limit+1))
	if err != nil {
		return nil, errNotRegular
	}
	if int64(len(content)) > limit {
		return nil, errTooBigLocal
	}
	return content, nil
}

func TooBigArchive() error {
	return containerLimitError("api.err.import_archive_too_big", MaxArchiveSize>>20)
}

func containerLimitError(key string, limit int) error {
	return &config.ValidationError{Key: key, Args: []any{limit}}
}
