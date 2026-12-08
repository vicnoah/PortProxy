package main

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"portproxy/locales"
)

func (a *app) confirmDeleteModal(d *design) {
	f := &a.deleteConfirm
	ui.Dialog(a.confirmDeleteOpen, func(panel ui.Element) {
		ui.Column().Style(s.Width(400), s.Gap(16)).Children(func() {
			ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
				ui.Box().
					Style(
						s.Width(34),
						s.Height(34),
						s.Radius(10),
						s.Background(d.dangerBg),
						s.Align(s.Center),
						s.Justify(s.Center),
						s.NoShrink(true),
					).
					Children(func() {
						ui.Icon(icoAlert).Style(s.FontSize(17), s.TextColor(d.danger))
					})
				ui.Text(locales.ConfirmDeleteTitle()).
					Style(s.FontSize(16), s.FontWeight(600), s.SingleLine(true))
			})
			ui.Divider()
			ui.Text(locales.ConfirmDeleteBody(len(f.ids))).
				Style(s.FontSize(12.5), s.TextColor(d.text), s.LineHeight(1.5), s.MaxLines(2))

			ui.Column().
				Style(s.Gap(6), s.Padding(10, 12), s.Radius(8), s.Background(d.soft)).
				Children(func() {
					shown := min(len(f.titles), 3)
					for _, title := range f.titles[:shown] {
						ui.Text(title).
							Style(
								s.Font("monospace"),
								s.FontSize(11),
								s.TextColor(d.muted),
								s.SingleLine(true),
							)
					}
					if len(f.titles) > shown {
						ui.Text(locales.MoreRules(len(f.titles)-shown)).
							Style(s.FontSize(11), s.TextColor(d.muted), s.SingleLine(true))
					}
				})

			ui.Row().Style(s.Gap(8), s.Justify(s.End)).Children(func() {
				ui.Button(locales.Cancel()).OnClick(func() {
					a.later(func() { a.deleteConfirm = deleteConfirmForm{} })
				})
				del := ui.PrimaryButton(locales.ConfirmDeleteButton()).
					Style(s.Background(d.danger), s.TextColor(d.statText))
				del.OnClick(func() {
					a.later(a.confirmDelete)
				})
			})
		})
	})
}
