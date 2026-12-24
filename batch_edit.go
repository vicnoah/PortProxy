package main

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"portproxy/locales"
)

func batchFieldLabel(field string) string {
	switch field {
	case "listenOn":
		return locales.ListenOn()
	case "listenPort":
		return locales.ListenPort()
	case "connectTo":
		return locales.ConnectTo()
	case "connectPort":
		return locales.ConnectPort()
	case "type":
		return locales.TypeLabel()
	case "comment":
		return locales.Comment()
	default:
		return locales.BatchEdit()
	}
}

func (a *app) batchModal(d *design) {
	f := &a.batch
	ui.Dialog(a.batchOpen, func(panel ui.Element) {
		listenOn := ui.NewSignal(f.listenOn)
		listenPort := ui.NewSignal(f.listenPort)
		connectTo := ui.NewSignal(f.connectTo)
		connectPort := ui.NewSignal(f.connectPort)
		typ := ui.NewSignal(f.typ)
		comment := ui.NewSignal(f.comment)
		field := f.field
		if field == "" {
			field = "listenOn"
		}
		label := batchFieldLabel(field)
		target := locales.BatchTargetFiltered(len(f.ids))
		if len(a.selection.PeekKeys()) > 0 {
			target = locales.BatchTargetSelected(len(f.ids))
		}

		ui.Column().Style(s.Width(460), s.Gap(14)).Children(func() {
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
					ui.Text(strings.Join([]string{locales.BatchEditTitle(), label}, " · ")).
						Style(s.FontSize(16), s.FontWeight(600), s.SingleLine(true))
					ui.Text(locales.BatchEditSub()).
						Style(s.FontSize(11.5), s.TextColor(d.muted), s.SingleLine(true))
				})
			})
			ui.Divider()
			ui.Text(target).
				Style(s.FontSize(12), s.FontWeight(600), s.TextColor(d.accent), s.SingleLine(true))

			switch field {
			case "listenOn":
				ui.TextInput(listenOn).
					Placeholder(locales.PlaceholderListenOn()).Label(label).
					OnChange(func() { f.listenOn = listenOn.Get() })
			case "listenPort":
				ui.TextInput(listenPort).
					Placeholder(locales.PlaceholderListenPort()).Label(label).
					OnChange(func() { f.listenPort = listenPort.Get() })
			case "connectTo":
				ui.TextInput(connectTo).
					Placeholder(locales.PlaceholderConnectTo()).Label(label).
					OnChange(func() { f.connectTo = connectTo.Get() })
			case "connectPort":
				ui.TextInput(connectPort).
					Placeholder(locales.PlaceholderConnectPort()).Label(label).
					OnChange(func() { f.connectPort = connectPort.Get() })
			case "type":
				ui.Select(typ, typeOptions()).Label(label).
					OnChange(func() { f.typ = typ.Get() })
			case "comment":
				ui.TextInput(comment).
					Placeholder(locales.PlaceholderComment()).Label(label).
					OnChange(func() { f.comment = comment.Get() })
			}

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
