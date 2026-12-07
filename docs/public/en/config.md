---
title: Lua Configuration & Keymaps
description: Configure Rex with Lua 5.1 in init.lua — chord keymaps, exclusive modes, Ghostty themes, and scripted JSON-RPC actions.
---

Rex embeds a pure-Go **Lua 5.1** scripting engine (`pkg/config`) so your configuration is concise, composable, and programmable. On startup (and whenever you run `rex config reload`), Rex evaluates `~/.config/rex/init.lua`.

## Configuration Location

| Platform | Default Path |
| --- | --- |
| macOS / Linux | `~/.config/rex/init.lua` (respects `$XDG_CONFIG_HOME`) |
| Windows | `%APPDATA%\rex\init.lua` |

Run `rex config path` to print the active path, `rex config init` to generate a starter file, and `rex config validate` to syntax- and schema-check changes before reloading.

## Core Lua API

### `rex.set(key, value)`
Configure appearance, terminal emulation, and server behavior:

```lua title="init.lua"
rex.set("theme", "Catppuccin Mocha")
rex.set("font_family", "JetBrains Mono")
rex.set("font_size", 13.5)
rex.set("cursor_style", "bar")
rex.set("scrollback_lines", 20000)
rex.set("confirm_close", false)
```

### `rex.bind(chord, handler)` & `rex.unbind(chord)`
Register or remove keybindings in the default keymap. A chord can be a single keystroke (`cmd+d`, `alt+1`) or a multi-step sequence joined with `>` (`ctrl+a>shift+\`, `ctrl+a>c`).

```lua title="init.lua"
-- Split panes using a tmux-style ctrl+a prefix chord
rex.bind("ctrl+a>shift+\\", rex.action("split_right"))
rex.bind("ctrl+a>-",        rex.action("split_down"))
rex.bind("ctrl+a>z",        rex.action("toggle_zoom"))
rex.bind("ctrl+a>x",        rex.action("kill_block"))

-- Directional focus navigation
rex.bind("ctrl+a>h", rex.action("focus_left"))
rex.bind("ctrl+a>j", rex.action("focus_down"))
rex.bind("ctrl+a>k", rex.action("focus_up"))
rex.bind("ctrl+a>l", rex.action("focus_right"))

-- Remove a built-in binding you do not want
rex.unbind("ctrl+shift+w")
```

:::tip[Inspecting Resolved Keymaps]
Run `rex keymap` at any time to print every active keystroke, chord prefix, and mode transition loaded from `init.lua`.
:::

### `rex.action(name, params?)`
Create a declarative reference to any built-in server or client action (list them with `rex actions`). Optional parameters are passed as a Lua table:

```lua
rex.bind("cmd+shift+t", rex.action("undo_close"))
rex.bind("cmd+k",       rex.action("clear_scrollback"))
rex.bind("ctrl+a>f",    rex.action("toggle_float", { width = 0.72, height = 0.65 }))
```

### `rex.mode(name, opts?, define)`
Define a named keymap mode. Setting `exclusive = true` isolates input inside the mode—keys stay captured by the mode rather than falling through to the active PTY until you invoke `exit_mode` (or pass `one_shot = true`).

```lua title="init.lua"
-- Enter the exclusive repeat mode with ctrl+a>r
rex.bind("ctrl+a>r", rex.mode("repeat"))

rex.mode("repeat", { exclusive = true }, function(m)
  -- Repeat directional resizes without re-pressing ctrl+a
  m.bind("h", rex.action("resize_left",  { step = 4 }))
  m.bind("j", rex.action("resize_down",  { step = 2 }))
  m.bind("k", rex.action("resize_up",    { step = 2 }))
  m.bind("l", rex.action("resize_right", { step = 4 }))

  -- Swap panes while in repeat mode
  m.bind("shift+h", rex.action("swap_left"))
  m.bind("shift+l", rex.action("swap_right"))

  -- Leave the mode cleanly
  m.bind("escape", rex.action("exit_mode"))
  m.bind("enter",  rex.action("exit_mode"))
end)
```

### `rex.call(method, params?)`
Invoke any server JSON-RPC method synchronously from a Lua handler and inspect the structured return value:

```lua title="init.lua"
rex.bind("ctrl+a>t", function()
  local current = rex.call("block.focused")
  local pane = rex.call("block.split", {
    block_id  = current.id,
    direction = "right",
    cwd       = current.cwd,
  })
  rex.call("block.send", {
    block_id = pane.id,
    text     = "go test ./...\n",
  })
end)
```

### `rex.client.queue(action, params?)`
Enqueue ordered UI operations on the invoking GUI client (such as focusing a pane, opening the command palette, showing a toast, or toggling sidebar visibility) without blocking the Lua script:

```lua title="init.lua"
rex.bind("ctrl+a>g", function()
  local pane = rex.call("block.split", {
    direction = "right",
    command   = { "lazygit" },
  })
  rex.client.queue("focus_block", { block_id = pane.id })
  rex.client.queue("toggle_zoom", { block_id = pane.id, state = true })
end)
```

## Ghostty Theme Compatibility

Rex natively loads **Ghostty theme files** (`background`, `foreground`, `cursor-color`, `selection-background`, and `palette = 0=#...` through `15=#...`).

```lua title="init.lua"
-- Load a built-in or Ghostty-format theme by name
rex.set("theme", "TokyoNight Storm")

-- Or switch automatically between light and dark OS appearance
rex.set("theme_dark",  "Catppuccin Mocha")
rex.set("theme_light", "Catppuccin Latte")

-- Override individual palette entries
rex.set("palette", {
  background = "#0b0d12",
  foreground = "#f3f4f6",
  cursor     = "#4da3ff",
})
```

You can also drop custom Ghostty theme files into `~/.config/rex/themes/` and reference them by filename.

## Reloading Safely

When you edit `init.lua`, validate and hot-reload without restarting your sessions:

```bash
rex config validate && rex config reload
```

If a syntax or runtime error is detected, Rex keeps the previous valid configuration active and reports the exact line number.
