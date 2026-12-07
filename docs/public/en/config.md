---
title: Lua Configuration & Keymaps
description: Configure Weft with Lua 5.1 in init.lua — chord keymaps, exclusive modes, Ghostty themes, and scripted JSON-RPC actions.
---

Weft embeds a pure-Go **Lua 5.1** scripting engine (`pkg/config`) so your configuration is concise, composable, and programmable. On startup (and whenever you run `weft config reload`), Weft evaluates `~/.config/weft/init.lua`.

## Configuration Location

| Platform | Default Path |
| --- | --- |
| macOS / Linux | `~/.config/weft/init.lua` (respects `$WEFT_CONFIG` and `$XDG_CONFIG_HOME`) |
| Windows | `%APPDATA%\weft\init.lua` |

Run `weft config path` to print the active path, `weft config init` to generate a starter file, and `weft config validate` to syntax- and schema-check changes before reloading.

## Core Lua API

### `weft.set(key, value)`
Configure appearance, terminal emulation, and server behavior:

```lua title="init.lua"
weft.set("theme", "Catppuccin Mocha")
weft.set("font_family", "JetBrains Mono")
weft.set("font_size", 13.5)
weft.set("cursor_style", "bar")
weft.set("scrollback_lines", 20000)
weft.set("confirm_close", false)
```

### `weft.bind(chord, handler)` & `weft.unbind(chord)`
Register or remove keybindings in the default keymap. A chord can be a single keystroke (`cmd+d`, `alt+1`) or a multi-step sequence joined with `>` (`ctrl+a>shift+\`, `ctrl+a>c`).

```lua title="init.lua"
-- Split panes using a tmux-style ctrl+a prefix chord
weft.bind("ctrl+a>shift+\\", weft.action("split_right"))
weft.bind("ctrl+a>-",        weft.action("split_down"))
weft.bind("ctrl+a>z",        weft.action("toggle_zoom"))
weft.bind("ctrl+a>x",        weft.action("kill_block"))

-- Directional focus navigation
weft.bind("ctrl+a>h", weft.action("focus_left"))
weft.bind("ctrl+a>j", weft.action("focus_down"))
weft.bind("ctrl+a>k", weft.action("focus_up"))
weft.bind("ctrl+a>l", weft.action("focus_right"))

-- Remove a built-in binding you do not want
weft.unbind("ctrl+shift+w")
```

:::tip[Inspecting Resolved Keymaps]
Run `weft keymap` at any time to print every active keystroke, chord prefix, and mode transition loaded from `init.lua`.
:::

### `weft.action(name, params?)`
Create a declarative reference to any built-in server or client action (list them with `weft actions`). Optional parameters are passed as a Lua table:

```lua
weft.bind("cmd+shift+t", weft.action("undo_close"))
weft.bind("cmd+k",       weft.action("clear_scrollback"))
weft.bind("ctrl+a>f",    weft.action("toggle_float", { width = 0.72, height = 0.65 }))
```

### `weft.mode(name, opts?, define)`
Define a named keymap mode. Setting `exclusive = true` isolates input inside the mode—keys stay captured by the mode rather than falling through to the active PTY until you invoke `exit_mode` (or pass `one_shot = true`).

```lua title="init.lua"
-- Enter the exclusive repeat mode with ctrl+a>r
weft.bind("ctrl+a>r", weft.mode("repeat"))

weft.mode("repeat", { exclusive = true }, function(m)
  -- Repeat directional resizes without re-pressing ctrl+a
  m.bind("h", weft.action("resize_left",  { step = 4 }))
  m.bind("j", weft.action("resize_down",  { step = 2 }))
  m.bind("k", weft.action("resize_up",    { step = 2 }))
  m.bind("l", weft.action("resize_right", { step = 4 }))

  -- Swap panes while in repeat mode
  m.bind("shift+h", weft.action("swap_left"))
  m.bind("shift+l", weft.action("swap_right"))

  -- Leave the mode cleanly
  m.bind("escape", weft.action("exit_mode"))
  m.bind("enter",  weft.action("exit_mode"))
end)
```

### `weft.call(method, params?)`
Invoke any server JSON-RPC method synchronously from a Lua handler and inspect the structured return value:

```lua title="init.lua"
weft.bind("ctrl+a>t", function()
  local current = weft.call("block.focused")
  local pane = weft.call("block.split", {
    block_id  = current.id,
    direction = "right",
    cwd       = current.cwd,
  })
  weft.call("block.send", {
    block_id = pane.id,
    text     = "go test ./...\n",
  })
end)
```

### `weft.client.queue(action, params?)`
Enqueue ordered UI operations on the invoking GUI client (such as focusing a pane, opening the command palette, showing a toast, or toggling sidebar visibility) without blocking the Lua script:

```lua title="init.lua"
weft.bind("ctrl+a>g", function()
  local pane = weft.call("block.split", {
    direction = "right",
    command   = { "lazygit" },
  })
  weft.client.queue("focus_block", { block_id = pane.id })
  weft.client.queue("toggle_zoom", { block_id = pane.id, state = true })
end)
```

## Ghostty Theme Compatibility

Weft natively loads **Ghostty theme files** (`background`, `foreground`, `cursor-color`, `selection-background`, and `palette = 0=#...` through `15=#...`).

```lua title="init.lua"
-- Load a built-in or Ghostty-format theme by name
weft.set("theme", "TokyoNight Storm")

-- Or switch automatically between light and dark OS appearance
weft.set("theme_dark",  "Catppuccin Mocha")
weft.set("theme_light", "Catppuccin Latte")

-- Override individual palette entries
weft.set("palette", {
  background = "#0b0d12",
  foreground = "#f3f4f6",
  cursor     = "#4da3ff",
})
```

You can also drop custom Ghostty theme files into `~/.config/weft/themes/` and reference them by filename.

## Reloading Safely

When you edit `init.lua`, validate and hot-reload without restarting your sessions:

```bash
weft config validate && weft config reload
```

If a syntax or runtime error is detected, Weft keeps the previous valid configuration active and reports the exact line number.
