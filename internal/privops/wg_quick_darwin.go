//go:build darwin

package privops

func wgQuickConfig(confPath string) (string, func(), error) {
	return confPath, func() {}, nil
}
