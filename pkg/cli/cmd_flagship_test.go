package cli

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCLIRecipeImportDoctorAndServerInstallDryRun(t *testing.T) {
	dir := t.TempDir()
	ghosttyCfg := filepath.Join(dir, "ghostty")
	if err := os.WriteFile(ghosttyCfg, []byte("font-family = JetBrains Mono\nfont-size = 15\ntheme = TokyoNight\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	t.Setenv("HOME", dir)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(dir, ".config"))
	t.Setenv("WEFT_SOCKET", filepath.Join(dir, "nonexistent.sock"))

	run := func(args ...string) (string, int) {
		var out, errBuf bytes.Buffer
		app := &App{Stdout: &out, Stderr: &errBuf}
		code := app.Run(context.Background(), args)
		return out.String() + errBuf.String(), code
	}

	// import ghostty
	out, code := run("import", "ghostty", "--path", ghosttyCfg)
	if code != 0 || !strings.Contains(out, `weft.setting("font_family", "JetBrains Mono")`) {
		t.Fatalf("import ghostty failed (code=%d): %s", code, out)
	}

	// recipe list includes built-in starter recipes
	out, code = run("recipe", "list")
	if code != 0 || !strings.Contains(out, "agent-dev") || !strings.Contains(out, "web-preview") {
		t.Fatalf("recipe list failed (code=%d): %s", code, out)
	}

	// config doctor runs cleanly even when server is stopped
	out, code = run("config", "doctor")
	if code != 0 || !strings.Contains(out, "Shell integration:") || !strings.Contains(out, "Agent hooks:") {
		t.Fatalf("config doctor failed (code=%d): %s", code, out)
	}

	// server install --dry-run
	out, code = run("server", "install", "--dry-run", "ssh://dev@buildbox")
	if code != 0 || !strings.Contains(out, "ssh://dev@buildbox") {
		t.Fatalf("server install --dry-run failed (code=%d): %s", code, out)
	}
}
