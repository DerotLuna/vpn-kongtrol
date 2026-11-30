//go:build linux

package privops

import (
	"fmt"
	"os"
	"path/filepath"
	"syscall"
)

func wgQuickConfig(confPath string) (string, func(), error) {
	return stageWGQuickConfig("/etc/wireguard", confPath, 0)
}

// Ubuntu's AppArmor profile permits wg-quick to read only under
// /etc/wireguard; the helper's authoritative copy stays in its state dir.
func stageWGQuickConfig(dir, confPath string, owner uint32) (string, func(), error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", nil, fmt.Errorf("create WireGuard directory: %w", err)
	}
	fi, err := os.Lstat(dir)
	if err != nil {
		return "", nil, fmt.Errorf("inspect WireGuard directory: %w", err)
	}
	st, ok := fi.Sys().(*syscall.Stat_t)
	if !fi.IsDir() || !ok || st.Uid != owner || fi.Mode().Perm()&0o022 != 0 {
		return "", nil, fmt.Errorf("WireGuard directory is not safely owned: %s", dir)
	}
	data, err := os.ReadFile(confPath)
	if err != nil {
		return "", nil, fmt.Errorf("read private WireGuard config: %w", err)
	}
	defer clear(data)
	tmp, err := os.MkdirTemp(dir, ".kongtrol-")
	if err != nil {
		return "", nil, fmt.Errorf("create WireGuard staging directory: %w", err)
	}
	path := filepath.Join(tmp, filepath.Base(confPath))
	cleanup := func() {
		_ = os.Remove(path)
		_ = os.Remove(tmp)
	}
	if err := writePrivateFile(path, data); err != nil {
		cleanup()
		return "", nil, fmt.Errorf("write WireGuard staging config: %w", err)
	}
	return path, cleanup, nil
}
