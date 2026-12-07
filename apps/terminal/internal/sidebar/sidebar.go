package sidebar

import (
	"fmt"
	"strings"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"
	"github.com/nsgo-dev/weft-app/apps/terminal/internal/state"
	"github.com/nsgo-dev/weft-app/apps/terminal/internal/theme"
	"github.com/nsgo-dev/weft-app/pkg/protocol"
)

// View renders the Weft sidebar: Host header, Sessions/Activity switcher with live count badge,
// filter input, collapsible session/tab groups with OSC 7501 status indicators, and footer.
type View struct {
	Store   *state.Store
	Overlay bool
}

func (v View) Render(cx *core.Scope) core.Node {
	store := v.Store

	panel := core.View{
		TestID: "sidebar",
		StyleFunc: func() core.Style {
			p := store.Palette()
			w := store.SidebarWidth.Get()
			if w < 180 {
				w = 240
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
				s.Shadows = []core.BoxShadow{
					{Color: theme.WithAlpha(core.RGB(0x000000), 0.35), Offset: core.Point{X: 6}, Blur: 24},
				}
			}
			return s
		},
		Children: []core.Node{
			v.renderHostHeader(cx),
			v.renderModeToggleAndFilter(cx),
			core.Scroll{
				Style: core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), MinHeight: core.Pt(0), Padding: core.Symmetric(4, 6)},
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
						return core.Style{
							Position:   core.Absolute,
							Left:       core.Pt(0),
							Top:        core.Pt(0),
							Right:      core.Pt(0),
							Bottom:     core.Pt(0),
							Background: store.Palette().ModalScrim,
						}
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
		TestID: "sidebar-host-header",
		StyleFunc: func() core.Style {
			p := store.Palette()
			return core.Style{
				Direction:      core.Row,
				AlignItems:     core.AlignCenter,
				JustifyContent: core.JustifySpaceBetween,
				Height:         core.Pt(38),
				Padding:        core.Symmetric(0, 10),
				Borders:        core.Edges{Bottom: 1},
				BorderColors:   core.EdgeColors{Bottom: p.Hairline},
				FlexShrink:     core.NoShrink,
			}
		},
		Children: []core.Node{
			core.View{
				Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 7},
				Children: []core.Node{
					core.View{
						StyleFunc: func() core.Style {
							p := store.Palette()
							col := p.StatusDone
							if store.ConnectionStatus.Get() != "connected" {
								col = p.StatusBlocked
							}
							return core.Style{Width: core.Pt(7), Height: core.Pt(7), CornerRadius: 4, Background: col}
						},
					},
					ui.Icon(lucide.Server, 13, func() core.Color { return store.Palette().TextMuted }),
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
						Style: core.Style{FontSize: 12, FontWeight: ui.Semibold},
						StyleFunc: func() core.Style {
							return core.Style{Color: store.Palette().Text}
						},
					},
				},
			},
			core.View{
				Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 2},
				Children: []core.Node{
					core.View{
						TestID: "sidebar-pair",
						Label:  store.Strings().PairDevice,
						OnPress: func(core.PressEvent) {
							store.Dispatch("client.pair_device", nil)
						},
						StyleFunc: func() core.Style {
							p := store.Palette()
							return core.Style{
								Width:          core.Pt(24),
								Height:         core.Pt(24),
								CornerRadius:   5,
								AlignItems:     core.AlignCenter,
								JustifyContent: core.JustifyCenter,
								Cursor:         core.CursorPointer,
								Hover:          &core.Style{Background: p.HoverBG},
							}
						},
						Children: []core.Node{
							ui.Icon(lucide.QrCode, 13, func() core.Color { return store.Palette().TextMuted }),
						},
					},
					core.View{
						TestID: "sidebar-add-host",
						Label:  store.Strings().AddHost,
						OnPress: func(core.PressEvent) {
							store.Dispatch("client.settings", map[string]any{"category": string(state.SettingsHosts)})
						},
						StyleFunc: func() core.Style {
							p := store.Palette()
							return core.Style{
								Width:          core.Pt(24),
								Height:         core.Pt(24),
								CornerRadius:   5,
								AlignItems:     core.AlignCenter,
								JustifyContent: core.JustifyCenter,
								Cursor:         core.CursorPointer,
								Hover:          &core.Style{Background: p.HoverBG},
							}
						},
						Children: []core.Node{
							ui.Icon(lucide.Plus, 13, func() core.Color { return store.Palette().TextMuted }),
						},
					},
				},
			},
		},
	}
}

func (v View) renderModeToggleAndFilter(cx *core.Scope) core.Node {
	store := v.Store
	return core.View{
		Style: core.Style{Padding: core.Symmetric(8, 8), Gap: 6, FlexShrink: core.NoShrink},
		Children: []core.Node{
			// Sessions / Activity segmented pill toggle
			core.View{
				StyleFunc: func() core.Style {
					p := store.Palette()
					return core.Style{
						Direction:    core.Row,
						Padding:      core.All(2),
						CornerRadius: 7,
						Background:   p.InputBG,
						BorderWidth:  1,
						BorderColor:  p.Hairline,
					}
				},
				Children: []core.Node{
					v.tabSegment(state.SidebarSessions, store.Strings().Sessions, "sidebar-tab-sessions", nil),
					v.tabSegment(state.SidebarActivity, store.Strings().Activity, "sidebar-tab-activity", func() int {
						store.Rev.Get()
						store.StatusRev.Get()
						return len(store.ActiveItems())
					}),
				},
			},
			// Filter input
			core.View{
				StyleFunc: func() core.Style {
					p := store.Palette()
					return core.Style{
						Direction:    core.Row,
						AlignItems:   core.AlignCenter,
						Gap:          6,
						Padding:      core.Symmetric(0, 8),
						Height:       core.Pt(26),
						CornerRadius: 6,
						Background:   p.InputBG,
						BorderWidth:  1,
						BorderColor:  p.Hairline,
					}
				},
				Children: []core.Node{
					ui.Icon(lucide.Search, 12, func() core.Color { return store.Palette().TextFaint }),
					core.Input{
						TestID:      "sidebar-filter",
						Placeholder: store.Strings().FilterHint,
						Value:       store.SidebarFilter.Get,
						OnChange:    store.SidebarFilter.Set,
						Style:       core.Style{FlexGrow: 1, Height: core.Pt(24), FontSize: 12},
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

func (v View) tabSegment(tab state.SidebarTab, label, testID string, badgeCount func() int) core.Node {
	store := v.Store
	return core.View{
		TestID: testID,
		OnPress: func(core.PressEvent) {
			store.SidebarTab.Set(tab)
		},
		StyleFunc: func() core.Style {
			p := store.Palette()
			active := store.SidebarTab.Get() == tab
			bg := core.RGBA(0, 0)
			if active {
				bg = p.ElevatedBG
			}
			return core.Style{
				FlexGrow:       1,
				Direction:      core.Row,
				AlignItems:     core.AlignCenter,
				JustifyContent: core.JustifyCenter,
				Gap:            5,
				Height:         core.Pt(24),
				CornerRadius:   5,
				Background:     bg,
				Cursor:         core.CursorPointer,
			}
		},
		Children: []core.Node{
			core.Text{
				Content: label,
				Style:   core.Style{FontSize: 11, FontWeight: ui.Medium},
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
						Padding:      core.Symmetric(0, 5),
						MinWidth:     core.Pt(16),
						Height:       core.Pt(15),
						CornerRadius: 8,
						AlignItems:   core.AlignCenter,
						JustifyContent: core.JustifyCenter,
						Background:   p.AccentSoft,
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

		// Filter matching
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

		// Session group header row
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
				Padding:        core.Symmetric(0, 6),
				Margin:         core.Edges{Top: 4},
				CornerRadius:   6,
				Background: func() core.Color {
					if isActiveSess {
						return p.ActiveBG
					}
					return core.RGBA(0, 0)
				}(),
				Cursor: core.CursorPointer,
				Hover:  &core.Style{Background: p.HoverBG},
			},
			Children: []core.Node{
				core.View{
					Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 5, FlexGrow: 1, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)},
					Children: []core.Node{
						core.View{
							OnPress: func(core.PressEvent) {
								store.ToggleSessionCollapsed(sess.SessionID)
							},
							Style: core.Style{Width: core.Pt(16), Height: core.Pt(16), AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter},
							Children: []core.Node{
								ui.Icon(chevIcon, 12, ui.Fixed(p.TextMuted)),
							},
						},
						ui.Icon(lucide.Layers, 12, ui.Fixed(func() core.Color {
							if isActiveSess {
								return p.Accent
							}
							return p.TextMuted
						}())),
						core.Text{
							Content:  sess.Label,
							MaxLines: 1,
							Style: core.Style{
								FontSize:   12,
								FontWeight: ui.Semibold,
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
						Width:          core.Pt(20),
						Height:         core.Pt(20),
						CornerRadius:   4,
						AlignItems:     core.AlignCenter,
						JustifyContent: core.JustifyCenter,
						Cursor:         core.CursorPointer,
						Hover:          &core.Style{Background: p.HoverBG},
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
						Padding:      core.Symmetric(1, 5),
						CornerRadius: 8,
						Background:   theme.WithAlpha(sc, 0.16),
					},
					Children: []core.Node{
						core.Text{
							Content: shortStatusName(store, ws.State),
							Style:   core.Style{FontSize: 9, FontWeight: ui.Bold, Color: sc},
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
					Style:   core.Style{FontSize: 10, Color: p.TextFaint, FontVariant: core.FontTabularNums},
				})
			}

			nodes = append(nodes, core.View{
				TestID: fmt.Sprintf("sidebar-tab-%d-%d", sIdx, wIdx),
				OnPress: func(core.PressEvent) {
					store.SelectWindow(sess.SessionID, w.WindowID)
					if v.Overlay {
						store.SidebarOpen.Set(false)
					}
				},
				Style: core.Style{
					Direction:      core.Row,
					AlignItems:     core.AlignCenter,
					JustifyContent: core.JustifySpaceBetween,
					Height:         core.Pt(26),
					Padding:        core.Edges{Left: 24, Right: 8},
					Margin:         core.Edges{Top: 1},
					CornerRadius:   5,
					Background: func() core.Color {
						if isActiveWin {
							return p.ElevatedBG
						}
						return core.RGBA(0, 0)
					}(),
					Cursor: core.CursorPointer,
					Hover:  &core.Style{Background: p.HoverBG},
				},
				Children: []core.Node{
					core.View{
						Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 6, FlexGrow: 1, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0)},
						Children: []core.Node{
							core.View{
								Style: core.Style{
									Width:        core.Pt(6),
									Height:       core.Pt(6),
									CornerRadius: 3,
									FlexShrink:   core.NoShrink,
									Background: func() core.Color {
										if hasStatus {
											return p.StatusColor(ws.State)
										}
										if isActiveWin {
											return p.Accent
										}
										return p.TextFaint
									}(),
								},
							},
							core.Text{
								Content:  w.Label,
								MaxLines: 1,
								Style: core.Style{
									FontSize: 12,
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
						Style:    core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 5, FlexShrink: core.NoShrink},
						Children: indicators,
					},
				},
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
	// Compact sort switch
	nodes = append(nodes, core.View{
		Style: core.Style{Direction: core.Row, Gap: 4, Margin: core.Edges{Bottom: 6}},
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
				Padding:      core.Symmetric(6, 8),
				Margin:       core.Edges{Bottom: 4},
				CornerRadius: 6,
				Background:   p.SurfaceBG,
				BorderWidth:  1,
				BorderColor:  p.Hairline,
				Gap:          3,
				Cursor:       core.CursorPointer,
				Hover:        &core.Style{Background: p.HoverBG},
			},
			Children: []core.Node{
				core.View{
					Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, JustifyContent: core.JustifySpaceBetween, Gap: 6},
					Children: []core.Node{
						core.View{
							Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 6, FlexGrow: 1, MinWidth: core.Pt(0)},
							Children: []core.Node{
								core.View{Style: core.Style{Width: core.Pt(7), Height: core.Pt(7), CornerRadius: 4, Background: sc, FlexShrink: core.NoShrink}},
								core.Text{Content: it.Block.Title, MaxLines: 1, Style: core.Style{FontSize: 12, FontWeight: ui.Medium, Color: p.Text}},
							},
						},
						core.Text{
							Content: shortStatusName(store, it.Block.Status.State),
							Style:   core.Style{FontSize: 10, FontWeight: ui.Bold, Color: sc},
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
			Style: core.Style{Padding: core.All(16), AlignItems: core.AlignCenter},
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
				Padding:      core.Symmetric(3, 8),
				CornerRadius: 5,
				Background:   bg,
				Cursor:       core.CursorPointer,
			}
		},
		Children: []core.Node{
			core.Text{
				Content: label,
				Style:   core.Style{FontSize: 10, FontWeight: ui.Medium},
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
				Height:         core.Pt(38),
				Padding:        core.Symmetric(0, 8),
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
						Gap:          6,
						Height:       core.Pt(26),
						Padding:      core.Symmetric(0, 8),
						CornerRadius: 6,
						Cursor:       core.CursorPointer,
						Hover:        &core.Style{Background: p.HoverBG},
					}
				},
				Children: []core.Node{
					ui.Icon(lucide.Plus, 13, func() core.Color { return store.Palette().Accent }),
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
						Height:         core.Pt(26),
						CornerRadius:   6,
						AlignItems:     core.AlignCenter,
						JustifyContent: core.JustifyCenter,
						Cursor:         core.CursorPointer,
						Hover:          &core.Style{Background: p.HoverBG},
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
