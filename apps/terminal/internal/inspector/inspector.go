package inspector

import (
	"fmt"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/desktop"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/ui"
	"github.com/nsgo-dev/weft-app/apps/terminal/internal/motion"
	"github.com/nsgo-dev/weft-app/apps/terminal/internal/state"
	"github.com/nsgo-dev/weft-app/apps/terminal/internal/theme"
	"github.com/nsgo-dev/weft-app/pkg/protocol"
)

// View renders the Ghostty-inspired Terminal Inspector slide-in right drawer
// showing live grid dimensions, working directory, OSC 7501 status, pane safety controls,
// extracted links/paths, and scrollback export actions.
type View struct {
	Store *state.Store
}

// Render implements core.Node.
func (v View) Render(cx *core.Scope) core.Node {
	store := v.Store
	drawerMotion := core.NewMotion(cx, &motion.DrawerRightEnter)
	drawerMotion.Exit(motion.DrawerRightExit)

	return core.View{
		TestID: "inspector-drawer",
		StyleFunc: func() core.Style {
			p := store.Palette()
			s := core.Style{
				Width:        core.Pt(292),
				Height:       core.Pct(100),
				FlexShrink:   core.NoShrink,
				Overflow:     core.Hidden,
				Background:   p.SidebarBG,
				Borders:      core.Edges{Left: 1},
				BorderColors: core.EdgeColors{Left: p.Hairline},
				Animated:     drawerMotion.Style(),
			}
			return s
		},
		Children: []core.Node{
			// Header
			core.View{
				StyleFunc: func() core.Style {
					p := store.Palette()
					return core.Style{
						Direction:      core.Row,
						AlignItems:     core.AlignCenter,
						JustifyContent: core.JustifySpaceBetween,
						Height:         core.Pt(44),
						Padding:        core.Symmetric(0, 14),
						Borders:        core.Edges{Bottom: 1},
						BorderColors:   core.EdgeColors{Bottom: p.Hairline},
						FlexShrink:     core.NoShrink,
					}
				},
				Children: []core.Node{
					core.View{
						Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 8},
						Children: []core.Node{
							ui.Icon(lucide.PanelRight, 14, func() core.Color { return store.Palette().Accent }),
							ui.Textf(func() string { return store.Strings().Inspector }, 13, ui.Semibold, func() core.Color { return store.Palette().Text }),
						},
					},
					core.View{
						TestID: "inspector-close",
						OnPress: func(core.PressEvent) {
							store.InspectorOpen.Set(false)
						},
						StyleFunc: func() core.Style {
							p := store.Palette()
							return core.Style{
								Width:          core.Pt(26),
								Height:         core.Pt(26),
								CornerRadius:   7,
								AlignItems:     core.AlignCenter,
								JustifyContent: core.JustifyCenter,
								Cursor:         core.CursorPointer,
								Transition:     motion.FastTransition,
								Hover:          &core.Style{Background: p.HoverBG},
								Active:         motion.PressScale(),
							}
						},
						Children: []core.Node{
							ui.Icon(lucide.X, 13.5, func() core.Color { return store.Palette().TextMuted }),
						},
					},
				},
			},

			// Live body
			core.Scroll{
				Style: core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), MinHeight: core.Pt(0), Padding: core.All(14)},
				Children: []core.Node{
					core.Dynamic(func(cx *core.Scope) core.Node {
						store.Rev.Get()
						store.StatusRev.Get()
						p := store.Palette()
						tr := store.Strings()
						blk := store.ActiveBlock()
						win := store.ActiveWindow()
						sess := store.ActiveSession()

						if blk == nil {
							return core.Text{Content: tr.NoPanes, Style: core.Style{FontSize: 12, Color: p.TextMuted}}
						}

						cols, rows := 80, 24
						if blk.Terminal != nil {
							c, r := blk.Terminal.Size()
							if c > 0 && r > 0 {
								cols, rows = c, r
							}
						}
						pwd := blk.Pwd
						if pwd == "" {
							pwd = "~"
						}
						statusName := tr.StatusIdle
						statusColor := p.TextMuted
						if blk.Status.State != "" && blk.Status.State != protocol.ProgramStateIdle {
							statusName = blk.Status.State
							if blk.Status.Message != "" {
								statusName += " · " + blk.Status.Message
							}
							statusColor = p.StatusColor(blk.Status.State)
						}

						sessLabel := "-"
						if sess != nil {
							sessLabel = sess.Label
						}
						winLabel := "-"
						broadcast := false
						if win != nil {
							winLabel = win.Label
							broadcast = win.Broadcast
						}

						detected := state.ExtractQuickSelectItems(store.ActiveScrollbackText(), 6)

						var linkNodes []core.Node
						if len(detected) == 0 {
							linkNodes = append(linkNodes, core.Text{
								Content: tr.NoQuickSelect,
								Style:   core.Style{FontSize: 11, Color: p.TextFaint},
							})
						} else {
							for _, it := range detected {
								it := it
								linkNodes = append(linkNodes, core.View{
									OnPress: func(core.PressEvent) {
										cx.SetClipboard(it.Text)
										store.Notify(tr.CopiedText)
									},
									Style: core.Style{
										Direction:      core.Row,
										AlignItems:     core.AlignCenter,
										JustifyContent: core.JustifySpaceBetween,
										Gap:            6,
										Padding:        core.Symmetric(5, 8),
										CornerRadius:   7,
										Background:     p.InputBG,
										Cursor:         core.CursorPointer,
										Transition:     motion.FastTransition,
										Hover:          &core.Style{Background: p.HoverBG},
									},
									Children: []core.Node{
										core.Text{
											Content:  it.Text,
											MaxLines: 1,
											Style:    core.Style{FontSize: 11, FontFamily: ui.Mono, Color: p.Text, FlexGrow: 1},
										},
										ui.Icon(lucide.Copy, 11, ui.Fixed(p.TextFaint)),
									},
								})
							}
						}

						return core.View{
							Style: core.Style{Gap: 12},
							Children: []core.Node{
								// Live Metadata Card
								sectionCard(p, func() []core.Node {
									rowsNodes := []core.Node{
										metaRow(p, tr.TerminalDimensions, fmt.Sprintf("%d × %d", cols, rows), p.Text),
										metaRow(p, "Session / Tab", sessLabel+" · "+winLabel, p.Text),
										metaRow(p, "Host", store.ConnectedHostName.Get(), p.Accent),
									}
									agentLabel := blk.Status.Label
									if agentLabel == "" {
										agentLabel = blk.Status.ID
									}
									if agentLabel != "" {
										rowsNodes = append(rowsNodes, metaRow(p, "Agent", agentLabel, p.Accent))
									}
									rowsNodes = append(rowsNodes,
										metaRow(p, "Status", statusName, statusColor),
										metaRow(p, "Pane ID", blk.BlockID, p.TextMuted),
									)
									if blk.Status.State == protocol.ProgramStateBlocked && !blk.ReadOnly {
										rowsNodes = append(rowsNodes, core.View{
											Style: core.Style{Direction: core.Row, Gap: 6, Margin: core.Edges{Top: 4}},
											Children: []core.Node{
												inspectorBtn(p, lucide.Check, tr.Approve+" (y)", func() {
													store.SendQuickReply(blk.BlockID, "y\r")
												}),
												inspectorBtn(p, lucide.X, tr.Deny+" (n)", func() {
													store.SendQuickReply(blk.BlockID, "n\r")
												}),
												inspectorBtn(p, lucide.CornerDownLeft, "Esc", func() {
													store.SendQuickReply(blk.BlockID, "\x1b")
												}),
											},
										})
									}
									return rowsNodes
								}()),

								// Working Directory Card with Copy & Reveal
								sectionCard(p, []core.Node{
									core.Text{Content: tr.WorkingDirectory, Style: core.Style{FontSize: 10.5, FontWeight: ui.Semibold, Color: p.TextFaint}},
									core.Text{Content: pwd, MaxLines: 2, Style: core.Style{FontSize: 11.5, FontFamily: ui.Mono, Color: p.Text}},
									core.View{
										Style: core.Style{Direction: core.Row, Gap: 6, Margin: core.Edges{Top: 2}},
										Children: []core.Node{
											inspectorBtn(p, lucide.Copy, tr.MenuCopy, func() {
												cx.SetClipboard(pwd)
												store.Notify(tr.CopiedText)
											}),
											inspectorBtn(p, lucide.FolderOpen, tr.RevealInFinder, func() {
												if desktop.IsAvailable(cx) {
													desktop.RevealFile(cx, pwd, nil)
												}
											}),
										},
									},
								}),

								// Safety & Broadcast Controls
								sectionCard(p, []core.Node{
									toggleRow(p, lucide.Lock, tr.ReadOnlyLock, blk.ReadOnly, "inspector-toggle-readonly", func() {
										store.Dispatch("pane.readonly.toggle", map[string]any{"block_id": blk.BlockID})
									}),
									toggleRow(p, lucide.Radio, tr.BroadcastInput, broadcast, "inspector-toggle-broadcast", func() {
										store.Dispatch("pane.broadcast.toggle", nil)
									}),
								}),

								// Scrollback Export Actions
								sectionCard(p, []core.Node{
									core.View{
										Style: core.Style{Direction: core.Row, Gap: 6},
										Children: []core.Node{
											inspectorBtn(p, lucide.ClipboardCopy, tr.CopyScrollback, func() {
												store.Dispatch("pane.scrollback.copy", nil)
											}),
											inspectorBtn(p, lucide.Download, tr.ExportTranscript, func() {
												store.Dispatch("pane.scrollback.export", nil)
											}),
										},
									},
								}),

								// Detected Links & Paths from live scrollback
								sectionCard(p, append([]core.Node{
									core.Text{Content: tr.ExtractedLinks, Style: core.Style{FontSize: 10.5, FontWeight: ui.Semibold, Color: p.TextFaint}},
								}, linkNodes...)),
							},
						}
					}),
				},
			},
		},
	}
}

func sectionCard(p theme.ChromePalette, children []core.Node) core.Node {
	return core.View{
		Style: core.Style{
			Padding:      core.Edges{Top: 2, Bottom: 12},
			Gap:          8,
			Borders:      core.Edges{Bottom: 1},
			BorderColors: core.EdgeColors{Bottom: p.Hairline},
		},
		Children: children,
	}
}

func metaRow(p theme.ChromePalette, label, val string, valColor core.Color) core.Node {
	return core.View{
		Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, JustifyContent: core.JustifySpaceBetween, Gap: 10, MinWidth: core.Pt(0)},
		Children: []core.Node{
			core.Text{Content: label, Style: core.Style{FontSize: 11, Color: p.TextFaint, FlexShrink: core.NoShrink}},
			core.Text{
				Content:  val,
				MaxLines: 1,
				Style: core.Style{
					FlexGrow:   1,
					FlexShrink: core.Shrink(1),
					MinWidth:   core.Pt(0),
					TextAlign:  core.TextAlignRight,
					FontSize:   11.5,
					FontFamily: ui.Mono,
					FontWeight: ui.Medium,
					Color:      valColor,
				},
			},
		},
	}
}

func inspectorBtn(p theme.ChromePalette, icon func() *core.SVG, label string, onPress func()) core.Node {
	return core.View{
		OnPress: func(core.PressEvent) {
			if onPress != nil {
				onPress()
			}
		},
		Style: core.Style{
			FlexGrow:       1,
			Direction:      core.Row,
			AlignItems:     core.AlignCenter,
			JustifyContent: core.JustifyCenter,
			Gap:            5,
			Height:         core.Pt(28),
			Padding:        core.Symmetric(0, 8),
			CornerRadius:   7,
			BorderCurve:    core.BorderCurveContinuous,
			Background:     p.ElevatedBG,
			BorderWidth:    1,
			BorderColor:    p.Border,
			Cursor:         core.CursorPointer,
			Transition:     motion.FastTransition,
			Hover:          &core.Style{Background: p.HoverBG},
			Active:         motion.PressScale(),
		},
		Children: []core.Node{
			ui.Icon(icon, 12, ui.Fixed(p.Accent)),
			core.Text{Content: label, MaxLines: 1, Style: core.Style{FontSize: 11, FontWeight: ui.Medium, Color: p.Text}},
		},
	}
}

func toggleRow(p theme.ChromePalette, icon func() *core.SVG, label string, on bool, testID string, onPress func()) core.Node {
	pillBG := p.InputBG
	pillBorder := p.Hairline
	dotCol := p.TextFaint
	if on {
		pillBG = theme.WithAlpha(p.StatusBlocked, 0.16)
		pillBorder = theme.WithAlpha(p.StatusBlocked, 0.36)
		dotCol = p.StatusBlocked
	}
	return core.View{
		TestID: testID,
		OnPress: func(core.PressEvent) {
			if onPress != nil {
				onPress()
			}
		},
		Style: core.Style{
			Direction:      core.Row,
			AlignItems:     core.AlignCenter,
			JustifyContent: core.JustifySpaceBetween,
			Padding:        core.Symmetric(6, 9),
			CornerRadius:   8,
			BorderCurve:    core.BorderCurveContinuous,
			Background:     pillBG,
			BorderWidth:    1,
			BorderColor:    pillBorder,
			Cursor:         core.CursorPointer,
			Transition:     motion.FastTransition,
			Active:         motion.PressScale(),
		},
		Children: []core.Node{
			core.View{
				Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 7},
				Children: []core.Node{
					ui.Icon(icon, 13, ui.Fixed(dotCol)),
					core.Text{Content: label, Style: core.Style{FontSize: 11.5, FontWeight: ui.Medium, Color: p.Text}},
				},
			},
			motion.PulseDot{Color: dotCol, Size: 7, Active: on},
		},
	}
}
