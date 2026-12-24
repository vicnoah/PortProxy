package main

import (
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"portproxy/locales"
)

func formField(d *design, label string, width float32, build func()) {
	col := ui.Column().Style(s.Gap(6))
	if width > 0 {
		col.Style(s.Width(width), s.NoShrink(true))
	} else {
		col.Style(s.Grow(1))
	}
	col.Children(func() {
		ui.Text(label).
			Style(s.FontSize(11.5), s.FontWeight(600), s.TextColor(d.muted), s.SingleLine(true))
		build()
	})
}

func (a *app) setProxyModal(d *design) {
	f := &a.set
	opts := typeOptions()
	// A language switch while the dialog is open must not leave a stale
	// localized "(Auto)" value that Select cannot show.
	if !slices.Contains(opts, f.typ) {
		f.typ = opts[0]
	}
	ui.Dialog(a.setOpen, func(panel ui.Element) {
		typ := ui.NewSignal(f.typ)
		listenOn := ui.NewSignal(f.listenOn)
		listenPort := ui.NewSignal(f.listenPort)
		connectTo := ui.NewSignal(f.connectTo)
		connectPort := ui.NewSignal(f.connectPort)
		comment := ui.NewSignal(f.comment)
		group := ui.NewSignal(f.group)
		firewall := ui.NewSignal(f.firewall)
		ui.Column().Style(s.Width(466), s.Gap(16)).Children(func() {
			ui.Row().Style(s.Gap(11), s.Align(s.Center)).Children(func() {
				icon := icoPlus
				if f.update {
					icon = icoEdit
				}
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
						ui.Icon(icon).Style(s.FontSize(17), s.TextColor(d.accent))
					})
				ui.Column().Style(s.Gap(2)).Children(func() {
					title, sub := locales.DlgNewTitle(), locales.DlgNewSub()
					if f.update {
						title, sub = locales.DlgEditTitle(), locales.DlgEditSub()
					}
					ui.Text(title).Style(s.FontSize(16), s.FontWeight(600), s.SingleLine(true))
					ui.Text(sub).Style(s.FontSize(11.5), s.TextColor(d.muted), s.SingleLine(true))
				})
			})
			ui.Divider()

			formField(d, locales.TypeLabel(), 0, func() {
				ui.Select(typ, opts).
					OnChange(func() { f.typ = typ.Get() }).
					Style(s.Width(200)).
					Label(locales.TypeLabel())
			})

			ui.Row().Style(s.Gap(12)).Children(func() {
				formField(d, locales.ListenOn(), 0, func() {
					ui.TextInput(listenOn).
						Placeholder(locales.PlaceholderListenOn()).
						OnChange(func() { f.listenOn = listenOn.Get() }).
						Label(locales.ListenOn()).
						Style(s.Width(s.Fill))
				})
				formField(d, locales.ListenPort(), 116, func() {
					ui.TextInput(listenPort).
						Placeholder(locales.PlaceholderListenPort()).
						OnChange(func() { f.listenPort = listenPort.Get() }).
						Label(locales.ListenPort()).
						Style(s.Width(116))
				})
			})

			ui.Row().Style(s.Justify(s.Center)).Children(func() {
				ui.Icon(icoArrow).Style(s.FontSize(16), s.TextColor(d.muted.Alpha(0.7)))
			})

			ui.Row().Style(s.Gap(12)).Children(func() {
				formField(d, locales.ConnectTo(), 0, func() {
					ui.TextInput(connectTo).
						Placeholder(locales.PlaceholderConnectTo()).
						OnChange(func() { f.connectTo = connectTo.Get() }).
						Label(locales.ConnectTo()).
						Style(s.Width(s.Fill))
				})
				formField(d, locales.ConnectPort(), 116, func() {
					ui.TextInput(connectPort).
						Placeholder(locales.PlaceholderConnectPort()).
						OnChange(func() { f.connectPort = connectPort.Get() }).
						Label(locales.ConnectPort()).
						Style(s.Width(116))
				})
			})

			formField(d, locales.Comment(), 0, func() {
				ui.TextInput(comment).
					Placeholder(locales.PlaceholderComment()).
					OnChange(func() { f.comment = comment.Get() }).
					Label(locales.Comment()).
					Style(s.Width(s.Fill))
			})
			formField(d, locales.Group(), 0, func() {
				ui.Combobox(group, a.groupNames()).
					Placeholder(locales.PlaceholderGroup()).
					OnChange(func() { f.group = group.Get() }).
					Label(locales.Group()).Style(s.Width(s.Fill))
			})
			ui.Switch(firewall, "").
				Label(locales.AllowFirewall()).
				OnChange(func() { f.firewall = firewall.Get() }).
				Tooltip(locales.FirewallOnlyEnabled())

			ui.Show(func() bool { return a.setError.Get() != "" }, func() {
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
						ui.Text(a.setError).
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
				ui.PrimaryButton(locales.Set()).OnClick(func() {
					a.later(a.applySetProxy)
				})
			})
		})
	})
}
