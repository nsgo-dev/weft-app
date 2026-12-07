---
title: CLI 参考
description: Rex 全部命令行子命令、全局连接参数与 JSON 自动化接口完整参考。
---

`rex` CLI 通过 JSON-RPC 控制协议与本地或远程 Rex 服务端通信。所有子命令均支持 `--json` 结构化输出，便于 Shell 脚本与 AI 编程 Agent 调用。

## 全局参数

| 参数 | 环境变量 | 说明 |
| --- | --- | --- |
| `--socket <path>` | `REX_SOCKET` | 指定 Unix Domain Socket 路径 |
| `--host <uri>` | `REX_HOST` | 指定已保存主机名或连接 URI（`unix://`、`tcp://`、`ws://`、`wss://`、`ssh://`） |
| `--session <id\|name>` | `REX_SESSION` | 指定目标会话 ID 或名称 |
| `--window <id>` | `REX_WINDOW` | 指定目标窗口（标签页）ID |
| `--block <id>` | `REX_BLOCK` | 指定目标窗格（Block）ID |
| `--json` | — | 以机器可读 JSON 格式输出 |
| `--timeout <dur>` | — | RPC 请求超时时间（如 `10s`） |

## 工作区与命令执行

### `rex new`
创建新会话（或在现有会话内新建窗口），可选直接启动初始命令。

```bash
rex new --name backend --cwd ~/api -- go run ./cmd/server
```

### `rex ls`
列出所有活动会话、窗口、窗格、工作目录、标题及 OSC 7501 程序状态。

```bash
rex ls
rex ls --json
```

### `rex run`
在新建或指定窗格中执行命令。加上 `--wait` 会阻塞等待命令结束并返回退出码。

```bash
rex run --block blk_01j9 --wait -- go test -race ./...
```

### `rex split`
在二分分屏树中切分当前或指定窗格（`--split=right|left|up|down`、`--ratio`、`--cwd`、`--float`）。

```bash
rex split --split=right --ratio 0.45 --cwd ~/project
```

### `rex do`
直接在服务端或当前聚焦客户端上触发内置或 Lua 定义的命名动作。

```bash
rex do toggle_zoom
rex do undo_close
```

### `rex send`
向指定窗格的 PTY 写入原始或 UTF-8 文本，加上 `--enter` 自动追加回车。

```bash
rex send blk_01j9 "git status" --enter
```

### `rex send-key`
向窗格发送结构化按键事件（支持修饰键、功能键与 Kitty 键盘协议编码）。

```bash
rex send-key blk_01j9 ctrl+c
rex send-key blk_01j9 escape
```

### `rex capture`
抓取窗格当前可见屏幕或回滚缓冲区内容，支持纯文本、ANSI 与 JSON 行输出。

```bash
rex capture blk_01j9 --lines 120
rex capture blk_01j9 --scrollback --ansi
```

### `rex kill`
终止指定窗格、窗口或整个会话（可选 `--force` / `--signal`）。

```bash
rex kill blk_01j9
rex kill --session dev
```

### `rex open`
通过附着的客户端调用宿主机原生打开方式打开 URL 或本地文件。

```bash
rex open https://localhost:5173
rex open ./coverage.html
```

## 文件传输与端口转发

### `rex cp`
直接复用 Rex 分帧二进制通道在本地与远程服务端之间拷贝文件或目录，无需另开 `scp` / `sftp`。

```bash
rex cp ssh://ops@prod:/var/log/app.log ./app.log
rex cp ./build.tar.gz ssh://ops@prod:/tmp/
```

### `rex forward`
在当前 Rex 连接之上创建和管理本地/远程 TCP 或 Unix 端口转发隧道。

```bash
rex forward 8080:127.0.0.1:8080
rex forward ls
rex forward rm fwd_01
```

## 布局与导航

### `rex focus`
将焦点移动到指定窗格 ID、相邻方向（`left`、`right`、`up`、`down`），或在焦点历史栈中前进/后退（`--back`、`--forward`）。

```bash
rex focus left
rex focus blk_01ja
rex focus --back
```

### `rex zoom`
切换当前或指定窗格的临时全屏缩放状态，不破坏原有分屏树结构。

```bash
rex zoom
rex zoom --block blk_01j9 --state on
```

### `rex move`
将窗格移动到分屏树其他位置、跨窗口迁移，或在平铺层与浮动层之间切换。

```bash
rex move blk_01j9 --to right
rex move blk_01j9 --float
```

### `rex swap`
在不中断进程的前提下交换两个窗格在分屏树中的位置。

```bash
rex swap blk_01j9 blk_01ja
```

### `rex resize`
沿指定方向（`left`、`right`、`up`、`down`）调整分屏比例，或设置浮动窗格几何尺寸。

```bash
rex resize right --amount 8
rex resize --block blk_01j9 --ratio 0.6
```

## 资源对象管理

### `rex session`
管理会话生命周期与撤销恢复（`ls`、`new`、`rename`、`kill`、`attach`、`undo-close`）。

```bash
rex session rename dev api-refactor
rex session undo-close
```

### `rex window`
管理会话内的窗口标签页（`ls`、`new`、`rename`、`focus`、`kill`、`next`、`prev`）。

```bash
rex window new --name logs
rex window rename win_02 tests
```

### `rex block`
底层窗格检查与控制命令（`ls`、`info`、`title`、`cwd`、`status`、`clear`、`kill`）。

```bash
rex block info blk_01j9 --json
```

### `rex client`
查看所有已连接的 GUI / CLI 客户端、视口尺寸，或向客户端发送交互动作（`ls`、`info`、`focus`、`notify`）。

```bash
rex client ls --json
```

## 事件订阅、等待与原始协议

### `rex events`
以 NDJSON 流式订阅服务端实时事件——包括布局变更、窗格生命周期、OSC 7501 程序状态、OSC 7577 续跑记录与系统通知。

```bash
rex events --filter program_status,notification --json
```

### `rex wait`
阻塞等待条件达成：进程退出、OSC 7501 进入指定状态（`done`、`blocked`、`error`、`idle`）或输出匹配目标模式。

```bash
rex wait blk_01j9 --status done,blocked --timeout 5m
```

### `rex api`
从命令行直接调用 `pkg/server` 暴露的任意 JSON-RPC 2.0 原始方法。

```bash
rex api session.list '{}'
rex api block.split '{"direction":"right"}'
```

### `rex actions`
列出全部已注册的内置动作与 Lua 自定义动作，包括描述与参数定义。

```bash
rex actions --json
```

## 服务端、配置与环境工具

### `rex server`
管理持久化 Rex 守护进程（`start`、`stop`、`restart`、`run`、`status`、`logs`）。

```bash
rex server start
rex server status --json
rex server stop
```

### `rex config`
初始化、查看路径、校验或热重载 `~/.config/rex/init.lua`（`init`、`path`、`validate`、`reload`、`get`）。

```bash
rex config validate
rex config reload
```

### `rex keymap`
查看从 Lua 配置解析出的生效快捷键、和弦前缀与独占模式映射。

```bash
rex keymap
rex keymap --mode repeat
```

### `rex hosts`
管理常用远程主机连接配置（SSH、TCP、WebSocket），支持列出、添加、连通性测试与删除。

```bash
rex hosts ls
rex hosts add prod ssh://ops@10.0.4.12
```

### `rex whoami`
打印当前子 PTY 继承的 Rex 上下文（`REX_SESSION`、`REX_WINDOW`、`REX_BLOCK`、`REX_SOCKET` 与服务端标识）。

```bash
rex whoami --json
```

### `rex terminfo`
输出或安装 `rex` 的 terminfo 定义（`show`、`install`）。

```bash
rex terminfo install
```

### `rex completion`
生成 `bash`、`zsh`、`fish` 或 `powershell` 的命令行自动补全脚本。

```bash
rex completion zsh > "${fpath[1]}/_rex"
```

### `rex skill`
安装、查看或移除 Rex AI Agent Skill 指南（`setup`、`remove`、`show`），让编程 Agent 自动掌握 Rex 操作方法。

```bash
rex skill setup
```

### `rex version`
显示 Rex CLI 版本、协议修订号、Go 运行时版本及目标平台架构。

```bash
rex version --json
```
