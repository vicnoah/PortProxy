package main

import (
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/plugins/updater"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"portproxy/locales"
)

func (a *app) view() {
	c := ui.Current()
	c.SetThemes(designFor(false).t, designFor(true).t)
	a.normalizeFilters()
	a.syncRows()
	a.queryInput = ui.NewSignal(a.query)
	a.statusInput = ui.NewSignal(a.statusIndex)
	a.typeInput = ui.NewSignal(a.typeChoice)
	a.pageSizeInput = ui.NewSignal(strconv.Itoa(a.pageSize))
	a.setOpen = ui.NewSignal(a.set.open)
	a.batchOpen = ui.NewSignal(a.batch.open)
	a.groupOpen = ui.NewSignal(a.group.open)
	a.confirmGroupOpen = ui.NewSignal(a.confirmOpen)
	a.confirmDeleteOpen = ui.NewSignal(a.deleteConfirm.open)
	a.aboutOpen = ui.NewSignal(a.about)
	ui.Watch(a.setOpen.Get, func(open, _ bool) {
		a.set.open = open
		if !open {
			a.set.err = ""
			a.setError.Set("")
		}
	})
	ui.Watch(a.batchOpen.Get, func(open, _ bool) {
		a.batch.open = open
		if !open {
			a.batch.err = ""
			a.batchError.Set("")
		}
	})
	ui.Watch(a.groupOpen.Get, func(open, _ bool) {
		a.group.open = open
		if !open {
			a.group.err = ""
			a.groupError.Set("")
		}
	})
	ui.Watch(a.confirmGroupOpen.Get, func(open, _ bool) { a.confirmOpen = open })
	ui.Watch(a.confirmDeleteOpen.Get, func(open, _ bool) {
		if !open {
			a.deleteConfirm = deleteConfirmForm{}
		} else {
			a.deleteConfirm.open = true
		}
	})
	ui.Watch(a.aboutOpen.Get, func(open, _ bool) { a.about = open })
	a.sortSignal = ui.NewSignal(a.sort)
	a.layoutSignal = ui.NewSignalFunc(a.columnLayout, ui.TableLayout.Equal)
	ui.Watch(a.sortSignal.Get, func(order, _ ui.SortOrder) {
		if a.sort != order {
			a.sort = order
			a.redraw()
		}
	})
	ui.Row().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
		ui.Dynamic(func() {
			a.revision.Get()
			a.sidebar(a.applyTheme())
		})
		ui.Column().
			Style(
				style.Grow(1),
				style.Shrink(1),
				style.MinWidth(0),
				style.Height(style.Fill),
				style.Background(style.Palette.Background),
				style.Overflow(style.Clip),
			).
			Children(func() {
				a.topbar()
				ui.Dynamic(func() { a.revision.Get(); a.statsRow(a.applyTheme()) })
				ui.Dynamic(func() { a.revision.Get(); a.content(a.applyTheme()) })
				ui.Dynamic(func() { a.revision.Get(); a.statusBar(a.applyTheme()) })
			})
	})

	a.shortcuts()
	ui.Dynamic(func() {
		d := a.applyTheme()
		a.setProxyModal(d)
		a.aboutModal(d)
		a.groupModal(d)
		a.confirmGroupModal(d)
		a.confirmDeleteModal(d)
		a.batchModal(d)
	})
	ui.Watch(a.revision.Get, func(int, int) {
		if a.toastMsg != "" {
			c.AddToast(ui.Toast{Title: a.toastMsg, Type: a.toastKind})
			a.toastMsg, a.toastKind = "", ""
		}
	})
}

func (a *app) viewTitle() string {
	switch a.filterGroup {
	case filterAll:
		return locales.AllRules()
	case filterUngrouped:
		return locales.Ungrouped()
	default:
		return a.filterGroup
	}
}

func sideItem(d *design, icon *ui.SVG, label string, count int,
	active bool, onClick func()) ui.Element {
	b := ui.ButtonBase().Label(label)
	bg := style.Transparent
	if active {
		bg = d.sideActive
	}
	hoverBg := d.sideHover
	if active {
		hoverBg = d.sideActive
	}
	fg := d.sideMuted
	if active {
		fg = d.sideText
	}
	bar := style.Transparent
	if active {
		bar = d.statFrom
	}
	b.Style(
		style.Background(bg),
		style.Height(38),
		style.Radius(9),
		style.Gap(9),
		style.Padding(0, 9),
		style.Margin(0, 10),
		style.Align(style.Center),
		style.Hover(style.Background(hoverBg)),
		ui.Animate(
			&ui.Transition{
				Animation: ui.Animation{Duration: 140 * time.Millisecond, Ease: ui.EaseOut},
				Colors:    true,
			},
		),
	)
	b.Children(func() {
		ui.Box().
			Style(
				style.Width(3),
				style.Height(18),
				style.Radius(2),
				style.Background(bar),
				style.NoShrink(true),
			)
		ui.Icon(icon).Style(style.FontSize(15), style.TextColor(fg))
		ui.Text(label).
			Style(
				style.FontSize(12.5),
				style.SingleLine(true),
				style.TextColor(fg),
				style.Grow(1),
				style.Shrink(1),
				style.FontWeight(style.Weight(
					map[bool]int{true: 600, false: 400}[active])),
			)
		if count >= 0 {
			ui.Box().
				Style(style.Padding(1, 7), style.Radius(999), style.Background(d.sideBadge)).
				Children(func() {
					ui.Text(strconv.Itoa(count)).
						Style(
							style.FontSize(10.5),
							style.FontWeight(600),
							style.TextColor(d.sideMuted),
							style.SingleLine(true),
						)
				})
		}
	})
	b.OnClick(func() {
		onClick()
	})
	return b
}

func (a *app) sidebar(d *design) {
	ui.Column().
		Style(
			style.Width(232),
			style.NoShrink(true),
			style.Height(style.Fill),
			ui.GradientFill(ui.LinearGradient{From: d.sideTop, To: d.sideBottom, Angle: 160}),
		).
		Children(func() {
			ui.Box().
				Style(
					style.Height(3),
					ui.GradientFill(ui.LinearGradient{From: d.statFrom, To: d.statTo, Angle: 90}),
				)
			ui.Row().
				Style(
					style.Height(86),
					style.NoShrink(true),
					style.Padding(0, 18),
					style.Gap(11),
					style.Align(style.Center),
				).
				Children(func() {
					ui.Box().
						Style(
							style.Width(38),
							style.Height(38),
							style.Radius(11),
							style.Background(d.statFrom),
							style.Align(style.Center),
							style.Justify(style.Center),
							style.Shadow(style.BoxShadow{
								X: 0, Y: 4, Blur: 14, Spread: 0, Color: d.glow,
							}),
							style.NoShrink(true),
						).
						Children(func() {
							ui.Icon(icoLogo).Style(style.FontSize(21), style.TextColor(d.statText))
						})
					ui.Column().Style(style.Gap(2)).Children(func() {
						ui.Text(appTitle).
							Style(
								style.FontSize(17),
								style.FontWeight(700),
								style.TextColor(d.sideText),
								style.SingleLine(true),
							)
						ui.Text(locales.AppSubtitle()).
							Style(
								style.FontSize(10.5),
								style.TextColor(d.sideMuted),
								style.SingleLine(true),
							)
					})
				})
			ui.Box().
				Style(style.Height(1), style.Margin(4, 18, 4, 18), style.Background(d.sideBorder))

			ui.Box().Style(style.Padding(0, 20), style.Height(30)).Children(func() {
				ui.Text(locales.Workspace()).
					Style(
						style.FontSize(10),
						style.FontWeight(700),
						style.LetterSpacing(1.2),
						style.TextColor(d.sideMuted),
						style.SingleLine(true),
					)
			})
			sideItem(d, icoLayers, locales.AllRules(), a.totalRules,
				a.filterGroup == filterAll,
				func() { a.later(func() { a.setFilter(filterAll) }) })
			sideItem(d, icoInbox, locales.Ungrouped(), a.ungrouped,
				a.filterGroup == filterUngrouped,
				func() { a.later(func() { a.setFilter(filterUngrouped) }) })

			ui.Row().
				Style(
					style.Height(36),
					style.NoShrink(true),
					style.Margin(8, 0, 8, 0),
					style.Padding(0, 20),
					style.Align(style.Center),
				).
				Children(func() {
					ui.Text(locales.GroupsSection()).
						Style(
							style.FontSize(10),
							style.FontWeight(700),
							style.LetterSpacing(1.2),
							style.TextColor(d.sideMuted),
							style.SingleLine(true),
						)
					ui.Spacer()
					plus := ui.ButtonBase().Label(locales.NewGroup()).
						Tooltip(locales.NewGroup())
					plus.Style(
						style.Width(22),
						style.Height(22),
						style.Radius(6),
						style.Align(style.Center),
						style.Justify(style.Center),
						style.Hover(style.Background(d.sideHover)),
					).
						Children(func() {
							ui.Icon(icoPlus).Style(style.FontSize(14), style.TextColor(d.sideMuted))
						})
					plus.OnClick(func() {
						a.later(a.openNewGroup)
					})
				})

			ui.List(
				a.sideGroups,
				func(g string) string { return g },
				func(name string, _ ui.ListRow) {
					item := sideItem(d, icoFolder, name, a.groupCounts[name],
						a.filterGroup == name,
						func() { a.later(func() { a.setFilter(name) }) })
					item.ContextMenu(func(m *ui.Menu) {
						m.Item(locales.NewRule()).OnClick(func() {
							a.later(func() { a.setFilter(name); a.openNewProxy() })
						})
						m.Separator()
						m.Item(locales.RenameGroup()).OnClick(func() {
							a.later(func() { a.openRenameGroup(name) })
						})
						m.Item(locales.DeleteGroup()).OnClick(func() {
							a.later(func() { a.openDeleteGroup(name) })
						})
					})
				}).
				Style(style.Grow(1), style.MinHeight(0))

			ui.Column().Style(style.Padding(0, 18, 16, 18), style.Gap(9)).Children(func() {
				ui.Box().Style(style.Height(1), style.Background(d.sideBorder))
				ui.Row().Style(style.Gap(8), style.Align(style.Center)).Children(func() {
					dot := d.success
					text := locales.ServiceRunning()
					if !a.serviceRunning {
						dot, text = d.danger, locales.ServiceStopped()
					}
					ui.Box().
						Style(
							style.Width(7),
							style.Height(7),
							style.Radius(999),
							style.Background(dot),
							style.Shadow(style.BoxShadow{
								X: 0, Y: 0, Blur: 6, Spread: 0, Color: dot.Alpha(0.8),
							}),
						)
					ui.Text(text).
						Style(
							style.FontSize(11),
							style.TextColor(d.sideMuted),
							style.SingleLine(true),
						)
				})
				ui.Text("v"+appVersion()).
					Style(
						style.FontSize(10),
						style.TextColor(d.sideMuted.Alpha(0.55)),
						style.SingleLine(true),
					)
			})
		})
}

func iconButton(label string, icon *ui.SVG, primary bool) ui.Element {
	if primary {
		return ui.PrimaryButton("").Label(label).Children(func() {
			ui.Icon(icon).Style(style.FontSize(15))
			ui.Text(label).Style(style.SingleLine(true), style.FontWeight(600))
		})
	}
	return ui.Button("").Label(label).Children(func() {
		ui.Icon(icon).Style(style.FontSize(15))
		ui.Text(label).Style(style.SingleLine(true))
	})
}

func iconOnlyButton(icon *ui.SVG, label string, fn func()) {
	b := ui.ButtonBase().Label(label).Tooltip(label)
	b.Style(
		style.Background(style.Palette.Surface),
		style.Hover(style.Background(style.Palette.SurfaceHover)),
		style.Width(34),
		style.Height(34),
		style.Radius(9),
		style.Align(style.Center),
		style.Justify(style.Center),
		style.BorderWidth(1),
		style.BorderColor(style.Palette.Border),
	).
		Children(func() {
			ui.Icon(icon).Style(style.FontSize(16), style.TextColor(style.Palette.TextMuted))
		})
	b.OnClick(func() {
		fn()
	})
}

func (a *app) topbar() {
	ui.Row().
		Style(
			style.Height(78),
			style.NoShrink(true),
			style.Padding(0, 24),
			style.Gap(9),
			style.Align(style.Center),
		).
		Children(func() {
			ui.Column().Style(style.Gap(3), style.Shrink(1), style.MinWidth(0)).Children(func() {
				ui.Text(func() string { a.revision.Get(); return a.viewTitle() }).
					Style(
						style.FontSize(21),
						style.FontWeight(650),
						style.LetterSpacing(-0.3),
						style.SingleLine(true),
					)
				ui.Text(func() string {
					a.revision.Get()
					return locales.RulesInView(a.visibleRules, a.totalRules)
				}).
					Style(
						style.FontSize(11.5),
						style.TextColor(style.Palette.TextMuted),
						style.SingleLine(true),
					)
			})
			ui.Spacer()
			ui.SearchField(a.queryInput).OnChange(func() {
				a.later(func() { a.query = a.queryInput.Get() })
			}).Style(
				style.Width(190),
				style.MinWidth(120),
				style.Shrink(1),
			).Label(locales.SearchRules())
			iconOnlyButton(icoRefresh, locales.Refresh(),
				func() { a.later(a.doRefresh) })
			iconOnlyButton(icoZap, locales.FlushDNS(),
				func() { a.later(a.flushDNS) })
			batchMode := ui.NewSignal(a.batchMode)
			ui.Switch(batchMode, locales.BatchEdit()).OnChange(func() {
				a.later(func() { a.batchMode = batchMode.Get() })
			})
			iconButton(locales.NewRule(), icoPlus, true).OnClick(func() {
				a.later(a.openNewProxy)
			})
			more := ui.Button("").Label(locales.More()).Children(func() {
				ui.Icon(icoMore).Style(style.FontSize(16))
				ui.Text(locales.More()).Style(style.SingleLine(true))
				ui.Icon(icoChevron).
					Style(style.FontSize(13), style.TextColor(style.Palette.TextMuted))
			})
			more.Menu(a.buildMoreMenu)
		})
}

func statCard(d *design, icon *ui.SVG, value, label string, accent bool) {
	card := ui.Row().
		Style(
			style.Grow(1),
			style.Height(80),
			style.Padding(0, 16),
			style.Gap(13),
			style.Align(style.Center),
			style.Radius(12),
			style.BorderWidth(1),
			style.BorderColor(d.border),
			style.Shadow(style.BoxShadow{X: 0, Y: 2, Blur: 8, Spread: 0, Color: d.shadow}),
		)
	fg, muted, tile := d.text, d.muted, d.soft
	if accent {
		card.Style(ui.GradientFill(ui.LinearGradient{From: d.statFrom, To: d.statTo, Angle: 135}))
		fg, muted, tile = d.statText, d.statText.Alpha(0.82), d.statText.Alpha(0.18)
	} else {
		card.Style(style.Background(d.surface))
	}
	card.Children(func() {
		ui.Box().
			Style(
				style.Width(42),
				style.Height(42),
				style.Radius(12),
				style.Background(tile),
				style.Align(style.Center),
				style.Justify(style.Center),
			).
			Children(func() {
				ui.Icon(icon).Style(style.FontSize(20), style.TextColor(fg))
			})
		ui.Column().Style(style.Gap(2)).Children(func() {
			ui.Text(value).
				Style(
					style.FontSize(24),
					style.FontWeight(700),
					style.FontFeatures("tnum"),
					style.TextColor(fg),
					style.SingleLine(true),
				)
			ui.Text(label).Style(style.FontSize(11), style.TextColor(muted), style.SingleLine(true))
		})
	})
}

func (a *app) statsRow(d *design) {
	ui.Row().
		Style(style.Height(96), style.NoShrink(true), style.Padding(0, 24, 8, 24), style.Gap(12)).
		Children(func() {
			statCard(d, icoLayers, strconv.Itoa(a.totalRules), locales.StatRules(), true)
			statCard(d, icoActivity, strconv.Itoa(a.activeRules), locales.StatActive(), false)
			statCard(d, icoFolder, strconv.Itoa(a.groupTotal), locales.StatGroups(), false)
		})
}

func pageSizeOptions() []string {
	out := make([]string, len(pageSizes))
	for i, n := range pageSizes {
		out[i] = strconv.Itoa(n)
	}
	return out
}

func (a *app) tableColumns() []ui.TableColumn {
	widths := a.displayWidths()
	titles := columnTitles()
	cols := make([]ui.TableColumn, 0, len(columnIDs)+2)
	for i, id := range columnIDs {
		col := ui.TableColumn{
			ID: id, Title: titles[i],
			Width:    float32(widths[i]),
			MinWidth: float32(minColumnWidths[i]),
			Sortable: id != "status",
		}
		if id == "comment" {
			col.Width = 0
			col.MinWidth = 160
		}
		if id == "listenPort" || id == "connectPort" {
			col.Align = style.End
		}
		cols = append(cols, col)
	}
	// A dedicated fixed column keeps row actions aligned regardless of how
	// long (or empty) the comment in the previous column is. It is not part
	// of columnIDs, so config.db keeps its 7 configurable column widths.
	cols = append(cols, ui.TableColumn{
		ID: "firewall", Title: locales.ColFirewall(),
		Width: 82, MinWidth: 82, Fixed: true, Sortable: false,
	})
	cols = append(cols, ui.TableColumn{
		ID: "actions", Title: locales.ColActions(),
		Width: 78, MinWidth: 78, Fixed: true, Sortable: false,
	})
	return cols
}

func (a *app) filterBar(d *design) {
	ui.Row().
		Style(
			style.Height(48),
			style.NoShrink(true),
			style.Padding(0, 14),
			style.Gap(9),
			style.Align(style.Center),
		).
		Children(func() {
			ui.Icon(icoSliders).Style(style.FontSize(15), style.TextColor(d.muted))
			ui.Segmented(a.statusInput, locales.FilterAll(),
				locales.LegendEnabled(), locales.LegendDisabled()).
				OnChange(func() { a.later(func() { a.statusIndex = a.statusInput.Get() }) }).
				Label(locales.FilterAll())
			ui.Select(a.typeInput, typeFilterOptions()).
				OnChange(func() { a.later(func() { a.typeChoice = a.typeInput.Get() }) }).
				Style(style.Width(132)).
				Label(locales.FilterAllTypes())
			if a.filterGroup != filterAll {
				name := a.filterGroup
				if name == filterUngrouped {
					name = locales.Ungrouped()
				}
				chip := ui.Row().
					Style(
						style.Gap(5),
						style.Padding(4, 8),
						style.Radius(999),
						style.Background(d.accent.Alpha(0.12)),
						style.Align(style.Center),
						style.NoShrink(true),
					)
				chip.Children(func() {
					ui.Icon(icoFolder).Style(style.FontSize(12), style.TextColor(d.accent))
					ui.Text(name).
						Style(
							style.FontSize(11),
							style.FontWeight(600),
							style.TextColor(d.accent),
							style.SingleLine(true),
							style.MaxLines(1),
						)
					clear := ui.ButtonBase().Label(locales.ClearFilters()).
						Children(func() {
							ui.Icon(icoClose).Style(style.FontSize(11), style.TextColor(d.accent))
						})
					clear.Style(
						style.Width(16),
						style.Height(16),
						style.Align(style.Center),
						style.Justify(style.Center),
					)
					clear.OnClick(func() {
						a.later(func() { a.setFilter(filterAll) })
					})
				})
			}
			ui.Spacer()
			if a.hasFilters() {
				ui.Button(locales.ClearFilters()).OnClick(func() {
					a.later(a.clearFilters)
				})
			}
			ui.Text(locales.FilterResults(a.visibleRules)).
				Style(style.FontSize(11), style.TextColor(d.muted), style.SingleLine(true))
		})
}

func (a *app) batchColumnBar(d *design) {
	if !a.batchMode {
		return
	}
	widths := a.displayWidths()
	ui.Row().Style(style.Height(34), style.NoShrink(true), style.Gap(0)).Children(func() {
		cell := func(width float32, label string, fn func()) {
			ui.Box().Style(
				style.Width(width), style.MinWidth(width), style.Height(34),
				style.Padding(0, 6), style.Align(style.Center), style.Justify(style.Center),
			).Children(func() {
				if label == "" {
					return
				}
				button := ui.ButtonBase().Label(label).Tooltip(label).Children(func() {
					ui.Icon(icoEdit).Style(style.FontSize(14), style.TextColor(d.muted))
				})
				button.Style(
					style.Width(28), style.Height(28), style.Radius(6),
					style.Align(style.Center), style.Justify(style.Center),
					style.Hover(style.Background(d.soft)),
				)
				button.OnClick(func() { a.later(fn) })
			})
		}
		cell(float32(widths[0]), "", nil)
		cell(float32(widths[1]), strings.Join([]string{
			locales.BatchEdit(), locales.TypeLabel(),
		}, " · "), func() {
			a.openBatchField("type")
		})
		cell(float32(widths[2]), strings.Join([]string{
			locales.BatchEdit(), locales.ListenOn(),
		}, " · "), func() {
			a.openBatchField("listenOn")
		})
		cell(float32(widths[3]), strings.Join([]string{
			locales.BatchEdit(), locales.ListenPort(),
		}, " · "), func() {
			a.openBatchField("listenPort")
		})
		cell(float32(widths[4]), strings.Join([]string{
			locales.BatchEdit(), locales.ConnectTo(),
		}, " · "), func() {
			a.openBatchField("connectTo")
		})
		cell(float32(widths[5]), strings.Join([]string{
			locales.BatchEdit(), locales.ConnectPort(),
		}, " · "), func() {
			a.openBatchField("connectPort")
		})
		ui.Box().Style(
			style.Grow(1), style.MinWidth(160), style.Height(34),
			style.Padding(0, 6), style.Align(style.Center), style.Justify(style.Center),
		).Children(func() {
			label := batchColumnLabel(locales.Comment())
			button := ui.ButtonBase().Label(label).Tooltip(label).Children(func() {
				ui.Icon(icoEdit).Style(style.FontSize(14), style.TextColor(d.muted))
			})
			button.Style(
				style.Width(28), style.Height(28), style.Radius(6),
				style.Align(style.Center), style.Justify(style.Center),
				style.Hover(style.Background(d.soft)),
			)
			button.OnClick(func() { a.later(func() { a.openBatchField("comment") }) })
		})
		cell(82, "", nil)
		cell(78, "", nil)
	})
}

func batchColumnLabel(column string) string {
	return strings.Join([]string{locales.BatchEdit(), column}, " · ")
}

func (a *app) content(d *design) {
	ui.Box().
		Style(style.Grow(1), style.Shrink(1), style.MinWidth(0), style.Padding(0, 24, 16, 24)).
		Children(func() {
			ui.Column().
				Style(
					style.Width(style.Fill),
					style.Height(style.Fill),
					style.MinWidth(0),
					style.Radius(12),
					style.Background(d.surface),
					style.BorderWidth(1),
					style.BorderColor(d.border),
					style.Shadow(style.BoxShadow{X: 0, Y: 2, Blur: 10, Spread: 0, Color: d.shadow}),
					style.Overflow(style.Clip),
				).
				Children(func() {
					a.filterBar(d)
					ui.Divider()
					if len(a.rows) == 0 {
						a.emptyState(d)
					} else {
						a.batchColumnBar(d)
						tbl := ui.Table(
							a.rows,
							func(r row) string { return r.key },
							a.tableColumns(),
							func(r row, col int) {
								ui.Dynamic(func() { a.selection.Has(r.key); a.cell(d, r, col) })
							},
						)
						tbl.Style(style.Grow(1)).
							Label(locales.TableLabel()).
							SelectMany(a.selection).
							Sort(a.sortSignal).
							Columns(a.layoutSignal).
							Header(func(r row) bool { return r.header }).
							RoundRows().
							OnActivate(func(r row) {
								if r.hasRule {
									a.later(func() { a.openModifyFor(r.rule) })
								}
							})
						tbl.Rows.KeepAccent()
						tbl.ContextMenu(a.buildContextMenu)
					}
					ui.Divider()
					a.tableFooter(d)
				})
		})
}

func legend(d *design, color style.Color, text string) {
	ui.Row().Style(style.Gap(6), style.Align(style.Center)).Children(func() {
		ui.Box().Style(style.Width(7), style.Height(7), style.Radius(999), style.Background(color))
		ui.Text(text).Style(style.FontSize(11), style.TextColor(d.muted), style.SingleLine(true))
	})
}

func pagerButton(label string, icon *ui.SVG,
	disabled bool, fn func()) {
	b := ui.Button("").Label(label).Tooltip(label).Disabled(disabled)
	b.Style(style.Width(28), style.Height(28)).Children(func() {
		ui.Icon(icon).Style(style.FontSize(14))
	})
	b.OnClick(func() {
		fn()
	})
}

func (a *app) tableFooter(d *design) {
	pages := a.pageCount(a.visibleRules)
	ui.Row().
		Style(
			style.Height(44),
			style.NoShrink(true),
			style.Padding(0, 14),
			style.Gap(14),
			style.Align(style.Center),
		).
		Children(func() {
			legend(d, d.success, locales.LegendEnabled())
			legend(d, d.muted.Alpha(0.4), locales.LegendDisabled())
			ui.Spacer()
			ui.Text(locales.PageSizeLabel()).
				Style(style.FontSize(11), style.TextColor(d.muted), style.SingleLine(true))
			ui.Select(a.pageSizeInput, pageSizeOptions()).OnChange(func() {
				n, err := strconv.Atoi(a.pageSizeInput.Get())
				if err == nil {
					size := n
					a.later(func() { a.setPageSize(size) })
				}
			}).Style(style.Width(72)).Label(locales.PageSizeLabel())
			pagerButton(locales.PagePrev(), icoChevronLeft, a.page <= 0,
				func() { a.later(func() { a.gotoPage(a.page - 1) }) })
			ui.Text(locales.PageOf(a.page+1, pages)).
				Style(style.FontSize(11), style.TextColor(d.text), style.SingleLine(true))
			pagerButton(locales.PageNext(), icoChevronRight, a.page >= pages-1,
				func() { a.later(func() { a.gotoPage(a.page + 1) }) })
		})
}

func (a *app) emptyState(d *design) {
	title, body := locales.EmptyTitle(), locales.EmptyBody()
	icon := icoActivity
	if a.totalRules > 0 {
		title, body = locales.EmptyFilterTitle(), locales.EmptyFilterBody()
		if a.query != "" {
			icon = icoSearch
		}
	}
	ui.Column().
		Style(
			style.Width(style.Fill),
			style.Height(style.Fill),
			style.Align(style.Center),
			style.Justify(style.Center),
			style.Gap(12),
			style.Padding(24),
		).
		Children(func() {
			ui.Box().
				Style(
					style.Width(58),
					style.Height(58),
					style.Radius(18),
					style.Background(d.soft),
					style.Align(style.Center),
					style.Justify(style.Center),
				).
				Children(func() {
					ui.Icon(icon).Style(style.FontSize(28), style.TextColor(d.muted))
				})
			ui.Text(title).
				Style(style.FontSize(17), style.FontWeight(600), style.TextAlign(style.Center))
			ui.Text(body).
				Style(
					style.FontSize(12),
					style.TextColor(d.muted),
					style.TextAlign(style.Center),
					style.MaxLines(2),
					style.MaxWidth(380),
				)
			ui.Row().Style(style.Gap(8)).Children(func() {
				iconButton(locales.NewRule(), icoPlus, true).OnClick(func() {
					a.later(a.openNewProxy)
				})
				if a.hasFilters() {
					ui.Button(locales.ClearFilters()).OnClick(func() {
						a.later(a.clearFilters)
					})
				}
			})
		})
}

func tag(text string, fg, bg style.Color) {
	ui.Box().Style(style.Padding(1, 5), style.Radius(5), style.Background(bg)).Children(func() {
		ui.Text(text).
			Style(
				style.FontSize(10.5),
				style.FontWeight(500),
				style.SingleLine(true),
				style.TextColor(fg),
			)
	})
}

func mono(s string, color style.Color) {
	ui.Text(s).
		Style(
			style.Font("monospace"),
			style.FontSize(12),
			style.SingleLine(true),
			style.TextColor(color),
		)
}

func rowButton(d *design, icon *ui.SVG, label string,
	danger bool, chosen bool, fn func()) {
	b := ui.ButtonBase().Label(label).Tooltip(label)
	bg := d.soft
	if danger {
		bg = d.dangerBg
	}
	if chosen {
		bg = d.accentText.Alpha(0.22)
	}
	fg := d.muted
	if chosen {
		fg = d.accentText.Alpha(0.9)
	}
	b.Style(
		style.Width(24),
		style.Height(24),
		style.Radius(6),
		style.Align(style.Center),
		style.Justify(style.Center),
		style.Hover(style.Background(bg)),
	).
		Children(func() {
			ui.Icon(icon).Style(style.FontSize(13), style.TextColor(fg))
		})
	b.OnClick(func() {
		fn()
	})
}

func (a *app) cell(d *design, rw row, col int) {
	if rw.header {
		if col == 0 {
			ui.Row().Style(style.Gap(8), style.Align(style.Center)).Children(func() {
				ui.Box().
					Style(
						style.Width(3),
						style.Height(14),
						style.Radius(2),
						style.Background(d.statFrom),
					)
				ui.Icon(icoFolder).Style(style.FontSize(13), style.TextColor(d.accent))
				ui.Text(rw.title).
					Style(
						style.FontWeight(600),
						style.FontSize(12),
						style.SingleLine(true),
						style.TextColor(d.text),
					)
				ui.Box().
					Style(style.Padding(0, 6), style.Radius(999), style.Background(d.soft)).
					Children(func() {
						ui.Textf("%d", rw.count).
							Style(
								style.FontSize(10),
								style.TextColor(d.muted),
								style.SingleLine(true),
							)
					})
			})
		}
		return
	}
	rule := rw.rule
	// mygo paints a chosen row with theme.Accent and inherits AccentText,
	// but our cells set explicit colors, which would otherwise stay dark on
	// the dark-blue highlight. Switch to light text for selected rows.
	chosen := a.selection.PeekHas(rw.key)
	fg, muted := d.text, d.muted
	tagFg, tagBg := d.accent, d.accent.Alpha(0.11)
	if chosen {
		fg, muted = d.accentText, d.accentText.Alpha(0.85)
		tagFg, tagBg = d.accentText, d.accentText.Alpha(0.22)
	}
	switch col {
	case 0:
		on := ui.NewSignal(rw.active)
		sw := ui.Switch(on, "").Label(locales.Enable())
		if chosen {
			sw.Style(style.Background(d.selSwitch))
		}
		sw.OnChange(func() { a.later(func() { a.toggleRule(rule, on.Get()) }) })
	case 1:
		tag(rule.Type, tagFg, tagBg)
	case 2:
		mono(rule.ListenOn, fg)
	case 3:
		mono(strconv.Itoa(rule.ListenPort), fg)
	case 4:
		mono(rule.ConnectTo, fg)
	case 5:
		mono(strconv.Itoa(rule.ConnectPort), fg)
	case 6:
		text, color := "—", muted.Alpha(0.65)
		if strings.TrimSpace(rule.Comment) != "" {
			text, color = rule.Comment, muted
			ui.Text(text).
				Style(style.FontSize(12), style.TextColor(color), style.SingleLine(true)).
				Tooltip(text)
		} else {
			ui.Text(text).Style(style.FontSize(12), style.TextColor(color), style.SingleLine(true))
		}
	case 7:
		allowed := rule.FirewallAllowed
		effective := allowed && rw.active
		color := muted.Alpha(0.55)
		if effective {
			color = d.success
		} else if allowed {
			color = muted
		}
		ui.Icon(icoShield).Style(style.FontSize(15), style.TextColor(color)).Tooltip(func() string {
			if effective {
				return locales.AllowFirewall()
			}
			if allowed {
				return locales.FirewallOnlyEnabled()
			}
			return locales.ColFirewall()
		}())
	case 8:
		ui.Row().
			Style(
				style.Gap(2),
				style.Align(style.Center),
				style.Width(style.Fill),
				style.Justify(style.Center),
			).
			Children(func() {
				rowButton(d, icoEdit, locales.ModifyItem(), false, chosen,
					func() { a.later(func() { a.openModifyFor(rule) }) })
				rowButton(d, icoTrash, locales.Delete(), true, chosen,
					func() { a.later(func() { a.deleteRule(rule) }) })
			})
	}
}

func (a *app) statusBar(d *design) {
	message := a.status
	if message == "" {
		message = locales.Welcome()
	}
	ui.Row().
		Style(
			style.Height(40),
			style.NoShrink(true),
			style.Padding(0, 24),
			style.Gap(10),
			style.BorderColor(d.border),
			style.Align(style.Center),
			style.BorderWidth(1, 0, 0, 0),
		).
		Children(func() {
			ui.Box().
				Style(
					style.Width(6),
					style.Height(6),
					style.Radius(999),
					style.Background(d.success),
					style.Shadow(style.BoxShadow{
						X: 0, Y: 0, Blur: 6, Spread: 0, Color: d.success.Alpha(0.7),
					}),
					style.NoShrink(true),
				)
			ui.Text(message).
				Style(
					style.FontSize(11.5),
					style.TextColor(d.muted),
					style.SingleLine(true),
					style.Shrink(1),
				)
			ui.Spacer()
			if !a.serviceRunning && a.serviceKnown {
				warn := ui.ButtonBase().Label(locales.ServiceWarning()).Children(func() {
					ui.Icon(icoAlert).Style(style.FontSize(13))
					ui.Text(locales.ServiceWarning()).
						Style(style.FontSize(11.5), style.FontWeight(600), style.SingleLine(true))
				})
				warn.Style(
					style.Background(d.dangerBg),
					style.TextColor(d.danger),
					style.Radius(999),
					style.Padding(5, 10),
					style.Gap(6),
					style.Align(style.Center),
				)
				warn.OnClick(func() {
					a.later(a.startService)
				})
			} else {
				ui.Text(locales.NetshHint()).
					Style(
						style.FontSize(11),
						style.TextColor(d.muted.Alpha(0.75)),
						style.SingleLine(true),
					)
			}
		})
}

func (a *app) buildContextMenu(m *ui.Menu) {
	ids := a.selectedIDs()
	anySel, oneSel := len(ids) > 0, len(ids) == 1
	anyDisabled, anyEnabled := false, false
	for _, id := range ids {
		if r := a.ruleByID(id); r != nil {
			if a.active[ruleKey(*r)] {
				anyEnabled = true
			} else {
				anyDisabled = true
			}
		}
	}
	m.Item(locales.Enable()).Disabled(!anyDisabled).
		Shortcut(ui.Ctrl, ui.KeyE).OnClick(func() {
		a.later(a.enableSelected)
	})
	m.Item(locales.Disable()).Disabled(!anyEnabled).
		Shortcut(ui.Ctrl, ui.KeyI).OnClick(func() {
		a.later(a.disableSelected)
	})
	m.Separator()
	m.Submenu(locales.MoveToGroup(), func(m *ui.Menu) {
		m.Item(locales.Ungrouped()).OnClick(func() {
			a.later(func() { a.moveToGroup("") })
		})
		for _, g := range a.sideGroups {
			name := g
			m.Item(name).OnClick(func() {
				a.later(func() { a.moveToGroup(name) })
			})
		}
		m.Separator()
		m.Item(locales.NewGroup()).OnClick(func() {
			a.later(a.openNewGroup)
		})
	}).Disabled(!anySel)
	m.Separator()
	m.Item(locales.Refresh()).Shortcut(0, ui.KeyF5).OnClick(func() {
		a.later(a.doRefresh)
	})
	m.Item(locales.FlushDNS()).OnClick(func() {
		a.later(a.flushDNS)
	})
	m.Separator()
	m.Item(locales.NewRuleItem()).Shortcut(ui.Cmd, ui.KeyN).OnClick(func() {
		a.later(a.openNewProxy)
	})
	m.Item(locales.ModifyItem()).Disabled(!oneSel).
		Shortcut(ui.Cmd, ui.KeyM).OnClick(func() {
		a.later(a.openModifyProxy)
	})
	m.Item(locales.Delete()).Disabled(!anySel).
		Shortcut(0, ui.KeyDelete).OnClick(func() {
		a.later(a.deleteSelected)
	})
	m.Separator()
	m.Submenu(locales.More(), a.buildMoreMenu)
	m.Separator()
	m.Item(locales.AboutItem()).OnClick(func() {
		a.later(func() { a.about = true })
	})
}

func (a *app) buildLanguageMenu(m *ui.Menu) {
	m.Item(locales.FollowSystem()).Checked(a.langOverride == "").OnClick(func() {
		a.later(func() { a.setLanguage("") })
	})
	m.Separator()
	for _, tag := range mygo.App.Languages() {
		if i18n.IsPseudo(tag) {
			continue
		}
		label := i18n.Autonym(tag)
		m.Item(label).Checked(a.langOverride == tag).OnClick(func() {
			a.later(func() { a.setLanguage(tag) })
		})
	}
}

func (a *app) buildMoreMenu(m *ui.Menu) {
	m.Item(locales.NewGroup()).OnClick(func() {
		a.later(a.openNewGroup)
	})
	if a.filterGroup != filterAll && a.filterGroup != filterUngrouped {
		m.Item(locales.RenameGroup()).OnClick(func() {
			a.later(func() { a.openRenameGroup(a.filterGroup) })
		})
		m.Item(locales.DeleteGroup()).OnClick(func() {
			a.later(func() { a.openDeleteGroup(a.filterGroup) })
		})
	}
	m.Separator()
	m.Item(locales.ImportConfig()).OnClick(func() {
		a.later(a.importDB)
	})
	m.Item(locales.ExportConfig()).OnClick(func() {
		a.later(a.exportDB)
	})
	m.Separator()
	m.Item(locales.ResetWindow()).OnClick(func() {
		a.later(a.resetWindow)
	})
	m.Separator()
	m.Submenu(locales.Language(), a.buildLanguageMenu)
	m.Separator()
	m.Item(locales.CheckForUpdates()).OnClick(func() {
		updater.CheckForUpdates()
	})
	m.Item(locales.AboutItem()).OnClick(func() {
		a.later(func() { a.about = true })
	})
}

func (a *app) shortcuts() {
	ui.Shortcut(ui.Cmd, ui.KeyN, func() {
		a.later(a.openNewProxy)
	})
	ui.Shortcut(ui.Cmd, ui.KeyG, func() {
		a.later(a.openNewGroup)
	})
	ui.Shortcut(0, ui.KeyF5, func() { a.later(a.doRefresh) })
	ui.Shortcut(ui.Cmd, ui.KeyR, func() { a.later(a.doRefresh) })
	ui.Shortcut(0, ui.KeyDelete, func() {
		if !a.set.open && !a.about && !a.group.open && !a.confirmOpen && !a.deleteConfirm.open {
			a.later(a.deleteSelected)
		}
	})
}
