---
title: Lua Configuration & Keymaps
description: Configure Weft with Lua 5.1 in init.lua — live settings, chord keymaps, exclusive modes, Ghostty themes, and scripted custom actions.
---

Weft embeds a sandboxed, pure-Go **Lua 5.1** scripting engine (`pkg/config`) for settings, keymaps, modal workflows, and custom actions. On startup (and whenever you run `weft config reload`), Weft evaluates `~/.config/weft/init.lua` and applies settings live in the GUI without restarting your sessions.

## Configuration Location

| Platform | Default Path |
| --- | --- |
| macOS / Linux | `~/.config/weft/init.lua` (respects `$WEFT_CONFIG` and `$XDG_CONFIG_HOME`) |
| Windows | `%AppData%\weft\init.lua` |

Manage your configuration from the CLI:

- `weft config path` — print the active `init.lua` path.
- `weft config init [--force] [PATH]` — write a starter `init.lua` configuration file.
- `weft config get [KEY]` — inspect all evaluated Lua settings (or a single key).
- `weft config check [PATH]` (alias `validate`) — validate Lua syntax, key specs, and prefix conflicts without reloading.
- `weft config doctor` — audit `init.lua`, server health, automatic shell integration, and native agent hooks.
- `weft config reload` — hot-reload `init.lua` on the running Weft server and GUI.

## Core Lua API

### `weft.setting(key, value)` (alias `weft.set`)

Configure appearance, terminal emulation, and pane UI behavior. Both `weft.setting(...)` and `weft.set(...)` are identical and applied live when `init.lua` loads or reloads:

```lua title="init.lua"
weft.setting("color_scheme", "dark")          -- "dark", "light", or "system"
weft.setting("dark_theme", "TokyoNight")
weft.setting("light_theme", "GitHub Light Default")
weft.setting("font_family", "JetBrains Mono")
weft.setting("font_size", 13.5)               -- 9..32
weft.setting("cursor_style", "bar")           -- "block", "bar", or "underline"
weft.setting("cursor_blink", true)
weft.setting("pane_headers", "auto")          -- "auto", "always", or "never"
weft.setting("scrollback_mb", 10)             -- 1..256

-- weft.set(...) is an alias for weft.setting(...)
weft.set("active_pane_border", true)
weft.set("inactive_pane_dimming", false)
weft.set("show_status_bar", true)

-- Desktop Quick Terminal, Menu Bar Tray & Remote Control Guard
weft.setting("quick_terminal_enabled", true)
weft.setting("quick_terminal_hotkey", "alt+grave") -- default: Alt+`
weft.setting("show_tray_icon", true)
weft.setting("allow_remote_control", true)         -- set false to block remote UI actions
```

Other supported live GUI settings include `theme` (sets both dark and light themes), `tint_with_theme`, `language`, `minimum_contrast`, `option_as_meta`, `allow_clipboard_read`, `allow_clipboard_write`, `no_link_highlight`, `pane_padding_x`, `pane_padding_y`, `transparent`, `autobalance_splits`, `show_tab_activity`, and `show_system_notifications`.

### Quick Terminal, Menu Bar Tray & Remote Control Guard

- **`quick_terminal_enabled`** (`false` by default) & **`quick_terminal_hotkey`** (`"alt+grave"` by default): Enables a top-docked drop-down Quick Terminal panel on desktop that hides on blur and toggles globally from any application via the configured hotkey (or `client.quick_terminal.toggle`).
- **`show_tray_icon`** (`false` by default): Displays a desktop Menu Bar Tray icon showing live agent alert counts (`Weft (N!)` when panes are blocked, `Weft (N)` when working) with quick actions to toggle Quick Terminal, jump to the next unread agent, open a new window, or open Settings.
- **`allow_remote_control`** (`true` by default): Acts as a **Remote Control Guard** for incoming remote UI commands (`client.perform`). When set to `false` (via `init.lua` or **Settings → Interface → Allow Remote UI Control**), remote CLI/client UI actions targeting that desktop window are blocked and surfaced as a notice.

### `weft.bind(keySpec, actionName, args?)` & `weft.unbind(keySpec)`

Register or remove keybindings in the keymap. A `keySpec` can be a single keystroke (`mod+d`, `shift+mod+z`), a multi-step chord joined with `>` (`ctrl+a>|`, `ctrl+a>-`), or a mode-scoped binding prefixed with `mode/` (`repeat/h`). The `mod` modifier resolves to `cmd` on macOS and `ctrl` on Linux/Windows.

```lua title="init.lua"
-- Split panes using a tmux-style ctrl+a prefix chord
weft.bind("ctrl+a>|", "pane.split", { direction = "right" })
weft.bind("ctrl+a>-", "pane.split", { direction = "below" })
weft.bind("ctrl+a>z", "pane.zoom")
weft.bind("ctrl+a>x", "pane.close")

-- Directional focus navigation
weft.bind("ctrl+a>h", "pane.focus", { direction = "left" })
weft.bind("ctrl+a>j", "pane.focus", { direction = "down" })
weft.bind("ctrl+a>k", "pane.focus", { direction = "up" })
weft.bind("ctrl+a>l", "pane.focus", { direction = "right" })

-- Built-in utility bindings
weft.bind("shift+mod+t", "pane.undo_close")
weft.bind("ctrl+a>s",    "pane.swap_next")

-- Remove a built-in binding you do not want
weft.unbind("shift+mod+w")
```

:::tip[Inspecting Resolved Keymaps]
Run `weft keymap` (or `weft keymap --mode repeat`) to inspect every active binding, mode, config generation, and SHA-256 hash loaded from `init.lua`. Run `weft actions` to list available action names.
:::

### `weft.mode(name, opts?)`

Declare a named keymap mode and bind keys inside it using `mode/key` notation. Setting `exclusive = true` isolates input inside the mode so unbound keys are not forwarded to the active PTY until `client.mode.exit` runs. You can also pass `blocked = { ... }` to suppress specific strokes inside a non-exclusive mode.

```lua title="init.lua"
-- Declare an exclusive resize mode
weft.mode("repeat", { exclusive = true })

-- Enter the mode with ctrl+a>r
weft.bind("ctrl+a>r", "client.mode.enter", { name = "repeat" })

-- Mode-scoped bindings use "mode/key" syntax
weft.bind("repeat/h",      "pane.resize", { direction = "left", amount = 5 })
weft.bind("repeat/j",      "pane.resize", { direction = "down", amount = 5 })
weft.bind("repeat/k",      "pane.resize", { direction = "up", amount = 5 })
weft.bind("repeat/l",      "pane.resize", { direction = "right", amount = 5 })
weft.bind("repeat/escape", "client.mode.exit")
weft.bind("repeat/enter",  "client.mode.exit")
```

### `weft.action(specTable)`

Register custom Lua actions that appear in the GUI Command Palette under the **Lua** group and can be bound with `weft.bind(...)` or invoked via `weft do <name>`. Inside `run(ctx, args)`:

- `ctx` provides `session_id`, `tab_id`, `pane_id`, `mode`, and `client_id`.
- `weft.call(method, params?)` synchronously invokes any server JSON-RPC method and returns the decoded Lua table.
- `weft.client.queue(actionName, args?)` enqueues ordered client/server actions without blocking the Lua script.

```lua title="init.lua"
weft.action({
  name = "workspace.dev",
  title = "Open Dev Split",
  description = "Open a side-by-side split pane to the right",
  run = function(ctx)
    weft.client.queue("pane.split", { direction = "right" })
  end,
})

weft.action({
  name = "goto_session",
  title = "Go to Session by Index",
  category = "Session",
  args = { index = "integer" },
  run = function(ctx, args)
    local res = weft.call("session.list")
    local target = res and res.sessions and res.sessions[args.index]
    if target then
      weft.client.queue("session.select", { session_id = target.session_id })
    end
  end,
})

weft.bind("ctrl+a>v", "workspace.dev")
```

## Ghostty Theme Compatibility

Weft ships with built-in Ghostty color themes and natively parses Ghostty theme files (`background`, `foreground`, `cursor-color`, `selection-background`, and `palette = 0=#...` through `15=#...`):

```lua title="init.lua"
-- Follow OS appearance and pick separate dark and light Ghostty themes
weft.setting("color_scheme", "system")
weft.setting("dark_theme", "TokyoNight Storm")
weft.setting("light_theme", "Catppuccin Latte")

-- Or set a single theme for both modes
weft.setting("theme", "Catppuccin Mocha")
```

You can also place custom Ghostty theme files in `~/.config/weft/themes/` and reference them by filename.

## Importing Ghostty, Kitty & Alacritty Settings

Migrate your existing terminal setup in one command without rewriting settings by hand:

```bash
# Preview the generated Lua snippet from ~/.config/ghostty/config
weft import ghostty

# Append imported settings directly into ~/.config/weft/init.lua
weft import ghostty --apply
weft import kitty --path ~/.config/kitty/kitty.conf --apply
weft import alacritty --apply
```

On desktop, you can also click **Import Ghostty Config** under **Settings → Interface** (`Import ~/.config/ghostty/config`) to apply your Ghostty font, theme, cursor, opacity, Option-as-Meta, scrollback, padding, and clipboard settings live.

## Workspace Recipes & Scrollback Snapshot Recovery

### Workspace Recipes

Save any session's multi-tab and split-pane layout (including terminal commands, working directories, and built-in Browser, Diff, Markdown, or File panes) as a reusable JSON recipe in `~/.config/weft/recipes/<name>.json`. Three starter recipes ship out of the box:

- **`agent-dev`** — Coding agent pane on the left, dev server top-right, tests bottom-right.
- **`agent-review`** — Shell pane on the left alongside a live Git Diff viewer on the right.
- **`web-preview`** — Dev terminal on the left with a built-in localhost Browser split on the right.

```bash
weft recipe list
weft recipe open agent-dev --dir ~/project
weft recipe save backend-dev --description "API, worker, and git diff"
weft recipe delete backend-dev
```

Recipes can also be opened and saved directly from the GUI Command Palette (`client.recipe.open` / `client.recipe.save`).

### Scrollback Snapshot Recovery

`weft server` keeps sessions only while it runs. Stopping or restarting it ends them, and nothing is restored.

A desktop app that finds no `weft` CLI runs the server itself. That server saves a snapshot when it is stopped with `weft server stop`, but not when the app quits. The next time the app runs its own server, tabs, splits and working directories come back with new shells, below up to 150 lines (24 KB) of dimmed earlier output and a `--- restored session ---` divider. Commands are not run again, and floating panes are not restored.

## Built-In Workspace Panes & Live Sidebar Context

Weft extends split panes and the desktop sidebar beyond plain shells:

- **Built-In Non-Terminal Split Panes**: Open a native WebView **Browser** (`weft browser open <url>`), live **Git Diff** viewer (`weft diff [--staged|--branch]` with Unstaged / Staged / Last Commit tabs and copy/refresh controls; `--branch` opens Last Commit), **Markdown** preview (`weft markdown <file>`), or numbered **File Viewer** (`weft view <file>`) directly inside any split tree.
- **Live Sidebar Git & Listening Ports**: Each sidebar tab displays the active pane's live Git branch and dirty indicator (`*`), while the sidebar **PORTS** section surfaces local listening ports as clickable chips (`:3000`, `:5173`, etc.) that open a built-in WebView Browser split for `http://127.0.0.1:<port>`.
- **Drag-and-Drop Reordering**: Drag sessions vertically in the sidebar or tabs horizontally in the tab bar (and vertically in the sidebar tree) to reorder your workspace without disturbing running processes.

## Validating & Reloading Safely

Generate, inspect, validate, audit, and hot-reload your configuration without restarting running terminals:

```bash
# Generate a starter ~/.config/weft/init.lua
weft config init

# Inspect evaluated settings
weft config get
weft config get dark_theme

# Audit config, server status, shell integration, and agent hooks
weft config doctor

# Validate syntax, key specs, and prefix conflicts, then reload live
weft config check && weft config reload
```

If `init.lua` contains a syntax or evaluation error, Weft keeps the previous valid configuration active and reports the error location. Lua execution runs in a sandboxed VM (no file I/O or `os.execute`) with a 5-second timeout.
