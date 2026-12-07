---
title: CLI Reference
description: Complete reference for every Rex CLI subcommand, global connection flag, and JSON automation interface.
---

The `rex` CLI controls local and remote Rex servers over the JSON-RPC control protocol. Every command supports structured `--json` output for scripting and AI coding agents.

## Global Flags

| Flag | Environment | Description |
| --- | --- | --- |
| `--socket <path>` | `REX_SOCKET` | Connect to a specific Unix domain socket |
| `--host <uri>` | `REX_HOST` | Connect to a named host or URI (`unix://`, `tcp://`, `ws://`, `wss://`, `ssh://`) |
| `--session <id\|name>` | `REX_SESSION` | Target session ID or name |
| `--window <id>` | `REX_WINDOW` | Target window (tab) ID |
| `--block <id>` | `REX_BLOCK` | Target block (pane) ID |
| `--json` | — | Emit machine-readable JSON output |
| `--timeout <dur>` | — | RPC request timeout (e.g. `10s`) |

## Workspace & Execution

### `rex new`
Create a new session (or window inside an existing session) and optionally run an initial command.

```bash
rex new --name backend --cwd ~/api -- go run ./cmd/server
```

### `rex ls`
List active sessions, windows, blocks, working directories, titles, and OSC 7501 program statuses.

```bash
rex ls
rex ls --json
```

### `rex run`
Execute a command in a new or existing block. Pass `--wait` to block until the command finishes and return its exit status.

```bash
rex run --block blk_01j9 --wait -- go test -race ./...
```

### `rex split`
Split the focused or target block into a binary split tree node (`--split=right|left|up|down`, `--ratio`, `--cwd`, `--float`).

```bash
rex split --split=right --ratio 0.45 --cwd ~/project
```

### `rex do`
Dispatch a named built-in or Lua-defined action directly on the server or focused client.

```bash
rex do toggle_zoom
rex do undo_close
```

### `rex send`
Write raw or UTF-8 text into a block's PTY input stream. Add `--enter` to append a carriage return.

```bash
rex send blk_01j9 "git status" --enter
```

### `rex send-key`
Send structured keyboard events (including modifiers, function keys, and Kitty keyboard protocol encodings) to a block.

```bash
rex send-key blk_01j9 ctrl+c
rex send-key blk_01j9 escape
```

### `rex capture`
Capture the visible screen or scrollback buffer of a block as plain text, ANSI, or JSON lines.

```bash
rex capture blk_01j9 --lines 120
rex capture blk_01j9 --scrollback --ansi
```

### `rex kill`
Terminate a block, window, or entire session cleanly (with optional `--force` / `--signal`).

```bash
rex kill blk_01j9
rex kill --session dev
```

### `rex open`
Open a URL, local file path, or remote resource through the attached client's native OS handler.

```bash
rex open https://localhost:5173
rex open ./coverage.html
```

## File Transfer & Tunnels

### `rex cp`
Copy files or directories between the local machine and a remote Rex server over the framed binary stream—no separate `scp` or `sftp` channel required.

```bash
rex cp ssh://ops@prod:/var/log/app.log ./app.log
rex cp ./build.tar.gz ssh://ops@prod:/tmp/
```

### `rex forward`
Create and manage local or remote TCP/Unix port forwards multiplexed through the active Rex connection.

```bash
rex forward 8080:127.0.0.1:8080
rex forward ls
rex forward rm fwd_01
```

## Layout & Navigation

### `rex focus`
Move focus to a specific block ID, direction (`left`, `right`, `up`, `down`), or step through focus history (`--back`, `--forward`).

```bash
rex focus left
rex focus blk_01ja
rex focus --back
```

### `rex zoom`
Toggle zoom on the active or specified block so it temporarily fills the entire window viewport.

```bash
rex zoom
rex zoom --block blk_01j9 --state on
```

### `rex move`
Move a block to another position in the binary split tree, another window, or convert between tiled and floating layers.

```bash
rex move blk_01j9 --to right
rex move blk_01j9 --float
```

### `rex swap`
Swap the positions of two blocks in the split tree without restarting their processes.

```bash
rex swap blk_01j9 blk_01ja
```

### `rex resize`
Adjust split ratios along a direction (`left`, `right`, `up`, `down`) or set an explicit floating geometry.

```bash
rex resize right --amount 8
rex resize --block blk_01j9 --ratio 0.6
```

## Resource Management

### `rex session`
Inspect, rename, attach, detach, or clean up sessions (`ls`, `new`, `rename`, `kill`, `attach`, `undo-close`).

```bash
rex session rename dev api-refactor
rex session undo-close
```

### `rex window`
Manage window tabs inside a session (`ls`, `new`, `rename`, `focus`, `kill`, `next`, `prev`).

```bash
rex window new --name logs
rex window rename win_02 tests
```

### `rex block`
Low-level block inspection and lifecycle commands (`ls`, `info`, `title`, `cwd`, `status`, `clear`, `kill`).

```bash
rex block info blk_01j9 --json
```

### `rex client`
List connected GUI/CLI clients, inspect viewport dimensions, or dispatch client-side UI actions (`ls`, `info`, `focus`, `notify`).

```bash
rex client ls --json
```

## Events, Waiting & Raw Protocol

### `rex events`
Stream real-time server pub/sub events as NDJSON—covering layout updates, block lifecycle, OSC 7501 program status, OSC 7577 resume records, and notifications.

```bash
rex events --filter program_status,notification --json
```

### `rex wait`
Block until a condition is met: a block exits, reaches an OSC 7501 status (`done`, `blocked`, `error`, `idle`), or matches an output pattern.

```bash
rex wait blk_01j9 --status done,blocked --timeout 5m
```

### `rex api`
Invoke any raw JSON-RPC 2.0 method exposed by `pkg/server` directly from the shell.

```bash
rex api session.list '{}'
rex api block.split '{"direction":"right"}'
```

### `rex actions`
List every registered built-in and Lua-defined action along with its description and parameter schema.

```bash
rex actions --json
```

## Daemon, Config & Environment

### `rex server`
Manage the persistent Rex daemon (`start`, `stop`, `restart`, `run`, `status`, `logs`).

```bash
rex server start
rex server status --json
rex server stop
```

### `rex config`
Initialize, inspect, reload, or validate `~/.config/rex/init.lua` (`init`, `path`, `validate`, `reload`, `get`).

```bash
rex config validate
rex config reload
```

### `rex keymap`
Display active key bindings, chord prefixes, and exclusive modes resolved from Lua config.

```bash
rex keymap
rex keymap --mode repeat
```

### `rex hosts`
List, add, test, or remove saved remote hosts (SSH, TCP, WebSocket) for quick attachment.

```bash
rex hosts ls
rex hosts add prod ssh://ops@10.0.4.12
```

### `rex whoami`
Print the current Rex context injected into child PTYs (`REX_SESSION`, `REX_WINDOW`, `REX_BLOCK`, `REX_SOCKET`, and server identity).

```bash
rex whoami --json
```

### `rex terminfo`
Print or install the `rex` terminfo definition (`show`, `install`).

```bash
rex terminfo install
```

### `rex completion`
Generate shell completion scripts for `bash`, `zsh`, `fish`, or `powershell`.

```bash
rex completion zsh > "${fpath[1]}/_rex"
```

### `rex skill`
Install, inspect, or remove the Rex AI Agent skill guide (`setup`, `remove`, `show`) so coding agents can operate Rex autonomously.

```bash
rex skill setup
```

### `rex version`
Print the Rex CLI version, protocol revision, Go runtime version, and target OS/architecture.

```bash
rex version --json
```
