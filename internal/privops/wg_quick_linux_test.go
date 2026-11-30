//go:build linux

package privops

import (
	"os"
	"path/filepath"
	"testing"
)

func TestStageWGQuickConfig(t *testing.T) {
	root := t.TempDir()
	source := filepath.Join(root, "profile.conf")
	if err := os.WriteFile(source, []byte(adoptConf), 0o600); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(root, "wireguard")
	path, cleanup, err := stageWGQuickConfig(dir, source, uint32(os.Geteuid()))
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup()
	data, err := os.ReadFile(path)
	if err != nil || string(data) != adoptConf {
		t.Fatalf("staged config: err=%v", err)
	}
	info, err := os.Stat(path)
	if err != nil || info.Mode().Perm() != 0o600 || filepath.Base(path) != "profile.conf" {
		t.Fatalf("staged file: info=%v err=%v", info, err)
	}
	parent := filepath.Dir(path)
	info, err = os.Stat(parent)
	if err != nil || info.Mode().Perm() != 0o700 {
		t.Fatalf("staging directory: info=%v err=%v", info, err)
	}
	cleanup()
	if _, err := os.Stat(parent); !os.IsNotExist(err) {
		t.Fatalf("staging directory remains: %v", err)
	}
	if _, err := os.Stat(source); err != nil {
		t.Fatalf("source was changed: %v", err)
	}
}

func TestStageWGQuickConfigRejectsUnsafeDirectory(t *testing.T) {
	root := t.TempDir()
	source := filepath.Join(root, "profile.conf")
	if err := os.WriteFile(source, []byte(adoptConf), 0o600); err != nil {
		t.Fatal(err)
	}
	unsafeDir := filepath.Join(root, "unsafe")
	if err := os.Mkdir(unsafeDir, 0o777); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(unsafeDir, 0o777); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(root, "link")
	if err := os.Symlink(root, link); err != nil {
		t.Fatal(err)
	}
	for _, dir := range []string{unsafeDir, link} {
		if _, _, err := stageWGQuickConfig(dir, source, uint32(os.Geteuid())); err == nil {
			t.Errorf("accepted unsafe directory %s", dir)
		}
	}
}
