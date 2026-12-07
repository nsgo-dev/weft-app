---
title: Lua 配置与快捷键
description: 使用 Lua 5.1 编写 init.lua——配置和弦快捷键、独占模式、Ghostty 主题与 JSON-RPC 自动化脚本。
---

Weft 内置纯 Go 实现的 **Lua 5.1** 配置与动作脚本引擎（`pkg/config`）。启动时以及执行 `weft config reload` 时，Weft 会加载并求值 `~/.config/weft/init.lua`。

## 配置文件路径

| 平台 | 默认路径 |
| --- | --- |
| macOS / Linux | `~/.config/weft/init.lua`（遵循 `$WEFT_CONFIG` 与 `$XDG_CONFIG_HOME`） |
| Windows | `%APPDATA%\weft\init.lua` |

可使用 `weft config path` 查看当前路径，`weft config init` 生成模板，`weft config validate` 在重载前校验语法与键位冲突。

## 核心 Lua API

### `weft.set(key, value)`
配置外观、终端仿真行为与服务端选项：

```lua title="init.lua"
weft.set("theme", "Catppuccin Mocha")
weft.set("font_family", "JetBrains Mono")
weft.set("font_size", 13.5)
weft.set("cursor_style", "bar")
weft.set("scrollback_lines", 20000)
weft.set("confirm_close", false)
```

### `weft.bind(chord, handler)` 与 `weft.unbind(chord)`
在默认键位表中注册或移除快捷键。支持单步按键（如 `cmd+d`、`alt+1`）与使用 `>` 拼接的多步和弦序列（如 `ctrl+a>shift+\`、`ctrl+a>c`）。

```lua title="init.lua"
-- tmux 风格的 ctrl+a 前缀和弦分屏
weft.bind("ctrl+a>shift+\\", weft.action("split_right"))
weft.bind("ctrl+a>-",        weft.action("split_down"))
weft.bind("ctrl+a>z",        weft.action("toggle_zoom"))
weft.bind("ctrl+a>x",        weft.action("kill_block"))

-- 方向焦点切换
weft.bind("ctrl+a>h", weft.action("focus_left"))
weft.bind("ctrl+a>j", weft.action("focus_down"))
weft.bind("ctrl+a>k", weft.action("focus_up"))
weft.bind("ctrl+a>l", weft.action("focus_right"))

-- 解绑不需要的默认快捷键
weft.unbind("ctrl+shift+w")
```

:::tip[查看解析后的生效键位]
随时运行 `weft keymap`，即可查看从 `init.lua` 加载的全部快捷键、和弦前缀与模式切换规则。
:::

### `weft.action(name, params?)`
声明式引用任意内置服务端或客户端动作（可通过 `weft actions` 列出全部可用动作），并传入可选的 Lua 参数表：

```lua
weft.bind("cmd+shift+t", weft.action("undo_close"))
weft.bind("cmd+k",       weft.action("clear_scrollback"))
weft.bind("ctrl+a>f",    weft.action("toggle_float", { width = 0.72, height = 0.65 }))
```

### `weft.mode(name, opts?, define)`
定义命名键盘模式。设置 `exclusive = true` 后，键盘输入会被锁定在当前模式内，不再透传给底层 PTY，直到触发 `exit_mode`（或配合 `one_shot = true` 单次触发后自动退出）。

```lua title="init.lua"
-- 按 ctrl+a>r 进入独占的 repeat 调整模式
weft.bind("ctrl+a>r", weft.mode("repeat"))

weft.mode("repeat", { exclusive = true }, function(m)
  -- 无需重复按 ctrl+a，连续微调分屏尺寸
  m.bind("h", weft.action("resize_left",  { step = 4 }))
  m.bind("j", weft.action("resize_down",  { step = 2 }))
  m.bind("k", weft.action("resize_up",    { step = 2 }))
  m.bind("l", weft.action("resize_right", { step = 4 }))

  -- 在 repeat 模式内交换窗格位置
  m.bind("shift+h", weft.action("swap_left"))
  m.bind("shift+l", weft.action("swap_right"))

  -- 退出模式，恢复正常终端输入
  m.bind("escape", weft.action("exit_mode"))
  m.bind("enter",  weft.action("exit_mode"))
end)
```

### `weft.call(method, params?)`
在 Lua 回调函数中同步调用任意服务端 JSON-RPC 方法并读取结构化返回值：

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
向触发快捷键的 GUI 客户端追加有序 UI 操作队列（如聚焦指定窗格、打开命令面板、弹出提示或切换缩放），不阻塞 Lua 脚本执行：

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

## Ghostty 主题兼容

Weft 原生解析 **Ghostty 配色主题文件**（支持 `background`、`foreground`、`cursor-color`、`selection-background` 与 `palette = 0=#...` 到 `15=#...`）。

```lua title="init.lua"
-- 按名称加载内置或 Ghostty 格式主题
weft.set("theme", "TokyoNight Storm")

-- 或跟随系统浅色/深色外观自动切换
weft.set("theme_dark",  "Catppuccin Mocha")
weft.set("theme_light", "Catppuccin Latte")

-- 按需微调单项配色
weft.set("palette", {
  background = "#0b0d12",
  foreground = "#f3f4f6",
  cursor     = "#4da3ff",
})
```

你也可以将自定义 Ghostty 主题文件放入 `~/.config/weft/themes/` 目录，直接按文件名引用。

## 安全热重载

编辑完 `init.lua` 后，无需重启任何会话即可校验并热重载：

```bash
weft config validate && weft config reload
```

如果检测到语法或运行期错误，Weft 会保留上一份有效配置并精确指出错误行号。
