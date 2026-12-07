package pane

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/nsgo-dev/nsgo/base/terminal"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/desktop"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"
	uiterminal "github.com/nsgo-dev/nsgo/ui/terminal"
	"github.com/nsgo-dev/weft-app/apps/terminal/internal/motion"
	"github.com/nsgo-dev/weft-app/apps/terminal/internal/state"
	"github.com/nsgo-dev/weft-app/apps/terminal/internal/theme"
	"github.com/nsgo-dev/weft-app/pkg/protocol"
)

// View renders a single terminal pane: compact header, Ghostty VT view,
// Find bar overlay, and Vim-style Copy Mode overlay.
type View struct {
	Store       *state.Store
	BlockID     string
	ShowHeader  bool
	IsFloating  bool
	IsFocused   bool
	IsZoomed    bool
	MultiPane   bool
	TestID      string
}

func (v View) Render(cx *core.Scope) core.Node {
	store := v.Store
	blk := store.Blocks[v.BlockID]
	if blk == nil {
		return core.View{Style: ui.FillRest}
	}

	paneTestID := v.TestID
	if paneTestID == "" {
		paneTestID = "pane-" + v.BlockID
	}
	fileDragOver := core.NewSignal(cx, false)

	return core.View{
		TestID:  paneTestID,
		MatchID: "pane-" + v.BlockID,
		OnPressDown: func(core.PressEvent) {
			if !v.IsFocused {
				store.FocusBlock(v.BlockID)
			}
		},
		OnFileDragEnter: func() {
			fileDragOver.Set(true)
		},
		OnFileDragLeave: func() {
			fileDragOver.Set(false)
		},
		OnFileDrop: func(uris []string) {
			fileDragOver.Set(false)
			if blk.ReadOnly {
				store.Notify(store.Strings().PaneLockedNotice)
				return
			}
			quoted := state.FormatDroppedPaths(uris)
			if quoted != "" && blk.Terminal != nil {
				blk.Terminal.Paste(quoted + " ")
			}
		},
		OnContextMenu: func(ev core.ContextMenuEvent) {
			if !desktop.IsAvailable(cx) {
				return
			}
			store.FocusBlock(v.BlockID)
			tr := store.Strings()
			lockLabel := tr.ReadOnlyLock
			if blk.ReadOnly {
				lockLabel = tr.ReadOnlyUnlock
			}
			broadcastChecked := false
			if w := store.ActiveWindow(); w != nil {
				broadcastChecked = w.Broadcast
			}
			desktop.PopupMenu(cx, []desktop.MenuItem{
				{Label: tr.MenuCopy, Shortcut: "mod+c", OnSelect: func() { store.Dispatch("pane.copy", nil) }},
				{Label: tr.MenuPaste, Shortcut: "mod+v", Disabled: blk.ReadOnly, OnSelect: func() { store.Dispatch("pane.paste", nil) }},
				{Label: tr.MenuSelectAll, OnSelect: func() { store.Dispatch("pane.select_all", nil) }},
				{Separator: true},
				{Label: tr.MenuFind, Shortcut: "mod+f", OnSelect: func() { store.Dispatch("client.find.open", nil) }},
				{Label: tr.QuickSelect, Shortcut: "shift+mod+o", OnSelect: func() { store.Dispatch("client.quick_select.toggle", nil) }},
				{Label: tr.Snippets, Shortcut: "shift+mod+s", OnSelect: func() { store.Dispatch("client.snippets.toggle", nil) }},
				{Separator: true},
				{Label: tr.SplitRight, Shortcut: "mod+d", OnSelect: func() { store.Dispatch("pane.split", map[string]any{"direction": "right"}) }},
				{Label: tr.SplitDown, Shortcut: "shift+mod+d", OnSelect: func() { store.Dispatch("pane.split", map[string]any{"direction": "down"}) }},
				{Label: tr.SwapNextPane, OnSelect: func() { store.Dispatch("pane.swap_next", nil) }},
				{Label: tr.BalanceSplits, OnSelect: func() { store.Dispatch("pane.balance", nil) }},
				{Label: tr.ZoomPane, Shortcut: "shift+mod+z", OnSelect: func() { store.Dispatch("pane.zoom", map[string]any{"block_id": v.BlockID}) }},
				{Label: tr.FloatPane, OnSelect: func() { store.Dispatch("pane.float", map[string]any{"block_id": v.BlockID}) }},
				{Separator: true},
				{Label: lockLabel, Checked: blk.ReadOnly, OnSelect: func() { store.Dispatch("pane.readonly.toggle", map[string]any{"block_id": v.BlockID}) }},
				{Label: tr.BroadcastInput, Checked: broadcastChecked, OnSelect: func() { store.Dispatch("pane.broadcast.toggle", nil) }},
				{Label: tr.Inspector, Shortcut: "alt+mod+i", Checked: store.InspectorOpen.Get(), OnSelect: func() { store.Dispatch("client.inspector.toggle", nil) }},
				{Separator: true},
				{Label: tr.CopyScrollback, OnSelect: func() { store.Dispatch("pane.scrollback.copy", nil) }},
				{Label: tr.ExportTranscript, OnSelect: func() { store.Dispatch("pane.scrollback.export", nil) }},
				{Label: tr.MenuClear, OnSelect: func() { store.Dispatch("weft.terminal.clear", nil) }},
				{Label: tr.MenuReset, OnSelect: func() { store.Dispatch("weft.terminal.reset", nil) }},
				{Separator: true},
				{Label: tr.Close, Shortcut: "mod+w", OnSelect: func() { store.Dispatch("pane.close", map[string]any{"block_id": v.BlockID}) }},
			}, ev.PagePosition, nil)
		},
		StyleFunc: func() core.Style {
			p := store.Palette()
			st := store.Settings.Get()
			op := core.Alpha(1)
			if !v.IsFocused && st.InactivePaneDimming && v.MultiPane && !v.IsFloating {
				op = core.Alpha(0.76)
			}
			// Edge-to-edge minimalist panes: subtle top accent bar on focused multi-pane, no heavy outer box.
			var topBorder core.Points
			var topColor core.Color
			if v.IsFocused && st.ActivePaneBorder && v.MultiPane && !v.IsFloating {
				topBorder = 2
				topColor = p.Accent
			}
			return core.Style{
				FlexGrow:     1,
				FlexShrink:   core.Shrink(1),
				MinWidth:     core.Pt(0),
				MinHeight:    core.Pt(0),
				Position:     core.Relative,
				Overflow:     core.Hidden,
				Background:   p.TermBG,
				Borders:      core.Edges{Top: topBorder},
				BorderColors: core.EdgeColors{Top: topColor},
				Opacity:      op,
				Transition:   motion.PaneTransition,
			}
		},
		Children: []core.Node{
			// Optional compact pane header bar
			core.Show{
				When: func() bool {
					if v.IsFloating {
						return false
					}
					mode := store.Settings.Get().PaneHeaders
					if mode == "never" {
						return false
					}
					if mode == "always" {
						return true
					}
					store.StatusRev.Get()
					return v.ShowHeader || v.MultiPane || v.IsZoomed || blk.ReadOnly
				},
				Then: func(cx *core.Scope) core.Node {
					return v.renderHeader(cx, blk)
				},
			},
			// Terminal view wrapped in Dynamic that follows visual settings & passKeys only
			core.View{
				Style: core.Style{
					FlexGrow:   1,
					FlexShrink: core.Shrink(1),
					MinWidth:   core.Pt(0),
					MinHeight:  core.Pt(0),
					Position:   core.Relative,
					Overflow:   core.Hidden,
				},
				Children: []core.Node{
					core.Dynamic(func(cx *core.Scope) core.Node {
						st := store.Settings.Get()
						store.KeymapRev.Get()
						lightTh := theme.ResolveTerminalTheme(st.LightTheme, false)
						darkTh := theme.ResolveTerminalTheme(st.DarkTheme, true)
						switch st.ColorScheme {
						case "dark":
							lightTh = darkTh
						case "light":
							darkTh = lightTh
						}
						padColor := terminal.PaddingBackground
						if st.FillPaddingWithProgramColor {
							padColor = terminal.PaddingExtend
						}
						termTestID := "terminal-" + v.BlockID
						if v.IsFocused {
							termTestID = "terminal-active"
						}
						if blk.Terminal == nil {
							return core.View{
								Style: core.Style{FlexGrow: 1, AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter},
								Children: []core.Node{
									ui.Text(store.Strings().NoPanes, 12, ui.Regular, func() core.Color { return store.Palette().TextMuted }),
								},
							}
						}
						return uiterminal.View{
							Terminal:            blk.Terminal,
							Ref:                 blk.Ref,
							TestID:              termTestID,
							Label:               blk.Title,
							AutoFocus:           v.IsFocused && !store.HasModalOpen() && !blk.FindOpen && !blk.CopyMode.Active && !blk.ReadOnly,
							Theme:               lightTh,
							DarkTheme:           darkTh,
							Font:                core.Font{Family: st.FontFamily, Size: core.Points(st.FontSize)},
							Padding:             terminal.Padding{X: core.Points(st.PanePaddingX), Y: core.Points(st.PanePaddingY)},
							PaddingColor:        padColor,
							MinimumContrast:     st.MinimumContrast,
							OptionAsMeta:        st.OptionAsMeta,
							AllowClipboardRead:  st.AllowClipboardRead,
							AllowClipboardWrite: st.AllowClipboardWrite,
							NoLinkHighlight:     st.NoLinkHighlight,
							PassKeys:            store.PassKeys(),
							OnFocus: func() {
								if !v.IsFocused {
									store.FocusBlock(v.BlockID)
								}
							},
							Style: core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), MinHeight: core.Pt(0)},
						}
					}),
					// Animated Find Bar overlay
					core.Presence{
						When: func() bool {
							store.Rev.Get()
							return blk.FindOpen
						},
						Then: func(cx *core.Scope) core.Node {
							return v.renderFindBar(cx, blk)
						},
					},
					// Animated Copy Mode overlay
					core.Presence{
						When: func() bool {
							store.Rev.Get()
							return blk.CopyMode.Active
						},
						Then: func(cx *core.Scope) core.Node {
							return v.renderCopyMode(cx, blk)
						},
					},
					// Drag-and-drop file path overlay
					core.Show{
						When: fileDragOver.Get,
						Then: func(cx *core.Scope) core.Node {
							p := store.Palette()
							return core.View{
								PointerEvents: core.PointerEventsNone,
								Style: core.Style{
									Position:        core.Absolute,
									Left:            core.Pt(8),
									Top:             core.Pt(8),
									Right:           core.Pt(8),
									Bottom:          core.Pt(8),
									ZIndex:          45,
									CornerRadius:    12,
									BorderCurve:     core.BorderCurveContinuous,
									Background:      theme.WithAlpha(p.Accent, 0.14),
									BackdropFilters: []core.Filter{core.Blur(10)},
									BorderWidth:     2,
									BorderStyle:     core.BorderDashed,
									BorderColor:     p.Accent,
									AlignItems:      core.AlignCenter,
									JustifyContent:  core.JustifyCenter,
									Gap:             8,
								},
								Children: []core.Node{
									ui.Icon(lucide.FileInput, 22, ui.Fixed(p.Accent)),
									core.Text{
										Content: store.Strings().DropToInsertPath,
										Style:   core.Style{FontSize: 13, FontWeight: ui.Semibold, Color: p.Text},
									},
								},
							}
						},
					},
				},
			},
		},
	}
}

func (v View) renderHeader(cx *core.Scope, blk *state.BlockState) core.Node {
	store := v.Store
	headerHovered := core.NewSignal(cx, false)
	return core.View{
		TestID: "pane-header-" + v.BlockID,
		OnMouseEnter: func(core.MouseEvent) {
			headerHovered.Set(true)
		},
		OnMouseLeave: func(core.MouseEvent) {
			headerHovered.Set(false)
		},
		StyleFunc: func() core.Style {
			p := store.Palette()
			return core.Style{
				Direction:      core.Row,
				AlignItems:     core.AlignCenter,
				JustifyContent: core.JustifySpaceBetween,
				Height:         core.Pt(26),
				Padding:        core.Symmetric(0, 10),
				Gap:            8,
				FlexShrink:     core.NoShrink,
				Background:     p.TermBG,
				Borders:        core.Edges{Bottom: 1},
				BorderColors:   core.EdgeColors{Bottom: p.Hairline},
				Transition:     motion.FastTransition,
			}
		},
		Children: []core.Node{
			// Left: pulsing status dot + title + short cwd + status badge
			core.View{
				Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 7, FlexGrow: 1, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0), Overflow: core.Hidden},
				Children: []core.Node{
					core.Dynamic(func(cx *core.Scope) core.Node {
						store.StatusRev.Get()
						p := store.Palette()
						col := p.TextFaint
						pulsing := false
						if blk.Status.State != "" && blk.Status.State != protocol.ProgramStateIdle {
							col = p.StatusColor(blk.Status.State)
							pulsing = blk.Status.State == protocol.ProgramStateWorking || blk.Status.State == protocol.ProgramStateBlocked
						} else if v.IsFocused {
							col = p.Accent
						}
						return motion.PulseDot{Color: col, Size: 6.5, Active: pulsing}
					}),
					core.Text{
						ContentFunc: func() string {
							store.StatusRev.Get()
							if blk.Title != "" {
								return blk.Title
							}
							return blk.Label
						},
						MaxLines: 1,
						Style:    core.Style{FontSize: 11, FontWeight: ui.Medium, FlexShrink: core.Shrink(1)},
						StyleFunc: func() core.Style {
							p := store.Palette()
							c := p.TextMuted
							if v.IsFocused {
								c = p.Text
							}
							return core.Style{Color: c}
						},
					},
					core.Text{
						ContentFunc: func() string {
							store.StatusRev.Get()
							return shortDir(blk.Pwd)
						},
						MaxLines: 1,
						Style:    core.Style{FontSize: 10, FlexShrink: core.Shrink(2)},
						StyleFunc: func() core.Style {
							return core.Style{Color: store.Palette().TextFaint}
						},
					},
					// Live OSC 7501 status badge
					core.Dynamic(func(cx *core.Scope) core.Node {
						store.StatusRev.Get()
						st := blk.Status
						if st.State == "" || st.State == protocol.ProgramStateIdle {
							return core.Group{}
						}
						p := store.Palette()
						sc := p.StatusColor(st.State)
						label := statusLabel(store, st)
						return core.View{
							TestID: "pane-status-" + st.State,
							Style: core.Style{
								Direction:    core.Row,
								AlignItems:   core.AlignCenter,
								Padding:      core.Symmetric(1, 6),
								CornerRadius: 9,
								Background:   theme.WithAlpha(sc, 0.16),
								BorderWidth:  1,
								BorderColor:  theme.WithAlpha(sc, 0.35),
								FlexShrink:   core.NoShrink,
							},
							Children: []core.Node{
								core.Text{
									Content: label,
									Style:   core.Style{FontSize: 10, FontWeight: ui.Semibold, Color: sc},
								},
							},
						}
					}),
					// Read-Only Lock pill
					core.Show{
						When: func() bool {
							store.StatusRev.Get()
							return blk.ReadOnly
						},
						Then: func(cx *core.Scope) core.Node {
							return core.View{
								TestID: "pane-readonly-badge",
								OnPress: func(core.PressEvent) {
									store.Dispatch("pane.readonly.toggle", map[string]any{"block_id": v.BlockID})
								},
								StyleFunc: func() core.Style {
									p := store.Palette()
									return core.Style{
										Direction:    core.Row,
										AlignItems:   core.AlignCenter,
										Gap:          4,
										Padding:      core.Symmetric(1.5, 6),
										CornerRadius: 9,
										Background:   theme.WithAlpha(p.StatusBlocked, 0.16),
										BorderWidth:  1,
										BorderColor:  theme.WithAlpha(p.StatusBlocked, 0.35),
										Cursor:       core.CursorPointer,
									}
								},
								Children: []core.Node{
									ui.Icon(lucide.Lock, 9.5, func() core.Color { return store.Palette().StatusBlocked }),
									ui.Text(store.Strings().PaneLockedBadge, 9.5, ui.Semibold, func() core.Color { return store.Palette().StatusBlocked }),
								},
							}
						},
					},
					// Exited pill
					core.Show{
						When: func() bool {
							store.StatusRev.Get()
							return blk.Exited
						},
						Then: func(cx *core.Scope) core.Node {
							return core.View{
								StyleFunc: func() core.Style {
									p := store.Palette()
									return core.Style{Padding: core.Symmetric(1, 5), CornerRadius: 4, Background: theme.WithAlpha(p.StatusError, 0.18)}
								},
								Children: []core.Node{
									ui.Text(store.Strings().Exited, 9, ui.Bold, func() core.Color { return store.Palette().StatusError }),
								},
							}
						},
					},
				},
			},
			// Right: quiet micro-actions — hidden at rest, fade in cleanly on pane header hover
			core.View{
				StyleFunc: func() core.Style {
					op := core.Alpha(0)
					if headerHovered.Get() {
						op = core.Alpha(1)
					}
					return core.Style{
						Direction:  core.Row,
						AlignItems: core.AlignCenter,
						Gap:        2,
						FlexShrink: core.NoShrink,
						Opacity:    op,
						Transition: motion.HoverTransition,
					}
				},
				Children: []core.Node{
					microBtn(store, lucide.Columns2, store.Strings().SplitRight, "pane-split-right-"+v.BlockID, func() {
						store.FocusBlock(v.BlockID)
						store.Dispatch("pane.split", map[string]any{"direction": "right"})
					}),
					microBtn(store, lucide.PictureInPicture2, store.Strings().FloatPane, "pane-float-"+v.BlockID, func() {
						store.Dispatch("pane.float", map[string]any{"block_id": v.BlockID})
					}),
					microBtn(store, lucide.Maximize2, store.Strings().ZoomPane, "pane-zoom-"+v.BlockID, func() {
						store.Dispatch("pane.zoom", map[string]any{"block_id": v.BlockID})
					}),
					microBtn(store, lucide.X, store.Strings().Close, "pane-close-"+v.BlockID, func() {
						store.Dispatch("pane.close", map[string]any{"block_id": v.BlockID})
					}),
				},
			},
		},
	}
}

func (v View) renderFindBar(cx *core.Scope, blk *state.BlockState) core.Node {
	store := v.Store
	query := core.NewSignal(cx, blk.FindQuery)

	cx.OnKeyWith("escape", core.KeyOptions{When: core.KeyAlways}, func() {
		store.Dispatch("client.find.close", nil)
	})

	barMotion := core.NewMotion(cx, &motion.BarSlideDownEnter)
	barMotion.Exit(motion.BarSlideDownExit)

	return core.View{
		TestID: "find-bar",
		StyleFunc: func() core.Style {
			p := store.Palette()
			return core.Style{
				Position:        core.Absolute,
				Top:             core.Pt(10),
				Right:           core.Pt(12),
				ZIndex:          30,
				Direction:       core.Row,
				AlignItems:      core.AlignCenter,
				Gap:             6,
				Padding:         core.Symmetric(6, 10),
				CornerRadius:    10,
				BorderCurve:     core.BorderCurveContinuous,
				Background:      p.GlassBG,
				BackdropFilters: []core.Filter{core.Blur(22)},
				BorderWidth:     1,
				BorderColor:     p.Border,
				Shadows:         motion.ModalShadows(p.Dark),
				Animated:        barMotion.Style(),
			}
		},
		Children: []core.Node{
			ui.Icon(lucide.Search, 13, func() core.Color { return store.Palette().TextMuted }),
			core.Input{
				TestID:      "find-input",
				AutoFocus:   true,
				Placeholder: store.Strings().FindPlaceholder,
				Value:       query.Get,
				OnChange: func(text string) {
					query.Set(text)
					store.ApplySearchQuery(v.BlockID, text)
				},
				OnSubmit: func(string) {
					store.Dispatch("client.find.next", nil)
				},
				Style: core.Style{Width: core.Pt(176), Height: core.Pt(24), FontSize: 12, Padding: core.Symmetric(0, 6)},
				StyleFunc: func() core.Style {
					p := store.Palette()
					return core.Style{Color: p.Text, PlaceholderColor: p.TextFaint}
				},
			},
			core.Text{
				TestID: "find-count",
				ContentFunc: func() string {
					store.StatusRev.Get()
					st := blk.SearchStatus
					if st.Text == "" {
						return ""
					}
					if st.Total == 0 {
						return store.Strings().FindNoMatches
					}
					return fmt.Sprintf("%d of %d", st.Selected, st.Total)
				},
				Style: core.Style{FontSize: 11, FontVariant: core.FontTabularNums},
				StyleFunc: func() core.Style {
					return core.Style{Color: store.Palette().TextMuted}
				},
			},
			microBtn(store, lucide.ArrowUp, store.Strings().FindPrev, "find-prev", func() {
				store.Dispatch("client.find.previous", nil)
			}),
			microBtn(store, lucide.ArrowDown, store.Strings().FindNext, "find-next", func() {
				store.Dispatch("client.find.next", nil)
			}),
			microBtn(store, lucide.X, store.Strings().Close, "find-close", func() {
				store.Dispatch("client.find.close", nil)
			}),
		},
	}
}

func (v View) renderCopyMode(cx *core.Scope, blk *state.BlockState) core.Node {
	store := v.Store

	bindCopyKey := func(k string) {
		cx.OnKeyWith(k, core.KeyOptions{When: core.KeyAlways}, func() {
			if !blk.CopyMode.Active {
				return
			}
			yanked, exit, handled := HandleCopyModeKey(&blk.CopyMode, k)
			if !handled {
				return
			}
			if yanked != "" {
				cx.SetClipboard(yanked)
				store.Notify(store.Strings().CopiedText)
			}
			if exit {
				store.Dispatch("pane.copy_mode.exit", nil)
			} else {
				store.StatusRev.Update(func(n uint64) uint64 { return n + 1 })
			}
		})
	}
	for _, k := range []string{"h", "j", "k", "l", "left", "down", "up", "right", "w", "b", "0", "shift+4", "g", "shift+g", "v", "shift+v", "y", "q", "escape"} {
		bindCopyKey(k)
	}

	copyMotion := core.NewMotion(cx, &motion.ToastEnter)
	copyMotion.Exit(motion.ToastExit)

	return core.View{
		TestID: "copy-mode-banner",
		StyleFunc: func() core.Style {
			p := store.Palette()
			return core.Style{
				Position:        core.Absolute,
				Right:           core.Pt(12),
				Bottom:          core.Pt(12),
				ZIndex:          30,
				Direction:       core.Row,
				AlignItems:      core.AlignCenter,
				Gap:             8,
				Padding:         core.Symmetric(6, 11),
				CornerRadius:    10,
				BorderCurve:     core.BorderCurveContinuous,
				Background:      p.GlassBG,
				BackdropFilters: []core.Filter{core.Blur(22)},
				BorderWidth:     1,
				BorderColor:     p.PaneBorder,
				Shadows:         motion.ModalShadows(p.Dark),
				Animated:        copyMotion.Style(),
			}
		},
		Children: []core.Node{
			core.View{
				StyleFunc: func() core.Style {
					p := store.Palette()
					return core.Style{Padding: core.Symmetric(2, 6), CornerRadius: 4, Background: p.Accent}
				},
				Children: []core.Node{
					core.Text{
						TestID: "copy-mode-label",
						ContentFunc: func() string {
							store.StatusRev.Get()
							tr := store.Strings()
							switch blk.CopyMode.Mode {
							case "visual":
								return tr.CopyModeVisual
							case "line":
								return tr.CopyModeLine
							default:
								return tr.CopyMode
							}
						},
						Style: core.Style{FontSize: 10, FontWeight: ui.Bold},
						StyleFunc: func() core.Style {
							return core.Style{Color: store.Palette().OnAccent}
						},
					},
				},
			},
			core.Text{
				TestID: "copy-mode-pos",
				ContentFunc: func() string {
					store.StatusRev.Get()
					return fmt.Sprintf("Ln %d, Col %d", blk.CopyMode.Row+1, blk.CopyMode.Col+1)
				},
				Style: core.Style{FontSize: 11, FontVariant: core.FontTabularNums},
				StyleFunc: func() core.Style {
					return core.Style{Color: store.Palette().Text}
				},
			},
			core.Text{
				Content: "hjkl · v/V · y · esc",
				Style:   core.Style{FontSize: 10},
				StyleFunc: func() core.Style {
					return core.Style{Color: store.Palette().TextMuted}
				},
			},
			microBtn(store, lucide.X, store.Strings().Close, "copy-mode-exit", func() {
				store.Dispatch("pane.copy_mode.exit", nil)
			}),
		},
	}
}

func microBtn(store *state.Store, icon func() *core.SVG, label, testID string, onPress func()) core.Node {
	return core.View{
		TestID: testID,
		Label:  label,
		OnPress: func(core.PressEvent) {
			if onPress != nil {
				onPress()
			}
		},
		StyleFunc: func() core.Style {
			p := store.Palette()
			return core.Style{
				Width:          core.Pt(22),
				Height:         core.Pt(22),
				CornerRadius:   5,
				BorderCurve:    core.BorderCurveContinuous,
				AlignItems:     core.AlignCenter,
				JustifyContent: core.JustifyCenter,
				Cursor:         core.CursorPointer,
				Transition:     motion.FastTransition,
				Hover:          &core.Style{Background: p.HoverBG},
				Active:         motion.PressScale(),
			}
		},
		Children: []core.Node{
			ui.Icon(icon, 12, func() core.Color { return store.Palette().TextMuted }),
		},
	}
}

func shortDir(dir string) string {
	dir = strings.TrimSpace(dir)
	if dir == "" || dir == "~" {
		return "~"
	}
	base := filepath.Base(dir)
	if base == "" || base == "." || base == "/" {
		return dir
	}
	return base
}

func statusLabel(store *state.Store, st protocol.ProgramStatus) string {
	tr := store.Strings()
	base := tr.StatusIdle
	switch st.State {
	case protocol.ProgramStateWorking:
		base = tr.StatusWorking
	case protocol.ProgramStateBlocked:
		base = tr.StatusBlocked
	case protocol.ProgramStateError:
		base = tr.StatusError
	case protocol.ProgramStateDone:
		base = tr.StatusDone
	}
	if st.Label != "" {
		base = st.Label
	} else if st.Message != "" {
		msg := st.Message
		if len(msg) > 22 {
			msg = msg[:22] + "…"
		}
		base = base + " · " + msg
	}
	if st.Progress != nil {
		base = fmt.Sprintf("%s %d%%", base, int(*st.Progress*100+0.5))
	}
	return base
}
