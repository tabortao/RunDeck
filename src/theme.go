package main

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Appearance names how RunDeck picks its colors.
const (
	appearanceSystem = "system"
	appearanceLight  = "light"
	appearanceDark   = "dark"
)

func appearanceName(mode string) string {
	switch mode {
	case appearanceLight:
		return "浅色"
	case appearanceDark:
		return "深色"
	}
	return "跟随系统"
}

func appearanceIndex(mode string) int {
	switch mode {
	case appearanceLight:
		return 1
	case appearanceDark:
		return 2
	}
	return 0
}

func appearanceFromIndex(i int) string {
	switch i {
	case 1:
		return appearanceLight
	case 2:
		return appearanceDark
	}
	return appearanceSystem
}

// rundeckThemes is RunDeck's own look: a quiet, sheet-like window with an
// indigo accent, in a light and a dark version. Selection and accent are
// set explicitly so a chosen row is always readable.
func rundeckThemes() (*ui.Theme, *ui.Theme) {
	light := ui.LightTheme()
	light.Background = s.Hex("#f2f2f5")
	light.Surface = s.Hex("#ffffff")
	light.SurfaceHover = s.Hex("#f2f2f6")
	light.SurfacePressed = s.Hex("#e8e8ee")
	light.Border = s.Hex("#e2e2e8")
	light.Text = s.Hex("#17171b")
	light.TextMuted = s.Hex("#71717a")
	light.Accent = s.Hex("#4f46e5")
	light.AccentHover = s.Hex("#4338ca")
	light.AccentPressed = s.Hex("#3730a3")
	light.AccentText = s.Hex("#ffffff")
	light.InactiveAccent = s.Hex("#a1a1aa")
	light.Selection = s.RGBA(79, 70, 229, 0.22)
	light.Focus = s.RGBA(79, 70, 229, 0.55)
	light.BorderStrong = s.Hex("#c8c8d0")
	light.Radius = 8

	dark := ui.DarkTheme()
	dark.Background = s.Hex("#17171b")
	dark.Surface = s.Hex("#212126")
	dark.SurfaceHover = s.Hex("#2b2b31")
	dark.SurfacePressed = s.Hex("#34343b")
	dark.Border = s.Hex("#33333a")
	dark.Text = s.Hex("#f2f2f5")
	dark.TextMuted = s.Hex("#9d9da7")
	dark.Accent = s.Hex("#6366f1")
	dark.AccentHover = s.Hex("#818cf8")
	dark.AccentPressed = s.Hex("#4f46e5")
	dark.AccentText = s.Hex("#ffffff")
	dark.InactiveAccent = s.Hex("#6b6b74")
	dark.Selection = s.RGBA(99, 102, 241, 0.35)
	dark.Focus = s.RGBA(129, 140, 248, 0.6)
	dark.BorderStrong = s.Hex("#52525b")
	dark.Radius = 8
	dark.Scrollbar = s.RGBA(255, 255, 255, 0.28)
	return light, dark
}

// applyTheme installs the theme the settings ask for.
func applyTheme(c *ui.Context, mode string) {
	light, dark := rundeckThemes()
	switch mode {
	case appearanceLight:
		c.SetTheme(light)
	case appearanceDark:
		c.SetTheme(dark)
	default:
		c.SetThemes(light, dark)
	}
}
