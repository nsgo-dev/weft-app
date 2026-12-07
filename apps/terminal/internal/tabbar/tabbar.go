package tabbar

import (
	"fmt"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"
	"github.com/nsgo-dev/weft-app/apps/terminal/internal/state"
	"github.com/nsgo-dev/weft-app/pkg/protocol"
)

// View renders the top Weft tab bar & toolbar: sidebar toggle, horizontal scrollable
// tab strip with OSC 7501 status dots, and right action cluster.
type View struct {
	Store *state.Store
}

func (v View) Render(cx *core.Scope) core.Node {
	store := v.Store
	return core.View{
		TestID: "tabbar",
		StyleFunc: func() core.Style {
			p := store.Palette()
			h := core.Points(38)
			if store.Settings.Get().CompactToolbar {
				h = 32
			}
			return core.Style{
				Direction:    core.Row,
				AlignItems:   core.AlignCenter,
				Height:       core.Pt(h),
				Padding:      core.Symmetric(0, 8),
				Gap:          6,
				Background:   p.ToolbarBG,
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

			// Horizontal scrollable tab strip
			core.Scroll{
				Horizontal:    true,
				HideIndicator: true,
				Style:         core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0), Height: core.Pct(100)},
				Children: []core.Node{
					core.Dynamic(func(cx *core.Scope) core.Node {
						store.Rev.Get()
						store.StatusRev.Get()
						sess := store.ActiveSession()
						if sess == nil {
							return core.Group{}
						}
						p := store.Palette()
						var tabs []core.Node
						for i, w := range sess.Windows {
							w := w
							active := w.WindowID == sess.ActiveWindowID
							ws := store.WindowStatus(w)
							hasStatus := ws.State != "" && ws.State != protocol.ProgramStateIdle

							tabs = append(tabs, core.View{
								TestID: fmt.Sprintf("tab-%d", i),
								OnPress: func(core.PressEvent) {
									store.SelectWindow(sess.SessionID, w.WindowID)
								},
								Style: core.Style{
									Direction:    core.Row,
									AlignItems:   core.AlignCenter,
									Gap:          6,
									Height:       core.Pt(26),
									Padding:      core.Edges{Left: 10, Right: 6},
									Margin:       core.Edges{Right: 3},
									CornerRadius: 6,
									FlexShrink:   core.NoShrink,
									Background: func() core.Color {
										if active {
											return p.WindowBG
										}
										return core.RGBA(0, 0)
									}(),
									BorderWidth: func() core.Points {
										if active {
											return 1
										}
										return 0
									}(),
									BorderColor: p.Border,
									Cursor:      core.CursorPointer,
									Hover:       &core.Style{Background: p.HoverBG},
								},
								Children: []core.Node{
									core.View{
										Style: core.Style{
											Width:        core.Pt(6),
											Height:       core.Pt(6),
											CornerRadius: 3,
											Background: func() core.Color {
												if hasStatus {
													return p.StatusColor(ws.State)
												}
												if active {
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
												if active {
													return ui.Medium
												}
												return ui.Regular
											}(),
											Color: func() core.Color {
												if active {
													return p.Text
												}
												return p.TextMuted
											}(),
										},
									},
									core.View{
										TestID: fmt.Sprintf("tab-%d-close", i),
										Label:  store.Strings().Close,
										OnPress: func(core.PressEvent) {
											store.Dispatch("client.tab.close", map[string]any{"window_id": w.WindowID})
										},
										Style: core.Style{
											Width:          core.Pt(16),
											Height:         core.Pt(16),
											CornerRadius:   4,
											AlignItems:     core.AlignCenter,
											JustifyContent: core.JustifyCenter,
											Hover:          &core.Style{Background: p.HoverBG},
										},
										Children: []core.Node{
											ui.Icon(lucide.X, 11, ui.Fixed(p.TextFaint)),
										},
									},
								},
							})
						}
						// New Tab "+" button inline after tabs
						tabs = append(tabs, core.View{
							TestID: "toolbar-new-tab",
							Label:  store.Strings().NewTab,
							OnPress: func(core.PressEvent) {
								store.Dispatch("client.tab.new", nil)
							},
							Style: core.Style{
								Width:          core.Pt(24),
								Height:         core.Pt(24),
								CornerRadius:   6,
								AlignItems:     core.AlignCenter,
								JustifyContent: core.JustifyCenter,
								Cursor:         core.CursorPointer,
								Hover:          &core.Style{Background: p.HoverBG},
							},
							Children: []core.Node{
								ui.Icon(lucide.Plus, 13, ui.Fixed(p.TextMuted)),
							},
						})
						return core.View{
							Style:    core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Height: core.Pct(100)},
							Children: tabs,
						}
					}),
				},
			},

			// Right action cluster: Split Right, Split Down, Zoom, Float, Palette, Settings
			core.View{
				Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 2, FlexShrink: core.NoShrink},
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
					toolBtn(store, lucide.Settings, store.Strings().Settings, "toolbar-settings", func() bool {
						return store.SettingsOpen.Get()
					}, func() {
						store.Dispatch("client.settings", nil)
					}),
				},
			},
		},
	}
}

func toolBtn(store *state.Store, icon func() *core.SVG, label, testID string, active func() bool, onPress func()) core.Node {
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
			bg := core.RGBA(0, 0)
			if active != nil && active() {
				bg = p.ActiveBG
			}
			return core.Style{
				Width:          core.Pt(26),
				Height:         core.Pt(26),
				CornerRadius:   6,
				AlignItems:     core.AlignCenter,
				JustifyContent: core.JustifyCenter,
				Background:     bg,
				Cursor:         core.CursorPointer,
				Hover:          &core.Style{Background: p.HoverBG},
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
