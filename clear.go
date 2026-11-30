package main

import (
	"log"

	"copied/locales"

	"github.com/egoist/mygo/ui"
)

// askClearHistory opens the dialog that asks whether to clear the history,
// which the panel's menu must not do in one click.
func (a *app) askClearHistory() {
	if a.editing() {
		a.finishEdit() // what was typed is saved before the dialog asks
	}
	a.cardMenuID, a.typeMenuOpen, a.groupMenuOpen = 0, false, false
	a.sourceMenuOpen = false
	a.clearError = ""
	a.clearOpen = true
}

// clearFromPanel clears the history the panel shows, keeping what is in a
// group, as the tray menu's Clear history does.
func (a *app) clearFromPanel() {
	if err := a.store.Clear(); err != nil {
		log.Print("clearing the history: ", err)
		a.clearError = "clearFailed"
		return
	}
	a.clearOpen, a.clearError = false, ""
	a.picked, a.pickRange = nil, nil
	a.chosen, a.scrollTo = 0, true
	a.pruneStack()
	a.reload()
	a.input.Focus()
}

// clearDialog asks whether to clear the history.
func (a *app) clearDialog(c *ui.Context) {
	t, tx := c.Theme(), locales.In(c.Locale())
	ui.DialogBase(c.Key("clear-history"), &a.clearOpen, func(backdrop, panel ui.Element) {
		width, height := c.Size()
		backdrop.Background(ui.RGBA(0, 0, 0, 0.4))
		popupSurface(c, panel).Column().Padding(18).Radius(12).Width(360).MaxWidth(width - 32).MaxHeight(height - 24).Gap(12)
		ui.Text(c, tx.ClearHistoryTitle()).FontSize(16).FontWeight(650)
		ui.Text(c, tx.ClearHistoryHint()).FontSize(12).TextColor(t.TextMuted)
		if a.clearError != "" {
			ui.Text(c, locales.Catalog.Format(c.Locale(), a.clearError, nil)).FontSize(12).TextColor(t.Danger)
		}
		ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
			if dialogButton(c, "cancel-clear", tx.Cancel(), false).Clicked() {
				a.clearOpen = false
			}
			ui.Spacer(c)
			button := dialogButton(c, "confirm-clear", tx.Clear(), true).Background(t.Danger)
			if button.Clicked() {
				a.clearFromPanel()
			}
		})
	})
	if !a.clearOpen && a.clearError != "" {
		a.clearError = "" // dismissed
	}
}
