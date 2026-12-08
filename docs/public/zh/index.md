---
title: 简介
description: Weft 概览——基于 NSGo 与 libghostty-vt 打造的跨平台持久化服务端-客户端终端复用器。
---

**Weft** 是基于 [NSGo](https://github.com/nsgo-dev/nsgo) 与 `libghostty-vt` 构建的跨平台、服务端-客户端架构终端模拟器与持久化复用器。它将长生命周期的终端会话与所有 GUI、CLI 客户端解耦，让 Shell、构建任务和 AI 编程 Agent 在窗口关闭、网络切换和跨设备接入时持续运行。

## 为什么选择 Weft？

传统终端模拟器将 UI 进程与 PTY 强绑定——关闭窗口就会终止所有子进程。而 `tmux` 等传统终端复用器虽然解决了持久化问题，却不得不引入嵌套转义序列转译，既缺乏原生桌面/移动端体验，也缺少面向 AI Agent 的结构化状态与控制接口。

Weft 用一套纯 Go 零 cgo 架构将两者合二为一：

- **持久化服务端守护进程（`weft server`）**：统一托管所有 PTY、二分分屏树、浮动图层、回滚缓冲区与 OSC/Agent 状态流，支持多客户端实时镜像同步。
- **通过 NSGo 接入原生 `libghostty-vt` 仿真**：完整支持现代终端协议（24 位真彩色、Kitty 图形与键盘协议、同步刷新、超链接、宽字符字素簇），全平台零 cgo。
- **8 款 AI Agent 实时检测与一键审批**：内置零配置检测（`pkg/agent`）覆盖 Claude Code、Codex、Gemini CLI、OpenCode、Aider、Goose、Amp 与 Cursor Agent，配合原生 Hook、OSC 7501/7577 以及桌面/移动端一键 **允许（`y`）** / **拒绝（`n`）**。
- **内置终端效率工具**：Terminal Inspector（终端检查器）、命令片段（Snippets，含标签与自动执行）、快速选取（Quick-Select）、多窗格广播输入（Broadcast Input）、只读锁定（Read-Only Lock）、布局预设（Layout Presets）与 Vim 复制模式（Copy Mode）。
- **可编程 Lua 5.1 配置**：在 `~/.config/weft/init.lua` 中配置实时生效选项（`weft.setting`）、和弦快捷键（`ctrl+a>|`）、独占模式（`repeat`）、Ghostty 配色主题以及 JSON-RPC 自定义动作。
- **多传输协议互联**：本地走 Unix Domain Socket，远程支持 TCP、WebSocket（`ws://` / `wss://` 配合扫码配对与单设备 Bearer Token）以及桌面端 OpenSSH stdio 桥接（`ssh -T ... weft server stdio`），内置端口转发（`weft forward`）与文件传输（`weft cp`）。

## 跨平台支持

服务端、传输层、布局引擎、Lua 虚拟机与 NSGo 图形界面均为 **纯 Go 零 cgo** 实现，覆盖所有主流平台：

| 平台 | 形态 | 主要传输方式 |
| --- | --- | --- |
| **macOS**（Apple Silicon 与 Intel） | NSGo 原生桌面端 + `weft` CLI 与服务端 | Unix Socket、OpenSSH（`ssh://`）、TCP、WebSocket |
| **Linux**（amd64 与 arm64） | NSGo 原生桌面端 + 无头 `weft server` | Unix Socket、OpenSSH（`ssh://`）、TCP、WebSocket |
| **Windows**（amd64 与 arm64） | NSGo 原生桌面端 + `weft` CLI 与服务端 | 命名管道 / TCP、OpenSSH（`ssh://`）、WebSocket |
| **iOS**（iPhone 与 iPad） | NSGo 原生触控客户端 | WebSocket（`ws://` / `wss://` + 扫码配对与 Token） |
| **Android**（arm64） | NSGo 原生触控客户端 | WebSocket（`ws://` / `wss://` + 扫码配对与 Token） |
| **Web / WASM** | 浏览器端 NSGo 客户端 | WebSocket（`ws://` / `wss://`） |

:::tip[一个服务端，多块屏幕实时同步]
macOS 桌面端、通过 WebSocket 配对连接的手机和平板以及后台自动化 CLI 可以同时附着到同一个 Weft 会话。每个客户端均通过 `base/terminal.Mirror` 实时同步终端帧状态。
:::

## 核心概念

Weft 将工作区抽象为四个层次：

1. **Session（会话）**：命名工作区容器（例如 `api-refactor` 或 `prod-ops`），包含独立的工作目录、环境变量和窗口列表。
2. **Window（窗口 / 标签页）**：会话内的标签页，持有一棵平铺窗格的二分分屏树以及可选的浮动悬浮图层。
3. **Block（窗格 / 块）**：由 PTY（或自定义 Block Creator）驱动的独立终端表面，拥有唯一 ID（如 `blk_01j9`）、独立的 `libghostty-vt` 镜像状态、当前目录、标题与实时程序/Agent 状态。
4. **Client（客户端）**：通过 JSON-RPC 控制协议和分帧二进制数据流接入的任意 GUI 窗口、CLI 命令或自动化 Agent。

## 下一步

- 阅读[快速开始](quick-start/)，安装 Weft、启动服务端并创建第一个会话。
- 查看[移动端与扫码配对](mobile/)，将 iOS 或 Android 设备快速接入桌面端。
- 查阅[CLI 参考](cli/)，了解全部子命令与 `--json` 自动化参数。
- 通过[Lua 配置与快捷键](config/)定制实时配置、和弦键位、独占模式与 Ghostty 主题。
- 查看[AI Agent 集成与 OSC 7501](agents/)，启用 8 款 Agent 状态监测与原生 Hook。
- 深入[架构与终端镜像](architecture/)，理解服务端镜像、传输层与零 cgo 设计。
