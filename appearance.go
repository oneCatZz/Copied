package main

import (
	"copied/locales"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

const (
	themeLight = "light"
	themeDark  = "dark"
)

// themeSetting is a saved theme the app knows; anything else follows the
// system.
func themeSetting(theme string) string {
	switch theme {
	case themeLight, themeDark:
		return theme
	default:
		return ""
	}
}

// themeSource is the appearance the app asks of the system for a setting.
func themeSource(theme string) mygo.ThemeSource {
	switch themeSetting(theme) {
	case themeLight:
		return mygo.ThemeLight
	case themeDark:
		return mygo.ThemeDark
	}
	return mygo.ThemeSystem
}

// configureTheme applies the saved theme as the app starts. The whole app
// takes it, the panel's material, the tray menu and their colors, which
// follow whether the appearance is dark.
func (a *app) configureTheme() {
	a.settings.Theme = themeSetting(a.settings.Theme)
	mygo.Theme.SetSource(themeSource(a.settings.Theme))
}

func (a *app) changeTheme(theme string) {
	a.settings.Theme = themeSetting(theme)
	mygo.Theme.SetSource(themeSource(a.settings.Theme))
	a.saveSettings()
}

func (a *app) themeOptions(c *ui.Context) {
	tx := locales.In(c.Locale())
	settingChoices(c, "theme", tx.Theme(), &a.settings.Theme, []settingChoice{
		{"", tx.FollowSystem()}, {themeLight, tx.LightTheme()}, {themeDark, tx.DarkTheme()},
	}, a.changeTheme)
}
