package theme

import (
	"github.com/nsgo-dev/nsgo/base/terminal"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/ui"
	"github.com/nsgo-dev/terminal-app/pkg/protocol"
)

// ChromePalette defines theme-tinted Weft UI surfaces and semantic colors.
type ChromePalette struct {
	Dark bool

	TermTheme   *terminal.Theme
	TermBG      core.Color
	TermFG      core.Color
	WindowBG    core.Color
	SidebarBG   core.Color
	ToolbarBG   core.Color
	SurfaceBG   core.Color
	ElevatedBG  core.Color
	InputBG     core.Color
	HoverBG     core.Color
	ActiveBG    core.Color
	Border      core.Color
	Hairline    core.Color
	Text        core.Color
	TextMuted   core.Color
	TextFaint   core.Color
	Accent      core.Color
	AccentSoft  core.Color
	OnAccent    core.Color
	PaneBorder  core.Color
	ModalScrim  core.Color

	StatusWorking core.Color
	StatusBlocked core.Color
	StatusError   core.Color
	StatusDone    core.Color
	StatusIdle    core.Color
}

// ResolveTerminalTheme loads a Ghostty theme by name, falling back to dark/light default.
func ResolveTerminalTheme(name string, dark bool) *terminal.Theme {
	if name != "" {
		if th, err := terminal.GhosttyTheme(name); err == nil && th != nil {
			return th
		}
	}
	if dark {
		if th, err := terminal.GhosttyTheme("Catppuccin Mocha"); err == nil && th != nil {
			return th
		}
		return terminal.DarkTheme()
	}
	if th, err := terminal.GhosttyTheme("GitHub Light Default"); err == nil && th != nil {
		return th
	}
	return terminal.LightTheme()
}

// Compute derives harmonious Weft chrome surfaces from the active Ghostty theme and NSGo palette.
func Compute(cx *core.Scope, dark bool, themeName string, tintWithTheme bool) ChromePalette {
	th := ResolveTerminalTheme(themeName, dark)
	bg := th.Background
	fg := th.Foreground
	if bg == 0 {
		if dark {
			bg = core.RGB(0x1e1e2e)
		} else {
			bg = core.RGB(0xffffff)
		}
	}
	if fg == 0 {
		if dark {
			fg = core.RGB(0xcdd6f4)
		} else {
			fg = core.RGB(0x24292f)
		}
	}

	// Pick vibrant accent from theme palette blue/cyan (index 4 or 12) when tinting.
	accent := core.RGB(0x89b4fa)
	if !dark {
		accent = core.RGB(0x0969da)
	}
	if cx != nil && !tintWithTheme {
		accent = cx.Palette().Accent
	} else if th.Palette[4] != 0 {
		if dark && th.Palette[12] != 0 {
			accent = th.Palette[12]
		} else {
			accent = th.Palette[4]
		}
	}

	statusWorking := core.RGB(0x38bdf8) // cyan-blue
	statusBlocked := core.RGB(0xf59e0b) // amber
	statusError := core.RGB(0xf43f5e)   // rose
	statusDone := core.RGB(0x10b981)    // emerald
	statusIdle := core.RGB(0x71717a)    // muted zinc
	if !dark {
		statusWorking = core.RGB(0x0284c7)
		statusBlocked = core.RGB(0xd97706)
		statusError = core.RGB(0xe11d48)
		statusDone = core.RGB(0x059669)
		statusIdle = core.RGB(0x94a3b8)
	}

	if !tintWithTheme && cx != nil {
		p := ui.ColorsOf(cx).Now()
		return ChromePalette{
			Dark:          dark,
			TermTheme:     th,
			TermBG:        bg,
			TermFG:        fg,
			WindowBG:      p.Background,
			SidebarBG:     p.Surface,
			ToolbarBG:     p.Surface,
			SurfaceBG:     p.Surface,
			ElevatedBG:    p.Raised,
			InputBG:       p.Field,
			HoverBG:       p.Hover,
			ActiveBG:      withAlpha(p.Accent, 0.16),
			Border:        p.Border,
			Hairline:      p.Line,
			Text:          p.Text,
			TextMuted:     p.Muted,
			TextFaint:     p.Faint,
			Accent:        p.Accent,
			AccentSoft:    withAlpha(p.Accent, 0.18),
			OnAccent:      p.OnAccent,
			PaneBorder:    p.Accent,
			ModalScrim:    core.RGBA(0x000000, 0.48),
			StatusWorking: statusWorking,
			StatusBlocked: statusBlocked,
			StatusError:   statusError,
			StatusDone:    statusDone,
			StatusIdle:    statusIdle,
		}
	}

	if dark {
		black := core.RGB(0x000000)
		white := core.RGB(0xffffff)
		sidebarBG := ui.Mix(bg, black, 0.24)
		toolbarBG := ui.Mix(bg, black, 0.16)
		surfaceBG := ui.Mix(bg, white, 0.04)
		elevatedBG := ui.Mix(bg, white, 0.08)
		inputBG := ui.Mix(bg, black, 0.30)
		hoverBG := ui.Mix(bg, white, 0.09)
		border := ui.Mix(bg, fg, 0.16)
		hairline := ui.Mix(bg, fg, 0.10)
		return ChromePalette{
			Dark:          true,
			TermTheme:     th,
			TermBG:        bg,
			TermFG:        fg,
			WindowBG:      bg,
			SidebarBG:     sidebarBG,
			ToolbarBG:     toolbarBG,
			SurfaceBG:     surfaceBG,
			ElevatedBG:    elevatedBG,
			InputBG:       inputBG,
			HoverBG:       hoverBG,
			ActiveBG:      withAlpha(accent, 0.18),
			Border:        border,
			Hairline:      hairline,
			Text:          fg,
			TextMuted:     ui.Mix(fg, bg, 0.36),
			TextFaint:     ui.Mix(fg, bg, 0.56),
			Accent:        accent,
			AccentSoft:    withAlpha(accent, 0.20),
			OnAccent:      core.RGB(0x0b0f19),
			PaneBorder:    accent,
			ModalScrim:    core.RGBA(0x05070c, 0.56),
			StatusWorking: statusWorking,
			StatusBlocked: statusBlocked,
			StatusError:   statusError,
			StatusDone:    statusDone,
			StatusIdle:    statusIdle,
		}
	}

	black := core.RGB(0x000000)
	white := core.RGB(0xffffff)
	sidebarBG := ui.Mix(bg, black, 0.04)
	toolbarBG := ui.Mix(bg, black, 0.025)
	surfaceBG := ui.Mix(bg, white, 0.60)
	elevatedBG := white
	inputBG := ui.Mix(bg, black, 0.05)
	hoverBG := ui.Mix(bg, black, 0.06)
	border := ui.Mix(bg, black, 0.14)
	hairline := ui.Mix(bg, black, 0.08)
	return ChromePalette{
		Dark:          false,
		TermTheme:     th,
		TermBG:        bg,
		TermFG:        fg,
		WindowBG:      bg,
		SidebarBG:     sidebarBG,
		ToolbarBG:     toolbarBG,
		SurfaceBG:     surfaceBG,
		ElevatedBG:    elevatedBG,
		InputBG:       inputBG,
		HoverBG:       hoverBG,
		ActiveBG:      withAlpha(accent, 0.13),
		Border:        border,
		Hairline:      hairline,
		Text:          fg,
		TextMuted:     ui.Mix(fg, bg, 0.42),
		TextFaint:     ui.Mix(fg, bg, 0.62),
		Accent:        accent,
		AccentSoft:    withAlpha(accent, 0.14),
		OnAccent:      white,
		PaneBorder:    accent,
		ModalScrim:    core.RGBA(0x0f172a, 0.32),
		StatusWorking: statusWorking,
		StatusBlocked: statusBlocked,
		StatusError:   statusError,
		StatusDone:    statusDone,
		StatusIdle:    statusIdle,
	}
}

// StatusColor maps an OSC 7501 ProgramStatus state string to a semantic color.
func (p ChromePalette) StatusColor(state string) core.Color {
	switch state {
	case protocol.ProgramStateWorking:
		return p.StatusWorking
	case protocol.ProgramStateBlocked:
		return p.StatusBlocked
	case protocol.ProgramStateError:
		return p.StatusError
	case protocol.ProgramStateDone:
		return p.StatusDone
	default:
		return p.StatusIdle
	}
}

// WithAlpha returns c with the specified alpha in [0, 1].
func WithAlpha(c core.Color, a float32) core.Color {
	return withAlpha(c, a)
}

func withAlpha(c core.Color, a float32) core.Color {
	rgb := uint32(c >> 8)
	return core.RGBA(rgb, a)
}
