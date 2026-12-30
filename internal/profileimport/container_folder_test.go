package profileimport

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A folder is a package only by what it is and what it holds: a real folder
// with the extension, with at least one configuration named as the other
// app names it (ADR-0151, ADR-0152).
func TestOpenFolderRefusesWhatIsNotAPackage(t *testing.T) {
	base := t.TempDir()
	write(t, filepath.Join(base, "file.tblk"), "not a folder")
	write(t, filepath.Join(base, "bundle.visz"), "a tar.gz is not a folder either")
	write(t, filepath.Join(base, "plain", "a.ovpn"), ovpnConf)
	write(t, filepath.Join(base, "Office.visc", "Config.conf"), ovpnConf)
	write(t, filepath.Join(base, "notes.tblk", "Info.plist"), "auto-connect")
	mkdir(t, filepath.Join(base, "empty.visc"))
	for _, tc := range []struct{ name, key string }{
		{"file.tblk", "api.err.import_package_root"},
		{"bundle.visz", "api.err.import_visz"},
		{"plain", "api.err.import_package_root"},
		{"Office.visc", "api.err.import_visc_config"},
		{"notes.tblk", "api.err.import_container_empty"},
		{"empty.visc", "api.err.import_container_empty"},
		{"missing.tblk", "api.err.import_package_root"},
	} {
		if _, err := OpenFolder(filepath.Join(base, tc.name)); err == nil || key(t, err) != tc.key {
			t.Errorf("%s: %v", tc.name, err)
		}
		// The path the CLI and the dashboard take says the same (a folder
		// without the extension is not a container at all).
		pathKey := tc.key
		if tc.name == "plain" {
			pathKey = "api.err.import_container_type"
		}
		if _, err := OpenPath(filepath.Join(base, tc.name)); err == nil || key(t, err) != pathKey {
			t.Errorf("OpenPath %s: %v", tc.name, err)
		}
	}
	if _, err := OpenPath(filepath.Join(base, "a.txt")); err == nil || key(t, err) != "api.err.import_container_type" {
		t.Fatalf("other extension: %v", err)
	}
}

const ovpnWithCA = "client\ndev tun\nremote office 1194\nca ca.crt\n"

func candidatePaths(container *Container) []string {
	out := []string{}
	for _, candidate := range container.Candidates() {
		out = append(out, candidate.Path)
	}
	return out
}

// Tunnelblick's layouts (ADR-0151): a distributed package lists the
// configurations in it and one nested level, an installed one those under
// Contents/Resources. Every candidate is OpenVPN; the package's scripts and
// preferences are not candidates, only the package-level note.
func TestOpenFolderTunnelblickLayouts(t *testing.T) {
	base := t.TempDir()
	pkg := filepath.Join(base, "work.tblk")
	write(t, filepath.Join(pkg, "office.ovpn"), ovpnWithCA)
	write(t, filepath.Join(pkg, "ca.crt"), caPEM)
	write(t, filepath.Join(pkg, "Info.plist"), "auto-connect")
	write(t, filepath.Join(pkg, "restart.sh"), "#!/bin/sh\nexit 0\n")
	container, err := OpenFolder(pkg)
	if err != nil || !container.Note() {
		t.Fatalf("distributed: %+v %v", container, err)
	}
	if paths := candidatePaths(container); len(paths) != 1 || paths[0] != "office.ovpn" {
		t.Fatalf("candidates = %v", paths)
	}
	// A single candidate takes the package's name.
	if items, err := CheckBatch(context.Background(), t.TempDir(), container, nil, nil); err != nil || !allOK(items) || items[0].Name != "work" || items[0].Type != "openvpn" || len(items[0].Included) != 1 {
		t.Fatalf("single: %+v %v", items, err)
	}

	// One nested level is a distributed collection; each keeps its own files.
	write(t, filepath.Join(pkg, "inner.tblk", "two.conf"), ovpnConf)
	container, err = OpenFolder(pkg)
	if err != nil || !container.Note() {
		t.Fatalf("nested: %+v %v", container, err)
	}
	if paths := candidatePaths(container); len(paths) != 2 || paths[0] != "inner.tblk/two.conf" || paths[1] != "office.ovpn" {
		t.Fatalf("candidates = %v", paths)
	}
	for _, candidate := range container.Candidates() {
		if candidate.Type != "openvpn" {
			t.Fatalf("a .conf in a package is OpenVPN: %+v", candidate)
		}
	}
	dir := t.TempDir()
	if items, err := ImportBatch(context.Background(), dir, container, candidateIDs(container), nil, false); err != nil || !allOK(items) || len(dirEntries(t, dir)) != 2 {
		t.Fatalf("nested save: %+v %v", items, err)
	}

	// Installed: only the Resources configurations count, and their files
	// are read from there.
	installed := filepath.Join(base, "Installed.tblk")
	write(t, filepath.Join(installed, "Contents", "Resources", "office.conf"), ovpnWithCA)
	write(t, filepath.Join(installed, "Contents", "Resources", "ca.crt"), caPEM)
	write(t, filepath.Join(installed, "Contents", "Info.plist"), "run-at-startup")
	write(t, filepath.Join(installed, "loose.ovpn"), ovpnConf)
	container, err = OpenFolder(installed)
	if err != nil || !container.Note() || len(container.Candidates()) != 1 || container.Candidates()[0].Path != "Contents/Resources/office.conf" {
		t.Fatalf("installed: %+v %v", container.Candidates(), err)
	}
	dir = t.TempDir()
	items, err := ImportBatch(context.Background(), dir, container, nil, nil, false)
	if err != nil || !allOK(items) || items[0].Name != "Installed" || !hasStored(t, items[0], "MIIB") {
		t.Fatalf("installed save: %+v %v", items, err)
	}
}

// What a folder on disk cannot be, or cannot hold, is refused before
// anything in it is read as a configuration.
func TestOpenFolderRefusesWhatItCannotReadSafely(t *testing.T) {
	base := t.TempDir()
	deep := filepath.Join(base, "deep.tblk")
	write(t, filepath.Join(deep, "inner.tblk", "deeper.tblk", "a.ovpn"), ovpnConf)
	if _, err := OpenFolder(deep); err == nil || key(t, err) != "api.err.import_tblk_nested" {
		t.Fatalf("two nested levels: %v", err)
	}

	tooDeep := filepath.Join(base, "tall.tblk")
	write(t, filepath.Join(tooDeep, strings.Repeat("d"+string(filepath.Separator), MaxContainerDepth)+"a.ovpn"), ovpnConf)
	if _, err := OpenFolder(tooDeep); err == nil || key(t, err) != "api.err.import_package_path" {
		t.Fatalf("17 folders deep: %v", err)
	}

	crowded := filepath.Join(base, "crowded.tblk")
	for i := 0; i <= MaxPackageEntries; i++ {
		write(t, filepath.Join(crowded, fmt.Sprintf("f%04d.dat", i)), "x")
	}
	if _, err := OpenFolder(crowded); err == nil || key(t, err) != "api.err.import_package_entries" {
		t.Fatalf("entries: %v", err)
	}

	many := filepath.Join(base, "many.tblk")
	for i := 0; i <= MaxPackageCandidates; i++ {
		write(t, filepath.Join(many, fmt.Sprintf("c%02d.ovpn", i)), ovpnConf)
	}
	if _, err := OpenFolder(many); err == nil || key(t, err) != "api.err.import_package_candidates" {
		t.Fatalf("candidates: %v", err)
	}
}

// A link inside a package, and a linked package, are refused (where links
// can be made: Windows needs a privilege for them).
func TestOpenFolderRefusesLinks(t *testing.T) {
	base := t.TempDir()
	write(t, filepath.Join(base, "elsewhere", "a.ovpn"), ovpnConf)
	linked := filepath.Join(base, "linked.tblk")
	mkdir(t, linked)
	if err := os.Symlink(filepath.Join(base, "elsewhere", "a.ovpn"), filepath.Join(linked, "a.ovpn")); err != nil {
		t.Skipf("links cannot be made here: %v", err)
	}
	if _, err := OpenFolder(linked); err == nil || key(t, err) != "api.err.import_package_path" {
		t.Fatalf("a link inside: %v", err)
	}
	if err := os.Symlink(filepath.Join(base, "elsewhere"), filepath.Join(base, "root.tblk")); err != nil {
		t.Skipf("a folder link cannot be made here: %v", err)
	}
	if _, err := OpenFolder(filepath.Join(base, "root.tblk")); err == nil || key(t, err) != "api.err.import_package_root" {
		t.Fatalf("a linked root: %v", err)
	}
}

// A package's references stay inside it: a file outside is missing even
// when it is right there, and a file Kongtrol may not open says so.
func TestFolderReferencesStayInsideThePackage(t *testing.T) {
	base := t.TempDir()
	pkg := filepath.Join(base, "work.tblk")
	write(t, filepath.Join(base, "ca.crt"), caPEM)
	write(t, filepath.Join(pkg, "outside.ovpn"), "client\ndev tun\nremote a 1194\nca ../ca.crt\n")
	write(t, filepath.Join(pkg, "absolute.ovpn"), "client\ndev tun\nremote b 1194\nca "+filepath.Join(base, "ca.crt")+"\n")
	mkdir(t, filepath.Join(pkg, "looks-like-a-file"))
	write(t, filepath.Join(pkg, "folder.ovpn"), "client\ndev tun\nremote c 1194\nca looks-like-a-file\n")
	write(t, filepath.Join(pkg, "big.crt"), strings.Repeat("A", MaxReferenceSize+1))
	write(t, filepath.Join(pkg, "big.ovpn"), "client\ndev tun\nremote d 1194\nca big.crt\n")
	write(t, filepath.Join(pkg, "gone.ovpn"), "client\ndev tun\nremote e 1194\nca missing.crt\n")
	write(t, filepath.Join(pkg, "huge.ovpn"), "#"+strings.Repeat("x", MaxSize))
	write(t, filepath.Join(pkg, "hook.ovpn"), "client\ndev tun\nremote g 1194\nup /bin/sh\n")
	write(t, filepath.Join(pkg, "fine.ovpn"), ovpnWithCA)
	write(t, filepath.Join(pkg, "ca.crt"), caPEM)
	container, err := OpenFolder(pkg)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{
		"outside.ovpn":  "api.err.import_missing_files",
		"absolute.ovpn": "api.err.import_missing_files",
		"folder.ovpn":   "api.err.import_ref_unreadable",
		"big.ovpn":      "api.err.import_ref_too_big",
		"gone.ovpn":     "api.err.import_missing_files",
		"huge.ovpn":     "api.err.import_too_big",
		"hook.ovpn":     "api.err.import_directive",
	}
	items, err := CheckBatch(context.Background(), t.TempDir(), container, candidateIDs(container), nil)
	if err != nil || len(items) != len(want)+1 {
		t.Fatalf("items=%+v err=%v", items, err)
	}
	for _, item := range items {
		if item.Path == "fine.ovpn" {
			if !item.OK || len(item.Included) != 1 {
				t.Fatalf("fine: %+v", item)
			}
			continue
		}
		if key, ok := want[item.Path]; !ok || item.OK || item.ErrorKey != key {
			t.Errorf("%s: %+v (want %s)", item.Path, item, key)
		}
	}
	// Nothing of that is stored, and the one good file is only stored alone.
	dir := t.TempDir()
	if items, err := ImportBatch(context.Background(), dir, container, candidateIDs(container), nil, false); !errors.Is(err, ErrBatchValidation) || !dirEmpty(t, dir) {
		t.Fatalf("refused batch was written: %+v %v", items, err)
	}
}

// A .visc is exactly one root config.conf (ADR-0152): its references resolve
// from the bundle root, by exact name or by letter case, and nothing else in
// the bundle matters beyond the note.
func TestOpenFolderFilesViscosityBundle(t *testing.T) {
	icon := make([]byte, MaxSize+1)
	files := []ContainerFile{
		{Path: "office.visc/config.conf", Content: []byte("client\ndev tun\nremote office 1194\nca certs/ca.crt\nauth-user-pass\n")},
		{Path: "office.visc/certs/ca.crt", Content: []byte(caPEM)},
		{Path: "office.visc/config.conf.backup", Content: []byte("old")},
		{Path: "office.visc/#viscosity preferences", Content: []byte("ignore")},
		{Path: "office.visc/start.sh", Content: []byte("exit 1")},
		{Path: "office.visc/icon.png", Content: icon}, // unreferenced, and over a configuration's ceiling
	}
	container, err := OpenFolderFiles("office.visc", files)
	if err != nil || !container.Note() || len(container.Candidates()) != 1 || container.Candidates()[0].Name != "office" {
		t.Fatalf("visc: %+v %v", container, err)
	}
	items, err := CheckBatch(context.Background(), t.TempDir(), container, nil, nil)
	if err != nil || !allOK(items) || !items[0].NeedsCredentials || len(items[0].Included) != 1 {
		t.Fatalf("items=%+v err=%v", items, err)
	}
	dir := t.TempDir()
	if items, err := ImportBatch(context.Background(), dir, container, nil, nil, false); err != nil || !allOK(items) || filepath.Base(items[0].StoredPath) != "office.ovpn" {
		t.Fatalf("stored: %+v %v", items, err)
	}

	// The same certificate found by letter case.
	files[1].Path = "office.visc/CERTS/CA.CRT"
	files[0].Content = []byte("client\ndev tun\nremote office 1194\nca certs/CA.crt\n")
	container, _ = OpenFolderFiles("office.visc", files)
	if items, _ := CheckBatch(context.Background(), t.TempDir(), container, nil, nil); !allOK(items) {
		t.Fatalf("by letter case: %+v", items)
	}
	// Outside the bundle root, in either direction, is missing.
	for _, reference := range []string{"../ca.crt", "certs/../../ca.crt", "/etc/ssl/ca.crt"} {
		files[0].Content = []byte("client\ndev tun\nremote office 1194\nca " + reference + "\n")
		container, _ = OpenFolderFiles("office.visc", files)
		items, _ := CheckBatch(context.Background(), t.TempDir(), container, nil, nil)
		if len(items) != 1 || items[0].OK || items[0].ErrorKey != "api.err.import_missing_files" {
			t.Errorf("%s: %+v", reference, items)
		}
	}
}

// The browser's paths are hostile input (ADR-0151): canonical relative slash
// paths inside the package, no two alike or alike by letter case, the same
// ceilings as on disk.
func TestOpenFolderFilesRefusesHostileInput(t *testing.T) {
	good := []byte(ovpnConf)
	for _, name := range []string{
		"./a.ovpn", "../a.ovpn", "/a.ovpn", `a\b.ovpn`, "a//b.ovpn", "a/./b.ovpn", "a/../b.ovpn",
		`C:\a.ovpn`, "C:/a.ovpn", "a\x00b.ovpn", "a/..", "a\xffb.ovpn", strings.Repeat("d/", MaxContainerDepth) + "a.ovpn",
	} {
		if _, err := OpenFolderFiles("pkg.tblk", []ContainerFile{{Path: name, Content: good}}); err == nil || key(t, err) != "api.err.import_package_path" {
			t.Errorf("%q: %v", name, err)
		}
	}
	for _, pair := range [][2]string{{"a.ovpn", "a.ovpn"}, {"a.ovpn", "A.OVPN"}, {"x/a.ovpn", "X/a.ovpn"}, {"pkg.tblk/a.ovpn", "a.ovpn"}} {
		_, err := OpenFolderFiles("pkg.tblk", []ContainerFile{{Path: pair[0], Content: good}, {Path: pair[1], Content: good}})
		if err == nil || key(t, err) != "api.err.import_archive_duplicate" {
			t.Errorf("%q / %q: %v", pair[0], pair[1], err)
		}
	}
	for name, want := range map[string]string{"": "api.err.import_package_root", "notes.zip": "api.err.import_package_root", "bundle.visz": "api.err.import_visz", "pkg.tblk": "api.err.import_container_empty"} {
		if _, err := OpenFolderFiles(name, []ContainerFile{{Path: "Info.plist", Content: []byte("x")}}); err == nil || key(t, err) != want {
			t.Errorf("%q: %v", name, err)
		}
	}

	crowded := make([]ContainerFile, 0, MaxPackageEntries+1)
	for i := 0; i <= MaxPackageEntries; i++ {
		crowded = append(crowded, ContainerFile{Path: fmt.Sprintf("f%04d.dat", i)})
	}
	if _, err := OpenFolderFiles("pkg.tblk", crowded); err == nil || key(t, err) != "api.err.import_package_entries" {
		t.Fatalf("entries: %v", err)
	}
	many := make([]ContainerFile, 0, MaxPackageCandidates+1)
	for i := 0; i <= MaxPackageCandidates; i++ {
		many = append(many, ContainerFile{Path: fmt.Sprintf("c%02d.ovpn", i), Content: good})
	}
	if _, err := OpenFolderFiles("pkg.tblk", many); err == nil || key(t, err) != "api.err.import_package_candidates" {
		t.Fatalf("candidates: %v", err)
	}

	// One nested level is distributed Tunnelblick, two are refused.
	if _, err := OpenFolderFiles("top.tblk", []ContainerFile{{Path: "top.tblk/inner.tblk/deep.tblk/a.ovpn", Content: good}}); err == nil || key(t, err) != "api.err.import_tblk_nested" {
		t.Fatalf("nested twice: %v", err)
	}
	container, err := OpenFolderFiles("top.tblk", []ContainerFile{{Path: "top.tblk/one.ovpn", Content: good}, {Path: "top.tblk/inner.tblk/two.ovpn", Content: good}})
	if err != nil || len(container.Candidates()) != 2 {
		t.Fatalf("nested once: %+v %v", container, err)
	}
	// A folder chosen with webkitdirectory names the picked folder first,
	// in any letter case.
	container, err = OpenFolderFiles("PKG.tblk", []ContainerFile{{Path: "pkg.tblk/a.ovpn", Content: good}})
	if err != nil || len(container.Candidates()) != 1 || container.Candidates()[0].Path != "a.ovpn" {
		t.Fatalf("webkitdirectory: %+v %v", container, err)
	}
}

// Two configurations with one file name are told apart by the folder they
// are in (ADR-0151).
func TestSuggestedNamesFollowThePath(t *testing.T) {
	container, err := OpenZIP(zipFixture(t, map[string]string{
		"udp/server.conf": wgConf, "tcp/server.conf": wgConf, "alone.conf": wgConf,
		"one/a.ovpn": ovpnConf, "two/a.ovpn": ovpnConf, "three/a.ovpn": ovpnConf,
		"isp/us 1.conf": wgConf,
	}))
	if err != nil {
		t.Fatal(err)
	}
	names := map[string]string{}
	for _, candidate := range container.Candidates() {
		names[candidate.Path] = candidate.Name
	}
	want := map[string]string{
		"udp/server.conf": "udp-server", "tcp/server.conf": "tcp-server", "alone.conf": "alone",
		"one/a.ovpn": "one-a", "two/a.ovpn": "two-a", "three/a.ovpn": "three-a", "isp/us 1.conf": "us-1",
	}
	for p, name := range want {
		if names[p] != name {
			t.Errorf("%s: suggested %q, want %q", p, names[p], name)
		}
	}
}
