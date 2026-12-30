package main

import (
	"context"
	"errors"
	"fmt"

	"github.com/vpn-kongtrol/kongtrol/internal/profileimport"
)

// runQRImageImport decodes a WireGuard QR image locally (PNG or JPEG, read
// like any file the user picked: no link, no swap, at most 10 MiB) and
// follows the single-profile path: --check writes nothing (ADR-0153).
func runQRImageImport(file, name string, overwrite bool) (profileimport.Result, error) {
	encoded, err := profileimport.ReadQRImage(file)
	if err != nil {
		return profileimport.Result{}, localizeConfigErr(err)
	}
	content, err := profileimport.DecodeQR(context.Background(), encoded)
	if err != nil {
		return profileimport.Result{}, localizeConfigErr(err)
	}
	return storeImport(file, name, "wireguard", content, overwrite, nil)
}

func openCameraImport() error {
	base := daemonAPIBase()
	spin := newSpinner(ct("cli.daemon.up.starting"))
	spin.Start()
	_, err := ensureDaemon(contextWithSignal(), base)
	spin.Stop()
	if err != nil {
		if errors.Is(err, context.Canceled) {
			return nil
		}
		return err
	}
	if err := openBrowserFn(daemonPanelURLFn(base, "/?add=file&source=qr-camera")); err != nil {
		return fmt.Errorf("%s", cf("cli.dashboard.open_failed", err))
	}
	fmt.Println(tuiInfo(ct("cli.profile.import.camera_waiting")))
	return nil
}
