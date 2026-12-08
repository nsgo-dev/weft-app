package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRecipesSaveLoadDelete(t *testing.T) {
	dir := t.TempDir()
	all, err := LoadRecipes(dir)
	if err != nil {
		t.Fatalf("LoadRecipes: %v", err)
	}
	if len(all) < 3 {
		t.Fatalf("expected built-in starter recipes, got %d", len(all))
	}

	r := Recipe{
		Name:        "my-stack",
		Description: "Custom 2-pane setup",
		Windows: []RecipeWindow{
			{
				Label: "Main",
				Tree: &RecipeNode{
					Axis:   "horizontal",
					Ratio:  0.6,
					First:  &RecipeNode{Label: "Code"},
					Second: &RecipeNode{Label: "Logs"},
				},
			},
		},
	}
	if _, err := SaveRecipe(dir, r); err != nil {
		t.Fatalf("SaveRecipe: %v", err)
	}
	got, ok, err := GetRecipe(dir, "my-stack")
	if err != nil || !ok || got.Name != "my-stack" || got.BuiltIn {
		t.Fatalf("unexpected GetRecipe: ok=%v err=%v got=%+v", ok, err, got)
	}
	if err := DeleteRecipe(dir, "my-stack"); err != nil {
		t.Fatalf("DeleteRecipe: %v", err)
	}
	if _, ok, _ := GetRecipe(dir, "my-stack"); ok {
		t.Fatalf("expected deleted recipe to be absent")
	}
}

func TestImportGhosttyKittyAlacritty(t *testing.T) {
	dir := t.TempDir()

	gPath := filepath.Join(dir, "ghostty.conf")
	gBody := strings.Join([]string{
		"# Ghostty sample",
		"font-family = JetBrains Mono",
		"font-size = 15",
		"theme = dark:TokyoNight,light:Catppuccin Latte",
		"cursor-style = bar",
		"cursor-style-blink = false",
		"background-opacity = 0.88",
		"macos-option-as-alt = true",
		"scrollback-limit = 20971520",
	}, "\n")
	if err := os.WriteFile(gPath, []byte(gBody), 0o644); err != nil {
		t.Fatal(err)
	}
	imp, err := ImportExternalConfig("ghostty", gPath)
	if err != nil {
		t.Fatalf("ImportExternalConfig ghostty: %v", err)
	}
	if imp.Settings["font_family"] != "JetBrains Mono" || imp.Settings["dark_theme"] != "TokyoNight" || imp.Settings["light_theme"] != "Catppuccin Latte" {
		t.Fatalf("unexpected ghostty import: %+v", imp.Settings)
	}
	if imp.Settings["transparent"] != true || imp.Settings["option_as_meta"] != true || imp.Settings["scrollback_mb"] != 20 {
		t.Fatalf("unexpected ghostty flags: %+v", imp.Settings)
	}
	lua := imp.RenderLuaSnippet()
	if !strings.Contains(lua, `weft.setting("font_family", "JetBrains Mono")`) {
		t.Fatalf("unexpected Lua snippet:\n%s", lua)
	}

	kPath := filepath.Join(dir, "kitty.conf")
	if err := os.WriteFile(kPath, []byte("font_family Menlo\nfont_size 14\ncursor_shape beam\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	kImp, err := ImportExternalConfig("kitty", kPath)
	if err != nil || kImp.Settings["cursor_style"] != "bar" {
		t.Fatalf("unexpected kitty import: err=%v settings=%+v", err, kImp.Settings)
	}

	aPath := filepath.Join(dir, "alacritty.toml")
	if err := os.WriteFile(aPath, []byte("[font]\nsize = 16\n[window]\nopacity = 0.9\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	aImp, err := ImportExternalConfig("alacritty", aPath)
	if err != nil || aImp.Settings["transparent"] != true {
		t.Fatalf("unexpected alacritty import: err=%v settings=%+v", err, aImp.Settings)
	}
}
