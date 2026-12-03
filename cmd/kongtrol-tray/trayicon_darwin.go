package main

import (
	"fyne.io/systray"

	"github.com/vpn-kongtrol/kongtrol/assets"
)

// macOS uses a regular image, not a template: both the primary face and
// the state badge retain their colors. The menu header also names the state.
// systray draws it at 16×16 pt, so the 32px PNG is the @2x rendition.

const menuIconSize = 32 // drawn at 16 pt by systray

func menuIconBytes(png []byte) []byte { return png }

func applyTrayIcon(badge assets.TrayBadge) error {
	png, err := assets.TrayPNG(32, badge)
	if err != nil {
		return err
	}
	systray.SetIcon(png)
	return nil
}
