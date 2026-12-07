---
title: Architecture & Mirroring
description: Deep dive into Weft's server-client architecture, base/terminal.Mirror, multi-transport networking, binary split trees, and pure-Go zero-cgo design.
---

Weft is engineered as a clean monorepo of composable Go packages with **zero cgo** across every desktop, mobile, and Web/WASM target.

## Monorepo Package Layout

| Package | Responsibility |
| --- | --- |
| `pkg/protocol` | JSON-RPC 2.0 control messages, framed binary streams (`weft.terminal.mirror.v1`, `weft.data.bytes.v1`), and Weft schema types |
| `pkg/layout` | Binary split-tree layout engine, floating overlay layer, zoom state, and geometry math |
| `pkg/osc` | Streaming parser for OSC 7501 (Program Status), OSC 7577 (Resume Records), OSC 9/777 (Notifications), OSC 7 (CWD), and OSC 0/2 (Title) |
| `pkg/config` | Embedded Lua 5.1 configuration engine (`init.lua`, chord trie, exclusive modes, Ghostty theme loader) |
| `pkg/server` | Persistent Weft daemon: PTY lifecycle, `base/terminal.Mirror` hub, block creators (`weft.terminal.shell`, `weft.fs`, `weft.tunnel.dial`, `weft.tunnel.listen`, `weft.onboarding`), pub/sub event bus, port tunnels, file transfer, undo-close, and focus history |
| `pkg/client` | Multi-transport client (Unix, TCP, WebSocket, SSH) and `MirrorConn` adapter for `base/terminal.Options.Conn` |
| `pkg/cli` & `cmd/weft` | Unified CLI and headless server binary |
| `apps/terminal` | Native cross-platform NSGo GUI client (macOS, Linux, Windows, iOS, Android, Web/WASM) |

## Server-Client Terminal Mirroring

Instead of forwarding raw escape sequences through a nested multiplexer layer like `screen` or `tmux`, Weft runs **`libghostty-vt` terminal state mirroring** cleanly between server and client using NSGo's `base/terminal.Mirror`:

1. **Server-Side PTY & Mirror**: Each block owns an OS PTY paired with a `base/terminal.Mirror` instance inside `pkg/server`. Every byte read from the PTY is fed simultaneously into:
   - the `pkg/osc` streaming parser (extracting live OSC 7501/7577/7/9/777 metadata), and
   - the terminal mirror state, which tracks screen grids, scrollback, cursor modes, and dirty updates.
2. **Framed Binary Stream (`pkg/protocol`)**: Each client connection multiplexes a single reliable transport into:
   - **Control channel**: JSON-RPC 2.0 requests, responses, and pub/sub event notifications (`session.*`, `window.*`, `block.*`, `layout.*`, `tunnel.*`, `fs.*`).
   - **Data / Mirror channels**: Binary framed streams per attached block carrying compressed terminal mirror snapshots, incremental deltas, keyboard input, and resize events.
3. **Client-Side `MirrorConn` Adapter (`pkg/client`)**: The NSGo GUI wires `pkg/client.MirrorConn` directly into `base/terminal.Options.Conn`. When a client attaches to an already-running session (even from a phone or browser), the server sends an immediate mirror snapshot so the screen appears complete on frame one—no garbled redraws or missing scrollback.

```text
┌────────────────────────────────────────────────────────────────┐
│                     Persistent Weft Server                     │
│  PTY ──▶ pkg/osc (7501/7577/7/9) ──▶ Event Bus (Pub/Sub)       │
│   │                                                            │
│   └──▶ base/terminal.Mirror ──▶ Layout Tree & Floating Layer   │
└───────────────────────────────┬────────────────────────────────┘
                                │ Framed Binary + JSON-RPC 2.0
          ┌─────────────────────┼─────────────────────┐
          ▼                     ▼                     ▼
    Unix / Named Pipe      TCP / SSH Tunnel       WebSocket
          │                     │                     │
          ▼                     ▼                     ▼
   macOS / Linux / Win    iOS / Android / CLI     Web / WASM
    (NSGo Native App)       (MirrorConn)        (Browser Client)
```

## Multi-Transport Stack

`pkg/client` and `pkg/server` share the exact same wire protocol across four transports:

- **Unix Domain Sockets**: Default on macOS and Linux for sub-millisecond local IPC with filesystem permission isolation.
- **TCP**: Direct LAN or VPN attachment (e.g., over Tailscale or WireGuard).
- **WebSocket (`ws://` / `wss://`)**: Enables browser-based Web/WASM clients and traversal through HTTPS reverse proxies.
- **SSH (`ssh://user@host`)**: Uses pure-Go `golang.org/x/crypto/ssh` to connect to a remote host, automatically start or locate the remote `weft server`, and tunnel the framed protocol over an SSH channel—also carrying `weft cp` file transfers and `weft forward` tunnels over the same authenticated connection.

## Binary Split Trees & Floating Layers

Layout management lives in `pkg/layout` as pure, deterministic data structures:

- **Binary Split Tree**: Every tiled window is a tree where internal nodes store a split axis (`horizontal` or `vertical`) and normalized ratio `(0.0, 1.0)`, and leaf nodes reference a `BlockID`. Operations like `split`, `move`, `swap`, `resize`, and `kill` mutate the tree atomically and recalculate pixel/cell rectangles in O(N).
- **Floating Layer**: Each window also carries an ordered list of floating overlay blocks with relative geometry `(x, y, width, height)` so scratchpads, git TUIs, or agent monitors can float above tiled panes.
- **Zoom, Focus History & Undo Close**: Zooming a block marks a window-level override without mutating the underlying split tree. Focus transitions are pushed onto a bounded history stack (`weft focus --back`), and closed panes/windows are retained in an undo ring so `undo_close` restores layout geometry cleanly.

## Pure Go, Zero cgo

Keeping `CGO_ENABLED=0` across the entire repository is a hard architectural rule:

- Cross-compilation for macOS, Linux, Windows, Android arm64, and Web/WASM works out of the box with standard `go build` and `go tool nsgo build`.
- No platform C toolchain mismatches, no glibc version pinning on headless Linux servers, and reproducible single-binary deployments.
- All cryptography (`x/crypto/ssh`), Lua 5.1 interpretation, terminal VT emulation via NSGo, and JSON-RPC framing execute cleanly in Go.
