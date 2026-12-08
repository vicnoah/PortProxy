package main

import (
	"github.com/egoist/mygo/plugins/updater"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"portproxy/locales"
)

func (a *app) aboutModal(d *design) {
	ui.Dialog(a.aboutOpen, func(panel ui.Element) {
		ui.Column().Style(s.Width(360), s.Gap(16)).Children(func() {
			ui.Column().Style(s.Align(s.Center), s.Justify(s.Center), s.Gap(10)).Children(func() {
				ui.Box().
					Style(
						s.Width(56),
						s.Height(56),
						s.Radius(16),
						s.Background(d.accent),
						s.Align(s.Center),
						s.Justify(s.Center),
					).
					Children(func() {
						ui.Icon(icoLogo).Style(s.FontSize(30), s.TextColor(d.accentText))
					})
				ui.Text(appTitle).Style(s.FontSize(20), s.FontWeight(600), s.SingleLine(true))
				pill("v"+appVersion(), d.accent, d.accent.Alpha(0.11))
			})

			ui.Divider()

			ui.Text(locales.AboutDesc1()).
				Style(
					s.FontSize(12.5),
					s.TextColor(d.text),
					s.TextAlign(s.Center),
					s.LineHeight(1.5),
				)
			ui.Text(locales.AboutDesc2()).
				Style(
					s.FontSize(11.5),
					s.TextColor(d.muted),
					s.TextAlign(s.Center),
					s.LineHeight(1.5),
				)

			ui.Row().Style(s.Gap(8), s.Justify(s.Center)).Children(func() {
				ui.Button(locales.CheckForUpdates()).OnClick(func() {
					updater.CheckForUpdates()
				})
				ui.Button(locales.Close()).OnClick(func() {
					a.later(func() { a.about = false })
				})
			})
		})
	})
}
