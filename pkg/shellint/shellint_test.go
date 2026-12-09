package shellint

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestInjectZshBashFishAndOptOut(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX shell integration test")
	}

	// Zsh injects ZDOTDIR and preserves original ZDOTDIR.
	cmd, env := Inject([]string{"/bin/zsh"}, []string{"ZDOTDIR=/custom/zsh"})
	if len(cmd) != 1 || cmd[0] != "/bin/zsh" {
		t.Fatalf("expected zsh command unchanged, got %v", cmd)
	}
	zdot, ok := lookupEnv(env, "ZDOTDIR")
	if !ok || !strings.HasSuffix(zdot, filepath.Join("zsh")) {
		t.Fatalf("expected ZDOTDIR injected, got %q", zdot)
	}
	if orig, _ := lookupEnv(env, "WEFT_ORIG_ZDOTDIR"); orig != "/custom/zsh" {
		t.Fatalf("expected WEFT_ORIG_ZDOTDIR preserved, got %q", orig)
	}
	if _, err := os.Stat(filepath.Join(zdot, ".zshrc")); err != nil {
		t.Fatalf("expected .zshrc materialized: %v", err)
	}
	zshrcRaw, err := os.ReadFile(filepath.Join(zdot, ".zshrc"))
	if err != nil || !strings.Contains(string(zshrcRaw), "7502;pid=") {
		t.Fatalf("expected OSC 7502 shell PID report in .zshrc, err=%v", err)
	}

	// Bash injects --rcfile without touching non-interactive commands.
	bCmd, _ := Inject([]string{"/bin/bash"}, nil)
	if len(bCmd) != 4 || bCmd[1] != "--rcfile" || bCmd[3] != "-i" {
		t.Fatalf("expected bash --rcfile -i, got %v", bCmd)
	}
	nonInteractive, _ := Inject([]string{"/bin/bash", "-c", "echo hi"}, nil)
	if len(nonInteractive) != 3 {
		t.Fatalf("non-interactive command should not be modified: %v", nonInteractive)
	}

	// Fish prepends XDG_DATA_DIRS.
	_, fEnv := Inject([]string{"/opt/homebrew/bin/fish"}, []string{"XDG_DATA_DIRS=/usr/share"})
	xdg, _ := lookupEnv(fEnv, "XDG_DATA_DIRS")
	if !strings.Contains(xdg, "fish-data") {
		t.Fatalf("expected fish-data in XDG_DATA_DIRS, got %q", xdg)
	}

	// Opt-out via WEFT_SHELL_INTEGRATION=0.
	rawCmd, rawEnv := Inject([]string{"/bin/zsh"}, []string{"WEFT_SHELL_INTEGRATION=0"})
	if len(rawCmd) != 1 {
		t.Fatalf("unexpected cmd: %v", rawCmd)
	}
	if got, _ := lookupEnv(rawEnv, "WEFT_HAS_ORIG_ZDOTDIR"); got != "" {
		t.Fatalf("expected no injection when opted out, got env %v", rawEnv)
	}
}
