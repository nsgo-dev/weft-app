package agent

import (
	"path/filepath"
	"strings"
)

// Kind identifies a supported AI coding agent.
type Kind string

const (
	KindUnknown  Kind = ""
	KindClaude   Kind = "claude"
	KindCodex    Kind = "codex"
	KindGemini   Kind = "gemini"
	KindOpenCode Kind = "opencode"
	KindAider    Kind = "aider"
	KindGoose    Kind = "goose"
	KindAmp      Kind = "amp"
	KindCursor   Kind = "cursor"
)

// Info describes a known AI coding agent's metadata and recognition signatures.
type Info struct {
	Kind          Kind     `json:"kind"`
	Name          string   `json:"name"`
	ShortName     string   `json:"short_name"`
	Commands      []string `json:"commands"`
	SupportsHooks bool     `json:"supports_hooks"`
}

var registry = []Info{
	{
		Kind:          KindClaude,
		Name:          "Claude Code",
		ShortName:     "Claude",
		Commands:      []string{"claude", "claude-code"},
		SupportsHooks: true,
	},
	{
		Kind:          KindCodex,
		Name:          "Codex",
		ShortName:     "Codex",
		Commands:      []string{"codex"},
		SupportsHooks: true,
	},
	{
		Kind:          KindGemini,
		Name:          "Gemini CLI",
		ShortName:     "Gemini",
		Commands:      []string{"gemini", "gemini-cli"},
		SupportsHooks: true,
	},
	{
		Kind:          KindOpenCode,
		Name:          "OpenCode",
		ShortName:     "OpenCode",
		Commands:      []string{"opencode"},
		SupportsHooks: false,
	},
	{
		Kind:          KindAider,
		Name:          "Aider",
		ShortName:     "Aider",
		Commands:      []string{"aider"},
		SupportsHooks: false,
	},
	{
		Kind:          KindGoose,
		Name:          "Goose",
		ShortName:     "Goose",
		Commands:      []string{"goose"},
		SupportsHooks: false,
	},
	{
		Kind:          KindAmp,
		Name:          "Amp",
		ShortName:     "Amp",
		Commands:      []string{"amp"},
		SupportsHooks: false,
	},
	{
		Kind:          KindCursor,
		Name:          "Cursor Agent",
		ShortName:     "Cursor",
		Commands:      []string{"cursor-agent"},
		SupportsHooks: false,
	},
}

// All returns metadata for all built-in coding agents.
func All() []Info {
	out := make([]Info, len(registry))
	copy(out, registry)
	return out
}

// Lookup finds an agent by Kind, command name, short name, or display name (case-insensitive).
func Lookup(idOrName string) (Info, bool) {
	key := strings.ToLower(strings.TrimSpace(idOrName))
	if key == "" {
		return Info{}, false
	}
	for _, info := range registry {
		if strings.EqualFold(string(info.Kind), key) ||
			strings.EqualFold(info.Name, key) ||
			strings.EqualFold(info.ShortName, key) {
			return info, true
		}
		for _, cmd := range info.Commands {
			if strings.EqualFold(cmd, key) {
				return info, true
			}
		}
	}
	return Info{}, false
}

// IdentifyFromCommand extracts a known coding agent from a shell command line
// (handling env assignments and launchers such as env, npx, bunx, uvx, pnpm dlx).
func IdentifyFromCommand(cmdline string) (Info, bool) {
	fields := strings.Fields(strings.TrimSpace(cmdline))
	if len(fields) == 0 {
		return Info{}, false
	}
	i := 0
	for i < len(fields) {
		tok := fields[i]
		// Skip leading VAR=val environment assignments.
		if strings.Contains(tok, "=") && !strings.HasPrefix(tok, "-") && !strings.HasPrefix(tok, "/") {
			i++
			continue
		}
		base := strings.ToLower(filepath.Base(tok))
		switch base {
		case "env", "sudo", "time", "nice", "nohup":
			i++
			for i < len(fields) && strings.HasPrefix(fields[i], "-") {
				i++
			}
			continue
		case "npx", "bunx", "uvx":
			i++
			for i < len(fields) && strings.HasPrefix(fields[i], "-") {
				i++
			}
			if i < len(fields) {
				pkg := normalizePackageToken(fields[i])
				if info, ok := matchPackageOrCmd(pkg); ok {
					return info, true
				}
			}
			return Info{}, false
		case "pnpm", "yarn":
			if i+1 < len(fields) && (fields[i+1] == "dlx" || fields[i+1] == "exec") {
				i += 2
				continue
			}
		}
		if info, ok := matchPackageOrCmd(base); ok {
			return info, true
		}
		return Info{}, false
	}
	return Info{}, false
}

func normalizePackageToken(tok string) string {
	tok = strings.ToLower(strings.TrimSpace(tok))
	// Strip @version suffix (keep leading @scope/).
	if idx := strings.LastIndex(tok, "@"); idx > 0 {
		tok = tok[:idx]
	}
	return tok
}

func matchPackageOrCmd(tok string) (Info, bool) {
	switch tok {
	case "@anthropic-ai/claude-code", "claude", "claude-code":
		return Lookup(string(KindClaude))
	case "@openai/codex", "codex":
		return Lookup(string(KindCodex))
	case "@google/gemini-cli", "gemini", "gemini-cli":
		return Lookup(string(KindGemini))
	case "opencode", "opencode-ai":
		return Lookup(string(KindOpenCode))
	case "aider", "aider-chat":
		return Lookup(string(KindAider))
	case "goose":
		return Lookup(string(KindGoose))
	case "@sourcegraph/amp", "amp":
		return Lookup(string(KindAmp))
	case "cursor-agent":
		return Lookup(string(KindCursor))
	}
	return Info{}, false
}

// IdentifyFromTitle detects an active coding agent from a terminal window title (OSC 0/2).
func IdentifyFromTitle(title string) (Info, bool) {
	t := strings.ToLower(strings.TrimSpace(title))
	if t == "" {
		return Info{}, false
	}
	// Strip common leading spinner/status runes emitted by Claude Code / Codex / Gemini.
	cleaned := strings.TrimSpace(strings.TrimLeftFunc(t, func(r rune) bool {
		return isSpinnerRune(r) || r == '✳' || r == '✦' || r == '●' || r == '○' || r == '·' || r == '-'
	}))
	switch {
	case strings.Contains(cleaned, "claude code") || cleaned == "claude" || strings.HasPrefix(cleaned, "claude "):
		return Lookup(string(KindClaude))
	case strings.Contains(cleaned, "openai codex") || cleaned == "codex" || strings.HasPrefix(cleaned, "codex "):
		return Lookup(string(KindCodex))
	case strings.Contains(cleaned, "gemini cli") || cleaned == "gemini" || strings.HasPrefix(cleaned, "gemini ") || strings.HasPrefix(t, "✦"):
		return Lookup(string(KindGemini))
	case strings.Contains(cleaned, "opencode") || cleaned == "opencode":
		return Lookup(string(KindOpenCode))
	case cleaned == "aider" || strings.HasPrefix(cleaned, "aider ") || strings.Contains(cleaned, "aider:"):
		return Lookup(string(KindAider))
	case cleaned == "goose" || strings.HasPrefix(cleaned, "goose "):
		return Lookup(string(KindGoose))
	case cleaned == "amp" || strings.HasPrefix(cleaned, "amp ") || strings.Contains(cleaned, "amp code"):
		return Lookup(string(KindAmp))
	case strings.Contains(cleaned, "cursor-agent") || strings.Contains(cleaned, "cursor agent"):
		return Lookup(string(KindCursor))
	}
	return Info{}, false
}

// IdentifyFromText detects an agent from distinctive startup banners or status footers.
func IdentifyFromText(text string) (Info, bool) {
	lower := strings.ToLower(text)
	switch {
	case strings.Contains(lower, "claude code") || strings.Contains(lower, "welcome to claude"):
		return Lookup(string(KindClaude))
	case strings.Contains(lower, "openai codex") || strings.Contains(lower, "codex cli"):
		return Lookup(string(KindCodex))
	case strings.Contains(lower, "gemini cli") || strings.Contains(lower, "google gemini"):
		return Lookup(string(KindGemini))
	case strings.Contains(lower, "opencode ") && strings.Contains(lower, "ctrl+"):
		return Lookup(string(KindOpenCode))
	case strings.Contains(lower, "aider v") || strings.Contains(lower, "aider.chat"):
		return Lookup(string(KindAider))
	case strings.Contains(lower, "starting goose") || strings.Contains(lower, "goose session"):
		return Lookup(string(KindGoose))
	}
	return Info{}, false
}

func isShellTitle(title string) bool {
	t := strings.ToLower(strings.TrimSpace(title))
	if t == "" {
		return false
	}
	base := filepath.Base(strings.Fields(t)[0])
	base = strings.TrimPrefix(base, "-")
	switch base {
	case "zsh", "bash", "fish", "sh", "dash", "ksh", "tcsh", "csh", "nu", "pwsh", "powershell", "cmd.exe":
		return true
	}
	return false
}

func isSpinnerRune(r rune) bool {
	// Braille spinner block U+2800..U+28FF plus Claude/Codex asterisk/star spinners.
	if r >= 0x2800 && r <= 0x28ff {
		return true
	}
	switch r {
	case '✢', '✶', '✻', '✽', '⠋', '⠙', '⠹', '⠸', '⠼', '⠴', '⠦', '⠧', '⠇', '⠏', '◐', '◓', '◑', '◒':
		return true
	}
	return false
}
