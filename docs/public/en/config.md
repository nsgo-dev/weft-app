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
```

Other supported live GUI settings include `theme` (sets both dark and light themes), `tint_with_theme`, `language`, `minimum_contrast`, `option_as_meta`, `allow_clipboard_read`, `allow_clipboard_write`, `no_link_highlight`, `pane_padding_x`, `pane_padding_y`, `transparent`, `autobalance_splits`, `show_tab_activity`, and `show_system_notifications`.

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

## Validating & Reloading Safely

Generate, inspect, validate, and hot-reload your configuration without restarting running terminals:

```bash
# Generate a starter ~/.config/weft/init.lua
weft config init

# Inspect evaluated settings
weft config get
weft config get dark_theme

# Validate syntax, key specs, and prefix conflicts, then reload live
weft config check && weft config reload
```

If `init.lua` contains a syntax or evaluation error, Weft keeps the previous valid configuration active and reports the error location. Lua execution runs in a sandboxed VM (no file I/O or `os.execute`) with a 5-second timeout.
