package main

import (
	"bytes"
	"image/png"

	"github.com/egoist/mygo/ui"
	"rundeck/internal/icon"
)

// trayIconPNG is the notification-area icon: a template image, so Windows
// tints it for a light or dark taskbar.
func trayIconPNG(size int) []byte { return icon.PNG(size, false) }

// appIconPNG is the window and taskbar icon, in RunDeck's accent color.
func appIconPNG(size int) []byte { return icon.PNG(size, true) }

// appIconBitmap is the window icon as a bitmap the UI can draw.
func appIconBitmap(size int) *ui.Bitmap {
	img, err := png.Decode(bytes.NewReader(appIconPNG(size)))
	if err != nil {
		return nil
	}
	return ui.NewBitmap(img)
}
