package main

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"portproxy/locales"
)

func (a *app) groupModal(d *design) {
	f := &a.group
	ui.Dialog(a.groupOpen, func(panel ui.Element) {
		name := ui.NewSignal(f.name)
		title, action := locales.NewGroup(), locales.Create()
		if f.rename {
			title, action = locales.RenameGroup(), locales.Rename()
		}
		ui.Column().Style(s.Width(360), s.Gap(16)).Children(func() {
			ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
				ui.Box().
					Style(
						s.Width(34),
						s.Height(34),
						s.Radius(10),
						s.Background(d.accent.Alpha(0.12)),
						s.Align(s.Center),
						s.Justify(s.Center),
						s.NoShrink(true),
					).
					Children(func() {
						ui.Icon(icoFolder).Style(s.FontSize(18), s.TextColor(d.accent))
					})
				ui.Text(title).Style(s.FontSize(16), s.FontWeight(600), s.SingleLine(true))
			})
			ui.Divider()
			ui.Text(locales.GroupNameLabel()).
				Style(s.FontSize(11.5), s.FontWeight(600), s.TextColor(d.muted), s.SingleLine(true))
			ui.TextInput(name).
				Placeholder(locales.GroupNamePlaceholder()).
				OnChange(func() { f.name = name.Get() }).
				Label(locales.GroupNameLabel()).
				AutoFocus().
				Style(s.Width(s.Fill))
			ui.Show(func() bool { return a.groupError.Get() != "" }, func() {
				ui.Row().
					Style(
						s.Gap(8),
						s.Padding(9, 11),
						s.Radius(8),
						s.Background(d.dangerBg),
						s.Align(s.Center),
					).
					Children(func() {
						ui.Icon(icoAlert).Style(s.FontSize(14), s.TextColor(d.danger))
						ui.Text(a.groupError).
							Style(
								s.FontSize(11.5),
								s.TextColor(d.danger),
								s.SingleLine(true),
								s.Shrink(1),
							)
					})
			})
			ui.Row().Style(s.Gap(8), s.Justify(s.End)).Children(func() {
				ui.Button(locales.Cancel()).OnClick(func() {
					a.later(func() { f.open, f.err = false, "" })
				})
				ui.PrimaryButton(action).OnClick(func() {
					a.later(a.applyGroupForm)
				})
			})
		})
	})
}

func (a *app) confirmGroupModal(d *design) {
	ui.Dialog(a.confirmGroupOpen, func(panel ui.Element) {
		ui.Column().Style(s.Width(360), s.Gap(16)).Children(func() {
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
				ui.Text(locales.ConfirmDeleteGroupTitle()).
					Style(s.FontSize(16), s.FontWeight(600), s.SingleLine(true))
			})
			ui.Divider()
			ui.Text(locales.ConfirmDeleteGroupBody(a.confirmName)).
				Style(s.FontSize(12.5), s.TextColor(d.text), s.LineHeight(1.55), s.MaxLines(3))
			ui.Row().Style(s.Gap(8), s.Justify(s.End)).Children(func() {
				ui.Button(locales.Cancel()).OnClick(func() {
					a.later(func() { a.confirmOpen = false })
				})
				del := ui.PrimaryButton(locales.DeleteGroupButton()).
					Style(s.Background(d.danger), s.TextColor(d.statText))
				del.OnClick(func() {
					name := a.confirmName
					a.later(func() { a.deleteGroup(name) })
				})
			})
		})
	})
}
