package palette

import (
	"fmt"
	"strings"

	"github.com/nsgo-dev/nsgo/base/terminal"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"
	"github.com/nsgo-dev/weft-app/apps/terminal/internal/motion"
	"github.com/nsgo-dev/weft-app/apps/terminal/internal/state"
	"github.com/nsgo-dev/weft-app/apps/terminal/internal/theme"
)

type entry struct {
	ID       string
	Group    string
	Title    string
	Subtitle string
	Shortcut string
	Icon     func() *core.SVG
	Swatches []core.Color
	Run      func()
}

// View renders the Weft Command Palette modal overlay with fuzzy search across
// Sessions, Tabs, Panes, Actions, and Ghostty Themes.
type View struct {
	Store *state.Store
}

func (v View) Render(cx *core.Scope) core.Node {
	store := v.Store
	query := core.NewSignal(cx, "")
	selected := core.NewSignal(cx, 0)

	allEntries := func() []entry {
		tr := store.Strings()
		q := strings.ToLower(strings.TrimSpace(query.Get()))
		var out []entry

		add := func(e entry) {
			if q == "" || fuzzyMatch(q, e.Title+" "+e.Subtitle+" "+e.Group) {
				out = append(out, e)
			}
		}

		// Sessions
		for _, sess := range store.Sessions {
			sess := sess
			add(entry{
				ID:       "sess-" + sess.SessionID,
				Group:    tr.GroupSessions,
				Title:    sess.Label,
				Subtitle: fmt.Sprintf("%d tabs", len(sess.Windows)),
				Icon:     lucide.Layers,
				Run:      func() { store.SelectSession(sess.SessionID) },
			})
		}

		// Tabs
		for _, sess := range store.Sessions {
			sess := sess
			for _, w := range sess.Windows {
				w := w
				add(entry{
					ID:       "tab-" + w.WindowID,
					Group:    tr.GroupTabs,
					Title:    w.Label,
					Subtitle: sess.Label,
					Icon:     lucide.AppWindow,
					Run:      func() { store.SelectWindow(sess.SessionID, w.WindowID) },
				})
			}
		}

		// Panes
		for id, blk := range store.Blocks {
			id, blk := id, blk
			add(entry{
				ID:       "pane-" + id,
				Group:    tr.GroupPanes,
				Title:    blk.Title,
				Subtitle: blk.Pwd,
				Icon:     lucide.Terminal,
				Run:      func() { store.FocusBlock(id) },
			})
		}

		// Actions
		actions := []struct {
			title, action, shortcut string
			args                    map[string]any
		}{
			{tr.NewSession, "session.new", "", nil},
			{tr.NewTab, "client.tab.new", "mod+t", nil},
			{tr.SplitRight, "pane.split", "mod+d", map[string]any{"direction": "right"}},
			{tr.SplitDown, "pane.split", "shift+mod+d", map[string]any{"direction": "down"}},
			{tr.BalanceSplits, "pane.balance", "ctrl+a b", nil},
			{tr.SwapNextPane, "pane.swap_next", "ctrl+a s", nil},
			{tr.ZoomPane, "pane.zoom", "shift+mod+z", nil},
			{tr.NewFloatingPane, "pane.new_floating", "", nil},
			{tr.FloatPane, "pane.float", "ctrl+a f", nil},
			{tr.BroadcastInput, "pane.broadcast.toggle", "alt+shift+mod+i", nil},
			{tr.ReadOnlyLock, "pane.readonly.toggle", "ctrl+a r", nil},
			{tr.CopyMode, "pane.copy_mode.enter", "ctrl+a [", nil},
			{tr.Snippets, "client.snippets.toggle", "shift+mod+s", nil},
			{tr.QuickSelect, "client.quick_select.toggle", "shift+mod+o", nil},
			{tr.Inspector, "client.inspector.toggle", "alt+mod+i", nil},
			{tr.CopyScrollback, "pane.scrollback.copy", "", nil},
			{tr.ExportTranscript, "pane.scrollback.export", "", nil},
			{tr.ShowStatusBar, "client.statusbar.toggle", "", nil},
			{tr.DuplicateTab, "client.tab.duplicate", "", nil},
			{tr.Rename, "client.tab.rename", "", nil},
			{tr.MenuFind, "client.find.open", "mod+f", nil},
			{tr.ToggleSidebar, "client.sidebar.toggle", "mod+b", nil},
			{tr.Activity, "client.sidebar.activity.toggle", "", nil},
			{tr.PairMobileDevice + "…", "client.pair_device", "", nil},
			{tr.Settings, "client.settings", "mod+,", nil},
			{tr.ReloadConfig, "client.config.reload", "", nil},
			{tr.MenuToggleTheme, "client.appearance.switch_mode", "", nil},
			{tr.MenuClear, "weft.terminal.clear", "", nil},
			{tr.MenuReset, "weft.terminal.reset", "", nil},
			{tr.MenuUndoClose, "session.undo_close", "shift+mod+t", nil},
			{tr.MenuFontInc, "client.font.increase", "mod+=", nil},
			{tr.MenuFontDec, "client.font.decrease", "mod+-", nil},
			{tr.MenuFontReset, "client.font.reset", "mod+0", nil},
		}
		for _, a := range actions {
			a := a
			add(entry{
				ID:       "act-" + a.action + "-" + a.title,
				Group:    tr.GroupActions,
				Title:    a.title,
				Shortcut: formatShortcut(a.shortcut),
				Icon:     lucide.Command,
				Run:      func() { store.Dispatch(a.action, a.args) },
			})
		}

		// Layout Presets
		presets := []struct {
			title, id string
		}{
			{tr.LayoutTwoCols, "2-columns"},
			{tr.LayoutMainStack, "main-stack"},
			{tr.LayoutGrid2x2, "2x2-grid"},
			{tr.LayoutThreeCols, "3-columns"},
		}
		for _, pr := range presets {
			pr := pr
			add(entry{
				ID:    "layout-" + pr.id,
				Group: tr.GroupLayouts,
				Title: pr.title,
				Icon:  lucide.LayoutGrid,
				Run:   func() { store.Dispatch("layout.preset", map[string]any{"preset": pr.id}) },
			})
		}

		// Saved Command Snippets
		for _, sn := range store.Snippets.Get() {
			sn := sn
			add(entry{
				ID:       "snip-" + sn.ID,
				Group:    tr.GroupSnippets,
				Title:    sn.Title,
				Subtitle: sn.Command,
				Icon:     lucide.Bookmark,
				Run:      func() { store.RunSnippet(sn, false) },
			})
		}

		// Ghostty Themes (popular when empty query, full list when searching)
		themeNames := state.PopularThemes
		if q != "" {
			themeNames = terminal.GhosttyThemes()
		}
		themeHits := 0
		for _, name := range themeNames {
			name := name
			if q == "" || fuzzyMatch(q, name+" theme") {
				th := theme.ResolveTerminalTheme(name, store.IsDark())
				add(entry{
					ID:       "theme-" + name,
					Group:    tr.GroupThemes,
					Title:    name,
					Icon:     lucide.Palette,
					Swatches: []core.Color{th.Background, th.Palette[1], th.Palette[2], th.Palette[4], th.Palette[5]},
					Run:      func() { store.Dispatch("client.theme.change", map[string]any{"theme": name}) },
				})
				themeHits++
				if themeHits >= 12 {
					break
				}
			}
		}

		return out
	}

	executeSelected := func() {
		items := allEntries()
		if len(items) == 0 {
			return
		}
		idx := selected.Get()
		if idx < 0 || idx >= len(items) {
			idx = 0
		}
		store.PaletteOpen.Set(false)
		items[idx].Run()
	}

	cx.OnKeyWith("escape", core.KeyOptions{When: core.KeyAlways}, func() {
		store.PaletteOpen.Set(false)
	})
	cx.OnKeyWith("down", core.KeyOptions{When: core.KeyAlways}, func() {
		n := len(allEntries())
		if n > 0 {
			selected.Update(func(i int) int { return (i + 1) % n })
		}
	})
	cx.OnKeyWith("up", core.KeyOptions{When: core.KeyAlways}, func() {
		n := len(allEntries())
		if n > 0 {
			selected.Update(func(i int) int { return (i - 1 + n) % n })
		}
	})
	cx.OnKeyWith("enter", core.KeyOptions{When: core.KeyAlways}, executeSelected)

	scrimMotion := core.NewMotion(cx, &motion.ScrimEnter)
	scrimMotion.Exit(motion.ScrimExit)
	cardMotion := core.NewMotion(cx, &motion.ModalEnter)
	cardMotion.Exit(motion.ModalExit)

	return core.View{
		TestID: "palette-overlay",
		Style: core.Style{
			Position:   core.Absolute,
			Left:       core.Pt(0),
			Top:        core.Pt(0),
			Right:      core.Pt(0),
			Bottom:     core.Pt(0),
			ZIndex:     100,
			AlignItems: core.AlignCenter,
			Padding:    core.Edges{Top: 68, Left: 16, Right: 16},
		},
		Children: []core.Node{
			// Frosted animated backdrop
			core.View{
				OnPress: func(core.PressEvent) { store.PaletteOpen.Set(false) },
				StyleFunc: func() core.Style {
					return core.Style{
						Position:        core.Absolute,
						Left:            core.Pt(0),
						Top:             core.Pt(0),
						Right:           core.Pt(0),
						Bottom:          core.Pt(0),
						Background:      store.Palette().ModalScrim,
						BackdropFilters: []core.Filter{core.Blur(8)},
						Animated:        scrimMotion.Style(),
					}
				},
			},
			// Frosted glass Spotlight-style palette card
			core.View{
				TestID: "palette-modal",
				StyleFunc: func() core.Style {
					p := store.Palette()
					s := core.Style{
						Width:           core.Pct(100),
						MaxWidth:        core.Pt(560),
						MaxHeight:       core.Pt(456),
						CornerRadius:    14,
						BorderCurve:     core.BorderCurveContinuous,
						Overflow:        core.Hidden,
						Background:      p.GlassBG,
						BackdropFilters: []core.Filter{core.Blur(32)},
						BorderWidth:     1,
						BorderColor:     p.Border,
						Shadows:         motion.ModalShadows(p.Dark),
						Animated:        cardMotion.Style(),
					}
					if !p.Dark {
						s.GlassEffect = core.GlassRegular
					}
					return s
				},
				Children: []core.Node{
					// Search input row
					core.View{
						StyleFunc: func() core.Style {
							p := store.Palette()
							return core.Style{
								Direction:    core.Row,
								AlignItems:   core.AlignCenter,
								Gap:          8,
								Height:       core.Pt(44),
								Padding:      core.Symmetric(0, 14),
								Borders:      core.Edges{Bottom: 1},
								BorderColors: core.EdgeColors{Bottom: p.Hairline},
								FlexShrink:   core.NoShrink,
							}
						},
						Children: []core.Node{
							ui.Icon(lucide.Search, 15, func() core.Color { return store.Palette().Accent }),
							core.Input{
								TestID:      "palette-input",
								AutoFocus:   true,
								Placeholder: store.Strings().PalettePlaceholder,
								Value:       query.Get,
								OnChange: func(text string) {
									query.Set(text)
									selected.Set(0)
								},
								OnSubmit: func(string) { executeSelected() },
								Style:    core.Style{FlexGrow: 1, Height: core.Pt(34), FontSize: 13},
								StyleFunc: func() core.Style {
									p := store.Palette()
									return core.Style{Color: p.Text, PlaceholderColor: p.TextFaint}
								},
							},
						},
					},
					// Grouped results
					core.Scroll{
						Style: core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), MinHeight: core.Pt(0), Padding: core.Edges{Top: 6, Bottom: 12, Left: 8, Right: 8}},
						Children: []core.Node{
							core.Dynamic(func(cx *core.Scope) core.Node {
								items := allEntries()
								sel := selected.Get()
								p := store.Palette()
								if len(items) == 0 {
									return core.View{
										Style: core.Style{Padding: core.All(24), AlignItems: core.AlignCenter},
										Children: []core.Node{
											core.Text{Content: store.Strings().NoResults, Style: core.Style{FontSize: 12, Color: p.TextFaint}},
										},
									}
								}
								var rows []core.Node
								lastGroup := ""
								for i, item := range items {
									i, item := i, item
									if item.Group != lastGroup {
										lastGroup = item.Group
										rows = append(rows, core.View{
											Style: core.Style{Padding: core.Edges{Top: 6, Bottom: 3, Left: 8}},
											Children: []core.Node{
												core.Text{
													Content: strings.ToUpper(item.Group),
													Style:   core.Style{FontSize: 10, FontWeight: ui.Bold, Color: p.TextFaint},
												},
											},
										})
									}
									isSel := i == sel
									bg := core.RGBA(0, 0)
									if isSel {
										bg = p.ActiveBG
									}
									var right []core.Node
									if len(item.Swatches) > 0 {
										var dots []core.Node
										for _, c := range item.Swatches {
											dots = append(dots, core.View{
												Style: core.Style{
													Width:        core.Pt(10),
													Height:       core.Pt(10),
													CornerRadius: 3,
													Background:   c,
													BorderWidth:  1,
													BorderColor:  p.Hairline,
												},
											})
										}
										right = append(right, core.View{
											Style:    core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 3},
											Children: dots,
										})
									}
									if item.Shortcut != "" {
										right = append(right, core.View{
											Style: core.Style{
												Padding:      core.Symmetric(2, 6),
												CornerRadius: 5,
												Background:   p.InputBG,
												BorderWidth:  1,
												BorderColor:  p.Hairline,
											},
											Children: []core.Node{
												core.Text{
													Content: item.Shortcut,
													Style:   core.Style{FontSize: 10, FontFamily: ui.Mono, Color: p.TextMuted},
												},
											},
										})
									}
									iconColor := p.TextFaint
									if isSel {
										iconColor = p.Accent
									}
									leftChildren := []core.Node{}
									if item.Icon != nil {
										leftChildren = append(leftChildren, ui.Icon(item.Icon, 13.5, ui.Fixed(iconColor)))
									}
									leftChildren = append(leftChildren,
										core.Text{
											Content:  item.Title,
											MaxLines: 1,
											Style:    core.Style{FontSize: 12.5, FontWeight: ui.Medium, Color: p.Text},
										},
									)
									if item.Subtitle != "" {
										leftChildren = append(leftChildren, core.Text{
											Content:  item.Subtitle,
											MaxLines: 1,
											Style:    core.Style{FontSize: 11, Color: p.TextFaint},
										})
									}
									rows = append(rows, core.View{
										TestID: fmt.Sprintf("palette-item-%d", i),
										OnPress: func(core.PressEvent) {
											store.PaletteOpen.Set(false)
											item.Run()
										},
										Style: core.Style{
											Direction:      core.Row,
											AlignItems:     core.AlignCenter,
											JustifyContent: core.JustifySpaceBetween,
											Height:         core.Pt(36),
											Padding:        core.Symmetric(0, 11),
											CornerRadius:   9,
											BorderCurve:    core.BorderCurveContinuous,
											Background:     bg,
											Cursor:         core.CursorPointer,
											Transition:     motion.FastTransition,
											Hover:          &core.Style{Background: p.HoverBG},
											Active:         motion.PressScale(),
										},
										Children: []core.Node{
											core.View{
												Style:    core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 9, FlexGrow: 1, MinWidth: core.Pt(0)},
												Children: leftChildren,
											},
											core.View{
												Style:    core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 8},
												Children: right,
											},
										},
									})
								}
								return core.View{Children: rows}
							}),
						},
					},
					// Keyboard hints footer bar
					core.View{
						StyleFunc: func() core.Style {
							p := store.Palette()
							return core.Style{
								Direction:      core.Row,
								AlignItems:     core.AlignCenter,
								JustifyContent: core.JustifySpaceBetween,
								Height:         core.Pt(32),
								Padding:        core.Symmetric(0, 14),
								Borders:        core.Edges{Top: 1},
								BorderColors:   core.EdgeColors{Top: p.Hairline},
								FlexShrink:     core.NoShrink,
							}
						},
						Children: []core.Node{
							core.View{
								Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 12},
								Children: []core.Node{
									keyHintChip(store, "↑↓", "Navigate"),
									keyHintChip(store, "↵", "Select"),
									keyHintChip(store, "Esc", "Close"),
								},
							},
							ui.Text("Weft", 10.5, ui.Medium, func() core.Color { return store.Palette().TextFaint }),
						},
					},
				},
			},
		},
	}
}

func keyHintChip(store *state.Store, k, label string) core.Node {
	return core.View{
		Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 5},
		Children: []core.Node{
			core.View{
				StyleFunc: func() core.Style {
					p := store.Palette()
					return core.Style{
						Padding:      core.Symmetric(1, 5),
						CornerRadius: 4,
						Background:   p.InputBG,
						BorderWidth:  1,
						BorderColor:  p.Hairline,
					}
				},
				Children: []core.Node{
					ui.Text(k, 9.5, ui.Medium, func() core.Color { return store.Palette().TextMuted }),
				},
			},
			ui.Text(label, 10.5, ui.Regular, func() core.Color { return store.Palette().TextFaint }),
		},
	}
}

func formatShortcut(s string) string {
	if s == "" {
		return ""
	}
	parts := strings.Fields(s)
	for i, part := range parts {
		tokens := strings.Split(part, "+")
		var b strings.Builder
		for _, tok := range tokens {
			switch tok {
			case "mod":
				b.WriteString("⌘")
			case "shift":
				b.WriteString("⇧")
			case "alt":
				b.WriteString("⌥")
			case "ctrl":
				b.WriteString("⌃")
			default:
				b.WriteString(strings.ToUpper(tok))
			}
		}
		parts[i] = b.String()
	}
	return strings.Join(parts, " ")
}

func fuzzyMatch(query, target string) bool {
	target = strings.ToLower(target)
	if strings.Contains(target, query) {
		return true
	}
	qi := 0
	qr := []rune(query)
	for _, r := range target {
		if r == qr[qi] {
			qi++
			if qi == len(qr) {
				return true
			}
		}
	}
	return false
}
