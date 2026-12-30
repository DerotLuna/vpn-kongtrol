package main

import (
	"archive/zip"
	"bytes"
	"context"
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/makiuchi-d/gozxing"
	"github.com/makiuchi-d/gozxing/qrcode"
	"github.com/spf13/cobra"
	"github.com/vpn-kongtrol/kongtrol/internal/profileimport"
)

// `kongtrol profile import` with a provider ZIP, a Tunnelblick .tblk, a
// Viscosity .visc and a QR image (ADR-0150 to ADR-0153): the same checks
// and the same storage as the dashboard, from the terminal.

const (
	cliWG   = "[Interface]\nPrivateKey = aaaa\nAddress = 10.0.0.2/32\n\n[Peer]\nPublicKey = bbbb\nAllowedIPs = 10.0.0.0/24\nEndpoint = vpn.example.com:51820\n"
	cliHook = "[Interface]\nPrivateKey = aaaa\nAddress = 10.0.0.2/32\nPostUp = calc.exe\n\n[Peer]\nPublicKey = bbbb\nAllowedIPs = 10.0.0.0/24\n"
	cliCA   = "-----BEGIN CERTIFICATE-----\nMIIB\n-----END CERTIFICATE-----\n"
)

// resetImportFlags leaves the import flags as the command starts and puts
// back what they were when the test ends. Starting from a known state
// matters: tests never depend on what an earlier one left behind.
func resetImportFlags(t *testing.T) {
	t.Helper()
	list, search, picked := profileImportList, profileImportSearch, profileImportSelect
	name, overwrite, check, asJSON := profileImportName, profileImportOverwrite, profileImportCheck, outputJSON
	t.Cleanup(func() {
		profileImportList, profileImportSearch, profileImportSelect = list, search, picked
		profileImportName, profileImportOverwrite, profileImportCheck, outputJSON = name, overwrite, check, asJSON
	})
	profileImportList, profileImportSearch, profileImportSelect = false, "", nil
	profileImportName, profileImportOverwrite, profileImportCheck, outputJSON = "", false, false, false
}

// importHome is a home folder of the test's own, Spanish messages and the
// import flags as the command starts.
func importHome(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("KONGTROL_LANG", "es")
	resetImportFlags(t)
	return home
}

func configsDir(home string) string { return filepath.Join(home, ".kongtrol", "configs") }

func writeZIP(t *testing.T, files map[string]string) string {
	t.Helper()
	archive := filepath.Join(t.TempDir(), "nord.zip")
	var out bytes.Buffer
	w := zip.NewWriter(&out)
	for name, content := range files {
		entry, err := w.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := entry.Write([]byte(content)); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(archive, out.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	return archive
}

func runImport(t *testing.T, archive string) (string, error) {
	t.Helper()
	return captureStdout(t, func() error { return runContainerImport(context.Background(), archive) })
}

func storedNames(t *testing.T, home string) []string {
	t.Helper()
	entries, err := os.ReadDir(configsDir(home))
	if err != nil {
		return nil
	}
	names := []string{}
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	return names
}

// --list shows the configurations of an archive without importing any, with
// the path, the name each would get, its type and its size; --search
// filters; --json answers the panel's model.
func TestProfileImportContainerList(t *testing.T) {
	home := importHome(t)
	// Two configurations called "server.conf" in different folders are told
	// apart by where they are (ADR-0151).
	archive := writeZIP(t, map[string]string{"udp/server.conf": cliWG, "tcp/server.conf": cliWG, "README": "ignore"})
	profileImportList = true
	out, err := runImport(t, archive)
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range []string{"tcp/server.conf\ttcp-server\twireguard\t135", "udp/server.conf\tudp-server\twireguard\t135"} {
		if !strings.Contains(out, row) {
			t.Errorf("list lacks %q:\n%s", row, out)
		}
	}
	if strings.Contains(out, "README") || strings.Contains(out, "%!") || !strings.Contains(out, "--select") {
		t.Errorf("list names a non-configuration, prints a formatting error or does not say the next step:\n%s", out)
	}
	if len(storedNames(t, home)) != 0 {
		t.Fatalf("--list stored %v", storedNames(t, home))
	}

	profileImportSearch = "TCP"
	if out, err = runImport(t, archive); err != nil || !strings.Contains(out, "tcp/server.conf") || strings.Contains(out, "udp/server.conf") {
		t.Errorf("--search: %v\n%s", err, out)
	}
	profileImportSearch, outputJSON = "", true
	if out, err = runImport(t, archive); err != nil || !strings.Contains(out, `"path": "udp/server.conf"`) || !strings.Contains(out, `"name": "tcp-server"`) {
		t.Errorf("--json: %v\n%s", err, out)
	}
}

// Several configurations are never chosen for the user: the command lists
// them and says how to pick; --search leaves one to import on its own; a
// search that leaves none says so.
func TestProfileImportContainerChoosesNothingOnItsOwn(t *testing.T) {
	home := importHome(t)
	files := map[string]string{}
	for i := 0; i < 25; i++ {
		files[fmt.Sprintf("s%d.conf", i)] = cliWG
	}
	archive := writeZIP(t, files)
	_, err := runImport(t, archive)
	for _, want := range []string{"tiene 25 configuraciones", "--select <ruta>", "s0.conf\ts0\twireguard\t135", "…y 5 más", "--list"} {
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("no selection: lacks %q in %v", want, err)
		}
	}
	if shown := strings.Count(err.Error(), "wireguard\t135"); shown != 20 {
		t.Errorf("listed %d rows, want the first 20", shown)
	}
	if len(storedNames(t, home)) != 0 {
		t.Fatalf("stored %v", storedNames(t, home))
	}
	outputJSON = true
	if _, err = runImport(t, archive); err == nil || strings.Contains(err.Error(), "\n") || !strings.Contains(err.Error(), "tiene 25 configuraciones") {
		t.Errorf("--json with no selection: %v", err)
	}
	outputJSON = false

	profileImportSearch = "s1"
	if _, err = runImport(t, archive); err == nil || !strings.Contains(err.Error(), "tiene 11 configuraciones") {
		t.Errorf("a search that leaves several: %v", err)
	}
	profileImportSearch = "s24"
	if out, err := runImport(t, archive); err != nil || len(storedNames(t, home)) != 1 || !strings.Contains(out, "s24.conf") {
		t.Errorf("a search that leaves one imports it: %v (%v)\n%s", err, storedNames(t, home), out)
	}
	profileImportSearch = "nothing-here"
	if _, err = runImport(t, archive); err == nil || !strings.Contains(err.Error(), "nothing-here") || !strings.Contains(err.Error(), "quita --search") {
		t.Errorf("a search that leaves none: %v", err)
	}
}

// --check reviews a selection and writes nothing; --name goes with one; a
// selection is a path or an id; what is imported lands where the dashboard
// puts it and is not replaced without --overwrite.
func TestProfileImportContainerSelectCheckAndImport(t *testing.T) {
	home := importHome(t)
	archive := writeZIP(t, map[string]string{"a.conf": cliWG, "b.conf": cliWG})

	profileImportCheck, profileImportSelect = true, []string{"a.conf"}
	out, err := runImport(t, archive)
	if err != nil || !strings.Contains(out, "a.conf") || len(storedNames(t, home)) != 0 {
		t.Fatalf("--check: %v\n%s", err, out)
	}
	profileImportName = "casa"
	if out, err = runImport(t, archive); err != nil || !strings.Contains(out, "casa.conf") {
		t.Fatalf("--check --name: %v\n%s", err, out)
	}
	profileImportSelect = []string{"a.conf", "b.conf"}
	if _, err = runImport(t, archive); err == nil || !strings.Contains(err.Error(), "--name solo sirve") {
		t.Fatalf("--name with several: %v", err)
	}

	// The selection may be the candidate's id, as the panel sends it.
	profileImportCheck, profileImportName = false, ""
	container, err := profileimport.OpenPath(archive)
	if err != nil {
		t.Fatal(err)
	}
	profileImportSelect = []string{container.Candidates()[0].ID}
	if out, err = runImport(t, archive); err != nil || len(storedNames(t, home)) != 1 {
		t.Fatalf("import by id: %v\n%s", err, out)
	}
	// Taken names refuse the whole save: the new one is not stored either,
	// and the command fails.
	profileImportSelect = []string{"a.conf", "b.conf"}
	if out, err = runImport(t, archive); err == nil || !strings.Contains(err.Error(), "No se pudieron importar todos") {
		t.Fatalf("a taken name: %v\n%s", err, out)
	}
	if names := storedNames(t, home); len(names) != 1 {
		t.Fatalf("the valid one was stored next to the taken name: %v", names)
	}
	profileImportOverwrite = true
	if _, err = runImport(t, archive); err != nil || len(storedNames(t, home)) != 2 {
		t.Fatalf("--overwrite: %v (%v)", err, storedNames(t, home))
	}
}

// One bad configuration refuses the selection: nothing is stored and the
// row says why, with what to do. The container flags are for containers.
func TestProfileImportContainerRefusesTheWholeSelection(t *testing.T) {
	home := importHome(t)
	archive := writeZIP(t, map[string]string{"good.conf": cliWG, "bad.conf": cliHook})
	profileImportSelect = []string{"good.conf", "b.conf"}
	if _, err := runImport(t, archive); err == nil || !strings.Contains(err.Error(), "b.conf") {
		t.Fatalf("an unknown selection: %v", err)
	}
	profileImportSelect = []string{"good.conf", "bad.conf"}
	out, err := runImport(t, archive)
	if err == nil || !strings.Contains(out, "PostUp") || len(storedNames(t, home)) != 0 {
		t.Fatalf("import: %v\n%s", err, out)
	}
	profileImportCheck = true
	if out, err = runImport(t, archive); err == nil || !strings.Contains(out, "PostUp") || len(storedNames(t, home)) != 0 {
		t.Fatalf("--check: %v\n%s", err, out)
	}

	plain := filepath.Join(t.TempDir(), "plain.conf")
	if err := os.WriteFile(plain, []byte(cliWG), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { profileImportExtra = nil })
	if _, err := runFlags(t, profileImportCmd, map[string]string{"list": "true"}, plain); err == nil || !strings.Contains(err.Error(), "--list") {
		t.Fatalf("--list with a plain file: %v", err)
	}
}

// runFlags empties a list flag after a run instead of keeping its default
// text as one item: --select is a list flag.
func TestRunFlagsEmptiesListFlags(t *testing.T) {
	var picked []string
	cmd := &cobra.Command{Use: "probe", Args: cobra.ArbitraryArgs, RunE: func(cmd *cobra.Command, args []string) error { return nil }}
	cmd.Flags().StringArrayVar(&picked, "select", nil, "paths")
	for range 2 {
		if _, err := runFlags(t, cmd, map[string]string{"select": "a.conf"}, "x"); err != nil {
			t.Fatal(err)
		}
	}
	if len(picked) != 0 {
		t.Fatalf("the list flag kept %q", picked)
	}
	if cmd.Flags().Changed("select") {
		t.Fatal("the flag is still marked as used")
	}
}

// A Tunnelblick package and a Viscosity bundle are imported from their
// folder; a .visz is named as unsupported.
func TestProfileImportFolderPackages(t *testing.T) {
	home := importHome(t)
	base := t.TempDir()
	visc := filepath.Join(base, "office.visc")
	if err := os.MkdirAll(filepath.Join(visc, "certs"), 0o700); err != nil {
		t.Fatal(err)
	}
	write := func(path, content string) {
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write(filepath.Join(visc, "config.conf"), "client\ndev tun\nremote office 1194\nca certs/ca.crt\n")
	write(filepath.Join(visc, "certs", "ca.crt"), cliCA)
	write(filepath.Join(visc, "start.sh"), "exit 1")

	// A .visc holds one configuration: it is imported on its own.
	profileImportCheck = true
	out, err := runImport(t, visc)
	if err != nil || !strings.Contains(out, "office.ovpn") || len(storedNames(t, home)) != 0 {
		t.Fatalf("a .visc --check: %v\n%s", err, out)
	}
	profileImportCheck = false
	if out, err = runImport(t, visc); err != nil || len(storedNames(t, home)) != 1 {
		t.Fatalf("a .visc: %v\n%s", err, out)
	}
	stored, err := os.ReadFile(filepath.Join(configsDir(home), "office.ovpn"))
	if err != nil || !bytes.Contains(stored, []byte("MIIB")) {
		t.Fatalf("the bundle's certificate was not put inside: %q %v", stored, err)
	}

	// A .tblk with several needs the selection.
	tblk := filepath.Join(base, "work.tblk")
	if err := os.MkdirAll(tblk, 0o700); err != nil {
		t.Fatal(err)
	}
	write(filepath.Join(tblk, "one.ovpn"), "client\ndev tun\nremote one 1194\n<ca>\nx\n</ca>\n")
	write(filepath.Join(tblk, "two.conf"), "client\ndev tun\nremote two 1194\n<ca>\ny\n</ca>\n")
	if _, err = runImport(t, tblk); err == nil || !strings.Contains(err.Error(), "tiene 2 configuraciones") {
		t.Fatalf("a .tblk with several: %v", err)
	}
	profileImportList = true
	if out, err = runImport(t, tblk); err != nil || !strings.Contains(out, "one.ovpn\tone\topenvpn\t") || !strings.Contains(out, "two.conf\ttwo\topenvpn\t") {
		t.Fatalf("a .tblk --list: %v\n%s", err, out)
	}
	profileImportList = false
	profileImportSelect = []string{"two.conf"}
	if out, err = runImport(t, tblk); err != nil || len(storedNames(t, home)) != 2 {
		t.Fatalf("a .tblk selection: %v\n%s", err, out)
	}
	if b, _ := os.ReadFile(filepath.Join(configsDir(home), "two.ovpn")); !bytes.Contains(b, []byte("<ca>\ny\n</ca>")) {
		t.Fatalf("two.ovpn = %q", b)
	}

	// A .visz is not a folder and is not supported.
	visz := filepath.Join(base, "bundle.visz")
	write(visz, "not a folder")
	if _, err = runImport(t, visz); err == nil || !strings.Contains(err.Error(), ".visz") {
		t.Fatalf("a .visz: %v", err)
	}
}

func qrPicture(t *testing.T, text string) []byte {
	t.Helper()
	matrix, err := qrcode.NewQRCodeWriter().Encode(text, gozxing.BarcodeFormat_QR_CODE, 320, 320, nil)
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := png.Encode(&out, matrix); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

func writePicture(t *testing.T, name, text string) string {
	t.Helper()
	picture := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(picture, qrPicture(t, text), 0o600); err != nil {
		t.Fatal(err)
	}
	return picture
}

// A QR image is decoded on the machine and follows the single-profile path:
// --check writes nothing, the import stores the decoded configuration.
func TestProfileImportQRImage(t *testing.T) {
	home := importHome(t)
	picture := writePicture(t, "phone.png", cliWG)

	profileImportCheck = true
	out, err := captureStdout(t, func() error { return checkProfileImport(picture, "") })
	if err != nil || !strings.Contains(out, "phone.conf") || !strings.Contains(out, "WireGuard") || len(storedNames(t, home)) != 0 {
		t.Fatalf("--check: %v\n%s", err, out)
	}
	profileImportCheck = false
	res, err := runProfileImport(picture, "", false)
	if err != nil || res.Path != filepath.Join(configsDir(home), "phone.conf") || res.Type != "wireguard" {
		t.Fatalf("import: %+v %v", res, err)
	}
	if b, _ := os.ReadFile(res.Path); string(b) != cliWG {
		t.Fatalf("stored %q", b)
	}
	if res, err = runProfileImport(picture, "casa", true); err != nil || filepath.Base(res.Path) != "casa.conf" {
		t.Fatalf("--name --overwrite: %+v %v", res, err)
	}

	// A picture of something else, and one of a configuration that runs
	// commands, are refused with what to do, never with what was decoded
	// (ADR-0153).
	other := writePicture(t, "card.png", "a loyalty card 4815162342")
	if _, err = runProfileImport(other, "card", false); err == nil || !strings.Contains(err.Error(), "QR") || strings.Contains(err.Error(), "loyalty") {
		t.Fatalf("another kind of code: %v", err)
	}
	hook := writePicture(t, "hook.png", cliHook)
	if _, err = runProfileImport(hook, "hook", false); err == nil || !strings.Contains(err.Error(), "QR") || !strings.Contains(err.Error(), "sin scripts") ||
		strings.Contains(err.Error(), "calc.exe") || strings.Contains(err.Error(), "PostUp") {
		t.Fatalf("a configuration with a hook: %v", err)
	}
	if len(storedNames(t, home)) != 2 {
		t.Fatalf("a refused QR stored %v", storedNames(t, home))
	}

	// --camera opens the panel and takes no file.
	profileImportCamera = true
	t.Cleanup(func() { profileImportCamera = false })
	if err := profileImportCmd.Args(profileImportCmd, []string{"phone.png"}); err == nil {
		t.Fatal("--camera accepted a file argument")
	}
	if err := profileImportCmd.Args(profileImportCmd, nil); err != nil {
		t.Fatalf("--camera with no file: %v", err)
	}
}
