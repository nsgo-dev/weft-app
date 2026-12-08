package state

import (
	"github.com/nsgo-dev/nsgo/base/terminal"
	"github.com/nsgo-dev/weft-app/apps/terminal/internal/i18n"
	"github.com/nsgo-dev/weft-app/pkg/config"
)

// Settings holds the complete Weft Terminal configuration model.
type Settings struct {
	// Appearance
	ColorScheme   string // "system", "dark", "light"
	LightTheme    string // Ghostty theme name
	DarkTheme     string // Ghostty theme name
	TintWithTheme bool
	Language      i18n.Lang

	// Interface
	PanePaddingX                float64
	PanePaddingY                float64
	FillPaddingWithProgramColor bool
	ActivePaneBorder            bool
	InactivePaneDimming         bool
	PaneHeaders                 string // "auto", "always", "never"
	AutobalanceSplits           bool
	CompactToolbar              bool
	ShowStatusBar               bool

	// Terminal
	FontFamily          string
	FontSize            float64
	CursorStyle         string // "block", "bar", "underline"
	CursorBlink         bool
	MinimumContrast     float64
	OptionAsMeta        bool
	AllowClipboardRead  bool
	AllowClipboardWrite bool
	NoLinkHighlight     bool
	ScrollbackMB        int

	// Notifications & Activity
	ShowTabActivity         bool
	ShowSystemNotifications bool
	StatusWorking           bool
	StatusBlocked           bool
	StatusError             bool
	StatusDone              bool

	// Config metadata (live from pkg/config.Manager)
	ConfigPath       string
	ConfigGeneration uint64
	ConfigHash       string
	KeyBindings      []config.Binding
}

// DefaultSettings returns Weft's default settings.
func DefaultSettings() Settings {
	return Settings{
		ColorScheme:   "dark",
		LightTheme:    "GitHub Light Default",
		DarkTheme:     "GitHub Dark Default",
		TintWithTheme: true,
		Language:      i18n.LangAuto,

		PanePaddingX:                16,
		PanePaddingY:                14,
		FillPaddingWithProgramColor: false,
		ActivePaneBorder:            true,
		InactivePaneDimming:         true,
		PaneHeaders:                 "auto",
		AutobalanceSplits:           false,
		CompactToolbar:              false,
		ShowStatusBar:               false,

		FontFamily:          "",
		FontSize:            13,
		CursorStyle:         "bar",
		CursorBlink:         true,
		MinimumContrast:     0,
		OptionAsMeta:        true,
		AllowClipboardRead:  false,
		AllowClipboardWrite: true,
		NoLinkHighlight:     false,
		ScrollbackMB:        10,

		ShowTabActivity:         true,
		ShowSystemNotifications: true,
		StatusWorking:           true,
		StatusBlocked:           true,
		StatusError:             true,
		StatusDone:              true,
	}
}

// TerminalCursorStyle converts Settings.CursorStyle to base/terminal.CursorStyle.
func (s Settings) TerminalCursorStyle() terminal.CursorStyle {
	switch s.CursorStyle {
	case "bar":
		return terminal.CursorBar
	case "underline":
		return terminal.CursorUnderline
	default:
		return terminal.CursorBlock
	}
}

// PopularThemes lists curated Ghostty themes shown first in the Themes picker & Palette.
var PopularThemes = []string{
	"GitHub Dark Default",
	"TokyoNight",
	"TokyoNight Storm",
	"Catppuccin Mocha",
	"Catppuccin Macchiato",
	"Catppuccin Frappe",
	"Catppuccin Latte",
	"Dracula",
	"Nord",
	"Rose Pine",
	"Rose Pine Dawn",
	"Gruvbox Dark",
	"Gruvbox Light",
	"One Half Dark",
	"Solarized Dark Higher Contrast",
	"GitHub Light Default",
}
