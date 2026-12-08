package agent

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// InstallOptions configures agent hook installation.
type InstallOptions struct {
	WeftBin string
	Path    string // Optional explicit config file path override (useful for tests).
	DryRun  bool
}

// InstallResult reports the outcome of installing or previewing hooks for one agent.
type InstallResult struct {
	Agent   Kind   `json:"agent"`
	Name    string `json:"name"`
	Path    string `json:"path"`
	Changed bool   `json:"changed"`
	DryRun  bool   `json:"dry_run"`
	Preview string `json:"preview,omitempty"`
	Note    string `json:"note,omitempty"`
}

// DefaultConfigPath returns the standard user config path for a hook-capable agent.
func DefaultConfigPath(kind Kind) (string, error) {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return "", fmt.Errorf("resolve home directory: %w", err)
	}
	switch kind {
	case KindClaude:
		return filepath.Join(home, ".claude", "settings.json"), nil
	case KindCodex:
		return filepath.Join(home, ".codex", "config.toml"), nil
	case KindGemini:
		return filepath.Join(home, ".gemini", "settings.json"), nil
	default:
		return "", fmt.Errorf("agent %q does not support hook config files (uses zero-config live detection)", kind)
	}
}

// RenderHookConfig returns a ready-to-paste hook configuration snippet for kind.
func RenderHookConfig(kind Kind, weftBin string) (string, error) {
	if strings.TrimSpace(weftBin) == "" {
		weftBin = "weft"
	}
	switch kind {
	case KindClaude:
		doc := map[string]any{"hooks": claudeHookSpec(weftBin)}
		raw, err := json.MarshalIndent(doc, "", "  ")
		return string(raw) + "\n", err
	case KindGemini:
		doc := map[string]any{"hooks": geminiHookSpec(weftBin)}
		raw, err := json.MarshalIndent(doc, "", "  ")
		return string(raw) + "\n", err
	case KindCodex:
		return fmt.Sprintf("# Add to ~/.codex/config.toml\nnotify = [%q, \"status\", \"done\", \"--agent\", \"codex\"]\n", weftBin), nil
	default:
		return "", fmt.Errorf("agent %q has no static hook template (detected automatically from terminal output)", kind)
	}
}

// InstallHooks idempotently merges Weft status hooks into the agent's config file.
func InstallHooks(kind Kind, opts InstallOptions) (InstallResult, error) {
	info, ok := Lookup(string(kind))
	if !ok {
		return InstallResult{}, fmt.Errorf("unknown agent %q", kind)
	}
	if !info.SupportsHooks {
		return InstallResult{
			Agent: info.Kind,
			Name:  info.Name,
			Note:  "Zero-config live detection is built in; no hook file needed.",
		}, nil
	}
	weftBin := strings.TrimSpace(opts.WeftBin)
	if weftBin == "" {
		weftBin = "weft"
	}
	cfgPath := strings.TrimSpace(opts.Path)
	if cfgPath == "" {
		var err error
		cfgPath, err = DefaultConfigPath(info.Kind)
		if err != nil {
			return InstallResult{}, err
		}
	}

	switch info.Kind {
	case KindClaude:
		return installJSONHooks(info, cfgPath, claudeHookSpec(weftBin), opts.DryRun)
	case KindGemini:
		return installJSONHooks(info, cfgPath, geminiHookSpec(weftBin), opts.DryRun)
	case KindCodex:
		return installCodexTOMLHook(info, cfgPath, weftBin, opts.DryRun)
	default:
		return InstallResult{}, fmt.Errorf("hook installation unsupported for %q", info.Kind)
	}
}

func claudeHookSpec(weftBin string) map[string][]any {
	entry := func(cmd string) any {
		return map[string]any{
			"hooks": []any{
				map[string]any{
					"type":    "command",
					"command": cmd,
				},
			},
		}
	}
	return map[string][]any{
		"UserPromptSubmit": {entry(weftBin + " status working --agent claude")},
		"PreToolUse":       {entry(weftBin + " status working --agent claude")},
		"Notification":     {entry(weftBin + " status blocked --agent claude \"Approval needed\"")},
		"Stop":             {entry(weftBin + " status done --agent claude")},
	}
}

func geminiHookSpec(weftBin string) map[string][]any {
	entry := func(cmd string) any {
		return map[string]any{
			"hooks": []any{
				map[string]any{
					"type":    "command",
					"command": cmd,
				},
			},
		}
	}
	return map[string][]any{
		"BeforeTool":   {entry(weftBin + " status working --agent gemini")},
		"Notification": {entry(weftBin + " status blocked --agent gemini \"Approval needed\"")},
		"AfterAgent":   {entry(weftBin + " status done --agent gemini")},
	}
}

func installJSONHooks(info Info, cfgPath string, desired map[string][]any, dryRun bool) (InstallResult, error) {
	doc := map[string]any{}
	if existing, err := os.ReadFile(cfgPath); err == nil && len(strings.TrimSpace(string(existing))) > 0 {
		if err := json.Unmarshal(existing, &doc); err != nil {
			return InstallResult{}, fmt.Errorf("parse existing %s: %w", cfgPath, err)
		}
	} else if err != nil && !os.IsNotExist(err) {
		return InstallResult{}, err
	}

	hooksMap, ok := doc["hooks"].(map[string]any)
	if !ok || hooksMap == nil {
		hooksMap = map[string]any{}
		doc["hooks"] = hooksMap
	}

	changed := false
	for eventName, desiredEntries := range desired {
		existingList, _ := hooksMap[eventName].([]any)
		for _, want := range desiredEntries {
			wantCmd := extractHookCommand(want)
			if wantCmd == "" || hasHookCommand(existingList, wantCmd) {
				continue
			}
			existingList = append(existingList, want)
			changed = true
		}
		hooksMap[eventName] = existingList
	}

	encoded, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return InstallResult{}, err
	}
	encoded = append(encoded, '\n')

	res := InstallResult{
		Agent:   info.Kind,
		Name:    info.Name,
		Path:    cfgPath,
		Changed: changed,
		DryRun:  dryRun,
		Preview: string(encoded),
	}
	if !changed || dryRun {
		return res, nil
	}
	if err := os.MkdirAll(filepath.Dir(cfgPath), 0o755); err != nil {
		return InstallResult{}, err
	}
	if err := os.WriteFile(cfgPath, encoded, 0o644); err != nil {
		return InstallResult{}, err
	}
	return res, nil
}

func extractHookCommand(entry any) string {
	m, ok := entry.(map[string]any)
	if !ok {
		return ""
	}
	inner, ok := m["hooks"].([]any)
	if !ok || len(inner) == 0 {
		return ""
	}
	first, ok := inner[0].(map[string]any)
	if !ok {
		return ""
	}
	cmd, _ := first["command"].(string)
	return strings.TrimSpace(cmd)
}

func hasHookCommand(list []any, targetCmd string) bool {
	for _, item := range list {
		if extractHookCommand(item) == targetCmd {
			return true
		}
	}
	return false
}

func installCodexTOMLHook(info Info, cfgPath, weftBin string, dryRun bool) (InstallResult, error) {
	line := fmt.Sprintf("notify = [%q, \"status\", \"done\", \"--agent\", \"codex\"]", weftBin)
	var existing string
	if raw, err := os.ReadFile(cfgPath); err == nil {
		existing = string(raw)
	} else if !os.IsNotExist(err) {
		return InstallResult{}, err
	}

	// Idempotent check: already contains a weft status notify hook.
	for _, l := range strings.Split(existing, "\n") {
		trim := strings.TrimSpace(l)
		if strings.HasPrefix(trim, "notify") && strings.Contains(trim, "status") && strings.Contains(trim, "codex") {
			return InstallResult{
				Agent:   info.Kind,
				Name:    info.Name,
				Path:    cfgPath,
				Changed: false,
				DryRun:  dryRun,
				Preview: existing,
				Note:    "Weft notify hook already present.",
			}, nil
		}
		if strings.HasPrefix(trim, "notify") && strings.Contains(trim, "=") {
			return InstallResult{
				Agent:   info.Kind,
				Name:    info.Name,
				Path:    cfgPath,
				Changed: false,
				DryRun:  dryRun,
				Preview: line + "\n",
				Note:    "Existing custom Codex notify hook found; preserved without overwriting.",
			}, nil
		}
	}

	var next strings.Builder
	if existing != "" {
		next.WriteString(existing)
		if !strings.HasSuffix(existing, "\n") {
			next.WriteByte('\n')
		}
		next.WriteByte('\n')
	}
	next.WriteString("# Weft agent status hook\n")
	next.WriteString(line)
	next.WriteByte('\n')

	res := InstallResult{
		Agent:   info.Kind,
		Name:    info.Name,
		Path:    cfgPath,
		Changed: true,
		DryRun:  dryRun,
		Preview: next.String(),
	}
	if dryRun {
		return res, nil
	}
	if err := os.MkdirAll(filepath.Dir(cfgPath), 0o755); err != nil {
		return InstallResult{}, err
	}
	if err := os.WriteFile(cfgPath, []byte(next.String()), 0o644); err != nil {
		return InstallResult{}, err
	}
	return res, nil
}
