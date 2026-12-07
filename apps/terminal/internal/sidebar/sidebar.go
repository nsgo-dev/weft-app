package sidebar

import (
	"fmt"
	"strings"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/desktop"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"
	"github.com/nsgo-dev/weft-app/apps/terminal/internal/motion"
	"github.com/nsgo-dev/weft-app/apps/terminal/internal/state"
	"github.com/nsgo-dev/weft-app/apps/terminal/internal/theme"
	"github.com/nsgo-dev/weft-app/pkg/protocol"
)

// View renders the Weft sidebar: Host header with unified macOS traffic-light clearance,
// animated Sessions/Activity segmented switcher, filter input, collapsible session/tab groups
// with pulsing OSC 7501 status indicators, and footer.
type View struct {
	Store   *state.Store
	Overlay bool
}

func (v View) Render(cx *core.Scope) core.Node {
	store := v.Store

	var drawerMotion *core.Motion
	var scrimMotion *core.Motion
	if v.Overlay {
		scrimMotion = core.NewMotion(cx, &motion.ScrimEnter)
		scrimMotion.Exit(motion.ScrimExit)
		drawerMotion = core.NewMotion(cx, &motion.DrawerLeftEnter)
		drawerMotion.Exit(motion.DrawerLeftExit)
	}

	panel := core.View{
		TestID: "sidebar",
		StyleFunc: func() core.Style {
			p := store.Palette()
			w := store.SidebarWidth.Get()
			if w < 180 {
				w = 248
			}
			s := core.Style{
				Width:        core.Pt(core.Points(w)),
				Height:       core.Pct(100),
				FlexShrink:   core.NoShrink,
				Background:   p.SidebarBG,
				Borders:      core.Edges{Right: 1},
				BorderColors: core.EdgeColors{Right: p.Hairline},
			}
			if v.Overlay {
				s.Position = core.Absolute
				s.Left = core.Pt(0)
				s.Top = core.Pt(0)
				s.Bottom = core.Pt(0)
				s.ZIndex = 60
				s.Background = p.GlassBG
				s.BackdropFilters = []core.Filter{core.Blur(28)}
				s.Shadows = motion.ModalShadows(p.Dark)
				if drawerMotion != nil {
					s.Animated = drawerMotion.Style()
				}
			}
			return s
		},
		Children: []core.Node{
			v.renderHostHeader(cx),
			v.renderModeToggleAndFilter(cx),
			core.Scroll{
				Style: core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), MinHeight: core.Pt(0), Padding: core.Symmetric(4, 8)},
				Children: []core.Node{
					core.Dynamic(func(cx *core.Scope) core.Node {
						store.Rev.Get()
						store.StatusRev.Get()
						if store.SidebarTab.Get() == state.SidebarActivity {
							return v.renderActivityList(cx)
						}
						return v.renderSessionTree(cx)
					}),
				},
			},
			v.renderFooter(cx),
		},
	}

	if v.Overlay {
		return core.View{
			TestID: "sidebar-drawer-backdrop",
			Style: core.Style{
				Position: core.Absolute,
				Left:     core.Pt(0),
				Top:      core.Pt(0),
				Right:    core.Pt(0),
				Bottom:   core.Pt(0),
				ZIndex:   55,
			},
			Children: []core.Node{
				core.View{
					OnPress: func(core.PressEvent) { store.SidebarOpen.Set(false) },
					StyleFunc: func() core.Style {
						s := core.Style{
							Position:        core.Absolute,
							Left:            core.Pt(0),
							Top:             core.Pt(0),
							Right:           core.Pt(0),
							Bottom:          core.Pt(0),
							Background:      store.Palette().ModalScrim,
							BackdropFilters: []core.Filter{core.Blur(6)},
						}
						if scrimMotion != nil {
							s.Animated = scrimMotion.Style()
						}
						return s
					},
				},
				panel,
			},
		}
	}
	return panel
}

func (v View) renderHostHeader(cx *core.Scope) core.Node {
	store := v.Store
	return core.View{
		TestID:  "sidebar-host-header",
		Desktop: core.DesktopViewProps{WindowDrag: core.WindowDragOn},
		StyleFunc: func() core.Style {
			p := store.Palette()
			leftPad := core.Points(12)
			if desktop.IsAvailable(cx) && !v.Overlay {
				if tb := desktop.TitleBar(cx); tb.Left > 0 {
					leftPad = tb.Left + 8
				}
			}
			return core.Style{
				Direction:      core.Row,
				AlignItems:     core.AlignCenter,
				JustifyContent: core.JustifySpaceBetween,
				Height:         core.Pt(42),
				Padding:        core.Edges{Left: leftPad, Right: 10},
				Borders:        core.Edges{Bottom: 1},
				BorderColors:   core.EdgeColors{Bottom: p.Hairline},
				FlexShrink:     core.NoShrink,
			}
		},
		Children: []core.Node{
			core.View{
				Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 7, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)},
				Children: []core.Node{
					core.Dynamic(func(cx *core.Scope) core.Node {
						p := store.Palette()
						st := store.ConnectionStatus.Get()
						col := p.StatusDone
						pulsing := false
						if st != "connected" {
							col = p.StatusBlocked
							pulsing = true
						}
						return motion.PulseDot{Color: col, Size: 7, Active: pulsing}
					}),
					core.Text{
						ContentFunc: func() string {
							id := store.ConnectedHostID.Get()
							for _, h := range store.Hosts {
								if h.HostID == id {
									return h.Name
								}
							}
							return store.Strings().LocalHost
						},
						MaxLines: 1,
						Style:    core.Style{FontSize: 12.5, FontWeight: ui.Semibold, LetterSpacing: -0.1},
						StyleFunc: func() core.Style {
							return core.Style{Color: store.Palette().Text}
						},
					},
				},
			},
			core.View{
				Desktop: core.DesktopViewProps{WindowDrag: core.WindowDragOff},
				Style:   core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 2, FlexShrink: core.NoShrink},
				Children: []core.Node{
					headerIconBtn(store, lucide.QrCode, store.Strings().PairDevice, "sidebar-pair", func() {
						store.Dispatch("client.pair_device", nil)
					}),
					headerIconBtn(store, lucide.Plus, store.Strings().AddHost, "sidebar-add-host", func() {
						store.Dispatch("client.settings", map[string]any{"category": string(state.SettingsHosts)})
					}),
				},
			},
		},
	}
}

func headerIconBtn(store *state.Store, icon func() *core.SVG, label, testID string, onPress func()) core.Node {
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
			ui.Icon(icon, 13.5, func() core.Color { return store.Palette().TextMuted }),
		},
	}
}

func (v View) renderModeToggleAndFilter(cx *core.Scope) core.Node {
	store := v.Store
	sessionsRef := &core.Ref{}
	activityRef := &core.Ref{}

	return core.View{
		Style: core.Style{Padding: core.Edges{Top: 10, Bottom: 8, Left: 10, Right: 10}, Gap: 8, FlexShrink: core.NoShrink},
		Children: []core.Node{
			// Sessions / Activity segmented pill with smooth Follow sliding indicator
			core.View{
				StyleFunc: func() core.Style {
					p := store.Palette()
					return core.Style{
						Direction:    core.Row,
						Position:     core.Relative,
						Padding:      core.All(3),
						CornerRadius: 9,
						BorderCurve:  core.BorderCurveContinuous,
						Background:   p.InputBG,
						BorderWidth:  1,
						BorderColor:  p.Hairline,
					}
				},
				Children: []core.Node{
					// Sliding elevated indicator pill following the active segment
					core.View{
						PointerEvents: core.PointerEventsNone,
						Follow: func() *core.Ref {
							if store.SidebarTab.Get() == state.SidebarActivity {
								return activityRef
							}
							return sessionsRef
						},
						FollowTransition: motion.FollowTransition,
						StyleFunc: func() core.Style {
							p := store.Palette()
							return core.Style{
								Position:     core.Absolute,
								Top:          core.Pt(3),
								Bottom:       core.Pt(3),
								CornerRadius: 6.5,
								BorderCurve:  core.BorderCurveContinuous,
								Background:   p.ElevatedBG,
								BorderWidth:  1,
								BorderColor:  p.Border,
								Shadows:      motion.CardShadows(p.Dark),
							}
						},
					},
					v.tabSegment(sessionsRef, state.SidebarSessions, store.Strings().Sessions, "sidebar-tab-sessions", nil),
					v.tabSegment(activityRef, state.SidebarActivity, store.Strings().Activity, "sidebar-tab-activity", func() int {
						store.Rev.Get()
						store.StatusRev.Get()
						return len(store.ActiveItems())
					}),
				},
			},
			// Filter input with smooth focus ring
			core.View{
				StyleFunc: func() core.Style {
					p := store.Palette()
					return core.Style{
						Direction:    core.Row,
						AlignItems:   core.AlignCenter,
						Gap:          7,
						Padding:      core.Symmetric(0, 9),
						Height:       core.Pt(30),
						CornerRadius: 8,
						BorderCurve:  core.BorderCurveContinuous,
						Background:   p.InputBG,
						BorderWidth:  1,
						BorderColor:  p.Hairline,
						Transition:   motion.FastTransition,
						FocusWithin:  &core.Style{BorderColor: theme.WithAlpha(p.Accent, 0.7)},
					}
				},
				Children: []core.Node{
					ui.Icon(lucide.Search, 12.5, func() core.Color { return store.Palette().TextFaint }),
					core.Input{
						TestID:      "sidebar-filter",
						Placeholder: store.Strings().FilterHint,
						Value:       store.SidebarFilter.Get,
						OnChange:    store.SidebarFilter.Set,
						Style:       core.Style{FlexGrow: 1, Height: core.Pt(26), FontSize: 12},
						StyleFunc: func() core.Style {
							p := store.Palette()
							return core.Style{Color: p.Text, PlaceholderColor: p.TextFaint}
						},
					},
				},
			},
		},
	}
}

func (v View) tabSegment(ref *core.Ref, tab state.SidebarTab, label, testID string, badgeCount func() int) core.Node {
	store := v.Store
	return core.View{
		Ref:    ref,
		TestID: testID,
		OnPress: func(core.PressEvent) {
			store.SidebarTab.Set(tab)
		},
		Style: core.Style{
			FlexGrow:       1,
			Direction:      core.Row,
			AlignItems:     core.AlignCenter,
			JustifyContent: core.JustifyCenter,
			Gap:            5,
			Height:         core.Pt(25),
			CornerRadius:   6.5,
			Cursor:         core.CursorPointer,
			ZIndex:         1,
		},
		Children: []core.Node{
			core.Text{
				Content: label,
				Style:   core.Style{FontSize: 11.5, FontWeight: ui.Medium},
				StyleFunc: func() core.Style {
					p := store.Palette()
					if store.SidebarTab.Get() == tab {
						return core.Style{Color: p.Text}
					}
					return core.Style{Color: p.TextMuted}
				},
			},
			core.Dynamic(func(cx *core.Scope) core.Node {
				if badgeCount == nil {
					return core.Group{}
				}
				n := badgeCount()
				if n <= 0 {
					return core.Group{}
				}
				p := store.Palette()
				return core.View{
					TestID: "sidebar-activity-count",
					Style: core.Style{
						Padding:        core.Symmetric(0, 5),
						MinWidth:       core.Pt(16),
						Height:         core.Pt(15),
						CornerRadius:   8,
						AlignItems:     core.AlignCenter,
						JustifyContent: core.JustifyCenter,
						Background:     p.AccentSoft,
					},
					Children: []core.Node{
						core.Text{
							Content: fmt.Sprintf("%d", n),
							Style:   core.Style{FontSize: 10, FontWeight: ui.Bold, Color: p.Accent, FontVariant: core.FontTabularNums},
						},
					},
				}
			}),
		},
	}
}

func (v View) renderSessionTree(cx *core.Scope) core.Node {
	store := v.Store
	filter := strings.ToLower(strings.TrimSpace(store.SidebarFilter.Get()))
	activeSessID := store.ActiveSessionID.Get()
	p := store.Palette()

	var nodes []core.Node
	for sIdx, sess := range store.Sessions {
		sess := sess
		isActiveSess := sess.SessionID == activeSessID
		collapsed := store.CollapsedSessions[sess.SessionID]

		sessMatches := filter == "" || strings.Contains(strings.ToLower(sess.Label), filter)
		var visibleWindows []*state.WindowState
		for _, w := range sess.Windows {
			if sessMatches || strings.Contains(strings.ToLower(w.Label), filter) {
				visibleWindows = append(visibleWindows, w)
			}
		}
		if filter != "" && !sessMatches && len(visibleWindows) == 0 {
			continue
		}

		chevIcon := lucide.ChevronDown
		if collapsed {
			chevIcon = lucide.ChevronRight
		}

		// Clean section-header session row
		nodes = append(nodes, core.View{
			TestID: fmt.Sprintf("sidebar-session-%d", sIdx),
			OnPress: func(core.PressEvent) {
				store.SelectSession(sess.SessionID)
			},
			Style: core.Style{
				Direction:      core.Row,
				AlignItems:     core.AlignCenter,
				JustifyContent: core.JustifySpaceBetween,
				Height:         core.Pt(28),
				Padding:        core.Symmetric(0, 8),
				Margin:         core.Edges{Top: 6, Bottom: 2},
				CornerRadius:   7,
				BorderCurve:    core.BorderCurveContinuous,
				Background:     core.RGBA(0, 0),
				Cursor:         core.CursorPointer,
				Transition:     motion.HoverTransition,
				Hover:          &core.Style{Background: p.HoverBG},
			},
			Children: []core.Node{
				core.View{
					Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 6, FlexGrow: 1, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)},
					Children: []core.Node{
						core.View{
							OnPress: func(core.PressEvent) {
								store.ToggleSessionCollapsed(sess.SessionID)
							},
							Style: core.Style{Width: core.Pt(16), Height: core.Pt(16), AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter},
							Children: []core.Node{
								ui.Icon(chevIcon, 12, ui.Fixed(p.TextFaint)),
							},
						},
						ui.Icon(lucide.Layers, 12.5, ui.Fixed(func() core.Color {
							if isActiveSess {
								return p.Accent
							}
							return p.TextFaint
						}())),
						core.Text{
							Content:  sess.Label,
							MaxLines: 1,
							Style: core.Style{
								FontSize:      11.5,
								FontWeight:    ui.Semibold,
								LetterSpacing: 0.1,
								Color: func() core.Color {
									if isActiveSess {
										return p.Text
									}
									return p.TextMuted
								}(),
							},
						},
					},
				},
				core.View{
					TestID: fmt.Sprintf("sidebar-session-%d-new-tab", sIdx),
					Label:  store.Strings().NewTab,
					OnPress: func(core.PressEvent) {
						store.SelectSession(sess.SessionID)
						store.Dispatch("client.tab.new", nil)
					},
					Style: core.Style{
						Width:          core.Pt(22),
						Height:         core.Pt(22),
						CornerRadius:   6,
						BorderCurve:    core.BorderCurveContinuous,
						AlignItems:     core.AlignCenter,
						JustifyContent: core.JustifyCenter,
						Cursor:         core.CursorPointer,
						Transition:     motion.FastTransition,
						Hover:          &core.Style{Background: p.HoverBG},
						Active:         motion.PressScale(),
					},
					Children: []core.Node{
						ui.Icon(lucide.Plus, 12, ui.Fixed(p.TextMuted)),
					},
				},
			},
		})

		if collapsed {
			continue
		}

		// Inline window/tab items under session
		for wIdx, w := range visibleWindows {
			w := w
			isActiveWin := isActiveSess && sess.ActiveWindowID == w.WindowID
			ws := store.WindowStatus(w)
			hasStatus := ws.State != "" && ws.State != protocol.ProgramStateIdle
			pulsing := ws.State == protocol.ProgramStateWorking || ws.State == protocol.ProgramStateBlocked
			paneCount := 0
			if w.Layout != nil && w.Layout.Tiled != nil && w.Layout.Tiled.Tree != nil {
				paneCount = len(w.Layout.Tiled.Tree.BlockOrder())
			}

			var indicators []core.Node
			if hasStatus {
				sc := p.StatusColor(ws.State)
				indicators = append(indicators, core.View{
					TestID: fmt.Sprintf("sidebar-status-%s", ws.State),
					Style: core.Style{
						Padding:      core.Symmetric(2, 6),
						CornerRadius: 9,
						Background:   theme.WithAlpha(sc, 0.14),
						BorderWidth:  1,
						BorderColor:  theme.WithAlpha(sc, 0.24),
					},
					Children: []core.Node{
						core.Text{
							Content: shortStatusName(store, ws.State),
							Style:   core.Style{FontSize: 9.5, FontWeight: ui.Semibold, Color: sc},
						},
					},
				})
			}
			if w.Unread {
				indicators = append(indicators, core.View{
					Style: core.Style{Width: core.Pt(6), Height: core.Pt(6), CornerRadius: 3, Background: p.Accent},
				})
			}
			if w.Muted {
				indicators = append(indicators, ui.Icon(lucide.BellOff, 11, ui.Fixed(p.TextFaint)))
			}
			if paneCount > 1 {
				indicators = append(indicators, core.Text{
					Content: fmt.Sprintf("%d", paneCount),
					Style:   core.Style{FontSize: 10.5, Color: p.TextFaint, FontVariant: core.FontTabularNums},
				})
			}

			dotColor := p.TextFaint
			if hasStatus {
				dotColor = p.StatusColor(ws.State)
			} else if isActiveWin {
				dotColor = p.Accent
			}

			rowStyle := core.Style{
				Direction:      core.Row,
				AlignItems:     core.AlignCenter,
				JustifyContent: core.JustifySpaceBetween,
				Height:         core.Pt(32),
				Padding:        core.Edges{Left: 12, Right: 10},
				Margin:         core.Edges{Top: 1, Left: 6},
				CornerRadius:   8,
				BorderCurve:    core.BorderCurveContinuous,
				Position:       core.Relative,
				Cursor:         core.CursorPointer,
				Transition:     motion.HoverTransition,
				Hover:          &core.Style{Background: p.HoverBG},
				Active:         motion.PressScale(),
			}
			if isActiveWin {
				rowStyle.Background = p.ElevatedBG
				rowStyle.BorderWidth = 1
				rowStyle.BorderColor = p.Border
				rowStyle.Shadows = motion.CardShadows(p.Dark)
			} else {
				rowStyle.Background = core.RGBA(0, 0)
			}

			var rowChildren []core.Node
			if isActiveWin {
				rowChildren = append(rowChildren, core.View{
					PointerEvents: core.PointerEventsNone,
					Style: core.Style{
						Position:     core.Absolute,
						Left:         core.Pt(0),
						Top:          core.Pt(7),
						Bottom:       core.Pt(7),
						Width:        core.Pt(3),
						CornerRadius: 2,
						Background:   p.Accent,
					},
				})
			}

			rowChildren = append(rowChildren,
				core.View{
					Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 8, FlexGrow: 1, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)},
					Children: []core.Node{
						motion.PulseDot{Color: dotColor, Size: 6.5, Active: pulsing},
						core.Text{
							Content:  w.Label,
							MaxLines: 1,
							Style: core.Style{
								FontSize: 12.5,
								FontWeight: func() core.FontWeight {
									if isActiveWin {
										return ui.Medium
									}
									return ui.Regular
								}(),
								Color: func() core.Color {
									if isActiveWin {
										return p.Text
									}
									return p.TextMuted
								}(),
							},
						},
					},
				},
				core.View{
					Style:    core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 6, FlexShrink: core.NoShrink},
					Children: indicators,
				},
			)

			nodes = append(nodes, core.View{
				TestID: fmt.Sprintf("sidebar-tab-%d-%d", sIdx, wIdx),
				OnPress: func(core.PressEvent) {
					store.SelectWindow(sess.SessionID, w.WindowID)
					if v.Overlay {
						store.SidebarOpen.Set(false)
					}
				},
				Style:    rowStyle,
				Children: rowChildren,
			})
		}
	}

	return core.View{Style: core.Style{Gap: 1}, Children: nodes}
}

func (v View) renderActivityList(cx *core.Scope) core.Node {
	store := v.Store
	p := store.Palette()
	tr := store.Strings()
	items := store.ActiveItems()
	filter := strings.ToLower(strings.TrimSpace(store.SidebarFilter.Get()))

	var nodes []core.Node
	nodes = append(nodes, core.View{
		Style: core.Style{Direction: core.Row, Gap: 4, Margin: core.Edges{Top: 4, Bottom: 8}},
		Children: []core.Node{
			sortPill(store, state.ActivityByPriority, tr.SortByPriority),
			sortPill(store, state.ActivityBySession, tr.SortBySession),
		},
	})

	shown := 0
	for i, it := range items {
		it := it
		if filter != "" &&
			!strings.Contains(strings.ToLower(it.Block.Title), filter) &&
			!strings.Contains(strings.ToLower(it.Block.Status.Message), filter) &&
			!strings.Contains(strings.ToLower(it.SessionLabel), filter) {
			continue
		}
		shown++
		sc := p.StatusColor(it.Block.Status.State)
		pulsing := it.Block.Status.State == protocol.ProgramStateWorking || it.Block.Status.State == protocol.ProgramStateBlocked
		subtitle := it.Block.Status.Message
		if subtitle == "" {
			subtitle = it.SessionLabel + " · " + it.WindowLabel
		}
		nodes = append(nodes, core.View{
			TestID: fmt.Sprintf("activity-item-%d", i),
			OnPress: func(core.PressEvent) {
				store.FocusBlock(it.Block.BlockID)
				if v.Overlay {
					store.SidebarOpen.Set(false)
				}
			},
			Style: core.Style{
				Padding:      core.Symmetric(8, 10),
				Margin:       core.Edges{Bottom: 6},
				CornerRadius: 9,
				BorderCurve:  core.BorderCurveContinuous,
				Background:   p.SurfaceBG,
				BorderWidth:  1,
				BorderColor:  p.Hairline,
				Gap:          4,
				Cursor:       core.CursorPointer,
				Transition:   motion.HoverTransition,
				Hover:        &core.Style{Background: p.HoverBG, BorderColor: p.Border},
				Active:       motion.PressScale(),
			},
			Children: []core.Node{
				core.View{
					Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, JustifyContent: core.JustifySpaceBetween, Gap: 6},
					Children: []core.Node{
						core.View{
							Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 7, FlexGrow: 1, MinWidth: core.Pt(0)},
							Children: []core.Node{
								motion.PulseDot{Color: sc, Size: 7, Active: pulsing},
								core.Text{Content: it.Block.Title, MaxLines: 1, Style: core.Style{FontSize: 12, FontWeight: ui.Medium, Color: p.Text}},
							},
						},
						core.Text{
							Content: shortStatusName(store, it.Block.Status.State),
							Style:   core.Style{FontSize: 10, FontWeight: ui.Semibold, Color: sc},
						},
					},
				},
				core.Text{
					Content:  subtitle,
					MaxLines: 1,
					Style:    core.Style{FontSize: 11, Color: p.TextMuted},
				},
			},
		})
	}

	if shown == 0 {
		nodes = append(nodes, core.View{
			Style: core.Style{Padding: core.All(18), AlignItems: core.AlignCenter},
			Children: []core.Node{
				core.Text{Content: tr.NoActivity, Style: core.Style{FontSize: 12, Color: p.TextFaint}},
			},
		})
	}
	return core.View{Children: nodes}
}

func sortPill(store *state.Store, mode state.ActivitySort, label string) core.Node {
	return core.View{
		OnPress: func(core.PressEvent) { store.ActivitySort.Set(mode) },
		StyleFunc: func() core.Style {
			p := store.Palette()
			active := store.ActivitySort.Get() == mode
			bg := core.RGBA(0, 0)
			if active {
				bg = p.AccentSoft
			}
			return core.Style{
				Padding:      core.Symmetric(4, 9),
				CornerRadius: 6,
				BorderCurve:  core.BorderCurveContinuous,
				Background:   bg,
				Cursor:       core.CursorPointer,
				Transition:   motion.FastTransition,
				Hover:        &core.Style{Background: p.HoverBG},
			}
		},
		Children: []core.Node{
			core.Text{
				Content: label,
				Style:   core.Style{FontSize: 10.5, FontWeight: ui.Medium},
				StyleFunc: func() core.Style {
					p := store.Palette()
					if store.ActivitySort.Get() == mode {
						return core.Style{Color: p.Accent}
					}
					return core.Style{Color: p.TextMuted}
				},
			},
		},
	}
}

func (v View) renderFooter(cx *core.Scope) core.Node {
	store := v.Store
	tr := store.Strings()
	return core.View{
		StyleFunc: func() core.Style {
			p := store.Palette()
			return core.Style{
				Direction:      core.Row,
				AlignItems:     core.AlignCenter,
				JustifyContent: core.JustifySpaceBetween,
				Height:         core.Pt(42),
				Padding:        core.Symmetric(0, 10),
				Gap:            6,
				Borders:        core.Edges{Top: 1},
				BorderColors:   core.EdgeColors{Top: p.Hairline},
				FlexShrink:     core.NoShrink,
			}
		},
		Children: []core.Node{
			core.View{
				TestID: "sidebar-new-session",
				Label:  tr.NewSession,
				OnPress: func(core.PressEvent) {
					store.Dispatch("session.new", nil)
				},
				StyleFunc: func() core.Style {
					p := store.Palette()
					return core.Style{
						FlexGrow:     1,
						Direction:    core.Row,
						AlignItems:   core.AlignCenter,
						Gap:          7,
						Height:       core.Pt(28),
						Padding:      core.Symmetric(0, 9),
						CornerRadius: 7,
						BorderCurve:  core.BorderCurveContinuous,
						Cursor:       core.CursorPointer,
						Transition:   motion.HoverTransition,
						Hover:        &core.Style{Background: p.HoverBG},
						Active:       motion.PressScale(),
					}
				},
				Children: []core.Node{
					ui.Icon(lucide.Plus, 13.5, func() core.Color { return store.Palette().Accent }),
					ui.Text(tr.NewSession, 12, ui.Medium, func() core.Color { return store.Palette().Text }),
				},
			},
			core.View{
				TestID: "sidebar-settings",
				Label:  tr.Settings,
				OnPress: func(core.PressEvent) {
					store.Dispatch("client.settings", nil)
				},
				StyleFunc: func() core.Style {
					p := store.Palette()
					return core.Style{
						Width:          core.Pt(28),
						Height:         core.Pt(28),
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
					ui.Icon(lucide.Settings, 14, func() core.Color { return store.Palette().TextMuted }),
				},
			},
		},
	}
}

func shortStatusName(store *state.Store, st string) string {
	tr := store.Strings()
	switch st {
	case protocol.ProgramStateWorking:
		return tr.StatusWorking
	case protocol.ProgramStateBlocked:
		return tr.StatusBlocked
	case protocol.ProgramStateError:
		return tr.StatusError
	case protocol.ProgramStateDone:
		return tr.StatusDone
	default:
		return tr.StatusIdle
	}
}
