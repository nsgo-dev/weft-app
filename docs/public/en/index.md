---
title: Introduction
description: Overview of Weft — a persistent, cross-platform server-client terminal multiplexer powered by NSGo and libghostty-vt.
---

**Weft** is a cross-platform, server-client terminal emulator and persistent multiplexer built with [NSGo](https://github.com/nsgo-dev/nsgo) and `libghostty-vt`. It separates long-lived terminal sessions from every GUI and CLI client so your shells, builds, and AI coding agents keep running across window restarts, network switches, and devices.

## Why Weft?

Traditional terminal emulators couple the UI process to every PTY—closing the app tears down every running shell. Traditional multiplexers like `tmux` solve persistence, but force terminal emulation through nested escape translation and lack native desktop/mobile UX or structured APIs for AI agents.

Weft unifies both worlds in a single pure-Go architecture:

- **Persistent Server Daemon (`weft server`)**: Owns every PTY, binary split tree, floating layer, scrollback buffer, and OSC/agent state stream. Multiple clients stay in sync simultaneously via live terminal mirroring.
- **Native `libghostty-vt` Emulation via NSGo**: Modern VT emulation (24-bit color, Kitty graphics & keyboard protocols, synchronized updates, hyperlinks, wide graphemes) with zero cgo across all targets.
- **8-Agent Live Status & One-Tap Approval**: Built-in zero-config detection (`pkg/agent`) for Claude Code, Codex, Gemini CLI, OpenCode, Aider, Goose, Amp, and Cursor Agent—plus native hooks, OSC 7501/7577 support, and one-tap **Approve (`y`)** / **Deny (`n`)** controls on both desktop and mobile.
- **Built-In Terminal Productivity**: Terminal Inspector, Command Snippets (with tags and auto-run), Quick-Select, Broadcast Input, Read-Only Lock, Layout Presets, and Vim Copy Mode.
- **Programmable Lua 5.1 Config**: Live settings (`weft.setting`), chord keymaps (`ctrl+a>|`), exclusive modal bindings (`repeat`), Ghostty themes, and custom JSON-RPC actions in `~/.config/weft/init.lua`.
- **Multi-Transport Connectivity**: Local Unix domain sockets, TCP, WebSocket (`ws://` / `wss://` with QR pairing and per-device bearer tokens), and desktop OpenSSH stdio bridging (`ssh -T ... weft server stdio`)—with built-in port forwarding (`weft forward`) and file transfer (`weft cp`).

## Cross-Platform Support

Because the entire stack—server, client transports, layout engine, Lua VM, and NSGo GUI—is **pure Go with zero cgo**, Weft compiles cleanly for every major platform:

| Platform | Binary / Client | Primary Transports |
| --- | --- | --- |
| **macOS** (Apple Silicon & Intel) | Native NSGo GUI + `weft` CLI & Server | Unix Socket, OpenSSH (`ssh://`), TCP, WebSocket |
| **Linux** (amd64 & arm64) | Native NSGo GUI + Headless `weft server` | Unix Socket, OpenSSH (`ssh://`), TCP, WebSocket |
| **Windows** (amd64 & arm64) | Native NSGo GUI + `weft` CLI & Server | Named Pipe / TCP, OpenSSH (`ssh://`), WebSocket |
| **iOS** (iPhone & iPad) | Native NSGo Touch Client | WebSocket (`ws://` / `wss://` + QR pairing & token) |
| **Android** (arm64) | Native NSGo Touch Client | WebSocket (`ws://` / `wss://` + QR pairing & token) |
| **Web / WASM** | Browser NSGo Client | WebSocket (`ws://` / `wss://`) |

:::tip[Single Server, Multiple Attached Screens]
Multiple clients—such as your macOS desktop app, an iPhone or Android device paired over WebSocket, and a headless CLI script—can attach to the same Weft session simultaneously. Every client receives synchronized terminal frames via `base/terminal.Mirror`.
:::

## Core Concepts

Weft organizes your workspace into four primitives:

1. **Session**: A named workspace container (for example, `api-refactor` or `prod-ops`) with its own working directory, environment, and window list.
2. **Window (Tab)**: A tab inside a session holding a binary split tree of tiled blocks plus an optional layer of floating overlay blocks.
3. **Block (Pane)**: An individual terminal surface backed by a PTY (or custom block creator) with a unique ID such as `blk_01j9`, its own `libghostty-vt` mirror state, CWD, title, and live program/agent status.
4. **Client**: Any connected GUI instance, CLI invocation, or automation agent attached over the JSON-RPC control protocol and framed binary data stream.

## Next Steps

- Follow the [Quick Start](quick-start/) guide to install Weft, launch the server, and open your first session.
- Pair your phone in seconds with [Mobile & QR Pairing](mobile/).
- Browse the [CLI Reference](cli/) for every subcommand and JSON automation flag.
- Customize live settings, chord keymaps, and themes in [Lua Configuration](config/).
- Set up 8-agent live detection and hooks in [AI Agent Integration](agents/).
- Explore the internal protocol and mirroring design in [Architecture & Mirroring](architecture/).
