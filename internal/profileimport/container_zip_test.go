package profileimport

import (
	"archive/zip"
	"bytes"
	"compress/flate"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"hash/crc32"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// rawEntry is a ZIP entry written exactly as declared (CreateRaw): the CRC,
// sizes, method, flags and mode in it are the archive's own claims, so a
// test can lie in them the way a hostile archive does.
type rawEntry struct {
	name   string
	data   []byte
	method uint16      // 0 = Store
	crc    *uint32     // nil = the truth
	size   int64       // declared uncompressed size; 0 = the truth
	flags  uint16      // e.g. 0x1 = "encrypted"
	mode   fs.FileMode // 0 = the writer's default
}

func zipRaw(tb testing.TB, entries []rawEntry) []byte {
	tb.Helper()
	var out bytes.Buffer
	w := zip.NewWriter(&out)
	for _, e := range entries {
		method := e.method
		if method == 0 {
			method = zip.Store
		}
		stored := e.data
		if strings.HasSuffix(e.name, "/") {
			stored = nil // a directory entry carries no data
		}
		if method == zip.Deflate {
			var buf bytes.Buffer
			fw, err := flate.NewWriter(&buf, flate.DefaultCompression)
			if err != nil {
				tb.Fatal(err)
			}
			_, _ = fw.Write(e.data)
			_ = fw.Close()
			stored = buf.Bytes()
		}
		size := e.size
		if size == 0 {
			size = int64(len(e.data))
		}
		fh := &zip.FileHeader{Name: e.name, Method: method, Flags: e.flags,
			UncompressedSize64: uint64(size), CompressedSize64: uint64(len(stored))}
		fh.CRC32 = crc32.ChecksumIEEE(e.data)
		if e.crc != nil {
			fh.CRC32 = *e.crc
		}
		if e.mode != 0 {
			fh.SetMode(e.mode)
		}
		out2, err := w.CreateRaw(fh)
		if err != nil {
			tb.Fatal(err)
		}
		if _, err := out2.Write(stored); err != nil {
			tb.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		tb.Fatal(err)
	}
	return out.Bytes()
}

// nordShape is an archive shaped like the measured NordVPN one (ADR-0150):
// thousands of small .conf files in country folders, each declaring a wrong
// CRC. Listing it must not inflate anything: an enumeration that read a
// single body would meet the bad CRC.
func nordShape(tb testing.TB, count int) []byte {
	tb.Helper()
	entries := make([]rawEntry, 0, count+8)
	for _, dir := range []string{"a/", "b/", "c/", "d/", "e/", "f/", "g/", "h/"} {
		entries = append(entries, rawEntry{name: dir})
	}
	wrong := ^crc32.ChecksumIEEE([]byte(wgConf))
	for i := 0; i < count; i++ {
		entries = append(entries, rawEntry{name: fmt.Sprintf("%c/us%d.conf", 'a'+i%8, i), data: []byte(wgConf), crc: &wrong})
	}
	return zipRaw(tb, entries)
}

func candidateIDs(container *Container) []string {
	ids := make([]string, 0, len(container.candidates))
	for _, candidate := range container.candidates {
		ids = append(ids, candidate.ID)
	}
	return ids
}

func TestOpenZIPNordShapeListsEverythingWithoutInflating(t *testing.T) {
	container, err := OpenZIP(nordShape(t, 30_712))
	if err != nil {
		t.Fatal(err)
	}
	candidates := container.Candidates()
	if len(candidates) != 30_712 {
		t.Fatalf("listed %d candidates", len(candidates))
	}
	for i, candidate := range candidates {
		if candidate.Type != "wireguard" || candidate.Size != int64(len(wgConf)) {
			t.Fatalf("candidate %d = %+v", i, candidate)
		}
		if i > 0 && candidates[i-1].Path >= candidate.Path {
			t.Fatalf("candidates are not sorted by path: %q then %q", candidates[i-1].Path, candidate.Path)
		}
	}
	if got := container.Search("US9"); len(got) == 0 {
		t.Fatal("search is not case-insensitive")
	}
	// Only a selection reads a body, and then the bad CRC is what it meets.
	items, err := CheckBatch(context.Background(), t.TempDir(), container, []string{candidates[0].ID}, nil)
	if err != nil || len(items) != 1 || items[0].OK || items[0].ErrorKey != "api.err.import_archive_read" {
		t.Fatalf("items=%+v err=%v", items, err)
	}
}

func BenchmarkOpenZIPNordShape(b *testing.B) {
	data := nordShape(b, 30_712)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := OpenZIP(data); err != nil {
			b.Fatal(err)
		}
	}
}

func entriesArchive(tb testing.TB, total int, candidates int) []byte {
	entries := make([]rawEntry, 0, total)
	for i := 0; i < candidates; i++ {
		entries = append(entries, rawEntry{name: fmt.Sprintf("c%05d.conf", i), data: []byte(wgConf)})
	}
	for len(entries) < total {
		entries = append(entries, rawEntry{name: fmt.Sprintf("f%05d.txt", len(entries))})
	}
	return zipRaw(tb, entries)
}

// The ceilings are on what the archive declares: 65,536 entries, directories
// included, and 32,768 .conf/.ovpn candidates; one more of either refuses it.
func TestOpenZIPEntryAndCandidateCeilings(t *testing.T) {
	if _, err := OpenZIP(entriesArchive(t, MaxContainerEntries, 3)); err != nil {
		t.Fatalf("at the entry ceiling: %v", err)
	}
	if _, err := OpenZIP(entriesArchive(t, MaxContainerEntries+1, 3)); key(t, err) != "api.err.import_archive_entries" {
		t.Fatalf("entries: %v", err)
	}
	if _, err := OpenZIP(entriesArchive(t, MaxArchiveCandidates+10, MaxArchiveCandidates)); err != nil {
		t.Fatalf("at the candidate ceiling: %v", err)
	}
	if _, err := OpenZIP(entriesArchive(t, MaxArchiveCandidates+10, MaxArchiveCandidates+1)); key(t, err) != "api.err.import_archive_candidates" {
		t.Fatalf("candidates: %v", err)
	}
	if container, err := OpenZIP(zipFixture(t, map[string]string{"README": "no profiles"})); err == nil || key(t, err) != "api.err.import_container_empty" {
		t.Fatalf("no candidates: %v (%+v)", err, container)
	}
}

// Every name an archive may carry is checked by Kongtrol itself (ADR-0150):
// a canonical, unrooted slash path of plain components, at most 1,024 bytes
// and 16 of them. The check does not lean on Go's optional zipinsecurepath.
func TestOpenZIPRefusesEveryUnsafePath(t *testing.T) {
	long := "a/" + strings.Repeat("n", MaxContainerPath-9) + "/x.conf" // exactly 1,024 bytes
	deep := strings.Repeat("d/", MaxContainerDepth-1) + "a.conf"       // exactly 16 components
	for _, ok := range []string{long, deep, "isp/berlin/berlin-401.conf", "a/b.conf"} {
		if _, err := OpenZIP(zipRaw(t, []rawEntry{{name: ok, data: []byte(wgConf)}})); err != nil {
			t.Errorf("%q (len %d): %v", ok, len(ok), err)
		}
	}
	hostile := []string{
		"../x.conf", "/x.conf", "a/../x.conf", "a//x.conf", "a/./x.conf", "./x.conf", "a/..", "a/.",
		`C:\x.conf`, `C:/x.conf`, `a\b.conf`, "a\x00b.conf", "a//", "a\xffb.conf",
		"a/" + strings.Repeat("n", MaxContainerPath-8) + "/x.conf", // one byte over
		strings.Repeat("d/", MaxContainerDepth) + "a.conf",         // 17 components
	}
	for _, name := range hostile {
		if _, err := OpenZIP(zipRaw(t, []rawEntry{{name: name, data: []byte(wgConf)}})); err == nil || key(t, err) != "api.err.import_archive_path" {
			t.Errorf("%q: %v", name, err)
		}
	}
	// With Go's own check on, the traversal names are refused all the same.
	t.Setenv("GODEBUG", strings.TrimPrefix(os.Getenv("GODEBUG")+",zipinsecurepath=0", ","))
	for _, name := range []string{"../x.conf", "/x.conf", `a\b.conf`} {
		if _, err := OpenZIP(zipRaw(t, []rawEntry{{name: name, data: []byte(wgConf)}})); err == nil {
			t.Errorf("%q under zipinsecurepath=0: accepted", name)
		}
	}
}

// What an entry claims about itself is refused up front: encryption, a
// method Kongtrol does not read, a link or device, a nested archive, and a
// path that collides with another one, by letter case included.
func TestOpenZIPRefusesWhatEntriesClaim(t *testing.T) {
	link := fs.ModeSymlink | 0o777
	device := fs.ModeDevice | fs.ModeCharDevice | 0o600
	for _, tc := range []struct {
		name    string
		entry   rawEntry
		wantKey string
	}{
		{"encrypted", rawEntry{name: "a.conf", data: []byte(wgConf), flags: 0x1}, "api.err.import_archive_method"},
		{"unsupported method", rawEntry{name: "a.conf", data: []byte(wgConf), method: 99}, "api.err.import_archive_method"},
		{"encrypted flag, zero method field", rawEntry{name: "a.conf", flags: 0x1}, "api.err.import_archive_method"},
		{"symlink", rawEntry{name: "a.conf", mode: link}, "api.err.import_archive_path"},
		{"device", rawEntry{name: "a.conf", mode: device}, "api.err.import_archive_path"},
	} {
		if _, err := OpenZIP(zipRaw(t, []rawEntry{tc.entry})); err == nil || key(t, err) != tc.wantKey {
			t.Errorf("%s: %v", tc.name, err)
		}
	}
	if _, err := OpenZIP(zipRaw(t, []rawEntry{{name: "more.zip", data: []byte("PK\x03\x04")}})); err == nil || key(t, err) != "api.err.import_archive_nested" {
		t.Fatalf("nested archive: %v", err)
	}
	for _, pair := range [][2]string{{"a.ovpn", "A.OVPN"}, {"x.conf", "X.conf"}, {"a.conf", "a.conf"}, {"d/", "D/"}} {
		if _, err := OpenZIP(zipRaw(t, []rawEntry{{name: pair[0], data: []byte(wgConf)}, {name: pair[1], data: []byte(wgConf)}})); err == nil || key(t, err) != "api.err.import_archive_duplicate" {
			t.Errorf("%q / %q: %v", pair[0], pair[1], err)
		}
	}
	// Lookup inside an archive is exact, so two folders that differ by
	// letter case are two folders: nothing is extracted, nothing collides.
	if container, err := OpenZIP(zipRaw(t, []rawEntry{{name: "A/x.ovpn", data: []byte(ovpnConf)}, {name: "a/y.ovpn", data: []byte(ovpnConf)}})); err != nil || len(container.Candidates()) != 2 {
		t.Fatalf("A/ and a/: %+v %v", container, err)
	}
	// A directory is an entry too, and never a candidate.
	container, err := OpenZIP(zipRaw(t, []rawEntry{{name: "isp/"}, {name: "isp/x.conf", data: []byte(wgConf)}}))
	if err != nil || len(container.Candidates()) != 1 || container.Candidates()[0].Path != "isp/x.conf" {
		t.Fatalf("directories: %+v %v", container.Candidates(), err)
	}
}

// Damaged and truncated archives, and one that claims ZIP64 counts without
// a ZIP64 end of record, are refused as a whole.
func TestOpenZIPRefusesDamagedArchives(t *testing.T) {
	good := zipFixture(t, map[string]string{"a.conf": wgConf})
	if _, err := OpenZIP(good[:len(good)-22]); err == nil || key(t, err) != "api.err.import_archive_invalid" {
		t.Fatalf("truncated: %v", err)
	}
	end := bytes.LastIndex(good, []byte("PK\x05\x06"))
	if end < 0 || len(good) < end+12 {
		t.Fatal("no end of central directory record")
	}
	malformed := append([]byte(nil), good...)
	binary.LittleEndian.PutUint16(malformed[end+8:], 0xffff)  // entries on this disk
	binary.LittleEndian.PutUint16(malformed[end+10:], 0xffff) // entries in total
	if _, err := OpenZIP(malformed); err == nil || key(t, err) != "api.err.import_archive_invalid" {
		t.Fatalf("malformed ZIP64: %v", err)
	}
	if _, err := OpenZIP(nil); err == nil || key(t, err) != "api.err.import_archive_invalid" {
		t.Fatalf("empty: %v", err)
	}
	if _, err := OpenZIP(make([]byte, MaxArchiveSize+1)); err == nil || key(t, err) != "api.err.import_archive_too_big" {
		t.Fatalf("over the archive ceiling: %v", err)
	}
}

// Declared sizes are hints only (ADR-0150): one that contradicts the entry
// is caught when the entry is read, never trusted while listing.
func TestZIPDeclaredSizesAreHints(t *testing.T) {
	container, err := OpenZIP(zipRaw(t, []rawEntry{{name: "small.conf", data: []byte(wgConf), method: zip.Deflate, size: 10}}))
	if err != nil {
		t.Fatal(err)
	}
	if container.Candidates()[0].Size != 10 {
		t.Fatalf("declared size = %d", container.Candidates()[0].Size)
	}
	items, err := CheckBatch(context.Background(), t.TempDir(), container, nil, nil)
	if err != nil || len(items) != 1 || items[0].OK || items[0].ErrorKey != "api.err.import_archive_read" {
		t.Fatalf("shorter than declared: %+v %v", items, err)
	}
	container, err = OpenZIP(zipRaw(t, []rawEntry{{name: "huge.conf", data: []byte(wgConf), size: 1 << 40}}))
	if err != nil {
		t.Fatal(err)
	}
	items, err = CheckBatch(context.Background(), t.TempDir(), container, nil, nil)
	if err != nil || len(items) != 1 || items[0].OK || items[0].ErrorKey != "api.err.import_archive_read" {
		t.Fatalf("larger than declared: %+v %v", items, err)
	}
}

// paddedWG is a valid WireGuard configuration of exactly size bytes (the
// validator's scanner takes no line over 64 KiB, so the padding is many
// short comment lines).
func paddedWG(size int) []byte {
	out := []byte(wgConf)
	for len(out) < size {
		n := size - len(out)
		if n < 6 {
			out = append(out, bytes.Repeat([]byte("\n"), n)...)
			break
		}
		line := min(n, 72)
		out = append(out, '#')
		out = append(out, bytes.Repeat([]byte(" p"), (line-3)/2)...)
		out = append(out, bytes.Repeat([]byte("\n"), line-1-2*((line-3)/2))...)
	}
	return out
}

// A compressed bomb is stopped by the byte ceiling on what is read, not by
// a compression-ratio guess: limit+1 bytes and no further.
type countingZero struct{ left, read int }

func (c *countingZero) Read(p []byte) (int, error) {
	if c.left == 0 {
		return 0, io.EOF
	}
	n := min(len(p), c.left)
	for i := range p[:n] {
		p[i] = 0
	}
	c.left -= n
	c.read += n
	return n, nil
}

func TestReadBoundedStopsAtLimitPlusOne(t *testing.T) {
	ctx := context.Background()
	source := &countingZero{left: 100 << 20}
	budget := &readBudget{remaining: MaxSelectionBytes}
	if _, err := readBounded(ctx, source, MaxSize, budget); err == nil || key(t, err) != "api.err.import_too_big" || source.read != MaxSize+1 {
		t.Fatalf("read %d bytes, err %v", source.read, err)
	}
	if budget.remaining != MaxSelectionBytes-MaxSize {
		t.Fatalf("budget = %d after a refused read", budget.remaining)
	}
	// A file under its ceiling is charged what was read, not what was reserved.
	budget = &readBudget{remaining: MaxSelectionBytes}
	b, err := readBounded(ctx, strings.NewReader("abc"), MaxSize, budget)
	if err != nil || string(b) != "abc" || budget.remaining != MaxSelectionBytes-3 {
		t.Fatalf("short read: %q %v budget %d", b, err, budget.remaining)
	}
	// The selection's own budget refuses before anything is read.
	source = &countingZero{left: 1 << 20}
	if _, err := readBounded(ctx, source, MaxSize, &readBudget{remaining: 10}); err == nil || key(t, err) != "api.err.import_selection_too_big" || source.read != 0 {
		t.Fatalf("over the selection budget: read %d, err %v", source.read, err)
	}
	// A cancelled selection reads nothing.
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	source = &countingZero{left: 1 << 20}
	if _, err := readBounded(cancelled, source, MaxSize, &readBudget{remaining: MaxSelectionBytes}); !errors.Is(err, context.Canceled) || source.read != 0 {
		t.Fatalf("cancelled: read %d, err %v", source.read, err)
	}
}

func TestZIPBombIsStoppedAtTheConfigCeiling(t *testing.T) {
	var out bytes.Buffer
	w := zip.NewWriter(&out)
	entry, err := w.Create("bomb.conf")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := entry.Write(paddedWG(8 << 20)); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	if out.Len() > 64<<10 {
		t.Fatalf("the fixture does not compress: %d bytes", out.Len())
	}
	container, err := OpenZIP(out.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	items, err := CheckBatch(context.Background(), t.TempDir(), container, nil, nil)
	if err != nil || len(items) != 1 || items[0].OK || items[0].ErrorKey != "api.err.import_too_big" {
		t.Fatalf("items=%+v err=%v", items, err)
	}
}

// The selection budget is 16 MiB of bytes actually read: 32 configurations
// of exactly 512 KiB fit, the 33rd does not, and then nothing is written.
func TestSelectionBudgetIsSixteenMiBOfRealBytes(t *testing.T) {
	files := map[string]string{}
	for i := 0; i <= MaxSelectionBytes/MaxSize; i++ {
		files[fmt.Sprintf("c%02d.conf", i)] = string(paddedWG(MaxSize))
	}
	container, err := OpenZIP(zipFixture(t, files))
	if err != nil || len(container.candidates) != 33 {
		t.Fatalf("candidates=%d err=%v", len(container.candidates), err)
	}
	ids := candidateIDs(container)
	ctx := context.Background()
	if items, err := CheckBatch(ctx, t.TempDir(), container, ids[:32], nil); err != nil || !allOK(items) {
		t.Fatalf("32 × 512 KiB: %+v %v", items, err)
	}
	items, err := CheckBatch(ctx, t.TempDir(), container, ids, nil)
	if err != nil || len(items) != 33 || !allOK(items[:32]) || items[32].OK || items[32].ErrorKey != "api.err.import_selection_too_big" {
		t.Fatalf("33 × 512 KiB: %+v %v", items, err)
	}
	dir := t.TempDir()
	if items, err = ImportBatch(ctx, dir, container, ids, nil, false); !errors.Is(err, ErrBatchValidation) || dirEmpty(t, dir) == false {
		t.Fatalf("over the budget was written: %+v %v", items, err)
	}
	items, err = ImportBatch(ctx, dir, container, ids[:32], nil, false)
	if err != nil || !allOK(items) || len(dirEntries(t, dir)) != 32 {
		t.Fatalf("at the budget: %+v %v", items, err)
	}
}

func allOK(items []BatchItem) bool {
	for _, item := range items {
		if !item.OK {
			return false
		}
	}
	return true
}

func dirEntries(t *testing.T, dir string) []os.DirEntry {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	return entries
}

func dirEmpty(t *testing.T, dir string) bool { return len(dirEntries(t, dir)) == 0 }

func twoCandidateZIP(t *testing.T) *Container {
	t.Helper()
	container, err := OpenZIP(zipFixture(t, map[string]string{"a.conf": wgConf, "b.conf": wgConf + "# b\n"}))
	if err != nil || len(container.candidates) != 2 {
		t.Fatalf("container=%+v err=%v", container, err)
	}
	return container
}

// One candidate is selected implicitly; several need an explicit selection
// of 1–100, by ID or by path, each once (ADR-0150).
func TestSelectionRules(t *testing.T) {
	ctx, dir := context.Background(), t.TempDir()
	single, err := OpenZIP(zipFixture(t, map[string]string{"only.conf": wgConf}))
	if err != nil {
		t.Fatal(err)
	}
	if items, err := CheckBatch(ctx, dir, single, nil, nil); err != nil || !allOK(items) {
		t.Fatalf("implicit single: %+v %v", items, err)
	}
	container := twoCandidateZIP(t)
	for _, tc := range []struct {
		name string
		ids  []string
		want string
	}{
		{"none of several", nil, "api.err.import_selection"},
		{"unknown", []string{"nope"}, "api.err.import_selection_unknown"},
		{"twice", []string{"a.conf", "a.conf"}, "api.err.import_selection_unknown"},
	} {
		if _, err := CheckBatch(ctx, dir, container, tc.ids, nil); err == nil || key(t, err) != tc.want {
			t.Errorf("%s: %v", tc.name, err)
		}
	}
	// 100 is the most one save takes.
	many, err := OpenZIP(entriesArchive(t, MaxSelection+1, MaxSelection+1))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := CheckBatch(ctx, dir, many, candidateIDs(many), nil); err == nil || key(t, err) != "api.err.import_selection" {
		t.Fatalf("101: %v", err)
	}
	// By path, with a name of the client's choosing (names go by candidate ID).
	ids := candidateIDs(container)
	items, err := ImportBatch(ctx, dir, container, []string{"a.conf"}, map[string]string{ids[0]: "home"}, false)
	if err != nil || !allOK(items) || items[0].Name != "home" || filepath.Base(items[0].StoredPath) != "home.conf" {
		t.Fatalf("by path: %+v %v", items, err)
	}
	// Two selected profiles may not share a name, and a custom name is a profile name.
	dir = t.TempDir()
	items, err = CheckBatch(ctx, dir, container, ids, map[string]string{ids[0]: "same", ids[1]: "same"})
	if err != nil || len(items) != 2 || items[0].Name != "same" || !items[0].OK || items[1].OK || items[1].ErrorKey != "api.err.import_duplicate_name" {
		t.Fatalf("same name: %+v %v", items, err)
	}
	items, err = CheckBatch(ctx, dir, container, ids, map[string]string{ids[0]: "../evil"})
	if err != nil || len(items) != 2 || items[0].OK || items[0].ErrorKey != "api.err.import_name" {
		t.Fatalf("bad custom name: %+v %v", items, err)
	}
}

// A taken name is a validation failure of the whole save unless the client
// asked to replace it: nothing is written, and the check had reported it as
// a field for the client to ask (ADR-0150, ADR-0118).
func TestImportBatchTakenNameBlocksTheWholeSave(t *testing.T) {
	ctx, container := context.Background(), twoCandidateZIP(t)
	dir := t.TempDir()
	write(t, filepath.Join(dir, "a.conf"), "# the one already imported")
	ids := candidateIDs(container)
	items, err := CheckBatch(ctx, dir, container, ids, nil)
	if err != nil || !allOK(items) || !items[0].Exists || items[0].File != "a.conf" || items[1].Exists || items[0].StoredPath != "" {
		t.Fatalf("check: %+v %v", items, err)
	}
	items, err = ImportBatch(ctx, dir, container, ids, nil, false)
	if !errors.Is(err, ErrBatchValidation) || items[0].ErrorKey != "api.err.import_exists" || items[0].OK || items[1].OK || items[1].ErrorKey != "api.err.import_batch_blocked" || items[1].StoredPath != "" {
		t.Fatalf("save without overwrite: %+v %v", items, err)
	}
	entries := dirEntries(t, dir)
	if len(entries) != 1 || entries[0].Name() != "a.conf" {
		t.Fatalf("the valid one was written next to the taken name: %v", entries)
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "a.conf")); string(b) != "# the one already imported" {
		t.Fatalf("the existing file was touched: %q", b)
	}
	items, err = ImportBatch(ctx, dir, container, ids, nil, true)
	if err != nil || !allOK(items) || !items[0].Overwritten || items[1].Overwritten {
		t.Fatalf("save with overwrite: %+v %v", items, err)
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "a.conf")); string(b) != wgConf {
		t.Fatalf("a.conf = %q", b)
	}
}

// Any invalid candidate refuses the whole selection before a byte is
// written, with every row answered: "ok" means stored, so the ones that
// passed but were not stored say why.
func TestImportBatchValidatesEverythingAndAnswersEveryRow(t *testing.T) {
	container, err := OpenZIP(zipFixture(t, map[string]string{"aa.conf": wgConf, "ab.conf": wgConf + "PostUp = calc.exe\n", "ac.conf": wgConf}))
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	items, err := ImportBatch(context.Background(), dir, container, candidateIDs(container), nil, false)
	if !errors.Is(err, ErrBatchValidation) || !dirEmpty(t, dir) {
		t.Fatalf("items=%+v err=%v", items, err)
	}
	want := map[string]string{"aa.conf": "api.err.import_batch_blocked", "ab.conf": "api.err.import_hook", "ac.conf": "api.err.import_batch_blocked"}
	if len(items) != 3 {
		t.Fatalf("items=%+v", items)
	}
	for _, item := range items {
		if item.OK || item.StoredPath != "" || item.ErrorKey != want[item.Path] {
			t.Errorf("%+v, want %s", item, want[item.Path])
		}
	}
}

// The commit is not atomic: a disk failure while writing leaves what came
// before stored, and the answer says exactly which is which.
func TestImportBatchReportsEachItemWhenADiskWriteFails(t *testing.T) {
	container := twoCandidateZIP(t)
	orig := storeFile
	t.Cleanup(func() { storeFile = orig })
	calls := 0
	storeFile = func(path string, content []byte, overwrite bool) (bool, error) {
		calls++
		if calls == 2 {
			return false, fs.ErrPermission
		}
		return store(path, content, overwrite)
	}
	dir := t.TempDir()
	items, err := ImportBatch(context.Background(), dir, container, candidateIDs(container), nil, false)
	if err != nil {
		t.Fatalf("the batch itself is not refused: %v", err)
	}
	if len(items) != 2 || !items[0].OK || items[0].StoredPath != filepath.Join(dir, "a.conf") || items[1].OK || !errors.Is(items[1].Err, ErrStore) || items[1].StoredPath != "" {
		t.Fatalf("items=%+v", items)
	}
	if entries := dirEntries(t, dir); len(entries) != 1 || entries[0].Name() != "a.conf" {
		t.Fatalf("entries=%v", entries)
	}
}

type cancelSource struct {
	reads  int
	cancel context.CancelFunc
}

func (s *cancelSource) read(context.Context, Candidate, *readBudget) (Request, error) {
	s.reads++
	s.cancel()
	return Request{Type: "wireguard", Content: []byte(wgConf)}, nil
}

// Cancellation stops the batch: no further candidate is read and nothing is
// written after it.
func TestBatchStopsReadingOnceCancelled(t *testing.T) {
	for _, save := range []bool{false, true} {
		ctx, cancel := context.WithCancel(context.Background())
		source := &cancelSource{cancel: cancel}
		container := &Container{candidates: []Candidate{
			{ID: "1", Path: "a.conf", Name: "a", Type: "wireguard"},
			{ID: "2", Path: "b.conf", Name: "b", Type: "wireguard"},
		}, source: source}
		dir := t.TempDir()
		both := []string{"1", "2"}
		var items []BatchItem
		var err error
		if save {
			items, err = ImportBatch(ctx, dir, container, both, nil, false)
		} else {
			items, err = CheckBatch(ctx, dir, container, both, nil)
		}
		// The first candidate was answered; the second is never read and
		// nothing is stored, whichever mode it was.
		if !errors.Is(err, context.Canceled) || source.reads != 1 || !dirEmpty(t, dir) || len(items) != 1 || !items[0].OK || items[0].StoredPath != "" {
			t.Fatalf("save=%v: reads=%d items=%+v err=%v", save, source.reads, items, err)
		}
	}
	// A selection cancelled before it starts reads nothing from a real archive.
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	container := twoCandidateZIP(t)
	dir := t.TempDir()
	if _, err := ImportBatch(ctx, dir, container, candidateIDs(container), nil, false); !errors.Is(err, context.Canceled) || !dirEmpty(t, dir) {
		t.Fatalf("pre-cancelled: %v", err)
	}
}

// References of two candidates with the same base names stay with their own
// directory: neither borrows the other's certificate (ADR-0150).
func TestZIPReferencesNeverBorrowFromAnotherDirectory(t *testing.T) {
	other := strings.Replace(caPEM, "MIIB", "MIIC", 1)
	container, err := OpenZIP(zipFixture(t, map[string]string{
		"one/a.ovpn":   "client\ndev tun\nremote one 1194\nca ca.crt\n",
		"one/ca.crt":   caPEM,
		"two/a.ovpn":   "client\ndev tun\nremote two 1194\nca ca.crt\n",
		"two/ca.crt":   other,
		"loose/a.ovpn": "client\ndev tun\nremote three 1194\nca ../one/ca.crt\n",
		"up/a.ovpn":    "client\ndev tun\nremote four 1194\nca /etc/ssl/ca.crt\n",
	}))
	if err != nil {
		t.Fatal(err)
	}
	// The two complete profiles are stored, each with its own certificate.
	complete := []string{}
	for _, candidate := range container.Candidates() {
		if candidate.Path == "one/a.ovpn" || candidate.Path == "two/a.ovpn" {
			complete = append(complete, candidate.ID)
		}
	}
	items, err := ImportBatch(context.Background(), t.TempDir(), container, complete, nil, false)
	if err != nil || len(items) != 2 {
		t.Fatalf("items=%+v err=%v", items, err)
	}
	for _, item := range items {
		switch item.Path {
		case "one/a.ovpn":
			if !item.OK || !hasStored(t, item, "MIIB") || hasStored(t, item, "MIIC") {
				t.Fatalf("one: %+v", item)
			}
		case "two/a.ovpn":
			if !item.OK || !hasStored(t, item, "MIIC") || hasStored(t, item, "MIIB") {
				t.Fatalf("two: %+v", item)
			}
		}
	}
	// The file exists one folder up, or at an absolute path: still missing.
	items, err = CheckBatch(context.Background(), t.TempDir(), container, candidateIDs(container), nil)
	if err != nil || len(items) != 4 {
		t.Fatalf("items=%+v err=%v", items, err)
	}
	for _, item := range items {
		switch item.Path {
		case "loose/a.ovpn", "up/a.ovpn":
			if item.OK || item.ErrorKey != "api.err.import_missing_files" || len(item.Missing) != 1 || item.Missing[0] != "ca.crt" {
				t.Fatalf("%s: %+v", item.Path, item)
			}
		}
	}
}

func hasStored(t *testing.T, item BatchItem, text string) bool {
	t.Helper()
	b, err := os.ReadFile(item.StoredPath)
	if err != nil {
		t.Fatal(err)
	}
	return bytes.Contains(b, []byte(text))
}

// A referenced file of an archive that is over its own ceiling names that
// file, and one the archive cannot deliver is missing, never borrowed.
func TestZIPReferenceCeilings(t *testing.T) {
	big := strings.Repeat("A", MaxReferenceSize+1)
	container, err := OpenZIP(zipFixture(t, map[string]string{
		"a.ovpn":     "client\ndev tun\nremote a 1194\nca ca.crt\n",
		"ca.crt":     big,
		"b.ovpn":     "client\ndev tun\nremote b 1194\nca keys/../ca.crt\n",
		"c.ovpn":     "client\ndev tun\nremote c 1194\nca C:ca.crt\n",
		"sub/d.ovpn": "client\ndev tun\nremote d 1194\nca ../../etc/ca.crt\n",
	}))
	if err != nil {
		t.Fatal(err)
	}
	items, err := CheckBatch(context.Background(), t.TempDir(), container, candidateIDs(container), nil)
	if err != nil || len(items) != 4 {
		t.Fatalf("items=%+v err=%v", items, err)
	}
	for _, item := range items {
		switch item.Path {
		case "a.ovpn":
			if item.OK || item.ErrorKey != "api.err.import_ref_too_big" {
				t.Fatalf("a: %+v", item)
			}
		case "b.ovpn":
			// "keys/../ca.crt" stays in the candidate's folder, where the oversized file is.
			if item.OK || item.ErrorKey != "api.err.import_ref_too_big" {
				t.Fatalf("b: %+v", item)
			}
		default:
			if item.OK || item.ErrorKey != "api.err.import_missing_files" {
				t.Fatalf("%s: %+v", item.Path, item)
			}
		}
	}
}
