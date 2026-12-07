---
title: 架构与终端镜像
description: 深入解析 Weft 的服务端-客户端架构、base/terminal.Mirror 终端镜像、多传输协议、二分分屏树与纯 Go 零 cgo 设计。
---

Weft 采用清晰的 Go Monorepo 分层架构，在全部桌面端、移动端与 Web/WASM 目标上坚持 **纯 Go 零 cgo** 实现。

## 仓库模块结构

| 模块 | 职责 |
| --- | --- |
| `pkg/protocol` | JSON-RPC 2.0 控制协议、分帧二进制流（`weft.terminal.mirror.v1`、`weft.data.bytes.v1`）以及 Weft Schema 类型定义 |
| `pkg/layout` | 二分分屏树布局引擎、浮动悬浮图层、缩放状态与几何计算 |
| `pkg/osc` | 流式 OSC 解析器，覆盖 OSC 7501（程序状态）、OSC 7577（续跑记录）、OSC 9/777（通知）、OSC 7（工作目录）与 OSC 0/2（标题） |
| `pkg/config` | 嵌入式 Lua 5.1 配置引擎（`init.lua`、和弦前缀树、独占模式与 Ghostty 主题加载器） |
| `pkg/server` | 持久化 Weft 守护进程：PTY 生命周期、`base/terminal.Mirror` 镜像中心、Block Creators（`weft.terminal.shell`、`weft.fs`、`weft.tunnel.dial`、`weft.tunnel.listen`、`weft.onboarding`）、事件发布订阅、端口转发、文件传输、关闭撤销与焦点历史 |
| `pkg/client` | 多传输客户端（Unix、TCP、WebSocket、SSH）以及对接 `base/terminal.Options.Conn` 的 `MirrorConn` 适配器 |
| `pkg/cli` 与 `cmd/weft` | 统一 CLI 工具与无头服务端二进制 |
| `apps/terminal` | 基于 NSGo 构建的跨平台原生 GUI 应用（macOS、Linux、Windows、iOS、Android、Web/WASM） |

## 服务端-客户端终端镜像

与 `screen` / `tmux` 将转义序列再做一次嵌套转译不同，Weft 借助 NSGo 的 `base/terminal.Mirror`，在服务端与客户端之间直接同步 **`libghostty-vt` 终端状态镜像**：

1. **服务端 PTY 与 Mirror**：每个窗格（Block）在 `pkg/server` 中持有一个操作系统 PTY 及对应的 `base/terminal.Mirror` 实例。PTY 输出的每一字节都会同步流向两条路径：
   - `pkg/osc` 流式解析器（实时提取 OSC 7501 / 7577 / 7 / 9 / 777 元数据并发布到事件总线）；
   - 终端状态镜像（维护屏幕网格、回滚缓冲区、光标模式与脏区域增量）。
2. **分帧二进制传输（`pkg/protocol`）**：单条可靠传输连接被复用为两类逻辑通道：
   - **控制通道**：承载 JSON-RPC 2.0 请求、响应与实时事件推送（`session.*`、`window.*`、`block.*`、`layout.*`、`tunnel.*`、`fs.*`）。
   - **数据 / 镜像通道**：按附着窗格隔离的分帧二进制流，传输终端镜像快照、增量差异帧、键盘输入与窗口尺寸变更事件。
3. **客户端 `MirrorConn` 适配器（`pkg/client`）**：NSGo 图形界面将 `pkg/client.MirrorConn` 直接挂载到 `base/terminal.Options.Conn`。当手机或浏览器重新附着到运行中的会话时，服务端立刻下发完整镜像快照，首帧即可还原屏幕与回滚历史，不出现花屏或重绘残影。

```text
┌────────────────────────────────────────────────────────────────┐
│                     持久化 Weft 服务端                          │
│  PTY ──▶ pkg/osc (7501/7577/7/9) ──▶ 事件总线 (Pub/Sub)        │
│   │                                                            │
│   └──▶ base/terminal.Mirror ──▶ 二分分屏树与浮动图层            │
└───────────────────────────────┬────────────────────────────────┘
                                │ 分帧二进制流 + JSON-RPC 2.0
          ┌─────────────────────┼─────────────────────┐
          ▼                     ▼                     ▼
   Unix / 命名管道         TCP / SSH 隧道          WebSocket
          │                     │                     │
          ▼                     ▼                     ▼
  macOS / Linux / Win    iOS / Android / CLI     Web / WASM
    (NSGo 原生应用)          (MirrorConn)        (浏览器客户端)
```

## 多传输协议栈

`pkg/client` 与 `pkg/server` 在四种传输协议上复用同一套线协议：

- **Unix Domain Socket**：macOS 与 Linux 本地默认通道，亚毫秒级 IPC 延迟并具备文件系统权限隔离。
- **TCP**：适合局域网、Tailscale 或 WireGuard 内网直连。
- **WebSocket（`ws://` / `wss://`）**：面向 Web/WASM 浏览器客户端，并可轻松穿透 HTTPS 反向代理。
- **SSH（`ssh://user@host`）**：基于纯 Go 的 `golang.org/x/crypto/ssh` 连接远程主机，自动启动或定位远端 `weft server`，在同一条认证 SSH 通道内同时复用终端镜像、`weft cp` 文件传输与 `weft forward` 端口转发。

## 二分分屏树与浮动图层

`pkg/layout` 使用纯确定性数据结构管理窗口布局：

- **二分分屏树（Binary Split Tree）**：平铺窗口是一棵二叉树，内部节点记录切分轴（水平 / 垂直）与归一化比例 `(0.0, 1.0)`，叶子节点指向 `BlockID`。`split`、`move`、`swap`、`resize` 与 `kill` 均以原子操作更新树结构，并在 O(N) 时间内计算每个窗格的精确矩形坐标。
- **浮动图层（Floating Layer）**：每个窗口独立维护一组相对坐标 `(x, y, width, height)` 的悬浮窗格列表，便于在平铺工作区上方随时呼出临时终端、Git TUI 或 Agent 监控窗。
- **缩放、焦点历史与关闭撤销**：窗格缩放（Zoom）作为窗口级覆盖标记存在，不改动底层分屏树；焦点切换记录在有界历史栈中支持 `weft focus --back`；已关闭窗格保留在撤销环中，可通过 `undo_close` 无损恢复原布局。

## 纯 Go 零 cgo 设计

全仓强制 `CGO_ENABLED=0` 是 Weft 的核心工程约束：

- 仅凭标准 `go build` 与 `go tool nsgo build` 即可直接交叉编译 macOS、Linux、Windows、Android arm64 与 Web/WASM 产物。
- 彻底规避跨平台 C 工具链差异与无头 Linux 服务器的 glibc 版本耦合，做到单二进制即拷即用。
- 加密通信（`x/crypto/ssh`）、Lua 5.1 解释器、通过 NSGo 驱动的终端仿真以及 JSON-RPC 分帧协议均在纯 Go 运行时内稳定执行。
