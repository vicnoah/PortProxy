package main

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"portproxy/locales"
)

func (a *app) batchModal(d *design) {
	f := &a.batch
	ui.Dialog(a.batchOpen, func(panel ui.Element) {
		listenOn := ui.NewSignal(f.listenOn)
		listenPort := ui.NewSignal(f.listenPort)
		connectTo := ui.NewSignal(f.connectTo)
		connectPort := ui.NewSignal(f.connectPort)
		typ := ui.NewSignal(f.typ)
		comment := ui.NewSignal(f.comment)
		listenOnEnabled := ui.NewSignal(f.listenOnEnabled)
		listenPortEnabled := ui.NewSignal(f.listenPortEnabled)
		connectToEnabled := ui.NewSignal(f.connectToEnabled)
		connectPortEnabled := ui.NewSignal(f.connectPortEnabled)
		typeEnabled := ui.NewSignal(f.typeEnabled)
		commentEnabled := ui.NewSignal(f.commentEnabled)
		target := locales.BatchTargetFiltered(len(f.ids))
		if len(a.selection.PeekKeys()) > 0 {
			target = locales.BatchTargetSelected(len(f.ids))
		}

		field := func(
			label string,
			enabled *ui.Signal[bool],
			buildInput func() ui.Element,
			changed func(),
		) {
			ui.Row().Style(s.Gap(10), s.Align(s.Center)).Children(func() {
				ui.Switch(enabled, "").Label(label).OnChange(changed)
				ui.Dynamic(func() {
					buildInput().Style(s.Grow(1), s.MinWidth(0)).Disabled(!enabled.Get())
				})
			})
		}

		ui.Column().Style(s.Width(520), s.Gap(14)).Children(func() {
			ui.Row().Style(s.Gap(11), s.Align(s.Center)).Children(func() {
				ui.Box().
					Style(
						s.Width(34), s.Height(34), s.Radius(10),
						s.Background(d.accent.Alpha(0.12)), s.Align(s.Center),
						s.Justify(s.Center), s.NoShrink(true),
					).
					Children(func() {
						ui.Icon(icoEdit).Style(s.FontSize(17), s.TextColor(d.accent))
					})
				ui.Column().Style(s.Gap(2)).Children(func() {
					ui.Text(locales.BatchEditTitle()).
						Style(s.FontSize(16), s.FontWeight(600), s.SingleLine(true))
					ui.Text(locales.BatchEditSub()).
						Style(s.FontSize(11.5), s.TextColor(d.muted), s.SingleLine(true))
				})
			})
			ui.Divider()
			ui.Text(target).
				Style(s.FontSize(12), s.FontWeight(600), s.TextColor(d.accent), s.SingleLine(true))
			field(locales.ListenOn(), listenOnEnabled, func() ui.Element {
				return ui.TextInput(listenOn).
					Placeholder(locales.PlaceholderListenOn()).Label(locales.ListenOn()).
					OnChange(func() { f.listenOn = listenOn.Get() })
			}, func() { f.listenOnEnabled = listenOnEnabled.Get() })
			field(locales.ListenPort(), listenPortEnabled, func() ui.Element {
				return ui.TextInput(listenPort).
					Placeholder(locales.PlaceholderListenPort()).Label(locales.ListenPort()).
					OnChange(func() { f.listenPort = listenPort.Get() })
			}, func() { f.listenPortEnabled = listenPortEnabled.Get() })
			field(locales.ConnectTo(), connectToEnabled, func() ui.Element {
				return ui.TextInput(connectTo).
					Placeholder(locales.PlaceholderConnectTo()).Label(locales.ConnectTo()).
					OnChange(func() { f.connectTo = connectTo.Get() })
			}, func() { f.connectToEnabled = connectToEnabled.Get() })
			field(locales.ConnectPort(), connectPortEnabled, func() ui.Element {
				return ui.TextInput(connectPort).
					Placeholder(locales.PlaceholderConnectPort()).Label(locales.ConnectPort()).
					OnChange(func() { f.connectPort = connectPort.Get() })
			}, func() { f.connectPortEnabled = connectPortEnabled.Get() })
			field(locales.TypeLabel(), typeEnabled, func() ui.Element {
				return ui.Select(typ, typeOptions()).Label(locales.TypeLabel()).
					OnChange(func() { f.typ = typ.Get() })
			}, func() { f.typeEnabled = typeEnabled.Get() })
			field(locales.Comment(), commentEnabled, func() ui.Element {
				return ui.TextInput(comment).
					Placeholder(locales.PlaceholderComment()).Label(locales.Comment()).
					OnChange(func() { f.comment = comment.Get() })
			}, func() { f.commentEnabled = commentEnabled.Get() })

			ui.Show(func() bool { return a.batchError.Get() != "" }, func() {
				ui.Row().
					Style(
						s.Gap(8), s.Padding(9, 11), s.Radius(8),
						s.Background(d.dangerBg), s.Align(s.Center),
					).
					Children(func() {
						ui.Icon(icoAlert).Style(s.FontSize(14), s.TextColor(d.danger))
						ui.Text(a.batchError).
							Style(s.FontSize(11.5), s.TextColor(d.danger),
								s.SingleLine(true), s.Shrink(1))
					})
			})
			ui.Row().Style(s.Gap(8), s.Justify(s.End)).Children(func() {
				ui.Button(locales.Cancel()).OnClick(func() {
					a.later(func() { a.batch = batchEditForm{} })
				})
				ui.PrimaryButton(locales.BatchApply()).OnClick(func() {
					a.later(a.applyBatchEdit)
				})
			})
		})
	})
}
