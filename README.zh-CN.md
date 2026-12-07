# Rex（NSGo 跨平台终端复用器）

<p align="center">
  <a href="README.md">English</a> |
  <strong>简体中文</strong>
</p>

基于 [NSGo](https://github.com/nsgo-dev/nsgo) 与 `libghostty-vt` 构建的跨平台、服务端-客户端分离架构终端模拟器与持久化复用器，1:1 复刻 Rex 的核心体验。

## 核心特性

- **服务端-客户端分离**：常驻 `rex` 服务端托管所有 PTY、Session、Window、二叉树分屏、浮动层以及基于 `base/terminal.Mirror` 的实时镜像流。关闭或重启客户端不会中断后台运行的 Shell、构建任务或 AI 编码代理。
- **全平台原生运行**：纯 Go（零 cgo），通过 NSGo 与 `libghostty-vt` 覆盖 **macOS、Windows、Linux、iOS、Android arm64 与 Web/WASM**。
- **一等 AI 代理支持**：原生解析 OSC 7501 程序状态（`working`、`blocked`、`error`、`done`、`idle`）、OSC 7577 恢复记录、OSC 9/777 通知，并提供完整可编程 CLI（`rex run --wait`、`rex capture`、`rex send`、`rex send-key`、`rex events`、`rex wait`）。
- **Lua 5.1 配置与模态快捷键**：支持 `init.lua`（`rex.bind`、`rex.unbind`、`rex.mode`、`rex.action`、`rex.call`、`rex.client.queue`）、多键和弦（如 `ctrl+a>shift+\`）、独占模式（如 `repeat`）与热重载。
- **内建网络与文件能力**：支持 Unix Socket、TCP、WebSocket（移动端/浏览器）、SSH 传输、`rex cp` 文件传输与 `rex forward`（`-L`/`-R`）端口转发。

## Monorepo 结构

```
.
├── pkg/
│   ├── protocol/      # JSON-RPC 控制协议、二进制镜像/数据帧、Rex 数据模型
│   ├── layout/        # 二叉树分屏与浮动层布局引擎
│   ├── osc/           # 流式 OSC 7501 / 7577 / 9 / 777 / 7 / 0 / 2 解析器
│   ├── config/        # 沙箱化 Lua 5.1 init.lua 引擎与和弦/模态按键匹配器
│   ├── server/        # 常驻 Rex 服务端（Unix / TCP / WebSocket / stdio）
│   ├── client/        # 多传输客户端与 MirrorConn 适配器
│   └── cli/           # 完整 34 命令 Rex CLI
├── cmd/rex/           # 统一 Rex CLI 与服务端二进制入口
├── apps/
│   ├── terminal/      # 全平台 NSGo 原生桌面/移动/Web 应用
│   └── website/       # 双语官网（nsgo-website / TanStack Start + Solid + Bun）
└── docs/public/{en,zh}# 中英文文档
```

## 快速开始

### 构建与运行 CLI / 服务端

```sh
go build -o bin/rex ./cmd/rex
./bin/rex server start
./bin/rex new dev
./bin/rex split --split=right -- echo "Hello from Rex"
./bin/rex ls --json
```

### 运行原生终端 App

```sh
cd apps/terminal
go tool nsgo dev
```

### 构建官网

```sh
cd apps/website
bun install && bun run build
```

### 运行测试

```sh
go test -race ./pkg/... ./cmd/...
go tool nsgo test ./apps/terminal/...
```

## 许可证

[MIT](LICENSE)
