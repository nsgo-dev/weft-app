---
title: 快速开始
description: 安装 Weft、启动持久化服务端守护进程、运行原生跨平台 GUI 应用并创建你的第一个复用会话。
---

几分钟内即可在 macOS、Linux、Windows 或 Web/WASM 上运行 Weft。

## 环境要求

- **Go 1.24+**（纯 Go 构建，无需 C 编译器或 `CGO_ENABLED=1`）
- **NSGo 工具链**（`go tool nsgo`，已通过 `go.mod` 自动管理）

## 安装 CLI 与服务端

克隆仓库并编译统一的 `weft` CLI 与持久化服务端二进制：

```bash
git clone https://github.com/nsgo-dev/terminal-app.git
cd terminal-app

# 编译纯 Go 零 cgo 的 CLI 与无头服务端二进制
CGO_ENABLED=0 go build -o ./bin/weft ./cmd/weft

# 可选：安装到 PATH
go install ./cmd/weft
```

验证安装结果：

```bash
weft version
```

## 启动持久化服务端

在后台启动本地 Weft 守护进程。macOS 与 Linux 默认监听用户级 Unix Domain Socket，同时支持开启 TCP 或 WebSocket 端口：

```bash
# 后台启动本地服务端
weft server start

# 查看运行状态、PID 与 Socket 路径
weft server status
```

:::note[隔离实例与自定义 Socket]
在开发或运行测试时，请使用 `--socket /path/to/weft.sock` 或设置 `WEFT_SOCKET` 环境变量，避免与个人日常会话冲突。
:::

### 开启 TCP 或 WebSocket（远程与浏览器访问）

如需从远程桌面、移动设备或 Web/WASM 客户端直接接入：

```bash
# 前台运行无头服务端，同时监听 Unix Socket 与 WebSocket
weft server run \
  --socket ~/.local/share/weft/server.sock \
  --ws 127.0.0.1:7500
```

若通过 SSH 访问远程主机，则无需额外暴露端口——直接使用 `weft --server ssh://user@hostname`（或设置 `WEFT_SERVER=ssh://user@hostname`）即可自动建立隧道并接入。

## 创建第一个会话

使用 CLI 创建会话、分屏并查看当前状态：

```bash
# 在当前目录创建名为 dev 的会话
weft new --name dev --cwd .

# 向右分屏创建一个新窗格
weft split --split=right

# 列出所有会话、窗口与窗格
weft ls
```

## 启动原生 GUI 客户端

从 `apps/terminal` 启动 NSGo 原生应用，它会自动发现并附着到正在运行的 `weft server`：

### macOS、Linux 与 Windows

```bash
# 通过 NSGo 直接运行原生桌面端
go tool nsgo run ./apps/terminal

# 或打包独立原生应用
go tool nsgo build ./apps/terminal
```

### Web / WASM

在浏览器中运行完整 Weft 客户端并通过 WebSocket 镜像连接服务端：

```bash
go tool nsgo run --target wasm ./apps/terminal
```

### iOS 与 Android

```bash
# 构建 iOS 模拟器或真机应用
go tool nsgo build --target ios ./apps/terminal

# 构建 Android arm64 原生应用（纯 Go 零 cgo）
go tool nsgo build --target android ./apps/terminal
```

## Shell 补全与 Terminfo

安装 `weft` terminfo 定义并开启 Shell 自动补全，以获得完整的颜色与键盘协议体验：

```bash
# 安装 weft terminfo
weft terminfo install

# 启用 Shell 补全（支持 bash / zsh / fish）
source <(weft completion zsh)
```

## 初始化 Lua 配置

生成 `~/.config/weft/init.lua`（或通过 `WEFT_CONFIG` 指定路径）配置配色主题、字体与和弦快捷键，并执行校验：

```bash
weft config init
weft config validate
```

更多键位编排、独占模式与 RPC 脚本文档请参见[Lua 配置与快捷键](config/)。
