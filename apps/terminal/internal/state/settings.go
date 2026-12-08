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

// DefaultSidebarWidth is the default docked desktop sidebar width in points.
const (
	DefaultSidebarWidth = 224.0
	MinSidebarWidth     = 180.0
	MaxSidebarWidth     = 380.0
)

// PersistedSettings is the JSON-serializable subset of user preferences saved across launches.
type PersistedSettings struct {
	ColorScheme   string    `json:"color_scheme"`
	LightTheme    string    `json:"light_theme"`
	DarkTheme     string    `json:"dark_theme"`
	TintWithTheme bool      `json:"tint_with_theme"`
	Language      i18n.Lang `json:"language"`

	PanePaddingX                float64 `json:"pane_padding_x"`
	PanePaddingY                float64 `json:"pane_padding_y"`
	FillPaddingWithProgramColor bool    `json:"fill_padding_with_program_color"`
	ActivePaneBorder            bool    `json:"active_pane_border"`
	InactivePaneDimming         bool    `json:"inactive_pane_dimming"`
	PaneHeaders                 string  `json:"pane_headers"`
	AutobalanceSplits           bool    `json:"autobalance_splits"`
	CompactToolbar              bool    `json:"compact_toolbar"`
	ShowStatusBar               bool    `json:"show_status_bar"`
	SidebarWidth                float64 `json:"sidebar_width"`

	FontFamily          string  `json:"font_family"`
	FontSize            float64 `json:"font_size"`
	CursorStyle         string  `json:"cursor_style"`
	CursorBlink         bool    `json:"cursor_blink"`
	MinimumContrast     float64 `json:"minimum_contrast"`
	OptionAsMeta        bool    `json:"option_as_meta"`
	AllowClipboardRead  bool    `json:"allow_clipboard_read"`
	AllowClipboardWrite bool    `json:"allow_clipboard_write"`
	NoLinkHighlight     bool    `json:"no_link_highlight"`
	ScrollbackMB        int     `json:"scrollback_mb"`

	ShowTabActivity         bool `json:"show_tab_activity"`
	ShowSystemNotifications bool `json:"show_system_notifications"`
	StatusWorking           bool `json:"status_working"`
	StatusBlocked           bool `json:"status_blocked"`
	StatusError             bool `json:"status_error"`
	StatusDone              bool `json:"status_done"`
}

// DefaultPersistedSettings returns the default persisted preferences snapshot.
func DefaultPersistedSettings() PersistedSettings {
	return DefaultSettings().ToPersisted(DefaultSidebarWidth)
}

// ToPersisted extracts user preferences suitable for persistent storage.
func (s Settings) ToPersisted(sidebarWidth float64) PersistedSettings {
	if sidebarWidth < MinSidebarWidth || sidebarWidth > MaxSidebarWidth {
		sidebarWidth = DefaultSidebarWidth
	}
	return PersistedSettings{
		ColorScheme:                 s.ColorScheme,
		LightTheme:                  s.LightTheme,
		DarkTheme:                   s.DarkTheme,
		TintWithTheme:               s.TintWithTheme,
		Language:                    s.Language,
		PanePaddingX:                s.PanePaddingX,
		PanePaddingY:                s.PanePaddingY,
		FillPaddingWithProgramColor: s.FillPaddingWithProgramColor,
		ActivePaneBorder:            s.ActivePaneBorder,
		InactivePaneDimming:         s.InactivePaneDimming,
		PaneHeaders:                 s.PaneHeaders,
		AutobalanceSplits:           s.AutobalanceSplits,
		CompactToolbar:              s.CompactToolbar,
		ShowStatusBar:               s.ShowStatusBar,
		SidebarWidth:                sidebarWidth,
		FontFamily:                  s.FontFamily,
		FontSize:                    s.FontSize,
		CursorStyle:                 s.CursorStyle,
		CursorBlink:                 s.CursorBlink,
		MinimumContrast:             s.MinimumContrast,
		OptionAsMeta:                s.OptionAsMeta,
		AllowClipboardRead:          s.AllowClipboardRead,
		AllowClipboardWrite:         s.AllowClipboardWrite,
		NoLinkHighlight:             s.NoLinkHighlight,
		ScrollbackMB:                s.ScrollbackMB,
		ShowTabActivity:             s.ShowTabActivity,
		ShowSystemNotifications:     s.ShowSystemNotifications,
		StatusWorking:               s.StatusWorking,
		StatusBlocked:               s.StatusBlocked,
		StatusError:                 s.StatusError,
		StatusDone:                  s.StatusDone,
	}
}

// ApplyPersisted merges a persisted preference snapshot over defaults with safe bounds.
func ApplyPersisted(p PersistedSettings) (Settings, float64) {
	st := DefaultSettings()
	if p.ColorScheme != "" {
		st.ColorScheme = p.ColorScheme
	}
	if p.LightTheme != "" {
		st.LightTheme = p.LightTheme
	}
	if p.DarkTheme != "" {
		st.DarkTheme = p.DarkTheme
	}
	st.TintWithTheme = p.TintWithTheme
	if p.Language != "" {
		st.Language = p.Language
	}
	if p.PanePaddingX >= 0 && p.PanePaddingX <= 32 {
		st.PanePaddingX = p.PanePaddingX
	}
	if p.PanePaddingY >= 0 && p.PanePaddingY <= 32 {
		st.PanePaddingY = p.PanePaddingY
	}
	st.FillPaddingWithProgramColor = p.FillPaddingWithProgramColor
	st.ActivePaneBorder = p.ActivePaneBorder
	st.InactivePaneDimming = p.InactivePaneDimming
	if p.PaneHeaders == "auto" || p.PaneHeaders == "always" || p.PaneHeaders == "never" {
		st.PaneHeaders = p.PaneHeaders
	}
	st.AutobalanceSplits = p.AutobalanceSplits
	st.CompactToolbar = p.CompactToolbar
	st.ShowStatusBar = p.ShowStatusBar
	st.FontFamily = p.FontFamily
	if p.FontSize >= 9 && p.FontSize <= 32 {
		st.FontSize = p.FontSize
	}
	if p.CursorStyle == "block" || p.CursorStyle == "bar" || p.CursorStyle == "underline" {
		st.CursorStyle = p.CursorStyle
	}
	st.CursorBlink = p.CursorBlink
	if p.MinimumContrast >= 0 && p.MinimumContrast <= 21 {
		st.MinimumContrast = p.MinimumContrast
	}
	st.OptionAsMeta = p.OptionAsMeta
	st.AllowClipboardRead = p.AllowClipboardRead
	st.AllowClipboardWrite = p.AllowClipboardWrite
	st.NoLinkHighlight = p.NoLinkHighlight
	if p.ScrollbackMB >= 1 && p.ScrollbackMB <= 256 {
		st.ScrollbackMB = p.ScrollbackMB
	}
	st.ShowTabActivity = p.ShowTabActivity
	st.ShowSystemNotifications = p.ShowSystemNotifications
	st.StatusWorking = p.StatusWorking
	st.StatusBlocked = p.StatusBlocked
	st.StatusError = p.StatusError
	st.StatusDone = p.StatusDone

	w := p.SidebarWidth
	if w < MinSidebarWidth || w > MaxSidebarWidth {
		w = DefaultSidebarWidth
	}
	return st, w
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
