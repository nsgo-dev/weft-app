package state

import (
	"testing"

	"github.com/nsgo-dev/weft-app/apps/terminal/internal/i18n"
)

func TestPersistedSettingsRoundTrip(t *testing.T) {
	st := DefaultSettings()
	st.ColorScheme = "light"
	st.DarkTheme = "TokyoNight"
	st.LightTheme = "Catppuccin Latte"
	st.TintWithTheme = false
	st.Language = i18n.LangZH
	st.FontFamily = "JetBrains Mono"
	st.FontSize = 16
	st.CursorStyle = "underline"
	st.CursorBlink = false
	st.ShowStatusBar = true
	st.ScrollbackMB = 32

	persisted := st.ToPersisted(280)
	got, gotW := ApplyPersisted(persisted)

	if got.ColorScheme != "light" || got.DarkTheme != "TokyoNight" || got.LightTheme != "Catppuccin Latte" {
		t.Fatalf("theme/scheme mismatch: %+v", got)
	}
	if got.TintWithTheme || got.Language != i18n.LangZH || got.FontSize != 16 || got.CursorStyle != "underline" || !got.ShowStatusBar || got.ScrollbackMB != 32 {
		t.Fatalf("settings round-trip mismatch: %+v", got)
	}
	if gotW != 280 {
		t.Fatalf("sidebar width = %.1f, want 280", gotW)
	}

	// Out-of-bounds or zero persisted fields fall back cleanly to safe defaults.
	safe, safeW := ApplyPersisted(PersistedSettings{FontSize: 2, ScrollbackMB: 0, SidebarWidth: 999})
	if safe.FontSize != 13 || safe.ScrollbackMB != 10 || safeW != DefaultSidebarWidth {
		t.Fatalf("expected safe defaults, got font=%.1f sb=%d w=%.1f", safe.FontSize, safe.ScrollbackMB, safeW)
	}
}
