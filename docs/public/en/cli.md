---
title: CLI Reference
description: Complete reference for every Weft CLI subcommand, global connection flag, and JSON automation interface.
---

The `weft` CLI controls local and remote Weft servers over the JSON-RPC control protocol. Every command supports structured `--json` output for scripting and AI coding agents.

## Global Flags

| Flag | Environment | Description |
| --- | --- | --- |
| `--socket <path>` | `WEFT_SOCKET` | Connect to a specific Unix domain socket |
| `-S, --server <uri>` | `WEFT_SERVER` | Connect to a named host or URI (`unix://`, `tcp://`, `ws://`, `wss://`, `ssh://`) |
| `--token <secret>` | `WEFT_TOKEN` | Bearer token for authenticated remote servers |
| `--session <id\|name>` | `WEFT_SESSION` | Target session ID or name |
| `--window <id>` | `WEFT_WINDOW` | Target window (tab) ID |
| `-b, --block <id>` | `WEFT_BLOCK` | Target block (pane) ID |
| `--config <path>` | `WEFT_CONFIG` | Path to `init.lua` configuration file |
| `--json` | — | Emit machine-readable JSON output |
| `--timeout <dur>` | — | RPC request timeout (e.g. `10s`) |

## Workspace & Execution

### `weft new`
Create a new session (or window inside an existing session) and optionally run an initial command.

```bash
weft new --name backend --cwd ~/api -- go run ./cmd/server
```

### `weft ls`
List active sessions, windows, blocks, working directories, titles, and OSC 7501 program statuses.

```bash
weft ls
weft ls --json
```

### `weft run`
Execute a command in a new or existing block. Pass `--wait` to block until the command finishes and return its exit status.

```bash
weft run --block blk_01j9 --wait -- go test -race ./...
```

### `weft split`
Split the focused or target block into a binary split tree node (`--split=right|left|up|down`, `--ratio`, `--cwd`, `--float`).

```bash
weft split --split=right --ratio 0.45 --cwd ~/project
```

### `weft do`
Dispatch a named built-in or Lua-defined action directly on the server or focused client.

```bash
weft do toggle_zoom
weft do undo_close
```

### `weft send`
Write raw or UTF-8 text into a block's PTY input stream. Add `--enter` to append a carriage return.

```bash
weft send blk_01j9 "git status" --enter
```

### `weft send-key`
Send structured keyboard events (including modifiers, function keys, and Kitty keyboard protocol encodings) to a block.

```bash
weft send-key blk_01j9 ctrl+c
weft send-key blk_01j9 escape
```

### `weft capture`
Capture the visible screen or scrollback buffer of a block as plain text, ANSI, or JSON lines.

```bash
weft capture blk_01j9 --lines 120
weft capture blk_01j9 --scrollback --ansi
```

### `weft kill`
Terminate a block, window, or entire session cleanly (with optional `--force` / `--signal`).

```bash
weft kill blk_01j9
weft kill --session dev
```

### `weft open`
Open a URL, local file path, or remote resource through the attached client's native OS handler.

```bash
weft open https://localhost:5173
weft open ./coverage.html
```

## File Transfer & Tunnels

### `weft cp`
Copy files or directories between the local machine and a remote Weft server over the framed binary stream—no separate `scp` or `sftp` channel required.

```bash
weft cp ssh://ops@prod:/var/log/app.log ./app.log
weft cp ./build.tar.gz ssh://ops@prod:/tmp/
```

### `weft forward`
Create and manage local or remote TCP/Unix port forwards multiplexed through the active Weft connection.

```bash
weft forward 8080:127.0.0.1:8080
weft forward ls
weft forward rm fwd_01
```

## Layout & Navigation

### `weft focus`
Move focus to a specific block ID, direction (`left`, `right`, `up`, `down`), or step through focus history (`--back`, `--forward`).

```bash
weft focus left
weft focus blk_01ja
weft focus --back
```

### `weft zoom`
Toggle zoom on the active or specified block so it temporarily fills the entire window viewport.

```bash
weft zoom
weft zoom --block blk_01j9 --state on
```

### `weft move`
Move a block to another position in the binary split tree, another window, or convert between tiled and floating layers.

```bash
weft move blk_01j9 --to right
weft move blk_01j9 --float
```

### `weft swap`
Swap the positions of two blocks in the split tree without restarting their processes.

```bash
weft swap blk_01j9 blk_01ja
```

### `weft resize`
Adjust split ratios along a direction (`left`, `right`, `up`, `down`) or set an explicit floating geometry.

```bash
weft resize right --amount 8
weft resize --block blk_01j9 --ratio 0.6
```

## Resource Management

### `weft session`
Inspect, rename, attach, detach, or clean up sessions (`ls`, `new`, `rename`, `kill`, `attach`, `undo-close`).

```bash
weft session rename dev api-refactor
weft session undo-close
```

### `weft window`
Manage window tabs inside a session (`ls`, `new`, `rename`, `focus`, `kill`, `next`, `prev`).

```bash
weft window new --name logs
weft window rename win_02 tests
```

### `weft block`
Low-level block inspection and lifecycle commands (`ls`, `info`, `title`, `cwd`, `status`, `clear`, `kill`).

```bash
weft block info blk_01j9 --json
```

### `weft client`
List connected GUI/CLI clients, inspect viewport dimensions, or dispatch client-side UI actions (`ls`, `info`, `focus`, `notify`).

```bash
weft client ls --json
```

## Events, Waiting & Raw Protocol

### `weft events`
Stream real-time server pub/sub events as NDJSON—covering layout updates, block lifecycle, OSC 7501 program status, OSC 7577 resume records, and notifications.

```bash
weft events --filter program_status,notification --json
```

### `weft wait`
Block until a condition is met: a block exits, reaches an OSC 7501 status (`done`, `blocked`, `error`, `idle`), or matches an output pattern.

```bash
weft wait blk_01j9 --status done,blocked --timeout 5m
```

### `weft api`
Invoke any raw JSON-RPC 2.0 method exposed by `pkg/server` directly from the shell.

```bash
weft api session.list '{}'
weft api block.split '{"direction":"right"}'
```

### `weft actions`
List every registered built-in and Lua-defined action along with its description and parameter schema.

```bash
weft actions --json
```

## Daemon, Config & Environment

### `weft server`
Manage the persistent Weft daemon (`start`, `stop`, `restart`, `run`, `status`, `logs`).

```bash
weft server start
weft server status --json
weft server stop
```

### `weft config`
Initialize, inspect, reload, or validate `~/.config/weft/init.lua` (`init`, `path`, `validate`, `reload`, `get`).

```bash
weft config validate
weft config reload
```

### `weft keymap`
Display active key bindings, chord prefixes, and exclusive modes resolved from Lua config.

```bash
weft keymap
weft keymap --mode repeat
```

### `weft hosts`
List, add, test, or remove saved remote hosts (SSH, TCP, WebSocket) for quick attachment.

```bash
weft hosts ls
weft hosts add prod ssh://ops@10.0.4.12
```

### `weft whoami`
Print the current Weft context injected into child PTYs (`WEFT_SESSION`, `WEFT_WINDOW`, `WEFT_BLOCK`, `WEFT_SOCKET`, `WEFT_SERVER`, and server identity).

```bash
weft whoami --json
```

### `weft terminfo`
Print or install the `weft` terminfo definition (`show`, `install`).

```bash
weft terminfo install
```

### `weft completion`
Generate shell completion scripts for `bash`, `zsh`, `fish`, or `powershell`.

```bash
weft completion zsh > "${fpath[1]}/_weft"
```

### `weft skill`
Install, inspect, or remove the Weft AI Agent skill guide (`setup`, `remove`, `show`) so coding agents can operate Weft autonomously.

```bash
weft skill setup
```

### `weft version`
Print the Weft CLI version, protocol revision, Go runtime version, and target OS/architecture.

```bash
weft version --json
```
