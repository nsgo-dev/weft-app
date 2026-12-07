---
title: Quick Start
description: Install Weft, start the persistent server daemon, launch the native GUI app, and create your first multiplexed session.
---

Get Weft running on macOS, Linux, Windows, or Web/WASM in a few minutes.

## Prerequisites

- **Go 1.24+** (pure Go—no C compiler or `CGO_ENABLED=1` required)
- **NSGo toolchain** (`go tool nsgo`, automatically resolved via `go.mod`)

## Install the CLI & Server

Clone the repository and build the unified `weft` CLI and persistent server binary:

```bash
git clone https://github.com/nsgo-dev/terminal-app.git
cd terminal-app

# Build the CLI & headless server binary (pure Go, zero cgo)
CGO_ENABLED=0 go build -o ./bin/weft ./cmd/weft

# Optionally install to your PATH
go install ./cmd/weft
```

Verify the installation:

```bash
weft version
```

## Start the Persistent Server

Start the background Weft daemon. On macOS and Linux, the server listens on a user-scoped Unix domain socket by default (and can also expose TCP or WebSocket endpoints):

```bash
# Start the local daemon in the background
weft server start

# Check daemon health, PID, and socket path
weft server status
```

:::note[Custom Socket & Isolated Instances]
Use `--socket /path/to/weft.sock` or set `WEFT_SOCKET` when running isolated development or test servers so you never collide with your live personal sessions.
:::

### Exposing TCP or WebSocket (Remote & Browser Access)

To allow remote desktop, mobile, or Web/WASM clients to attach directly:

```bash
# Start a headless server listening on Unix socket + WebSocket
weft server run \
  --socket ~/.local/share/weft/server.sock \
  --ws 127.0.0.1:7500
```

For remote machines over SSH, you do not even need to open a port—Weft can tunnel automatically via `weft --server ssh://user@hostname` (or `WEFT_SERVER=ssh://user@hostname`).

## Create Your First Session

Use the CLI to create a session, split a pane, and run a command:

```bash
# Create a new session rooted in your current project
weft new --name dev --cwd .

# Split the active pane to the right
weft split --split=right

# List all sessions, windows, and blocks
weft ls
```

## Launch the Native GUI App

Launch the NSGo native application from `apps/terminal`. It automatically discovers and attaches to your running `weft server`:

### macOS, Linux, and Windows

```bash
# Run the native desktop GUI via NSGo
go tool nsgo run ./apps/terminal

# Or build a standalone native app bundle
go tool nsgo build ./apps/terminal
```

### Web / WASM

Run the Weft client directly in any modern browser connected to your server's WebSocket endpoint:

```bash
go tool nsgo run --target wasm ./apps/terminal
```

### iOS & Android

```bash
# Build for iOS Simulator or device
go tool nsgo build --target ios ./apps/terminal

# Build for Android arm64 (pure Go, zero cgo)
go tool nsgo build --target android ./apps/terminal
```

## Shell Integration & Completions

Enable shell completions and install the `weft` terminfo entry for full color and keyboard protocol fidelity:

```bash
# Install weft terminfo entry
weft terminfo install

# Enable shell completions (bash, zsh, or fish)
source <(weft completion zsh)
```

## Configure Your Keymaps

Create `~/.config/weft/init.lua` (or point `WEFT_CONFIG` to a custom file) to set your Ghostty theme, font, and tmux-style prefix chords, then verify it:

```bash
weft config init
weft config validate
```

See the [Lua Configuration](config/) guide for full details on `weft.bind`, `weft.mode`, and `weft.call`.
