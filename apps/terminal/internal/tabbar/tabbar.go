package tabbar

import (
	"fmt"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/desktop"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"
	"github.com/nsgo-dev/weft-app/apps/terminal/internal/motion"
	"github.com/nsgo-dev/weft-app/apps/terminal/internal/state"
	"github.com/nsgo-dev/weft-app/apps/terminal/internal/theme"
	"github.com/nsgo-dev/weft-app/pkg/layout"
	"github.com/nsgo-dev/weft-app/pkg/protocol"
)

// View renders the unified Weft title/tab bar inside the elevated workspace card:
// smooth traffic-light clearance as sidebar slides, keyed core.Each tabs with a
// spring-gliding Follow pill, Rex-style hover split-tree preview, and grouped right actions.
type View struct {
	Store         *state.Store
	SidebarReveal func() float64
}

func (v View) Render(cx *core.Scope) core.Node {
	store := v.Store
	tabRefs := make(map[string]*core.Ref)
	hoveredWinID := core.NewSignal(cx, "")

	getTabRef := func(id string) *core.Ref {
		r, ok := tabRefs[id]
		if !ok {
			r = &core.Ref{}
			tabRefs[id] = r
		}
		return r
	}

	windowIDs := func() []string {
		store.Rev.Get()
		sess := store.ActiveSession()
		if sess == nil {
			return nil
		}
		ids := make([]string, len(sess.Windows))
		for i, w := range sess.Windows {
			ids[i] = w.WindowID
		}
		return ids
	}

	findWindow := func(id string) (*state.SessionState, *state.WindowState) {
		sess := store.ActiveSession()
		if sess == nil {
			return nil, nil
		}
		for _, w := range sess.Windows {
			if w.WindowID == id {
				return sess, w
			}
		}
		return sess, nil
	}

	return core.View{
		Style: core.Style{Position: core.Relative, FlexShrink: core.NoShrink, ZIndex: 20},
		Children: []core.Node{
			core.View{
				TestID:  "tabbar",
				Desktop: core.DesktopViewProps{WindowDrag: core.WindowDragOn},
				StyleFunc: func() core.Style {
					p := store.Palette()
					h := core.Points(44)
					if store.Settings.Get().CompactToolbar {
						h = 36
					}
					rev := 0.0
					if v.SidebarReveal != nil {
						rev = v.SidebarReveal()
					} else if store.SidebarOpen.Get() {
						rev = 1.0
					}
					leftPad := core.Points(10)
					if desktop.IsAvailable(cx) {
						if tb := desktop.TitleBar(cx); tb.Left > 0 {
							// Smoothly glide clear of macOS traffic lights as sidebar slides away.
							closedPad := tb.Left + 10
							leftPad = core.Points(float64(closedPad)*(1-rev) + 10*rev)
						}
					}
					return core.Style{
						Direction:    core.Row,
						AlignItems:   core.AlignCenter,
						Height:       core.Pt(h),
						Padding:      core.Edges{Left: leftPad, Right: 10},
						Gap:          8,
						Background:   p.TermBG,
						Borders:      core.Edges{Bottom: 1},
						BorderColors: core.EdgeColors{Bottom: p.Hairline},
						FlexShrink:   core.NoShrink,
					}
				},
				Children: []core.Node{
					// Sidebar toggle
					toolBtn(store, lucide.PanelLeft, store.Strings().ToggleSidebar, "toolbar-sidebar-toggle", func() bool {
						return store.SidebarOpen.Get()
					}, func() {
						store.Dispatch("client.sidebar.toggle", nil)
					}),

					// Horizontal scrollable keyed tab strip with spring-gliding Follow pill
					core.Scroll{
						Horizontal:    true,
						HideIndicator: true,
						Style:         core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0), Height: core.Pct(100)},
						Children: []core.Node{
							core.View{
								Style: core.Style{
									Direction:  core.Row,
									AlignItems: core.AlignCenter,
									Height:     core.Pct(100),
									Position:   core.Relative,
									Gap:        3,
								},
								Children: []core.Node{
									// Spring-gliding active tab pill (persists across switches!)
									core.View{
										PointerEvents: core.PointerEventsNone,
										Follow: func() *core.Ref {
											store.Rev.Get()
											sess := store.ActiveSession()
											if sess == nil || sess.ActiveWindowID == "" {
												return nil
											}
											return getTabRef(sess.ActiveWindowID)
										},
										FollowTransition: motion.FollowTransition,
										StyleFunc: func() core.Style {
											p := store.Palette()
											bg := core.RGBA(0xffffff, 0.085)
											if !p.Dark {
												bg = core.RGBA(0x000000, 0.06)
											}
											return core.Style{
												Position:     core.Absolute,
												Top:          core.Pt(8),
												Bottom:       core.Pt(8),
												CornerRadius: 8,
												BorderCurve:  core.BorderCurveContinuous,
												Background:   bg,
												BorderWidth:  1,
												BorderColor:  p.Hairline,
											}
										},
									},
									core.Each(windowIDs, func(id string) string { return id }, func(cx *core.Scope, idFn func() string, idxFn func() int) core.Node {
										winID := idFn()
										ref := getTabRef(winID)
										renameBuf := core.NewSignal(cx, "")
										return core.View{
											Ref:     ref,
											Desktop: core.DesktopViewProps{WindowDrag: core.WindowDragOff},
											TestID:  fmt.Sprintf("tab-%d", idxFn()),
											OnPress: func(core.PressEvent) {
												if sess, _ := findWindow(winID); sess != nil {
													store.SelectWindow(sess.SessionID, winID)
												}
											},
											OnContextMenu: func(ev core.ContextMenuEvent) {
												if !desktop.IsAvailable(cx) {
													return
												}
												_, w := findWindow(winID)
												tr := store.Strings()
												muted := w != nil && w.Muted
												unread := w != nil && w.Unread
												bcast := w != nil && w.Broadcast
												curColor := ""
												if w != nil {
													curColor = w.ColorTag
												}
												colorItem := func(key, label string) desktop.MenuItem {
													return desktop.MenuItem{
														Label:   label,
														Checked: curColor == key,
														OnSelect: func() {
															store.Dispatch("client.tab.color", map[string]any{"window_id": winID, "color": key})
														},
													}
												}
												desktop.PopupMenu(cx, []desktop.MenuItem{
													{Label: tr.Rename, OnSelect: func() {
														if w != nil {
															renameBuf.Set(w.Label)
														}
														store.RenamingWindowID.Set(winID)
													}},
													{Label: tr.DuplicateTab, OnSelect: func() {
														store.Dispatch("client.tab.duplicate", map[string]any{"window_id": winID})
													}},
													{Label: tr.TabColor, Items: []desktop.MenuItem{
														colorItem("", tr.ColorNone),
														{Separator: true},
														colorItem("blue", "Blue"),
														colorItem("green", "Green"),
														colorItem("amber", "Amber"),
														colorItem("rose", "Rose"),
														colorItem("purple", "Purple"),
														colorItem("cyan", "Cyan"),
													}},
													{Separator: true},
													{Label: tr.BroadcastInput, Checked: bcast, OnSelect: func() {
														if sess, _ := findWindow(winID); sess != nil {
															store.SelectWindow(sess.SessionID, winID)
														}
														store.Dispatch("pane.broadcast.toggle", nil)
													}},
													{Label: tr.Mute, Checked: muted, OnSelect: func() {
														store.Dispatch("client.tab.mute", map[string]any{"window_id": winID})
													}},
													{Label: tr.MarkUnread, Checked: unread, OnSelect: func() {
														store.Dispatch("client.tab.unread", map[string]any{"window_id": winID})
													}},
													{Separator: true},
													{Label: tr.Close, OnSelect: func() {
														store.Dispatch("client.tab.close", map[string]any{"window_id": winID})
													}},
												}, ev.PagePosition, nil)
											},
											OnMouseEnter: func(core.MouseEvent) {
												hoveredWinID.Set(winID)
											},
											OnMouseLeave: func(core.MouseEvent) {
												if hoveredWinID.Get() == winID {
													hoveredWinID.Set("")
												}
											},
											StyleFunc: func() core.Style {
												p := store.Palette()
												return core.Style{
													Direction:    core.Row,
													AlignItems:   core.AlignCenter,
													Gap:          7,
													Height:       core.Pt(28),
													Padding:      core.Edges{Left: 11, Right: 7},
													CornerRadius: 8,
													BorderCurve:  core.BorderCurveContinuous,
													FlexShrink:   core.NoShrink,
													Cursor:       core.CursorPointer,
													ZIndex:       1,
													Transition:   motion.HoverTransition,
													Hover:        &core.Style{Background: p.HoverBG},
													Active:       motion.PressScale(),
												}
											},
											Children: []core.Node{
												core.Dynamic(func(cx *core.Scope) core.Node {
													store.Rev.Get()
													store.StatusRev.Get()
													sess, w := findWindow(winID)
													if w == nil {
														return core.Group{}
													}
													p := store.Palette()
													active := sess != nil && sess.ActiveWindowID == winID
													ws := store.WindowStatus(w)
													hasStatus := ws.State != "" && ws.State != protocol.ProgramStateIdle
													pulsing := ws.State == protocol.ProgramStateWorking || ws.State == protocol.ProgramStateBlocked
													dotCol := p.TextFaint
													if w.ColorTag != "" {
														if tc, ok := theme.TagColor(w.ColorTag); ok {
															dotCol = tc
														}
													}
													if hasStatus {
														dotCol = p.StatusColor(ws.State)
													} else if w.ColorTag == "" && active {
														dotCol = p.Accent
													}
													return motion.PulseDot{Color: dotCol, Size: 6, Active: pulsing}
												}),
												core.Show{
													When: func() bool { return store.RenamingWindowID.Get() == winID },
													Then: func(cx *core.Scope) core.Node {
														if renameBuf.Get() == "" {
															if _, w := findWindow(winID); w != nil {
																renameBuf.Set(w.Label)
															}
														}
														cx.OnKeyWith("escape", core.KeyOptions{When: core.KeyAlways}, func() {
															store.RenamingWindowID.Set("")
														})
														return core.Input{
															TestID:    "tab-rename-input",
															AutoFocus: true,
															Value:     renameBuf.Get,
															OnChange:  renameBuf.Set,
															OnSubmit: func(text string) {
																store.Dispatch("client.tab.rename", map[string]any{"window_id": winID, "label": text})
																store.RenamingWindowID.Set("")
															},
															OnBlur: func() {
																if store.RenamingWindowID.Get() == winID {
																	store.Dispatch("client.tab.rename", map[string]any{"window_id": winID, "label": renameBuf.Get()})
																	store.RenamingWindowID.Set("")
																}
															},
															StyleFunc: func() core.Style {
																p := store.Palette()
																return core.Style{
																	Width:      core.Pt(92),
																	Height:     core.Pt(20),
																	FontSize:   12,
																	Color:      p.Text,
																	Background: p.InputBG,
																}
															},
														}
													},
													Else: func(cx *core.Scope) core.Node {
														return core.Text{
															ContentFunc: func() string {
																store.Rev.Get()
																if _, w := findWindow(winID); w != nil {
																	return w.Label
																}
																return ""
															},
															MaxLines: 1,
															StyleFunc: func() core.Style {
																store.Rev.Get()
																p := store.Palette()
																sess := store.ActiveSession()
																active := sess != nil && sess.ActiveWindowID == winID
																fw := ui.Regular
																col := p.TextMuted
																if active {
																	fw = ui.Medium
																	col = p.Text
																}
																return core.Style{FontSize: 12, FontWeight: fw, Color: col}
															},
														}
													},
												},
												core.View{
													TestID: fmt.Sprintf("tab-%d-close", idxFn()),
													Label:  store.Strings().Close,
													OnPress: func(core.PressEvent) {
														if hoveredWinID.Get() == winID {
															hoveredWinID.Set("")
														}
														store.Dispatch("client.tab.close", map[string]any{"window_id": winID})
													},
													StyleFunc: func() core.Style {
														p := store.Palette()
														return core.Style{
															Width:          core.Pt(18),
															Height:         core.Pt(18),
															CornerRadius:   5,
															AlignItems:     core.AlignCenter,
															JustifyContent: core.JustifyCenter,
															Opacity:        core.Alpha(0.5),
															Transition:     motion.FastTransition,
															Hover:          &core.Style{Background: p.HoverBG, Opacity: core.Alpha(1)},
														}
													},
													Children: []core.Node{
														ui.Icon(lucide.X, 11, func() core.Color { return store.Palette().TextMuted }),
													},
												},
											},
										}
									}),
									// New Tab "+" button inline after tabs
									core.View{
										TestID:  "toolbar-new-tab",
										Label:   store.Strings().NewTab,
										Desktop: core.DesktopViewProps{WindowDrag: core.WindowDragOff},
										OnPress: func(core.PressEvent) {
											store.Dispatch("client.tab.new", nil)
										},
										StyleFunc: func() core.Style {
											p := store.Palette()
											return core.Style{
												Width:          core.Pt(26),
												Height:         core.Pt(26),
												CornerRadius:   7,
												BorderCurve:    core.BorderCurveContinuous,
												AlignItems:     core.AlignCenter,
												JustifyContent: core.JustifyCenter,
												Cursor:         core.CursorPointer,
												Transition:     motion.HoverTransition,
												Hover:          &core.Style{Background: p.HoverBG},
												Active:         motion.PressScale(),
											}
										},
										Children: []core.Node{
											ui.Icon(lucide.Plus, 13.5, func() core.Color { return store.Palette().TextMuted }),
										},
									},
								},
							},
						},
					},

					// Grouped right action cluster: Layout controls | App actions
					core.View{
						Desktop: core.DesktopViewProps{WindowDrag: core.WindowDragOff},
						Style:   core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 2, FlexShrink: core.NoShrink},
						Children: []core.Node{
							toolBtn(store, lucide.Columns2, store.Strings().SplitRight, "toolbar-split-right", nil, func() {
								store.Dispatch("pane.split", map[string]any{"direction": "right"})
							}),
							toolBtn(store, lucide.Rows2, store.Strings().SplitDown, "toolbar-split-down", nil, func() {
								store.Dispatch("pane.split", map[string]any{"direction": "down"})
							}),
							toolBtn(store, lucide.Maximize2, store.Strings().ZoomPane, "toolbar-zoom", func() bool {
								store.Rev.Get()
								w := store.ActiveWindow()
								return w != nil && w.Layout != nil && w.Layout.ZoomedBlockID != ""
							}, func() {
								store.Dispatch("pane.zoom", nil)
							}),
							toolBtn(store, lucide.PictureInPicture2, store.Strings().NewFloatingPane, "toolbar-new-float", nil, func() {
								store.Dispatch("pane.new_floating", nil)
							}),
							core.View{
								StyleFunc: func() core.Style {
									return core.Style{
										Width:      core.Pt(1),
										Height:     core.Pt(14),
										Margin:     core.Symmetric(0, 5),
										Background: store.Palette().Hairline,
									}
								},
							},
							toolBtn(store, lucide.Bookmark, store.Strings().Snippets, "toolbar-snippets", func() bool {
								return store.SnippetsOpen.Get()
							}, func() {
								store.Dispatch("client.snippets.toggle", nil)
							}),
							toolBtn(store, lucide.Smartphone, store.Strings().PairDevice, "tabbar-pair", func() bool {
								return store.PairModalOpen.Get()
							}, func() {
								store.Dispatch("client.pair_device", nil)
							}),
							toolBtn(store, lucide.Command, store.Strings().CommandPalette, "toolbar-palette", func() bool {
								return store.PaletteOpen.Get()
							}, func() {
								store.Dispatch("client.palette.toggle", nil)
							}),
							toolBtn(store, lucide.PanelRight, store.Strings().Inspector, "toolbar-inspector", func() bool {
								return store.InspectorOpen.Get()
							}, func() {
								store.Dispatch("client.inspector.toggle", nil)
							}),
							toolBtn(store, lucide.Settings, store.Strings().Settings, "toolbar-settings", func() bool {
								return store.SettingsOpen.Get()
							}, func() {
								store.Dispatch("client.settings", nil)
							}),
						},
					},
				},
			},

			// Rex-style animated Tab Hover Split-Tree Preview popover
			core.Presence{
				When: func() bool {
					hid := hoveredWinID.Get()
					if hid == "" {
						return false
					}
					_, w := findWindow(hid)
					return w != nil && w.Layout != nil && w.Layout.Tiled != nil && w.Layout.Tiled.Tree != nil && len(w.Layout.Tiled.Tree.BlockOrder()) > 1
				},
				Then: func(cx *core.Scope) core.Node {
					popMotion := core.NewMotion(cx, &motion.BarSlideDownEnter)
					popMotion.Exit(motion.BarSlideDownExit)
					return core.Dynamic(func(cx *core.Scope) core.Node {
						hid := hoveredWinID.Get()
						_, w := findWindow(hid)
						if w == nil || w.Layout == nil || w.Layout.Tiled == nil || w.Layout.Tiled.Tree == nil {
							return core.Group{}
						}
						p := store.Palette()
						order := w.Layout.Tiled.Tree.BlockOrder()
						return core.View{
							TestID:        "tab-hover-preview",
							PointerEvents: core.PointerEventsNone,
							Style: core.Style{
								Position:        core.Absolute,
								Top:             core.Pt(48),
								Left:            core.Pt(48),
								ZIndex:          70,
								Width:           core.Pt(236),
								Padding:         core.All(10),
								Gap:             8,
								CornerRadius:    12,
								BorderCurve:     core.BorderCurveContinuous,
								Background:      p.GlassBG,
								BackdropFilters: []core.Filter{core.Blur(24)},
								GlassEffect:     core.GlassRegular,
								BorderWidth:     1,
								BorderColor:     p.Border,
								Shadows:         motion.ModalShadows(p.Dark),
								Animated:        popMotion.Style(),
							},
							Children: []core.Node{
								core.View{
									Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, JustifyContent: core.JustifySpaceBetween},
									Children: []core.Node{
										core.Text{Content: w.Label, Style: core.Style{FontSize: 11.5, FontWeight: ui.Semibold, Color: p.Text}},
										core.Text{Content: fmt.Sprintf("%d panes", len(order)), Style: core.Style{FontSize: 10, Color: p.TextFaint, FontVariant: core.FontTabularNums}},
									},
								},
								core.View{
									Style: core.Style{
										Width:        core.Pct(100),
										Height:       core.Pt(118),
										CornerRadius: 7,
										Background:   p.CanvasBG,
										Padding:      core.All(4),
										BorderWidth:  1,
										BorderColor:  p.Hairline,
									},
									Children: []core.Node{
										renderMiniTree(store, w.Layout.Tiled.Tree.Root, w.Layout.FocusedBlockID, p),
									},
								},
							},
						}
					})
				},
			},
		},
	}
}

func renderMiniTree(store *state.Store, n *layout.Node, focusedID string, p theme.ChromePalette) core.Node {
	if n == nil {
		return core.Group{}
	}
	if n.IsLeaf() {
		blk := store.Blocks[n.BlockID]
		title := "shell"
		dotCol := p.TextFaint
		if blk != nil {
			if blk.Title != "" {
				title = blk.Title
			}
			if blk.Status.State != "" && blk.Status.State != protocol.ProgramStateIdle {
				dotCol = p.StatusColor(blk.Status.State)
			} else if n.BlockID == focusedID {
				dotCol = p.Accent
			}
		}
		border := p.Hairline
		bg := p.TermBG
		if n.BlockID == focusedID {
			border = p.PaneBorder
			bg = ui.Mix(p.TermBG, p.Accent, 0.08)
		}
		return core.View{
			Style: core.Style{
				FlexGrow:     1,
				FlexShrink:   core.Shrink(1),
				MinWidth:     core.Pt(0),
				MinHeight:    core.Pt(0),
				CornerRadius: 4,
				Background:   bg,
				BorderWidth:  1,
				BorderColor:  border,
				Padding:      core.All(4),
				Gap:          3,
				Overflow:     core.Hidden,
			},
			Children: []core.Node{
				core.View{
					Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 4},
					Children: []core.Node{
						core.View{Style: core.Style{Width: core.Pt(5), Height: core.Pt(5), CornerRadius: 3, Background: dotCol, FlexShrink: core.NoShrink}},
						core.Text{Content: title, MaxLines: 1, Style: core.Style{FontSize: 8.5, Color: p.TextMuted}},
					},
				},
			},
		}
	}
	dir := core.Column
	if n.Axis == layout.AxisHorizontal {
		dir = core.Row
	}
	ratio := n.Ratio
	if ratio < layout.MinRatio || ratio > layout.MaxRatio {
		ratio = layout.DefaultRatio
	}
	return core.View{
		Style: core.Style{Direction: dir, FlexGrow: 1, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0), MinHeight: core.Pt(0), Gap: 3},
		Children: []core.Node{
			core.View{
				Style:    core.Style{FlexGrow: float32(ratio), FlexShrink: core.Shrink(1), FlexBasis: core.Pt(0), MinWidth: core.Pt(0), MinHeight: core.Pt(0)},
				Children: []core.Node{renderMiniTree(store, n.First, focusedID, p)},
			},
			core.View{
				Style:    core.Style{FlexGrow: float32(1 - ratio), FlexShrink: core.Shrink(1), FlexBasis: core.Pt(0), MinWidth: core.Pt(0), MinHeight: core.Pt(0)},
				Children: []core.Node{renderMiniTree(store, n.Second, focusedID, p)},
			},
		},
	}
}

func toolBtn(store *state.Store, icon func() *core.SVG, label, testID string, active func() bool, onPress func()) core.Node {
	return core.View{
		TestID:  testID,
		Label:   label,
		Desktop: core.DesktopViewProps{WindowDrag: core.WindowDragOff},
		OnPress: func(core.PressEvent) {
			if onPress != nil {
				onPress()
			}
		},
		StyleFunc: func() core.Style {
			p := store.Palette()
			isActive := active != nil && active()
			bg := core.RGBA(0, 0)
			if isActive {
				bg = p.ActiveBG
			}
			return core.Style{
				Width:          core.Pt(28),
				Height:         core.Pt(28),
				CornerRadius:   7,
				BorderCurve:    core.BorderCurveContinuous,
				AlignItems:     core.AlignCenter,
				JustifyContent: core.JustifyCenter,
				Background:     bg,
				Cursor:         core.CursorPointer,
				Transition:     motion.HoverTransition,
				Hover:          &core.Style{Background: p.HoverBG},
				Active:         motion.PressScale(),
			}
		},
		Children: []core.Node{
			ui.Icon(icon, 14, func() core.Color {
				p := store.Palette()
				if active != nil && active() {
					return p.Accent
				}
				return p.TextMuted
			}),
		},
	}
}
