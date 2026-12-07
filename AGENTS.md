# Weft (NSGo Terminal Multiplexer)

A cross-platform, server-client terminal emulator and persistent multiplexer built with [NSGo](https://github.com/nsgo-dev/nsgo) and `libghostty-vt`.

## Monorepo Layout

- `pkg/protocol` — JSON-RPC control protocol, framed binary data/mirror streams, and Weft schema types.
- `pkg/layout` — Binary split-tree and floating-layer layout engine.
- `pkg/osc` — Streaming parser for Weft OSC extensions (OSC 7501 Program Status, OSC 7577 Resume Records, OSC 9/777 Notifications, OSC 7 CWD, OSC 0/2 Title).
- `pkg/config` — Lua 5.1 configuration & action scripting engine (`init.lua`, `weft.bind`, `weft.unbind`, `weft.mode`, `weft.action`, `weft.call`, `weft.client.queue`).
- `pkg/server` — Persistent Weft server daemon (Unix socket, TCP, WebSocket, PTY + `base/terminal.Mirror`, block creators, event pub/sub, tunnels, filesystem transfer, undo close, focus history).
- `pkg/client` — Multi-transport client (Unix, TCP, WebSocket, SSH) and `MirrorConn` adapter for `base/terminal.Options.Conn`.
- `pkg/cli` & `cmd/weft` — Complete Weft CLI and headless server binary.
- `apps/terminal` — Native cross-platform NSGo GUI app (macOS, Linux, Windows, iOS, Android, Web/WASM).
- `apps/website` — Official website built with `nsgo-website` (TanStack Start + Solid + Bun).
- `docs/public/{en,zh}` — Bilingual user and developer documentation.

## Rules

- Stay pure Go with zero cgo across macOS, Windows, Linux, Android arm64, and Web/WASM.
- Never touch or collide with a user's live `~/Library/Application Support/weft/server.sock` during tests; isolate via `--socket` / `WEFT_SOCKET` / temp dirs.
- Report any NSGo framework bugs or missing capabilities to `nsgo-dev/nsgo`, implement & merge upstream fixes, and update `go.mod`.
