package main

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
)

// The palette comes from the logo: a red-to-blue sweep on black.
var (
	black = color.NRGBA{A: 0xFF}
	ash   = color.NRGBA{R: 0x10, G: 0x13, B: 0x18, A: 0xFF}
	coal  = color.NRGBA{R: 0x1C, G: 0x20, B: 0x28, A: 0xFF}
	steel = color.NRGBA{R: 0x9A, G: 0xA7, B: 0xB8, A: 0xFF}
	chalk = color.NRGBA{R: 0xF2, G: 0xF4, B: 0xF7, A: 0xFF}
	blue  = color.NRGBA{R: 0x12, G: 0x72, B: 0xB4, A: 0xFF}
	plum  = color.NRGBA{R: 0x7A, G: 0x45, B: 0x62, A: 0xFF} // halfway through the sweep
	red   = color.NRGBA{R: 0xD0, G: 0x2C, B: 0x18, A: 0xFF}
)

type spankTheme struct{ fyne.Theme }

func newTheme() fyne.Theme { return spankTheme{theme.DefaultTheme()} }

func (t spankTheme) Color(n fyne.ThemeColorName, _ fyne.ThemeVariant) color.Color {
	switch n {
	case theme.ColorNameBackground:
		return black
	case theme.ColorNameButton, theme.ColorNameInputBackground, theme.ColorNameOverlayBackground:
		return coal
	case theme.ColorNameForeground, theme.ColorNameForegroundOnPrimary, theme.ColorNameForegroundOnError,
		theme.ColorNameForegroundOnWarning:
		return chalk
	case theme.ColorNameDisabled: // also used for low-importance text
		return steel
	case theme.ColorNamePrimary:
		return blue
	case theme.ColorNameWarning:
		return plum
	case theme.ColorNameError:
		return red
	}
	// The logo needs a black window, so stay dark whatever Windows is set to.
	return t.Theme.Color(n, theme.VariantDark)
}
