---
title: Lua 配置与快捷键
description: 使用 Lua 5.1 编写 init.lua——配置实时生效选项、和弦快捷键、独占模式、Ghostty 主题与自定义脚本动作。
---

Weft 内置沙箱化、纯 Go 实现的 **Lua 5.1** 配置与动作脚本引擎（`pkg/config`）。启动时以及执行 `weft config reload` 时，Weft 会加载并求值 `~/.config/weft/init.lua`，并在不中断现有会话的前提下将配置实时应用到 GUI。

## 配置文件路径

| 平台 | 默认路径 |
| --- | --- |
| macOS / Linux | `~/.config/weft/init.lua`（遵循 `$WEFT_CONFIG` 与 `$XDG_CONFIG_HOME`） |
| Windows | `%AppData%\weft\init.lua` |

常用配置管理命令：

- `weft config path` — 打印当前生效的 `init.lua` 路径。
- `weft config init [--force] [PATH]` — 生成一份开箱即用的 `init.lua` 模板。
- `weft config get [KEY]` — 查看全部（或单个键）求值后的 Lua 设置项。
- `weft config check [PATH]`（别名 `validate`）— 校验语法、按键格式与前缀冲突，不影响当前配置。
- `weft config doctor` — 一站式检查 `init.lua`、服务端运行状态、自动 Shell 集成与原生 Agent Hook。
- `weft config reload` — 向运行中的 Weft 服务端与 GUI 热重载 `init.lua`。

## 核心 Lua API

### `weft.setting(key, value)`（别名 `weft.set`）

配置外观、终端仿真与窗格界面行为。`weft.setting(...)` 与别名 `weft.set(...)` 行为完全一致，加载或重载后直接在 GUI 实时生效：

```lua title="init.lua"
weft.setting("color_scheme", "dark")          -- "dark"、"light" 或 "system"
weft.setting("dark_theme", "TokyoNight")
weft.setting("light_theme", "GitHub Light Default")
weft.setting("font_family", "JetBrains Mono")
weft.setting("font_size", 13.5)               -- 9..32
weft.setting("cursor_style", "bar")           -- "block"、"bar" 或 "underline"
weft.setting("cursor_blink", true)
weft.setting("pane_headers", "auto")          -- "auto"、"always" 或 "never"
weft.setting("scrollback_mb", 10)             -- 1..256

-- weft.set(...) 与 weft.setting(...) 等价
weft.set("active_pane_border", true)
weft.set("inactive_pane_dimming", false)
weft.set("show_status_bar", true)

-- 桌面端 Quick Terminal、菜单栏托盘与远程控制守卫
weft.setting("quick_terminal_enabled", true)
weft.setting("quick_terminal_hotkey", "alt+grave") -- 默认：Alt+`
weft.setting("show_tray_icon", true)
weft.setting("allow_remote_control", true)         -- 设为 false 可阻止远程 UI 控制动作
```

其他支持实时应用的 GUI 设置键包括：`theme`（同时设置深/浅主题）、`tint_with_theme`、`language`、`minimum_contrast`、`option_as_meta`、`allow_clipboard_read`、`allow_clipboard_write`、`no_link_highlight`、`pane_padding_x`、`pane_padding_y`、`transparent`、`autobalance_splits`、`show_tab_activity` 与 `show_system_notifications`。

### Quick Terminal、菜单栏托盘与远程控制守卫

- **`quick_terminal_enabled`**（默认 `false`）与 **`quick_terminal_hotkey`**（默认 `"alt+grave"`）：在桌面端启用顶部停靠下拉式 Quick Terminal 面板（失焦自动隐藏），在任意应用中按下全局快捷键（或触发 `client.quick_terminal.toggle`）即可呼出或收起。
- **`show_tray_icon`**（默认 `false`）：在桌面菜单栏显示托盘图标并实时呈现 Agent 状态计数（存在阻塞审批时显示 `Weft (N!)`，运行中显示 `Weft (N)`），菜单内支持快速切换 Quick Terminal、跳转下一个未读 Agent、新建窗口与打开设置。
- **`allow_remote_control`**（默认 `true`）：作为 **远程控制守卫（Remote Control Guard）** 控制是否允许外部向本客户端派发远程 UI 动作（`client.perform`）。通过 `init.lua` 或 **设置 → 界面 → Allow Remote UI Control** 关闭后，远程 UI 控制请求会被拦截并弹出提示。

### `weft.bind(keySpec, actionName, args?)` 与 `weft.unbind(keySpec)`

注册或移除快捷键。`keySpec` 支持单步按键（如 `mod+d`、`shift+mod+z`）、用 `>` 拼接的多步和弦（如 `ctrl+a>|`、`ctrl+a>-`），以及带 `模式名/` 前缀的模式内绑定（如 `repeat/h`）。`mod` 修饰键在 macOS 上解析为 `cmd`，在 Linux/Windows 上解析为 `ctrl`。

```lua title="init.lua"
-- tmux 风格的 ctrl+a 前缀和弦分屏
weft.bind("ctrl+a>|", "pane.split", { direction = "right" })
weft.bind("ctrl+a>-", "pane.split", { direction = "below" })
weft.bind("ctrl+a>z", "pane.zoom")
weft.bind("ctrl+a>x", "pane.close")

-- 方向焦点切换
weft.bind("ctrl+a>h", "pane.focus", { direction = "left" })
weft.bind("ctrl+a>j", "pane.focus", { direction = "down" })
weft.bind("ctrl+a>k", "pane.focus", { direction = "up" })
weft.bind("ctrl+a>l", "pane.focus", { direction = "right" })

-- 常用内置动作绑定
weft.bind("shift+mod+t", "pane.undo_close")
weft.bind("ctrl+a>s",    "pane.swap_next")

-- 移除不需要的默认快捷键
weft.unbind("shift+mod+w")
```

:::tip[查看生效键位与可用动作]
运行 `weft keymap`（或 `weft keymap --mode repeat`）可查看从 `init.lua` 加载的全部快捷键、模式、配置代数与 SHA-256 哈希；运行 `weft actions` 可列出所有可用动作名。
:::

### `weft.mode(name, opts?)`

声明命名键盘模式，并用 `mode/key` 语法为该模式添加按键绑定。设置 `exclusive = true` 时，该模式下未绑定的按键不会透传给底层 PTY，直到触发 `client.mode.exit` 退出。非独占模式下还可通过 `blocked = { ... }` 屏蔽指定按键。

```lua title="init.lua"
-- 声明独占的 repeat 调整模式
weft.mode("repeat", { exclusive = true })

-- 按 ctrl+a>r 进入 repeat 模式
weft.bind("ctrl+a>r", "client.mode.enter", { name = "repeat" })

-- 使用 "模式名/按键" 注册模式内快捷键
weft.bind("repeat/h",      "pane.resize", { direction = "left", amount = 5 })
weft.bind("repeat/j",      "pane.resize", { direction = "down", amount = 5 })
weft.bind("repeat/k",      "pane.resize", { direction = "up", amount = 5 })
weft.bind("repeat/l",      "pane.resize", { direction = "right", amount = 5 })
weft.bind("repeat/escape", "client.mode.exit")
weft.bind("repeat/enter",  "client.mode.exit")
```

### `weft.action(specTable)`

注册自定义 Lua 动作。注册后的动作会自动出现在 GUI 命令面板的 **Lua** 分组中，也可通过 `weft.bind(...)` 绑定快捷键或使用 `weft do <name>` 触发。在 `run(ctx, args)` 回调内：

- `ctx` 包含当前上下文字段：`session_id`、`tab_id`、`pane_id`、`mode` 与 `client_id`。
- `weft.call(method, params?)` 同步调用任意服务端 JSON-RPC 方法并返回解码后的 Lua 表。
- `weft.client.queue(actionName, args?)` 向客户端追加有序动作队列，不阻塞脚本执行。

```lua title="init.lua"
weft.action({
  name = "workspace.dev",
  title = "打开开发分屏",
  description = "在右侧打开并排分屏",
  run = function(ctx)
    weft.client.queue("pane.split", { direction = "right" })
  end,
})

weft.action({
  name = "goto_session",
  title = "按序号切换会话",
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

## Ghostty 主题兼容

Weft 内置精选 Ghostty 配色主题，并原生解析 Ghostty 主题文件（支持 `background`、`foreground`、`cursor-color`、`selection-background` 与 `palette = 0=#...` 至 `15=#...`）：

```lua title="init.lua"
-- 跟随系统深浅外观自动切换不同的 Ghostty 主题
weft.setting("color_scheme", "system")
weft.setting("dark_theme", "TokyoNight Storm")
weft.setting("light_theme", "Catppuccin Latte")

-- 或统一为深色与浅色模式设置同一主题
weft.setting("theme", "Catppuccin Mocha")
```

也可以将自定义 Ghostty 主题文件放入 `~/.config/weft/themes/` 目录，直接按文件名引用。

## 导入 Ghostty、Kitty 与 Alacritty 配置

无需手动重写配置，一条命令即可将现有终端设置迁移为 Weft Lua 配置：

```bash
# 预览从 ~/.config/ghostty/config 转换出的 Lua 配置片段
weft import ghostty

# 直接追加写入 ~/.config/weft/init.lua
weft import ghostty --apply
weft import kitty --path ~/.config/kitty/kitty.conf --apply
weft import alacritty --apply
```

在桌面端也可以前往 **设置 → 界面 → Import Ghostty Config**（点击 `Import ~/.config/ghostty/config`），将 Ghostty 的字体、主题、光标样式、透明度、Option 键、回滚大小、内边距与剪贴板设置实时导入到当前界面。

## 工作区模板与回滚快照恢复

### 工作区模板（Workspace Recipes）

将任意会话的多标签页与分屏树布局（含终端命令、工作目录以及内置 Browser、Diff、Markdown、File 窗格）保存为可复用的 JSON 模板，存放在 `~/.config/weft/recipes/<name>.json`。内置三套开箱即用模板：

- **`agent-dev`** — 左侧运行编程 Agent，右上角运行开发服务器，右下角运行测试。
- **`agent-review`** — 左侧 Shell 终端，右侧并排打开实时 Git Diff 视图。
- **`web-preview`** — 左侧开发终端，右侧打开内置 localhost 浏览器分屏。

```bash
weft recipe list
weft recipe open agent-dev --dir ~/project
weft recipe save backend-dev --description "API, worker, and git diff"
weft recipe delete backend-dev
```

在桌面端命令面板中也可直接打开或保存模板（`client.recipe.open` / `client.recipe.save`）。

### 回滚快照恢复（Scrollback Snapshot Recovery）

`weft server` 只在运行期间保留会话。停止或重启它会结束所有会话，之后不会恢复。

桌面应用找不到 `weft` CLI 时会自己运行服务端。用 `weft server stop` 停止这个服务端会保存快照，退出应用则不会。应用下次自己运行服务端时，会用新的 Shell 恢复标签页、分屏与工作目录，并在 `--- restored session ---` 分隔线之前以暗化样式显示最多 150 行（24 KB）的历史输出。原来的命令不会重新运行，浮动窗格也不会恢复。

## 内置工作区窗格与实时侧边栏信息

Weft 将分屏树与侧边栏能力延伸到纯终端之外：

- **内置非终端分屏窗格**：在任意分屏树中直接打开原生 WebView **浏览器**（`weft browser open <url>`）、实时 **Git Diff** 查看器（`weft diff [--staged|--branch]`，支持 Unstaged / Staged / Last Commit 切换与复制/刷新，`--branch` 打开 Last Commit）、**Markdown 预览**（`weft markdown <file>`）以及带行号的 **只读文件查看器**（`weft view <file>`）。
- **侧边栏实时 Git 与监听端口**：侧边栏每个标签页自动展示当前聚焦窗格的 Git 分支名与脏工作区标记（`*`）；侧边栏 **PORTS** 区域实时列出本机监听端口筹码（如 `:3000`、`:5173`），点击即可在内置 WebView 浏览器分屏中打开对应 `http://127.0.0.1:<port>`。
- **拖拽重排会话与标签页**：在侧边栏纵向拖拽会话或标签页、在顶部标签栏横向拖拽标签页，即可在不中断进程的前提下调整工作区顺序。

## 校验与安全热重载

无需重启终端会话即可生成、查看、体检、校验并热重载配置：

```bash
# 生成默认配置模板 ~/.config/weft/init.lua
weft config init

# 查看生效设置
weft config get
weft config get dark_theme

# 体检配置、服务端状态、Shell 集成与 Agent Hook
weft config doctor

# 校验语法、按键格式与前缀冲突后热重载
weft config check && weft config reload
```

若 `init.lua` 存在语法或运行期错误，Weft 会保留上一份有效配置并报错定位。Lua 配置在沙箱 VM 中执行（禁用文件读写与 `os.execute`），默认求值超时 5 秒。
