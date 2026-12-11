package main

import (
	s "github.com/egoist/mygo/style"
)

// The window's shared styles. Colors come from s.Palette, so they follow
// the system's light and dark appearance without a binding.
var (
	stPage = s.Of(
		s.Width(s.Fill), s.Height(s.Fill),
		s.Background(s.Palette.Background),
	)

	// The view draws its own title bar; the window keeps its shadow,
	// rounded corners and resizing edges.
	stTitleBar = s.Of(
		s.Width(s.Fill),
		s.Height(36),
		s.Align(s.Center),
		s.Gap(8),
		s.Padding(0, 0, 0, 12),
		s.Background(s.Palette.Surface),
		s.BorderWidth(0, 0, 1, 0),
		s.BorderColor(s.Palette.Border),
	)

	stWindowButton = s.Of(
		s.Width(46), s.Height(36),
		s.Align(s.Center), s.Justify(s.Center),
		s.Hover(s.Background(s.Palette.SurfaceHover)),
		s.Pressed(s.Background(s.Palette.SurfacePressed)),
	)

	stCloseButton = s.Of(
		stWindowButton,
		s.Hover(s.Background(s.Hex("#c42b1c")), s.TextColor(s.Hex("#ffffff"))),
		s.Pressed(s.Background(s.Hex("#a52a1c")), s.TextColor(s.Hex("#ffffff"))),
	)

	stLangButton = s.Of(
		s.Height(24), s.Padding(0, 8), s.Gap(5),
		s.Align(s.Center), s.Justify(s.Center), s.Radius(6),
		s.Hover(s.Background(s.Palette.SurfaceHover)),
		s.Pressed(s.Background(s.Palette.SurfacePressed)),
	)

	stToolbar = s.Of(
		s.Width(s.Fill),
		s.Align(s.Center),
		s.Gap(8),
		s.Padding(12, 18, 12, 18),
	)

	stCard = s.Of(
		s.Background(s.Palette.Surface),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
		s.Radius(12),
	)

	stSmallButton = s.Of(s.Padding(5, 12), s.FontSize(12))
	stTinyButton  = s.Of(s.Padding(3, 8), s.FontSize(11.5))
	stMuted       = s.Of(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
	stTitle       = s.Of(s.FontSize(15), s.FontWeight(s.Bold))
	stFieldLabel  = s.Of(s.FontSize(11.5), s.TextColor(s.Palette.TextMuted))
	stDialogPanel = s.Of(s.Width(580), s.Padding(22), s.Gap(16), s.Radius(16))
	stDialogRow   = s.Of(s.Align(s.Center), s.Gap(8))
)
