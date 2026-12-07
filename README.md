# Rex (NSGo Terminal Multiplexer)

<p align="center">
  <strong>English</strong> |
  <a href="README.zh-CN.md">简体中文</a>
</p>

A cross-platform, server-client terminal emulator and persistent multiplexer built with [NSGo](https://github.com/nsgo-dev/nsgo) and `libghostty-vt`, modeled 1:1 on Rex.

## Highlights

- **Server-Client Separation**: Persistent `rex` server owns PTYs, sessions, windows, split trees, floating layers, and live `base/terminal.Mirror` streams. Close or restart any client without losing running shells, builds, or AI coding agents.
- **Native Across All Platforms**: Pure Go (zero cgo) native GUI powered by NSGo + `libghostty-vt` on **macOS, Windows, Linux, iOS, Android arm64, and Web/WASM**.
- **First-Class AI Agent Support**: Native OSC 7501 Program Status (`working`, `blocked`, `error`, `done`, `idle`), OSC 7577 Resume Records, OSC 9/777 Notifications, and full programmatic CLI (`rex run --wait`, `rex capture`, `rex send`, `rex send-key`, `rex events`, `rex wait`).
- **Lua 5.1 Configuration & Modal Keymaps**: `init.lua` with `rex.bind`, `rex.unbind`, `rex.mode`, `rex.action`, `rex.call`, `rex.client.queue`, multi-stroke chords (`ctrl+a>shift+\`), exclusive modes (`repeat`), and live hot-reload.
- **Built-in Networking**: Unix domain socket, TCP, WebSocket (for mobile/browser), SSH transport, `rex cp` tar file transfer, and `rex forward` (`-L`/`-R`) port forwarding.

## Monorepo Structure

```
.
├── pkg/
│   ├── protocol/      # JSON-RPC control protocol, binary mirror/data frames, Rex schema
│   ├── layout/        # Binary split tree & floating layer layout engine
│   ├── osc/           # Streaming OSC 7501 / 7577 / 9 / 777 / 7 / 0 / 2 parser
│   ├── config/        # Sandboxed Lua 5.1 init.lua engine & modal chord key matcher
│   ├── server/        # Persistent Rex server daemon (Unix / TCP / WebSocket / stdio)
│   ├── client/        # Multi-transport client & MirrorConn for base/terminal
│   └── cli/           # Complete 34-command Rex CLI
├── cmd/rex/           # Unified Rex CLI & headless server binary
├── apps/
│   ├── terminal/      # Cross-platform NSGo GUI app (macOS, Windows, Linux, iOS, Android, Web)
│   └── website/       # Official bilingual website (nsgo-website / TanStack Start + Solid + Bun)
└── docs/public/{en,zh}# Bilingual documentation
```

## Quick Start

### Build & Run CLI + Server

```sh
go build -o bin/rex ./cmd/rex
./bin/rex server start
./bin/rex new dev
./bin/rex split --split=right -- echo "Hello from Rex"
./bin/rex ls --json
```

### Run Native GUI App

```sh
cd apps/terminal
go tool nsgo dev
```

### Build Website

```sh
cd apps/website
bun install && bun run build
```

### Run Tests

```sh
go test -race ./pkg/... ./cmd/...
go tool nsgo test ./apps/terminal/...
```

## License

[MIT](LICENSE)
