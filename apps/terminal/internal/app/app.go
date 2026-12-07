package app

import (
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/desktop"
	"github.com/nsgo-dev/nsgo/ui"
	"github.com/nsgo-dev/weft-app/apps/terminal/internal/keyengine"
	"github.com/nsgo-dev/weft-app/apps/terminal/internal/mobileui"
	"github.com/nsgo-dev/weft-app/apps/terminal/internal/motion"
	"github.com/nsgo-dev/weft-app/apps/terminal/internal/pairing"
	"github.com/nsgo-dev/weft-app/apps/terminal/internal/palette"
	"github.com/nsgo-dev/weft-app/apps/terminal/internal/settings"
	"github.com/nsgo-dev/weft-app/apps/terminal/internal/sidebar"
	"github.com/nsgo-dev/weft-app/apps/terminal/internal/state"
	"github.com/nsgo-dev/weft-app/apps/terminal/internal/tabbar"
	"github.com/nsgo-dev/weft-app/apps/terminal/internal/workspace"
)

// NewRoot returns an NSGo root view function configured with opts.
// If onStore is non-nil, it receives the created *state.Store (useful for tests).
func NewRoot(opts state.Options, onStore func(*state.Store)) func(cx *core.Scope) core.Node {
	return func(cx *core.Scope) core.Node {
		winOpts := opts
		if winOpts.OnNewWindow == nil {
			winOpts.OnNewWindow = func() {
				desktop.OpenWindow(cx, desktop.WindowOptions{
					Title:  "Weft",
					Width:  1200,
					Height: 780,
				}, NewRoot(opts, nil))
			}
		}

		store := state.NewStore(cx, winOpts)
		if onStore != nil {
			onStore(store)
		}

		// Handle weft://pair?... deep links (e.g. from mobile camera QR scans).
		cx.OnOpenLinks(func(links []string) {
			for _, l := range links {
				store.HandleOpenLink(l)
			}
		})

		// Sync initial appearance & desktop unified title bar / menu bar.
		if desktop.IsAvailable(cx) {
			desktop.SetTitle(cx, "Weft")
			desktop.SetTitleBar(cx, desktop.TitleBarHidden, 42)
			installMenuBar(cx, store)
		}

		cx.Effect(func() {
			store.Rev.Get()
			if !desktop.IsAvailable(cx) {
				return
			}
			title := "Weft"
			if sess := store.ActiveSession(); sess != nil {
				title = "Weft — " + sess.Label
				if w := store.ActiveWindow(); w != nil {
					title += " · " + w.Label
				}
			}
			desktop.SetTitle(cx, title)
		})

		// Auto-collapse sidebar on narrow/mobile viewports initially.
		isNarrow := func() bool {
			env := cx.Env()
			if !env.Desktop() {
				return true
			}
			w := env.Window().Width
			return w > 0 && w < 720
		}
		if core.Untracked(cx, isNarrow) {
			store.SidebarOpen.Set(false)
		}

		// Smooth native layout animation when toggling the docked desktop sidebar.
		prevSidebar := core.Untracked(cx, store.SidebarOpen.Get)
		cx.Effect(func() {
			open := store.SidebarOpen.Get()
			if open == prevSidebar {
				return
			}
			prevSidebar = open
			if !core.Untracked(cx, isNarrow) {
				motion.AnimateLayout(cx, motion.SidebarLayoutAnim)
			}
		})

		return core.View{
			TestID: "weft-root",
			StyleFunc: func() core.Style {
				sa := cx.Env().SafeArea()
				return core.Style{
					Width:      core.Pct(100),
					Height:     core.Pct(100),
					Position:   core.Relative,
					Overflow:   core.Hidden,
					Background: store.Palette().WindowBG,
					Padding:    core.Edges{Top: sa.Top, Bottom: sa.Bottom},
				}
			},
			Children: []core.Node{
				// Global key chord / modal engine binder
				keyengine.Binder{Store: store},

				// Mobile (iOS/Android/Phone) shell vs Desktop shell
				core.Show{
					When: func() bool { return !cx.Env().Desktop() },
					Then: func(cx *core.Scope) core.Node {
						return mobileui.View{Store: store}
					},
					Else: func(cx *core.Scope) core.Node {
						return core.View{
							Style: core.Style{
								Direction:  core.Row,
								FlexGrow:   1,
								FlexShrink: core.Shrink(1),
								MinHeight:  core.Pt(0),
								Position:   core.Relative,
							},
							Children: []core.Node{
								// Docked sidebar on wide viewports (animates smoothly with AnimateLayout)
								core.Show{
									When: func() bool { return store.SidebarOpen.Get() && !isNarrow() },
									Then: func(cx *core.Scope) core.Node {
										return sidebar.View{Store: store, Overlay: false}
									},
								},
								// Main column: TabBar + Workspace
								core.View{
									Style: core.Style{
										FlexGrow:   1,
										FlexShrink: core.Shrink(1),
										MinWidth:   core.Pt(0),
										MinHeight:  core.Pt(0),
										Position:   core.Relative,
									},
									Children: []core.Node{
										tabbar.View{Store: store},
										workspace.View{Store: store},
									},
								},
								// Animated overlay drawer sidebar on narrow desktop viewports
								core.Presence{
									When: func() bool { return store.SidebarOpen.Get() && isNarrow() },
									Then: func(cx *core.Scope) core.Node {
										return sidebar.View{Store: store, Overlay: true}
									},
								},
							},
						}
					},
				},

				// Key Sequence Hints & Mode HUD
				keyengine.HUD{Store: store},

				// Animated Command Palette modal
				core.Presence{
					When: store.PaletteOpen.Get,
					Then: func(cx *core.Scope) core.Node {
						return palette.View{Store: store}
					},
				},

				// Animated Settings modal
				core.Presence{
					When: store.SettingsOpen.Get,
					Then: func(cx *core.Scope) core.Node {
						return settings.View{Store: store}
					},
				},

				// Animated Desktop QR Pairing modal
				pairing.Modal{Store: store},

				// Animated frosted-glass Toast banner
				core.Presence{
					When: func() bool { return store.ToastMessage.Get() != "" },
					Then: func(cx *core.Scope) core.Node {
						toastMotion := core.NewMotion(cx, &motion.ToastEnter)
						toastMotion.Exit(motion.ToastExit)
						return core.View{
							TestID: "weft-toast",
							StyleFunc: func() core.Style {
								p := store.Palette()
								return core.Style{
									Position:        core.Absolute,
									Bottom:          core.Pt(18),
									Left:            core.Pt(18),
									ZIndex:          95,
									Direction:       core.Row,
									AlignItems:      core.AlignCenter,
									Gap:             8,
									Padding:         core.Symmetric(8, 14),
									CornerRadius:    10,
									BorderCurve:     core.BorderCurveContinuous,
									Background:      p.GlassBG,
									BackdropFilters: []core.Filter{core.Blur(20)},
									BorderWidth:     1,
									BorderColor:     p.Border,
									Shadows:         motion.CardShadows(p.Dark),
									Animated:        toastMotion.Style(),
								}
							},
							Children: []core.Node{
								core.View{
									StyleFunc: func() core.Style {
										return core.Style{
											Width:        core.Pt(6),
											Height:       core.Pt(6),
											CornerRadius: 3,
											Background:   store.Palette().Accent,
										}
									},
								},
								ui.Textf(store.ToastMessage.Get, 12, ui.Medium, func() core.Color { return store.Palette().Text }),
							},
						}
					},
				},
			},
		}
	}
}

func installMenuBar(cx *core.Scope, store *state.Store) {
	tr := store.Strings()
	desktop.SetApplicationMenu(cx, []desktop.MenuItem{
		{
			Label: tr.AppName,
			Items: []desktop.MenuItem{
				{Role: desktop.MenuAbout},
				{Separator: true},
				{Label: tr.Settings, Shortcut: "mod+,", OnSelect: func() { store.Dispatch("client.settings", nil) }},
				{Label: tr.PairMobileDevice + "…", OnSelect: func() { store.Dispatch("client.pair_device", nil) }},
				{Label: tr.ReloadConfig, OnSelect: func() { store.Dispatch("client.config.reload", nil) }},
				{Separator: true},
				{Role: desktop.MenuHide},
				{Role: desktop.MenuHideOthers},
				{Role: desktop.MenuShowAll},
				{Separator: true},
				{Label: tr.MenuQuit, Role: desktop.MenuQuit},
			},
		},
		{
			Label: tr.MenuFile,
			Items: []desktop.MenuItem{
				{Label: tr.NewSession, OnSelect: func() { store.Dispatch("session.new", nil) }},
				{Label: tr.NewTab, Shortcut: "mod+t", OnSelect: func() { store.Dispatch("client.tab.new", nil) }},
				{Label: tr.MenuNewWindow, Shortcut: "mod+n", OnSelect: func() { store.Dispatch("client.window.new", nil) }},
				{Separator: true},
				{Label: tr.MenuUndoClose, Shortcut: "shift+mod+t", OnSelect: func() { store.Dispatch("session.undo_close", nil) }},
				{Label: tr.Close, Shortcut: "mod+w", OnSelect: func() { store.Dispatch("pane.close", nil) }},
			},
		},
		{
			Label: tr.MenuEdit,
			Items: []desktop.MenuItem{
				{Label: tr.MenuCopy, Role: desktop.MenuCopy, OnSelect: func() { store.Dispatch("pane.copy", nil) }},
				{Label: tr.MenuPaste, Role: desktop.MenuPaste, OnSelect: func() { store.Dispatch("pane.paste", nil) }},
				{Label: tr.MenuSelectAll, Role: desktop.MenuSelectAll, OnSelect: func() { store.Dispatch("pane.select_all", nil) }},
				{Separator: true},
				{Label: tr.MenuFind, Shortcut: "mod+f", OnSelect: func() { store.Dispatch("client.find.open", nil) }},
				{Label: tr.CopyMode, OnSelect: func() { store.Dispatch("pane.copy_mode.enter", nil) }},
				{Separator: true},
				{Label: tr.MenuClear, OnSelect: func() { store.Dispatch("weft.terminal.clear", nil) }},
				{Label: tr.MenuReset, OnSelect: func() { store.Dispatch("weft.terminal.reset", nil) }},
			},
		},
		{
			Label: tr.MenuView,
			Items: []desktop.MenuItem{
				{Label: tr.CommandPalette, Shortcut: "shift+mod+p", OnSelect: func() { store.Dispatch("client.palette.toggle", nil) }},
				{Label: tr.ToggleSidebar, Shortcut: "mod+b", OnSelect: func() { store.Dispatch("client.sidebar.toggle", nil) }},
				{Label: tr.MenuToggleTheme, OnSelect: func() { store.Dispatch("client.appearance.switch_mode", nil) }},
				{Separator: true},
				{Label: tr.MenuFontInc, Shortcut: "mod+=", OnSelect: func() { store.Dispatch("client.font.increase", nil) }},
				{Label: tr.MenuFontDec, Shortcut: "mod+-", OnSelect: func() { store.Dispatch("client.font.decrease", nil) }},
				{Label: tr.MenuFontReset, Shortcut: "mod+0", OnSelect: func() { store.Dispatch("client.font.reset", nil) }},
				{Separator: true},
				{Label: tr.MenuPrevPrompt, OnSelect: func() { store.Dispatch("client.prompt.previous", nil) }},
				{Label: tr.MenuNextPrompt, OnSelect: func() { store.Dispatch("client.prompt.next", nil) }},
			},
		},
		{
			Label: tr.MenuPane,
			Items: []desktop.MenuItem{
				{Label: tr.SplitRight, Shortcut: "mod+d", OnSelect: func() { store.Dispatch("pane.split", map[string]any{"direction": "right"}) }},
				{Label: tr.SplitDown, Shortcut: "shift+mod+d", OnSelect: func() { store.Dispatch("pane.split", map[string]any{"direction": "down"}) }},
				{Label: tr.BalanceSplits, OnSelect: func() { store.Dispatch("pane.balance", nil) }},
				{Separator: true},
				{Label: tr.ZoomPane, Shortcut: "shift+mod+z", OnSelect: func() { store.Dispatch("pane.zoom", nil) }},
				{Label: tr.FloatPane, OnSelect: func() { store.Dispatch("pane.float", nil) }},
				{Label: tr.NewFloatingPane, OnSelect: func() { store.Dispatch("pane.new_floating", nil) }},
			},
		},
		{
			Label: tr.MenuWindow,
			Role:  desktop.MenuWindowMenu,
			Items: []desktop.MenuItem{
				{Role: desktop.MenuMinimize},
				{Role: desktop.MenuZoom},
				{Role: desktop.MenuToggleFullScreen},
			},
		},
		{
			Label: tr.MenuHelp,
			Role:  desktop.MenuHelpMenu,
		},
	})
}
