package main

import (
	"fyne.io/systray"

	"github.com/vpn-kongtrol/kongtrol/assets"
)

// Windows: the tray (notification area) loads icons with
// LoadImage(IMAGE_ICON) from a file, so icons are .ico. The primary logo
// keeps its colors on both taskbar themes.

// menuIconSize: systray converts menu icons to a SM_CXSMICON bitmap; it
// loads the .ico at the default (large) size first, so 32px scales down.
const menuIconSize = 32

func menuIconBytes(png []byte) []byte { return assets.MenuIconICO(png, menuIconSize) }

func applyTrayIcon(badge assets.TrayBadge) error {
	ico, err := assets.TrayICO(badge)
	if err != nil {
		return err
	}
	systray.SetIcon(ico)
	return nil
}
