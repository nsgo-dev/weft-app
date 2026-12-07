# Rex (NSGo Terminal Multiplexer)

A cross-platform, server-client terminal emulator and persistent multiplexer built with [NSGo](https://github.com/nsgo-dev/nsgo) and `libghostty-vt`, modeled 1:1 on Rex.

## Monorepo Layout

- `pkg/protocol` — JSON-RPC control protocol, framed binary data/mirror streams, and Rex schema types.
- `pkg/layout` — Binary split-tree and floating-layer layout engine.
- `pkg/osc` — Streaming parser for Rex OSC extensions (OSC 7501 Program Status, OSC 7577 Resume Records, OSC 9/777 Notifications, OSC 7 CWD, OSC 0/2 Title).
- `pkg/config` — Lua 5.1 configuration & action scripting engine (`init.lua`, `rex.bind`, `rex.unbind`, `rex.mode`, `rex.action`, `rex.call`, `rex.client.queue`).
- `pkg/server` — Persistent Rex server daemon (Unix socket, TCP, WebSocket, PTY + `base/terminal.Mirror`, block creators, event pub/sub, tunnels, filesystem transfer, undo close, focus history).
- `pkg/client` — Multi-transport client (Unix, TCP, WebSocket, SSH) and `MirrorConn` adapter for `base/terminal.Options.Conn`.
- `pkg/cli` & `cmd/rex` — Complete Rex CLI and headless server binary.
- `apps/terminal` — Native cross-platform NSGo GUI app (macOS, Linux, Windows, iOS, Android, Web/WASM).
- `apps/website` — Official website built with `nsgo-website` (TanStack Start + Solid + Bun).
- `docs/public/{en,zh}` — Bilingual user and developer documentation.

## Rules

- Stay pure Go with zero cgo across macOS, Windows, Linux, Android arm64, and Web/WASM.
- Never touch or collide with a user's live `~/Library/Application Support/rex/server.sock` during tests; isolate via `--socket` / `REX_SOCKET` / temp dirs.
- Report any NSGo framework bugs or missing capabilities to `nsgo-dev/nsgo`, implement & merge upstream fixes, and update `go.mod`.
