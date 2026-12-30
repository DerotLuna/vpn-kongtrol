package profileimport

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func zipFixture(t *testing.T, files map[string]string) []byte {
	t.Helper()
	var out bytes.Buffer
	writer := zip.NewWriter(&out)
	for name, content := range files {
		entry, err := writer.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := entry.Write([]byte(content)); err != nil {
			t.Fatal(err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

func TestOpenZIPListsWithoutInflating(t *testing.T) {
	container, err := OpenZIP(zipFixture(t, map[string]string{"udp/a.ovpn": "client\nremote a 1194\n", "wg/b.conf": wgConf, "README": "ignore"}))
	if err != nil {
		t.Fatal(err)
	}
	candidates := container.Candidates()
	if len(candidates) != 2 || candidates[0].ID == candidates[0].Path || candidates[0].Type != "openvpn" {
		t.Fatalf("candidates = %+v", candidates)
	}
	if got := container.Search("WG/"); len(got) != 1 || got[0].Path != "wg/b.conf" {
		t.Fatalf("search = %+v", got)
	}
}

func TestOpenZIPRefusesHostilePathsAndDuplicates(t *testing.T) {
	for _, name := range []string{"../x.ovpn", "/x.ovpn", `C:\\x.ovpn`, "a//x.ovpn", "a/./x.ovpn"} {
		t.Run(name, func(t *testing.T) {
			if _, err := OpenZIP(zipFixture(t, map[string]string{name: ovpnConf})); err == nil || key(t, err) != "api.err.import_archive_path" {
				t.Fatalf("%v", err)
			}
		})
	}
	var out bytes.Buffer
	writer := zip.NewWriter(&out)
	for _, name := range []string{"a.ovpn", "A.OVPN"} {
		entry, _ := writer.Create(name)
		_, _ = entry.Write([]byte(ovpnConf))
	}
	_ = writer.Close()
	if _, err := OpenZIP(out.Bytes()); err == nil || key(t, err) != "api.err.import_archive_duplicate" {
		t.Fatalf("%v", err)
	}
}

func TestZIPReferencesKeepTheirDirectory(t *testing.T) {
	container, err := OpenZIP(zipFixture(t, map[string]string{
		"one/a.ovpn": "client\ndev tun\nremote one 1194\nca ca.crt\n",
		"one/ca.crt": caPEM,
		"two/a.ovpn": "client\ndev tun\nremote two 1194\nca ca.crt\n",
		"two/ca.crt": strings.Replace(caPEM, "MIIB", "MIIC", 1),
	}))
	if err != nil {
		t.Fatal(err)
	}
	ids := []string{}
	for _, candidate := range container.Candidates() {
		ids = append(ids, candidate.ID)
	}
	dir := t.TempDir()
	items, err := ImportBatch(context.Background(), dir, container, ids, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	for _, item := range items {
		if !item.OK {
			t.Fatalf("%+v", item)
		}
		content, err := os.ReadFile(item.StoredPath)
		if err != nil {
			t.Fatal(err)
		}
		if item.Path == "one/a.ovpn" && !bytes.Contains(content, []byte("MIIB")) {
			t.Fatal("first certificate was mixed")
		}
		if item.Path == "two/a.ovpn" && !bytes.Contains(content, []byte("MIIC")) {
			t.Fatal("second certificate was mixed")
		}
	}
}

func TestImportBatchValidatesEverythingBeforeWriting(t *testing.T) {
	container, err := OpenZIP(zipFixture(t, map[string]string{"good.conf": wgConf, "bad.conf": "[Interface]\nPostUp = calc.exe\n"}))
	if err != nil {
		t.Fatal(err)
	}
	ids := []string{container.Candidates()[0].ID, container.Candidates()[1].ID}
	dir := t.TempDir()
	items, err := ImportBatch(context.Background(), dir, container, ids, nil, false)
	if !errors.Is(err, ErrBatchValidation) {
		t.Fatalf("items=%+v err=%v", items, err)
	}
	entries, readErr := os.ReadDir(dir)
	if readErr != nil || len(entries) != 0 {
		t.Fatalf("entries=%v err=%v", entries, readErr)
	}
}

func TestOpenFolderFilesViscAndTunnelblick(t *testing.T) {
	visc, err := OpenFolderFiles("office.visc", []ContainerFile{
		{Path: "office.visc/config.conf", Content: []byte("client\ndev tun\nremote office 1194\nca certs/ca.crt\n")},
		{Path: "office.visc/certs/ca.crt", Content: []byte(caPEM)},
		{Path: "office.visc/start.sh", Content: []byte("exit 1")},
	})
	if err != nil || !visc.Note() {
		t.Fatalf("visc=%+v err=%v", visc, err)
	}
	items, err := CheckBatch(context.Background(), t.TempDir(), visc, nil, nil)
	if err != nil || len(items) != 1 || !items[0].OK || items[0].Name != "office" {
		t.Fatalf("items=%+v err=%v", items, err)
	}
	tblk, err := OpenFolderFiles("collection.tblk", []ContainerFile{
		{Path: "one.ovpn", Content: []byte(ovpnConf)},
		{Path: "nested.tblk/two.conf", Content: []byte(ovpnConf)},
		{Path: "Info.plist", Content: []byte("auto-connect")},
	})
	if err != nil || len(tblk.Candidates()) != 2 || !tblk.Note() {
		t.Fatalf("tblk=%+v err=%v", tblk, err)
	}
	for _, candidate := range tblk.Candidates() {
		if candidate.Type != "openvpn" {
			t.Fatalf("candidate = %+v", candidate)
		}
	}
}

func TestOpenFolderDisk(t *testing.T) {
	root := filepath.Join(t.TempDir(), "installed.tblk")
	write(t, filepath.Join(root, "Contents", "Resources", "office.conf"), "client\ndev tun\nremote office 1194\nca ca.crt\n")
	write(t, filepath.Join(root, "Contents", "Resources", "ca.crt"), caPEM)
	write(t, filepath.Join(root, "Contents", "Info.plist"), "run-at-startup")
	container, err := OpenFolder(root)
	if err != nil {
		t.Fatal(err)
	}
	items, err := ImportBatch(context.Background(), t.TempDir(), container, nil, nil, false)
	if err != nil || len(items) != 1 || !items[0].OK {
		t.Fatalf("items=%+v err=%v", items, err)
	}
}

func TestOpenFolderFilesRejectsViscCaseCollision(t *testing.T) {
	_, err := OpenFolderFiles("office.visc", []ContainerFile{{Path: "config.conf", Content: []byte(ovpnConf)}, {Path: "Config.conf", Content: []byte(ovpnConf)}})
	if err == nil || key(t, err) != "api.err.import_archive_duplicate" {
		t.Fatalf("%v", err)
	}
}
