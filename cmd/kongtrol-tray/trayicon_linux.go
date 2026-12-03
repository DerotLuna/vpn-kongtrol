package main

import (
	"fyne.io/systray"

	"github.com/vpn-kongtrol/kongtrol/assets"
)

// Linux: systray publishes a StatusNotifierItem IconPixmap (it decodes
// PNG; .ico is not decodable there) and menu icons as dbusmenu
// "icon-data" PNG. The primary logo keeps its colors; the badge carries state.

const menuIconSize = 16

func menuIconBytes(png []byte) []byte { return png }

func applyTrayIcon(badge assets.TrayBadge) error {
	png, err := assets.TrayPNG(32, badge)
	if err != nil {
		return err
	}
	systray.SetIcon(png)
	return nil
}
