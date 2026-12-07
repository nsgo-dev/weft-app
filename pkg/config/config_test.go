package config

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestKeyNormalizationAndParsing(t *testing.T) {
	tests := []struct {
		name      string
		spec      string
		apple     bool
		wantMode  string
		wantChord []string
		wantCanon string
		wantDisp  string
	}{
		{
			name:      "tmux split right with >",
			spec:      `ctrl+a>shift+\`,
			apple:     true,
			wantChord: []string{"ctrl+a", `shift+\`},
			wantCanon: `ctrl+a shift+\`,
			wantDisp:  `ctrl+a shift+\`,
		},
		{
			name:      "tmux split right with pipe alias",
			spec:      `ctrl+a>|`,
			apple:     true,
			wantChord: []string{"ctrl+a", `shift+\`},
			wantCanon: `ctrl+a shift+\`,
			wantDisp:  `ctrl+a shift+\`,
		},
		{
			name:      "tmux split right with space separator",
			spec:      `ctrl+a shift+\`,
			apple:     true,
			wantChord: []string{"ctrl+a", `shift+\`},
			wantCanon: `ctrl+a shift+\`,
			wantDisp:  `ctrl+a shift+\`,
		},
		{
			name:      "spaced modifiers and >",
			spec:      `Control + A > Shift + \`,
			apple:     true,
			wantChord: []string{"ctrl+a", `shift+\`},
			wantCanon: `ctrl+a shift+\`,
			wantDisp:  `ctrl+a shift+\`,
		},
		{
			name:      "canonical modifier ordering",
			spec:      `command+shift+option+control+z`,
			apple:     true,
			wantChord: []string{"ctrl+alt+shift+cmd+z"},
			wantCanon: "ctrl+alt+shift+cmd+z",
			wantDisp:  "ctrl+alt+shift+cmd+z",
		},
		{
			name:      "shift cmd z display",
			spec:      `cmd+shift+z`,
			apple:     true,
			wantChord: []string{"shift+cmd+z"},
			wantCanon: "shift+cmd+z",
			wantDisp:  "shift+cmd+z",
		},
		{
			name:      "mod resolves to cmd on apple",
			spec:      `mod+t`,
			apple:     true,
			wantChord: []string{"cmd+t"},
			wantCanon: "cmd+t",
			wantDisp:  "cmd+t",
		},
		{
			name:      "mod resolves to ctrl on non-apple",
			spec:      `mod+t`,
			apple:     false,
			wantChord: []string{"ctrl+t"},
			wantCanon: "ctrl+t",
			wantDisp:  "ctrl+t",
		},
		{
			name:      "meta and super aliases",
			spec:      `super+k`,
			apple:     false,
			wantChord: []string{"cmd+k"},
			wantCanon: "cmd+k",
			wantDisp:  "cmd+k",
		},
		{
			name:      "opt and meta aliases",
			spec:      `meta+opt+bs`,
			apple:     true,
			wantChord: []string{"alt+cmd+backspace"},
			wantCanon: "alt+cmd+backspace",
			wantDisp:  "alt+cmd+backspace",
		},
		{
			name:      "mode prefix repeat/esc",
			spec:      `repeat/esc`,
			apple:     true,
			wantMode:  "repeat",
			wantChord: []string{"escape"},
			wantCanon: "repeat/escape",
			wantDisp:  "repeat/esc",
		},
		{
			name:      "mode prefix repeat/escape matches display repeat/esc",
			spec:      `repeat/escape`,
			apple:     true,
			wantMode:  "repeat",
			wantChord: []string{"escape"},
			wantCanon: "repeat/escape",
			wantDisp:  "repeat/esc",
		},
		{
			name:      "mode prefix repeat/return",
			spec:      `repeat/return`,
			apple:     true,
			wantMode:  "repeat",
			wantChord: []string{"enter"},
			wantCanon: "repeat/enter",
			wantDisp:  "repeat/enter",
		},
		{
			name:      "mode prefix repeat/shift+h",
			spec:      `repeat/shift+h`,
			apple:     true,
			wantMode:  "repeat",
			wantChord: []string{"shift+h"},
			wantCanon: "repeat/shift+h",
			wantDisp:  "repeat/shift+h",
		},
		{
			name:      "del and spc aliases",
			spec:      `ctrl+spc>del`,
			apple:     true,
			wantChord: []string{"ctrl+space", "delete"},
			wantCanon: "ctrl+space delete",
			wantDisp:  "ctrl+space delete",
		},
		{
			name:      "slash key without mode",
			spec:      `cmd+/`,
			apple:     true,
			wantChord: []string{"cmd+/"},
			wantCanon: "cmd+/",
			wantDisp:  "cmd+/",
		},
		{
			name:      "slash key inside mode",
			spec:      `repeat//`,
			apple:     true,
			wantMode:  "repeat",
			wantChord: []string{"/"},
			wantCanon: "repeat//",
			wantDisp:  "repeat//",
		},
		{
			name:      "plus key with modifier",
			spec:      `cmd++`,
			apple:     true,
			wantChord: []string{"cmd++"},
			wantCanon: "cmd++",
			wantDisp:  "cmd++",
		},
		{
			name:      "greater-than key after modifier",
			spec:      `cmd+>`,
			apple:     true,
			wantChord: []string{"shift+cmd+."},
			wantCanon: "shift+cmd+.",
			wantDisp:  "shift+cmd+.",
		},
		{
			name:      "chord ending in greater-than key",
			spec:      `ctrl+a>>`,
			apple:     true,
			wantChord: []string{"ctrl+a", "shift+."},
			wantCanon: "ctrl+a shift+.",
			wantDisp:  "ctrl+a shift+.",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ks, err := ParseKeySpecWith(tc.spec, tc.apple)
			if err != nil {
				t.Fatalf("ParseKeySpecWith(%q) unexpected error: %v", tc.spec, err)
			}
			if ks.Mode != tc.wantMode {
				t.Errorf("Mode = %q, want %q", ks.Mode, tc.wantMode)
			}
			if !reflect.DeepEqual(ks.Strokes, tc.wantChord) {
				t.Errorf("Strokes = %#v, want %#v", ks.Strokes, tc.wantChord)
			}
			if ks.Canonical() != tc.wantCanon {
				t.Errorf("Canonical() = %q, want %q", ks.Canonical(), tc.wantCanon)
			}
			if ks.Display() != tc.wantDisp {
				t.Errorf("Display() = %q, want %q", ks.Display(), tc.wantDisp)
			}
		})
	}
}

func TestInvalidKeySpecs(t *testing.T) {
	bad := []string{
		"",
		"   ",
		"ctrl+",
		"ctrl",
		"ctrl+a>",
		"ctrl+a > ",
		">ctrl+a",
		"bogus+a",
		"repeat/ ",
	}
	for _, spec := range bad {
		if ks, err := ParseKeySpecWith(spec, true); err == nil {
			t.Errorf("ParseKeySpecWith(%q) expected error, got %+v", spec, ks)
		}
	}
}

const realWorldInitLua = `-- Real-world Weft init.lua
weft.setting("font_size", 14)
weft.setting("theme", "tokyonight")

-- Unbind a default shortcut
weft.unbind("cmd+k")

-- Override sidebar toggle explicitly
weft.bind("cmd+b", "ui.sidebar.toggle")

-- Tmux-style ctrl+a prefix chords
weft.bind("ctrl+a>shift+\\", "pane.split", { direction = "right" })
weft.bind("ctrl+a>-", "pane.split", { direction = "down" })
weft.bind("ctrl+a>c", "tab.create")
weft.bind("ctrl+a>x", "pane.close")
weft.bind("ctrl+a>z", "pane.zoom")
weft.bind("ctrl+a>ctrl+r", "client.mode.enter", { mode = "repeat" })

-- Loop bindings for tab selection
for i = 1, 9 do
	weft.bind("ctrl+a>" .. i, "tab.select", { index = i })
end

-- Exclusive repeat mode for pane resizing
weft.mode("repeat", { exclusive = true })
weft.bind("repeat/shift+h", "pane.resize", { direction = "left", amount = 5 })
weft.bind("repeat/shift+j", "pane.resize", { direction = "down", amount = 5 })
weft.bind("repeat/shift+k", "pane.resize", { direction = "up", amount = 5 })
weft.bind("repeat/shift+l", "pane.resize", { direction = "right", amount = 5 })
weft.bind("repeat/esc", "client.mode.exit")
weft.bind("repeat/enter", "client.mode.exit")

-- Kitty-style shortcuts
weft.bind("ctrl+shift+t", "tab.create")
weft.bind("ctrl+shift+w", "tab.close")
weft.bind("ctrl+shift+enter", "pane.split", { direction = "right" })

-- Custom Lua action calling RPC and queuing client action
weft.action({
	name = "goto_session",
	title = "Go to Session",
	category = "session",
	description = "Find a session by name and select it",
	args = {
		{ name = "name", type = "string", required = true, description = "Target session name" },
	},
	run = function(ctx, args)
		local res = weft.call("session.list", { include_inactive = true })
		for _, s in ipairs(res.sessions or {}) do
			if s.name == args.name then
				weft.client.queue("session.select", {
					session_id = s.id,
					from_pane = ctx.pane_id,
				})
				return
			end
		end
		error("session not found: " .. tostring(args.name))
	end,
})

weft.bind("ctrl+a>g", "goto_session", { name = "work" })
`

func TestRealWorldInitLuaAndMatcher(t *testing.T) {
	mgr, snap, err := LoadString(realWorldInitLua, "/Users/test/.config/weft/init.lua", WithAppleKeys(true))
	if err != nil {
		t.Fatalf("LoadString failed: %v", err)
	}
	defer mgr.Close()

	// Verify metadata.
	if !snap.Exists {
		t.Error("expected Exists = true")
	}
	if snap.Generation != 1 {
		t.Errorf("Generation = %d, want 1", snap.Generation)
	}
	if len(snap.Hash) != 64 {
		t.Errorf("Hash len = %d, want 64 hex chars", len(snap.Hash))
	}
	if len(snap.Warnings) != 0 {
		t.Errorf("unexpected warnings: %v", snap.Warnings)
	}

	// Verify settings.
	if snap.Settings["font_size"] != 14 {
		t.Errorf("settings[font_size] = %#v, want 14", snap.Settings["font_size"])
	}
	if snap.Settings["theme"] != "tokyonight" {
		t.Errorf("settings[theme] = %#v, want tokyonight", snap.Settings["theme"])
	}

	// Verify weft.unbind removed default cmd+k.
	if _, ok := snap.FindBinding("cmd+k"); ok {
		t.Error("expected cmd+k to be unbound")
	}

	// Verify default binding still intact when not unbound.
	if b, ok := snap.FindBinding("shift+cmd+z"); !ok || b.Action != "pane.zoom" || b.Source != "builtin" {
		t.Errorf("default shift+cmd+z binding = %+v (ok=%v)", b, ok)
	}

	// Verify source line tracking for bindings and actions.
	if b, ok := snap.FindBinding("cmd+b"); !ok {
		t.Fatal("missing cmd+b binding")
	} else if b.Source != "init.lua:9" {
		t.Errorf("cmd+b Source = %q, want %q", b.Source, "init.lua:9")
	}
	if b, ok := snap.FindBinding(`ctrl+a>|`); !ok {
		t.Fatal("missing ctrl+a>shift+\\ binding")
	} else {
		if b.Display != `ctrl+a shift+\` {
			t.Errorf("Display = %q, want %q", b.Display, `ctrl+a shift+\`)
		}
		if b.Source != "init.lua:12" {
			t.Errorf("Source = %q, want %q", b.Source, "init.lua:12")
		}
		if b.Args["direction"] != "right" {
			t.Errorf("Args = %#v, want direction=right", b.Args)
		}
	}

	// Verify loop bindings 1..9.
	for i := 1; i <= 9; i++ {
		spec := "ctrl+a>" + string(rune('0'+i))
		b, ok := snap.FindBinding(spec)
		if !ok {
			t.Fatalf("missing binding %s", spec)
		}
		if b.Action != "tab.select" || b.Args["index"] != i {
			t.Errorf("binding %s = %+v, want tab.select index=%d", spec, b, i)
		}
	}

	// Verify mode metadata.
	repMode, ok := snap.Modes["repeat"]
	if !ok {
		t.Fatal("missing repeat mode")
	}
	if !repMode.Exclusive {
		t.Error("expected repeat mode exclusive = true")
	}
	if repMode.Source != "init.lua:25" {
		t.Errorf("repeat mode Source = %q, want init.lua:25", repMode.Source)
	}

	// Verify custom action metadata.
	act, ok := snap.Actions["goto_session"]
	if !ok {
		t.Fatal("missing goto_session action")
	}
	if act.Title != "Go to Session" || act.Category != "session" || !act.HasRunner {
		t.Errorf("unexpected action spec: %+v", act)
	}
	if !strings.HasPrefix(act.Source, "init.lua:") {
		t.Errorf("action Source = %q, want init.lua:<line>", act.Source)
	}
	if len(act.Args) != 1 || act.Args[0].Name != "name" || !act.Args[0].Required {
		t.Errorf("action Args = %+v", act.Args)
	}

	// --- Test Matcher chords ---
	m := snap.NewMatcher()

	// Verify PassKeys includes ctrl+a, cmd+b, cmd+1..9, ctrl+shift+t, etc.
	pass := m.PassKeys()
	for _, want := range []string{"ctrl+a", "cmd+b", "cmd+1", "cmd+9", "ctrl+shift+t", "shift+cmd+z"} {
		if !slices.Contains(pass, want) {
			t.Errorf("PassKeys missing %q; got %v", want, pass)
		}
	}
	if slices.Contains(pass, "cmd+k") {
		t.Errorf("PassKeys should not contain unbound cmd+k")
	}

	// Unbound key passes through.
	if res := m.Feed("a"); res.Status != MatchNone {
		t.Errorf("Feed(a) = %v, want MatchNone", res.Status)
	}

	// Chord: ctrl+a -> MatchPending with hints -> shift+\ -> pane.split right.
	res := m.Feed("ctrl+a")
	if res.Status != MatchPending {
		t.Fatalf("Feed(ctrl+a) status = %v, want MatchPending", res.Status)
	}
	if !reflect.DeepEqual(res.Prefix, []string{"ctrl+a"}) {
		t.Errorf("Prefix = %v, want [ctrl+a]", res.Prefix)
	}
	foundSplitHint := false
	foundGotoHint := false
	for _, h := range res.Hints {
		if h.Stroke == `shift+\` && h.Action == "pane.split" {
			foundSplitHint = true
		}
		if h.Stroke == "g" && h.Action == "goto_session" && h.Label == "Go to Session" {
			foundGotoHint = true
		}
	}
	if !foundSplitHint {
		t.Errorf("expected shift+\\ hint for pane.split, got %+v", res.Hints)
	}
	if !foundGotoHint {
		t.Errorf("expected g hint with ActionSpec.Title 'Go to Session', got %+v", res.Hints)
	}

	res = m.Feed(`|`) // Alias for shift+\
	if res.Status != MatchAction {
		t.Fatalf("Feed(|) status = %v, want MatchAction", res.Status)
	}
	if res.Action != "pane.split" || res.Args["direction"] != "right" {
		t.Errorf("Feed(|) = action:%q args:%#v", res.Action, res.Args)
	}
	if len(m.PendingPrefix()) != 0 {
		t.Errorf("expected pending prefix cleared after action, got %v", m.PendingPrefix())
	}

	// Pending chord cancelled by unmatched key returns MatchConsumed.
	if r := m.Feed("ctrl+a"); r.Status != MatchPending {
		t.Fatalf("expected MatchPending, got %v", r.Status)
	}
	if r := m.Feed("q"); r.Status != MatchConsumed {
		t.Errorf("unmatched key during chord status = %v, want MatchConsumed", r.Status)
	}
	if len(m.PendingPrefix()) != 0 {
		t.Error("expected pending prefix cleared after cancel")
	}

	// --- Test Exclusive Mode ---
	// ctrl+a -> ctrl+r enters "repeat" mode.
	if r := m.Feed("ctrl+a"); r.Status != MatchPending {
		t.Fatalf("expected MatchPending, got %v", r.Status)
	}
	r := m.Feed("ctrl+r")
	if r.Status != MatchAction || r.Action != ActionModeEnter || r.Mode != "repeat" {
		t.Fatalf("Feed(ctrl+r) = %+v, want MatchAction entering repeat mode", r)
	}
	if m.ActiveMode() != "repeat" {
		t.Fatalf("ActiveMode() = %q, want repeat", m.ActiveMode())
	}

	// Repeated shift+h fires pane.resize multiple times without leaving repeat mode.
	for i := 0; i < 3; i++ {
		r = m.Feed("shift+h")
		if r.Status != MatchAction || r.Action != "pane.resize" || r.Args["direction"] != "left" || r.Args["amount"] != 5 {
			t.Fatalf("iteration %d: Feed(shift+h) = %+v", i, r)
		}
		if m.ActiveMode() != "repeat" {
			t.Fatalf("iteration %d: left repeat mode prematurely", i)
		}
	}

	// Unbound keys are swallowed while in exclusive mode (including default bindings like cmd+t and plain 'x').
	for _, swallowed := range []string{"x", "cmd+t", "ctrl+c"} {
		r = m.Feed(swallowed)
		if r.Status != MatchConsumed {
			t.Errorf("exclusive mode Feed(%q) = %v, want MatchConsumed", swallowed, r.Status)
		}
	}

	// Escape exits repeat mode back to "".
	r = m.Feed("escape")
	if r.Status != MatchAction || r.Action != ActionModeExit || r.Mode != "" {
		t.Fatalf("Feed(escape) = %+v, want MatchAction exiting to default mode", r)
	}
	if m.ActiveMode() != "" {
		t.Fatalf("ActiveMode() = %q, want empty", m.ActiveMode())
	}

	// Normal keys pass through again.
	if r := m.Feed("x"); r.Status != MatchNone {
		t.Errorf("after exit Feed(x) = %v, want MatchNone", r.Status)
	}

	// --- Test ExecuteLuaAction end-to-end ---
	type sessionSummary struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	}
	var gotCallMethod string
	var gotCallParams map[string]any
	var gotQueueAction string
	var gotQueueArgs map[string]any

	bridge := HostBridge{
		Call: func(method string, params map[string]any) (any, error) {
			gotCallMethod = method
			gotCallParams = params
			return map[string]any{
				"sessions": []sessionSummary{
					{ID: "sess-1", Name: "home"},
					{ID: "sess-2", Name: "work"},
				},
			}, nil
		},
		Queue: func(action string, args map[string]any) {
			gotQueueAction = action
			gotQueueArgs = args
		},
	}

	err = mgr.ExecuteLuaAction(
		"goto_session",
		ActionContext{SessionID: "sess-1", PaneID: "pane-7", ClientID: "cli-1"},
		map[string]any{"name": "work"},
		bridge,
	)
	if err != nil {
		t.Fatalf("ExecuteLuaAction(goto_session) failed: %v", err)
	}
	if gotCallMethod != "session.list" {
		t.Errorf("weft.call method = %q, want session.list", gotCallMethod)
	}
	if gotCallParams["include_inactive"] != true {
		t.Errorf("weft.call params = %#v, want include_inactive=true", gotCallParams)
	}
	if gotQueueAction != "session.select" {
		t.Errorf("weft.client.queue action = %q, want session.select", gotQueueAction)
	}
	if gotQueueArgs["session_id"] != "sess-2" || gotQueueArgs["from_pane"] != "pane-7" {
		t.Errorf("weft.client.queue args = %#v, want session_id=sess-2 from_pane=pane-7", gotQueueArgs)
	}

	// Verify Lua error propagates cleanly when target session does not exist.
	err = mgr.ExecuteLuaAction("goto_session", ActionContext{}, map[string]any{"name": "missing"}, bridge)
	if err == nil || !strings.Contains(err.Error(), "session not found: missing") {
		t.Errorf("expected session not found error, got %v", err)
	}

	// Verify Go error from HostBridge.Call propagates cleanly.
	errBridge := HostBridge{
		Call: func(method string, params map[string]any) (any, error) {
			return nil, errors.New("rpc disconnected")
		},
	}
	err = mgr.ExecuteLuaAction("goto_session", ActionContext{}, map[string]any{"name": "work"}, errBridge)
	if err == nil || !strings.Contains(err.Error(), "rpc disconnected") {
		t.Errorf("expected rpc error, got %v", err)
	}
}

func TestCheckReloadHashAndGeneration(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "init.lua")

	// Check on missing file succeeds with Exists=false and defaults populated.
	snap0, err := Check(cfgPath, WithAppleKeys(true))
	if err != nil {
		t.Fatalf("Check missing file error: %v", err)
	}
	if snap0.Exists {
		t.Error("expected Exists = false for missing file")
	}
	if len(snap0.Bindings) == 0 {
		t.Error("expected default bindings when file does not exist")
	}

	// Write v1 config and load via LoadFile.
	v1 := `weft.bind("ctrl+a>c", "tab.create")` + "\n"
	if err := os.WriteFile(cfgPath, []byte(v1), 0o600); err != nil {
		t.Fatal(err)
	}

	mgr, snap1, err := LoadFile(cfgPath, WithAppleKeys(true))
	if err != nil {
		t.Fatalf("LoadFile v1 failed: %v", err)
	}
	defer mgr.Close()

	if !snap1.Exists || snap1.Generation != 1 {
		t.Fatalf("snap1 Exists=%v Gen=%d", snap1.Exists, snap1.Generation)
	}

	// Reload with identical content: hash stays identical, generation increments.
	snap2, err := mgr.Reload()
	if err != nil {
		t.Fatalf("Reload same content failed: %v", err)
	}
	if snap2.Generation != 2 {
		t.Errorf("snap2 Generation = %d, want 2", snap2.Generation)
	}
	if snap2.Hash != snap1.Hash {
		t.Errorf("Hash changed on identical content: %s vs %s", snap1.Hash, snap2.Hash)
	}

	// Modify file with syntax error: Reload fails and preserves previous state!
	if err := os.WriteFile(cfgPath, []byte(`weft.bind("ctrl+a>c", `), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := mgr.Reload(); err == nil {
		t.Fatal("expected Reload syntax error")
	}
	kept := mgr.Snapshot()
	if kept.Generation != 2 || kept.Hash != snap2.Hash {
		t.Errorf("failed reload mutated manager state: gen=%d hash=%s", kept.Generation, kept.Hash)
	}

	// Modify file with valid v2: hash changes, generation increments to 3.
	v2 := `weft.bind("ctrl+a>n", "tab.next")` + "\n"
	if err := os.WriteFile(cfgPath, []byte(v2), 0o600); err != nil {
		t.Fatal(err)
	}
	snap3, err := mgr.Reload()
	if err != nil {
		t.Fatalf("Reload v2 failed: %v", err)
	}
	if snap3.Generation != 3 {
		t.Errorf("snap3 Generation = %d, want 3", snap3.Generation)
	}
	if snap3.Hash == snap2.Hash {
		t.Error("expected Hash to change after content update")
	}
	if _, ok := snap3.FindBinding("ctrl+a>n"); !ok {
		t.Error("expected new binding ctrl+a>n after reload")
	}
	if _, ok := snap3.FindBinding("ctrl+a>c"); ok {
		t.Error("old binding ctrl+a>c should not remain after reload")
	}
}

func TestNonExclusiveModeAndBlockedKeys(t *testing.T) {
	src := `
weft.mode("nav", { exclusive = false, blocked = { "ctrl+c", "alt+x" } })
weft.bind("nav/j", "pane.focus", { direction = "down" })
weft.bind("nav/esc", "client.mode.exit")
`
	mgr, snap, err := LoadString(src, "init.lua", WithAppleKeys(true))
	if err != nil {
		t.Fatalf("LoadString failed: %v", err)
	}
	defer mgr.Close()

	m := snap.NewMatcher()
	m.EnterMode("nav")
	if m.ActiveMode() != "nav" {
		t.Fatalf("ActiveMode = %q, want nav", m.ActiveMode())
	}

	// Mode-specific binding works.
	if r := m.Feed("j"); r.Status != MatchAction || r.Action != "pane.focus" {
		t.Errorf("Feed(j) = %+v", r)
	}
	// Blocked keys are consumed.
	if r := m.Feed("ctrl+c"); r.Status != MatchConsumed {
		t.Errorf("blocked ctrl+c = %v, want MatchConsumed", r.Status)
	}
	if r := m.Feed("opt+x"); r.Status != MatchConsumed {
		t.Errorf("blocked opt+x = %v, want MatchConsumed", r.Status)
	}
	// Non-exclusive falls through to default bindings (e.g. cmd+t).
	if r := m.Feed("cmd+t"); r.Status != MatchAction || r.Action != "tab.create" {
		t.Errorf("fallthrough cmd+t = %+v, want tab.create", r)
	}
	// Unmatched non-blocked key passes through to terminal.
	if r := m.Feed("z"); r.Status != MatchNone {
		t.Errorf("unmatched z = %v, want MatchNone", r.Status)
	}

	// Nested mode stack + exit_all.
	m.EnterMode("repeat")
	if !reflect.DeepEqual(m.ModeStack(), []string{"nav", "repeat"}) {
		t.Errorf("ModeStack = %v, want [nav repeat]", m.ModeStack())
	}
	if !m.ApplyModeAction(ActionModeExitAll, nil) {
		t.Error("expected ApplyModeAction(exit_all) = true")
	}
	if m.ActiveMode() != "" {
		t.Errorf("ActiveMode after exit_all = %q, want empty", m.ActiveMode())
	}
}

func TestSandboxAndTimeoutSafety(t *testing.T) {
	// Unsafe globals must be nil.
	unsafeCalls := []string{
		`os.execute("echo hi")`,
		`io.open("/etc/passwd", "r")`,
		`dofile("/etc/passwd")`,
		`loadfile("/etc/passwd")`,
		`require("os")`,
	}
	for _, code := range unsafeCalls {
		if _, _, err := LoadString(code, "unsafe.lua"); err == nil {
			t.Errorf("expected sandbox error for %q", code)
		}
	}

	// Safe stdlib works (string, table, math, os.getenv, os.time, os.clock).
	t.Setenv("WEFT_TEST_THEME", "nord")
	safeSrc := `
local theme = os.getenv("WEFT_TEST_THEME")
local now = os.time()
local c = os.clock()
local nums = { 3, 1, 2 }
table.sort(nums)
weft.setting("theme", string.upper(theme))
weft.setting("max", math.max(nums[1], nums[3]))
weft.setting("has_time", now > 0 and c >= 0)
`
	mgr, snap, err := LoadString(safeSrc, "safe.lua")
	if err != nil {
		t.Fatalf("safe stdlib failed: %v", err)
	}
	mgr.Close()
	if snap.Settings["theme"] != "NORD" || snap.Settings["max"] != 3 || snap.Settings["has_time"] != true {
		t.Errorf("unexpected safe settings: %#v", snap.Settings)
	}

	// Infinite loop terminates promptly via WithEvalTimeout.
	start := time.Now()
	_, _, err = LoadString(`while true do end`, "loop.lua", WithEvalTimeout(80*time.Millisecond))
	if err == nil {
		t.Fatal("expected timeout error for infinite loop")
	}
	if elapsed := time.Since(start); elapsed > 2*time.Second {
		t.Errorf("infinite loop took too long to abort: %v", elapsed)
	}
}

func TestDefaultConfigPath(t *testing.T) {
	t.Setenv("WEFT_CONFIG", "/custom/weft/init.lua")
	if got := DefaultConfigPath(); got != "/custom/weft/init.lua" {
		t.Errorf("DefaultConfigPath with WEFT_CONFIG = %q", got)
	}

	t.Setenv("WEFT_CONFIG", "")
	t.Setenv("XDG_CONFIG_HOME", "/tmp/xdg-test")
	got := DefaultConfigPath()
	wantSuffix := filepath.Join("weft", "init.lua")
	if !strings.HasSuffix(got, wantSuffix) {
		t.Errorf("DefaultConfigPath = %q, want suffix %q", got, wantSuffix)
	}
}

func TestWarningsForUndeclaredModeAndPrefixConflict(t *testing.T) {
	src := `
weft.bind("ghost/j", "pane.focus", { direction = "down" })
weft.bind("ctrl+x", "pane.close")
weft.bind("ctrl+x>k", "tab.close")
`
	mgr, snap, err := LoadString(src, "warn.lua", WithDefaults(false))
	if err != nil {
		t.Fatalf("LoadString failed: %v", err)
	}
	defer mgr.Close()

	if len(snap.Warnings) != 2 {
		t.Fatalf("expected 2 warnings, got %d: %v", len(snap.Warnings), snap.Warnings)
	}
}

func TestConcurrentMatcherAndLuaAction(t *testing.T) {
	src := `
weft.action({
	name = "ping",
	run = function(ctx, args)
		local res = weft.call("echo", { n = args.n })
		weft.client.queue("pong", { n = res.n })
	end,
})
weft.bind("ctrl+a>p", "ping", { n = 1 })
`
	mgr, snap, err := LoadString(src, "race.lua")
	if err != nil {
		t.Fatalf("LoadString failed: %v", err)
	}
	defer mgr.Close()

	m := snap.NewMatcher()
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(2)
		go func(id int) {
			defer wg.Done()
			_ = m.Feed("ctrl+a")
			_ = m.PassKeys()
			m.ResetPending()
		}(i)
		go func(id int) {
			defer wg.Done()
			err := mgr.ExecuteLuaAction("ping", ActionContext{ClientID: "c"}, map[string]any{"n": id}, HostBridge{
				Call: func(method string, params map[string]any) (any, error) {
					return map[string]any{"n": params["n"]}, nil
				},
				Queue: func(action string, args map[string]any) {},
			})
			if err != nil {
				t.Errorf("ExecuteLuaAction(%d) error: %v", id, err)
			}
		}(i)
	}
	wg.Wait()
}
