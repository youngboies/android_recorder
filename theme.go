package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
)

const (
	themeLight      = "light"
	themeDark       = "dark"
	themeLabelLight = "浅色"
	themeLabelDark  = "深色"
)

func themeNameFromLabel(label string) string {
	if label == themeLabelDark {
		return themeDark
	}
	return themeLight
}

func themeLabelFromName(name string) string {
	if name == themeDark {
		return themeLabelDark
	}
	return themeLabelLight
}

// savedThemeName returns the stored theme, or picks the matching built-in
// light/dark theme from the system preference on first launch.
func savedThemeName(prefs fyne.Preferences) string {
	name := prefs.StringWithFallback(prefTheme, "")
	if name == themeLight || name == themeDark {
		return name
	}
	if fyne.CurrentApp().Settings().ThemeVariant() == theme.VariantDark {
		return themeDark
	}
	return themeLight
}

// applyTheme selects one of Fyne's two built-in palettes. These fixed themes
// intentionally ignore the system variant so the user's choice wins.
func applyTheme(name string) {
	if name == themeDark {
		fyne.CurrentApp().Settings().SetTheme(theme.DarkTheme())
	} else {
		fyne.CurrentApp().Settings().SetTheme(theme.LightTheme())
	}
	updateDrawerTheme()
}
