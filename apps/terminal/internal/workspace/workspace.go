package workspace

import (
	"fmt"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"
	"github.com/nsgo-dev/weft-app/apps/terminal/internal/motion"
	"github.com/nsgo-dev/weft-app/apps/terminal/internal/pane"
	"github.com/nsgo-dev/weft-app/apps/terminal/internal/state"
	"github.com/nsgo-dev/weft-app/apps/terminal/internal/theme"
	"github.com/nsgo-dev/weft-app/pkg/layout"
)

// View renders the active window's recursive binary split tree, zoom overlay,
// floating pane cards, and minimized floating dock chips.
type View struct {
	Store *state.Store
}

func (v View) Render(cx *core.Scope) core.Node {
	store := v.Store
	wsRef := &core.Ref{}
	wsSize := core.NewSignal(cx, core.Size{Width: 1000, Height: 700})

	// Trigger native spring spatial layout animation whenever splits, zoom, or floating count change.
	layoutSig := func() string {
		store.Rev.Get()
		w := store.ActiveWindow()
		if w == nil || w.Layout == nil {
			return ""
		}
		cnt := 0
		if w.Layout.Tiled != nil && w.Layout.Tiled.Tree != nil {
			cnt = len(w.Layout.Tiled.Tree.BlockOrder())
		}
		return fmt.Sprintf("%s:%d:%s:%d", w.WindowID, cnt, w.Layout.ZoomedBlockID, len(w.Layout.Floating))
	}
	prevSig := core.Untracked(cx, layoutSig)
	cx.Effect(func() {
		sig := layoutSig()
		if sig == prevSig {
			return
		}
		prevSig = sig
		motion.AnimateLayout(cx, motion.SplitLayoutAnim)
	})

	return core.View{
		Ref:    wsRef,
		TestID: "workspace",
		OnLayout: func(b core.Bounds) {
			if b.Size.Width > 0 && b.Size.Height > 0 {
				wsSize.Set(b.Size)
			}
		},
		StyleFunc: func() core.Style {
			return core.Style{
				FlexGrow:   1,
				FlexShrink: core.Shrink(1),
				MinWidth:   core.Pt(0),
				MinHeight:  core.Pt(0),
				Height:     core.Pct(100),
				Position:   core.Relative,
				Overflow:   core.Hidden,
				Background: store.Palette().TermBG,
			}
		},
		Children: []core.Node{
			core.Dynamic(func(cx *core.Scope) core.Node {
				store.Rev.Get()
				win := store.ActiveWindow()
				if win == nil || win.Layout == nil {
					return core.View{
						Style: core.Style{FlexGrow: 1, AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter},
						Children: []core.Node{
							ui.Text(store.Strings().NoPanes, 13, ui.Regular, func() core.Color { return store.Palette().TextMuted }),
						},
					}
				}

				wl := win.Layout
				multiPane := wl.Tiled != nil && wl.Tiled.Tree != nil && len(wl.Tiled.Tree.BlockOrder()) > 1

				// Zoomed mode: fill workspace with zoomed pane + ZOOMED badge to unzoom.
				if wl.ZoomedBlockID != "" && store.Blocks[wl.ZoomedBlockID] != nil {
					return core.View{
						Style: core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), MinHeight: core.Pt(0), Position: core.Relative},
						Children: []core.Node{
							pane.View{
								Store:      store,
								BlockID:    wl.ZoomedBlockID,
								IsFocused:  true,
								IsZoomed:   true,
								MultiPane:  true,
								ShowHeader: true,
							},
							core.View{
								TestID: "zoomed-badge",
								OnPress: func(core.PressEvent) {
									store.Dispatch("pane.zoom", map[string]any{"block_id": wl.ZoomedBlockID})
								},
								StyleFunc: func() core.Style {
									p := store.Palette()
									return core.Style{
										Position:     core.Absolute,
										Right:        core.Pt(14),
										Bottom:       core.Pt(12),
										ZIndex:       25,
										Direction:    core.Row,
										AlignItems:   core.AlignCenter,
										Gap:          5,
										Padding:      core.Symmetric(4, 10),
										CornerRadius: 12,
										Background:   p.Accent,
										Cursor:       core.CursorPointer,
									}
								},
								Children: []core.Node{
									ui.Icon(lucide.Minimize2, 11, func() core.Color { return store.Palette().OnAccent }),
									ui.Text(store.Strings().Zoomed, 10, ui.Bold, func() core.Color { return store.Palette().OnAccent }),
								},
							},
						},
					}
				}

				var children []core.Node
				if wl.Tiled != nil && wl.Tiled.Tree != nil && wl.Tiled.Tree.Root != nil {
					children = append(children, renderNode(cx, store, win.WindowID, wl.Tiled.Tree.Root, "", wl.FocusedBlockID, multiPane))
				}

				// Render visible floating layers above the tiled tree.
				var minimized []*layout.Layer
				for _, fl := range wl.Floating {
					if fl.Minimized {
						minimized = append(minimized, fl)
						continue
					}
					children = append(children, renderFloatingLayer(cx, store, fl, wl.FocusedBlockID, wsSize))
				}

				// Minimized floating dock bar at bottom-left.
				if len(minimized) > 0 {
					var chips []core.Node
					for _, fl := range minimized {
						fl := fl
						title := "Float"
						if fl.Tree != nil {
							if order := fl.Tree.BlockOrder(); len(order) > 0 {
								if blk := store.Blocks[order[0]]; blk != nil && blk.Title != "" {
									title = blk.Title
								}
							}
						}
						chips = append(chips, core.View{
							TestID: "float-chip-" + fl.LayerID,
							OnPress: func(core.PressEvent) {
								store.Dispatch("pane.minimize_floating", map[string]any{"layer_id": fl.LayerID})
							},
							StyleFunc: func() core.Style {
								p := store.Palette()
								return core.Style{
									Direction:    core.Row,
									AlignItems:   core.AlignCenter,
									Gap:          6,
									Padding:      core.Symmetric(4, 10),
									CornerRadius: 14,
									Background:   p.ElevatedBG,
									BorderWidth:  1,
									BorderColor:  p.Border,
									Cursor:       core.CursorPointer,
									Hover:        &core.Style{Background: p.HoverBG},
								}
							},
							Children: []core.Node{
								ui.Icon(lucide.PictureInPicture2, 11, func() core.Color { return store.Palette().Accent }),
								ui.Text(title, 11, ui.Medium, func() core.Color { return store.Palette().Text }),
							},
						})
					}
					children = append(children, core.View{
						TestID: "floating-dock",
						Style: core.Style{
							Position:   core.Absolute,
							Left:       core.Pt(10),
							Bottom:     core.Pt(10),
							ZIndex:     40,
							Direction:  core.Row,
							Gap:        6,
							AlignItems: core.AlignCenter,
						},
						Children: chips,
					})
				}

				return core.View{
					Style:    core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), MinHeight: core.Pt(0), Position: core.Relative},
					Children: children,
				}
			}),

			// Animated iTerm2-style Broadcast Input bar when active tab broadcasts to all unlocked panes
			core.Presence{
				When: func() bool {
					store.Rev.Get()
					w := store.ActiveWindow()
					return w != nil && w.Broadcast
				},
				Then: func(cx *core.Scope) core.Node {
					barMotion := core.NewMotion(cx, &motion.ToastEnter)
					barMotion.Exit(motion.ToastExit)
					bcastInput := core.NewSignal(cx, "")
					sendBroadcast := func() {
						txt := bcastInput.Get()
						if txt == "" {
							return
						}
						bcastInput.Set("")
						store.Dispatch("pane.broadcast.send", map[string]any{"text": txt})
					}
					return core.View{
						TestID: "broadcast-bar",
						StyleFunc: func() core.Style {
							p := store.Palette()
							return core.Style{
								Direction:       core.Row,
								AlignItems:      core.AlignCenter,
								Gap:             10,
								Height:          core.Pt(40),
								Padding:         core.Symmetric(0, 12),
								Background:      theme.WithAlpha(p.StatusBlocked, 0.14),
								BackdropFilters: []core.Filter{core.Blur(18)},
								Borders:         core.Edges{Top: 1},
								BorderColors:    core.EdgeColors{Top: theme.WithAlpha(p.StatusBlocked, 0.45)},
								FlexShrink:      core.NoShrink,
								Animated:        barMotion.Style(),
							}
						},
						Children: []core.Node{
							core.View{
								Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 7, FlexShrink: core.NoShrink},
								Children: []core.Node{
									core.Dynamic(func(cx *core.Scope) core.Node {
										return motion.PulseDot{Color: store.Palette().StatusBlocked, Size: 7, Active: true}
									}),
									core.Text{
										ContentFunc: func() string {
											store.Rev.Get()
											store.StatusRev.Get()
											n := 0
											if w := store.ActiveWindow(); w != nil && w.Layout != nil {
												for _, l := range w.Layout.AllLayers() {
													if l.Tree == nil {
														continue
													}
													for _, bid := range l.Tree.BlockOrder() {
														if b := store.Blocks[bid]; b != nil && !b.ReadOnly {
															n++
														}
													}
												}
											}
											return fmt.Sprintf("%s · %d", store.Strings().BroadcastActive, n)
										},
										StyleFunc: func() core.Style {
											return core.Style{FontSize: 10.5, FontWeight: ui.Bold, Color: store.Palette().StatusBlocked}
										},
									},
								},
							},
							core.View{
								StyleFunc: func() core.Style {
									p := store.Palette()
									return core.Style{
										FlexGrow:     1,
										Height:       core.Pt(26),
										Padding:      core.Symmetric(0, 9),
										CornerRadius: 7,
										BorderCurve:  core.BorderCurveContinuous,
										Background:   p.InputBG,
										BorderWidth:  1,
										BorderColor:  theme.WithAlpha(p.StatusBlocked, 0.35),
										JustifyContent: core.JustifyCenter,
									}
								},
								Children: []core.Node{
									core.Input{
										TestID:      "broadcast-input",
										Placeholder: store.Strings().BroadcastPlaceholder,
										Value:       bcastInput.Get,
										OnChange:    bcastInput.Set,
										OnSubmit:    func(string) { sendBroadcast() },
										StyleFunc: func() core.Style {
											p := store.Palette()
											return core.Style{FontSize: 12, FontFamily: ui.Mono, Color: p.Text, PlaceholderColor: p.TextFaint}
										},
									},
								},
							},
							core.View{
								TestID: "broadcast-stop",
								OnPress: func(core.PressEvent) {
									store.Dispatch("pane.broadcast.toggle", nil)
								},
								StyleFunc: func() core.Style {
									p := store.Palette()
									return core.Style{
										Height:         core.Pt(24),
										Padding:        core.Symmetric(0, 10),
										CornerRadius:   6,
										BorderCurve:    core.BorderCurveContinuous,
										AlignItems:     core.AlignCenter,
										JustifyContent: core.JustifyCenter,
										Background:     theme.WithAlpha(p.StatusBlocked, 0.22),
										BorderWidth:    1,
										BorderColor:    theme.WithAlpha(p.StatusBlocked, 0.45),
										Cursor:         core.CursorPointer,
										Transition:     motion.FastTransition,
										Active:         motion.PressScale(),
									}
								},
								Children: []core.Node{
									ui.Textf(func() string { return store.Strings().StopBroadcast }, 11, ui.Semibold, func() core.Color { return store.Palette().StatusBlocked }),
								},
							},
						},
					}
				},
			},
		},
	}
}

func renderNode(cx *core.Scope, store *state.Store, windowID string, n *layout.Node, path, focusedID string, multiPane bool) core.Node {
	if n == nil {
		return core.Group{}
	}
	if n.IsLeaf() {
		return pane.View{
			Store:     store,
			BlockID:   n.BlockID,
			IsFocused: n.BlockID == focusedID,
			MultiPane: multiPane,
		}
	}

	isRow := n.Axis == layout.AxisHorizontal
	dir := core.Column
	if isRow {
		dir = core.Row
	}
	ratio := n.Ratio
	if ratio < layout.MinRatio || ratio > layout.MaxRatio {
		ratio = layout.DefaultRatio
	}

	containerRef := &core.Ref{}
	containerSize := core.Size{Width: 800, Height: 600}
	dragging := core.NewSignal(cx, false)
	var dragStartPage core.Point
	var dragStartRatio float64

	childPath0 := "0"
	childPath1 := "1"
	if path != "" {
		childPath0 = path + ".0"
		childPath1 = path + ".1"
	}

	dividerCursor := core.CursorRowResize
	dividerStyle := core.Style{Height: core.Pt(5), FlexShrink: core.NoShrink, AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter}
	barStyle := core.Style{Height: core.Pt(1), Width: core.Pct(100), Transition: motion.FastTransition}
	if isRow {
		dividerCursor = core.CursorColResize
		dividerStyle = core.Style{Width: core.Pt(5), FlexShrink: core.NoShrink, AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter}
		barStyle = core.Style{Width: core.Pt(1), Height: core.Pct(100), Transition: motion.FastTransition}
	}
	dividerStyle.Cursor = dividerCursor

	return core.View{
		Ref: containerRef,
		OnLayout: func(b core.Bounds) {
			if b.Size.Width > 0 && b.Size.Height > 0 {
				containerSize = b.Size
			}
		},
		OnMouseMove: func(ev core.MouseEvent) {
			if !dragging.Get() {
				return
			}
			var delta, span float64
			if isRow {
				delta = float64(ev.PagePosition.X - dragStartPage.X)
				span = float64(containerSize.Width)
			} else {
				delta = float64(ev.PagePosition.Y - dragStartPage.Y)
				span = float64(containerSize.Height)
			}
			if span > 20 {
				next := dragStartRatio + delta/span
				store.SetSplitRatio(windowID, path, next)
			}
		},
		OnPressUp: func(core.PressEvent) {
			if dragging.Get() {
				dragging.Set(false)
			}
		},
		Style: core.Style{
			Direction:  dir,
			FlexGrow:   1,
			FlexShrink: core.Shrink(1),
			MinWidth:   core.Pt(0),
			MinHeight:  core.Pt(0),
		},
		Children: []core.Node{
			core.View{
				Style: core.Style{
					FlexGrow:   float32(ratio),
					FlexShrink: core.Shrink(1),
					FlexBasis:  core.Pt(0),
					MinWidth:   core.Pt(0),
					MinHeight:  core.Pt(0),
				},
				Children: []core.Node{renderNode(cx, store, windowID, n.First, childPath0, focusedID, multiPane)},
			},
			core.View{
				TestID: fmt.Sprintf("split-divider-%s", path),
				OnPressDown: func(ev core.PressEvent) {
					dragging.Set(true)
					dragStartPage = ev.PagePosition
					dragStartRatio = ratio
				},
				OnPressUp: func(core.PressEvent) {
					dragging.Set(false)
				},
				Style: dividerStyle,
				Children: []core.Node{
					core.View{
						Style: barStyle,
						StyleFunc: func() core.Style {
							p := store.Palette()
							if dragging.Get() {
								return core.Style{Background: p.Accent}
							}
							return core.Style{
								Background: p.Hairline,
								Hover:      &core.Style{Background: p.Accent},
							}
						},
					},
				},
			},
			core.View{
				Style: core.Style{
					FlexGrow:   float32(1 - ratio),
					FlexShrink: core.Shrink(1),
					FlexBasis:  core.Pt(0),
					MinWidth:   core.Pt(0),
					MinHeight:  core.Pt(0),
				},
				Children: []core.Node{renderNode(cx, store, windowID, n.Second, childPath1, focusedID, multiPane)},
			},
		},
	}
}

func renderFloatingLayer(cx *core.Scope, store *state.Store, fl *layout.Layer, focusedID string, wsSize *core.Signal[core.Size]) core.Node {
	var blockID string
	if fl.Tree != nil {
		if order := fl.Tree.BlockOrder(); len(order) > 0 {
			blockID = order[0]
		}
	}
	if blockID == "" {
		return core.Group{}
	}
	blk := store.Blocks[blockID]
	title := "Float"
	if blk != nil && blk.Title != "" {
		title = blk.Title
	}
	isFocused := blockID == focusedID

	dragging := core.NewSignal(cx, false)
	var startPage core.Point
	var startX, startY float64

	return core.View{
		TestID: "floating-layer-" + fl.LayerID,
		OnPressDown: func(core.PressEvent) {
			store.RaiseFloating(fl.LayerID)
		},
		OnMouseMove: func(ev core.MouseEvent) {
			if !dragging.Get() {
				return
			}
			sz := wsSize.Get()
			if sz.Width > 20 && sz.Height > 20 {
				dx := float64(ev.PagePosition.X-startPage.X) / float64(sz.Width)
				dy := float64(ev.PagePosition.Y-startPage.Y) / float64(sz.Height)
				store.MoveFloating(fl.LayerID, startX+dx, startY+dy)
			}
		},
		OnPressUp: func(core.PressEvent) {
			dragging.Set(false)
		},
		StyleFunc: func() core.Style {
			p := store.Palette()
			border := p.Border
			if isFocused {
				border = p.Accent
			}
			return core.Style{
				Position:     core.Absolute,
				Left:         core.Pct(float32(fl.Bounds[0] * 100)),
				Top:          core.Pct(float32(fl.Bounds[1] * 100)),
				Width:        core.Pct(float32(fl.Bounds[2] * 100)),
				Height:       core.Pct(float32(fl.Bounds[3] * 100)),
				ZIndex:       10 + fl.ZIndex,
				CornerRadius: 12,
				BorderCurve:  core.BorderCurveContinuous,
				Overflow:     core.Hidden,
				Background:   p.TermBG,
				BorderWidth:  1,
				BorderColor:  border,
				Shadows:      motion.ModalShadows(p.Dark),
				Transition:   motion.PaneTransition,
			}
		},
		Children: []core.Node{
			// Draggable floating titlebar
			core.View{
				OnPressDown: func(ev core.PressEvent) {
					store.RaiseFloating(fl.LayerID)
					dragging.Set(true)
					startPage = ev.PagePosition
					startX, startY = fl.Bounds[0], fl.Bounds[1]
				},
				OnPressUp: func(core.PressEvent) {
					dragging.Set(false)
				},
				StyleFunc: func() core.Style {
					p := store.Palette()
					return core.Style{
						Direction:      core.Row,
						AlignItems:     core.AlignCenter,
						JustifyContent: core.JustifySpaceBetween,
						Height:         core.Pt(28),
						Padding:        core.Symmetric(0, 10),
						Background:     p.ElevatedBG,
						Borders:        core.Edges{Bottom: 1},
						BorderColors:   core.EdgeColors{Bottom: p.Hairline},
						Cursor:         core.CursorGrab,
						FlexShrink:     core.NoShrink,
					}
				},
				Children: []core.Node{
					core.View{
						Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 6},
						Children: []core.Node{
							ui.Icon(lucide.PictureInPicture2, 12, func() core.Color { return store.Palette().Accent }),
							ui.Text(title, 11, ui.Semibold, func() core.Color { return store.Palette().Text }),
						},
					},
					core.View{
						Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 4},
						Children: []core.Node{
							floatBtn(store, lucide.Minus, store.Strings().Minimize, "float-min-"+fl.LayerID, func() {
								store.Dispatch("pane.minimize_floating", map[string]any{"layer_id": fl.LayerID})
							}),
							floatBtn(store, lucide.X, store.Strings().Close, "float-close-"+fl.LayerID, func() {
								store.CloseFloatingLayer(fl.LayerID)
							}),
						},
					},
				},
			},
			pane.View{
				Store:      store,
				BlockID:    blockID,
				IsFloating: true,
				IsFocused:  isFocused,
			},
		},
	}
}

func floatBtn(store *state.Store, icon func() *core.SVG, label, testID string, onPress func()) core.Node {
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
				Width:          core.Pt(20),
				Height:         core.Pt(20),
				CornerRadius:   4,
				AlignItems:     core.AlignCenter,
				JustifyContent: core.JustifyCenter,
				Cursor:         core.CursorPointer,
				Hover:          &core.Style{Background: p.HoverBG},
			}
		},
		Children: []core.Node{
			ui.Icon(icon, 12, func() core.Color { return store.Palette().TextMuted }),
		},
	}
}
