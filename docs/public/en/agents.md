---
title: AI Agent Integration & OSC 7501
description: Zero-config live detection for 8 AI coding agents, multi-signal status fusion, native hooks, one-tap approval, OSC 7501/7577, and CLI orchestration.
---

Modern development routinely runs multiple AI coding agents across parallel panes. Weft builds agent observability, approval controls, and deterministic CLI orchestration directly into the terminal server (`pkg/agent`, `pkg/osc`, `pkg/server`).

## Zero-Config Live Detection for 8 Coding Agents

Out of the box—without installing plugins or hooks—Weft's built-in detector (`pkg/agent`) tracks live agent activity across every pane and surfaces `Working`, `Blocked`, `Done`, `Error`, and `Idle` states in the desktop sidebar, pane headers, tab indicators, mobile Sessions list, and `weft agent status`.

| Agent | Identifier | Detected Commands | Mode |
| --- | --- | --- | --- |
| **Claude Code** | `claude` | `claude`, `claude-code` | Zero-config + native hooks (`~/.claude/settings.json`) |
| **Codex** | `codex` | `codex` | Zero-config + native hooks (`~/.codex/config.toml`) |
| **Gemini CLI** | `gemini` | `gemini`, `gemini-cli` | Zero-config + native hooks (`~/.gemini/settings.json`) |
| **OpenCode** | `opencode` | `opencode` | Zero-config |
| **Aider** | `aider` | `aider` | Zero-config |
| **Goose** | `goose` | `goose` | Zero-config |
| **Amp** | `amp` | `amp` | Zero-config |
| **Cursor Agent** | `cursor` | `cursor-agent` | Zero-config |

### Multi-Signal Status Fusion

`pkg/agent.Detector` fuses multiple terminal signals into a single debounced `ProgramStatus` stream, prioritized from highest to lowest authority:

1. **Explicit OSC 7501 & Hooks** (`weft status`, native agent hooks, or raw OSC 7501) — authoritative, with a 15-second grace window so noisy PTY output cannot overwrite explicit state transitions.
2. **OSC 9;4 Native Progress** — ConEmu/Ghostty progress sequences emitted natively by modern CLIs and agents (5-second grace window).
3. **OSC 9 / OSC 777 Notifications** — desktop notification titles and bodies classified into `blocked` (permission/approval prompts), `error`, or `done`.
4. **OSC 0/2 Window Titles & Spinners** — Braille and star spinner runes indicate `working`; steady completion markers (such as `✳`) transition to `done`; reclaiming a shell title returns to `idle`.
5. **OSC 133 Command Marks** — semantic prompt/command boundaries (`A`/`B`/`C`/`D`) track command execution and exit codes.
6. **PTY Output Classification** — streaming ANSI-stripped output analysis detects agent banners, interactive approval prompts, failures, and completion cues.

## Native Agent Hooks & One-Tap Approval

For instant, zero-latency transitions on **Claude Code**, **Codex**, and **Gemini CLI**, install Weft's native hooks either from the CLI or in one click from the desktop app.

### Desktop Settings → Agents

Open **Settings → Agents** in the Weft desktop app to view all 8 supported agents, inspect hook status, and click **Install** (or **Install All**) to idempotently merge Weft status hooks into `~/.claude/settings.json`, `~/.codex/config.toml`, and `~/.gemini/settings.json` without touching your existing hooks.

### CLI Hook & Agent Commands

```bash
# List all 8 supported coding agents and their detection modes
weft agent list

# Show currently active coding agents across all sessions
weft agent status
weft agent status --json

# Preview, install, verify, or remove native hooks
weft agent hooks print claude
weft agent hooks install all
weft agent hooks status
weft agent hooks doctor all
weft agent hooks uninstall gemini
```

`weft agent hooks install` and `uninstall` also support `--dry-run`, `--path <file>`, and `--bin <weft-path>`.

### One-Tap Approve / Deny Controls

Whenever a pane enters the `blocked` state (for example, waiting on a tool permission or command approval prompt):

- **Desktop**: The pane header renders inline **Approve (`y`)** and **Deny (`n`)** buttons right next to the status badge.
- **Mobile**: A dedicated **Approval Quick-Reply bar** appears above the terminal with one-tap **Approve (`y↵`)**, **Deny (`n↵`)**, **Enter (`↵`)**, **Esc**, and **Ctrl+C** actions.

## Reporting Status Manually (`weft status`)

Custom scripts, CI tasks, and agent hooks can report status with `weft status`. When `WEFT_SOCKET` and `WEFT_BLOCK` are present in the environment, it updates the block directly via server RPC; otherwise (or with `--osc`) it writes an OSC 7501 sequence to the terminal.

```bash
# Mark current pane as working with optional agent name and progress
weft status working "Running integration tests" --agent claude --progress 40

# Request user approval
weft status blocked "Approve schema migration?" --agent codex

# Mark completion or failure
weft status done "All 42 tests passed"
weft status error "Migration failed"

# Clear status back to idle
weft status idle
weft status clear

# Always emit raw OSC 7501 to stdout
weft status working "Building..." --osc
```

## OSC 7501 & OSC 7577 Wire Protocols

### Standard Status Values

| State | Meaning | Indicator |
| --- | --- | --- |
| `idle` | Waiting at a prompt with no active work | Neutral dot |
| `working` | Agent or build tool is actively executing a task | Amber dot |
| `blocked` | Agent needs user confirmation, input, or approval | Alert badge + one-tap Approve/Deny |
| `error` | Task failed or encountered an error | Red indicator |
| `done` | Task finished cleanly and is ready for review | Green dot |

### OSC 7501 Wire Format

`pkg/osc` accepts JSON, shorthand state-first, or key-value payloads terminated with BEL (`\x07`) or ST (`\x1b\\`):

```bash
# JSON payload (emitted by `weft status --osc`)
printf '\033]7501;{"state":"working","id":"claude","message":"Running tests"}\007'

# Key-value format
printf '\033]7501;state=blocked;message=Approve schema migration?\007'

# Shorthand state-first format
printf '\033]7501;done;All 42 tests passed\007'
printf '\033]7501;clear\007'
```

:::note[Additional OSC Extensions]
Alongside OSC 7501, `pkg/osc` parses **OSC 0/2** (titles), **OSC 7** (live CWD tracking), **OSC 9 / OSC 9;4 / OSC 777** (notifications and native progress), **OSC 52** (clipboard), and **OSC 7577** (resume records).
:::

### OSC 7577: Agent Resume Records

Programs with resumable conversation IDs can emit **OSC 7577** so Weft attaches structured resume metadata to the block:

```bash
printf '\033]7577;tool=claude;session_id=ses_01j9abc;cwd=/Users/dev/project\007'
```

Inspect saved resume metadata via `weft block inspect <id> --json`.

## Orchestrating Agents with the CLI

Every Weft block injects `WEFT_SESSION`, `WEFT_WINDOW`, `WEFT_BLOCK`, `WEFT_SOCKET`, and `WEFT_SERVER` into its child environment so scripts and agents can inspect their own context with `weft whoami --json`.

### Run and Wait Deterministically

```bash
# Run a command in a new window/block and wait for exit status
weft run --wait --dir ~/project -- go test -race ./pkg/...

# Or wait for a status transition on an existing agent pane
weft wait "$PANE" --status done,blocked,error --timeout 10m
```

### Capture Clean Terminal Output

Read the rendered terminal screen directly from the server's `libghostty-vt` mirror without raw ANSI noise (unless `--ansi` is passed):

```bash
weft capture blk_01j9 --lines 80
weft capture blk_01j9 --scrollback --json
```

### Subscribe to Live Agent Events (`weft events`)

Stream real-time NDJSON events to build dashboards, notification relays, or multi-agent supervisors:

```bash
weft events --type block.status_changed --json
weft events --type block.status_changed,block.resume_recorded,block.notification --json
```

Example `block.status_changed` event payload:

```json
{
  "type": "block.status_changed",
  "timestamp": "2026-12-08T08:21:27Z",
  "session_id": "ses_01",
  "window_id": "win_01",
  "block_id": "blk_02k4",
  "data": {
    "state": "blocked",
    "id": "claude",
    "label": "Claude Code",
    "message": "Approval needed"
  }
}
```

## Installing the Agent Skill (`weft skill`)

Weft ships with a built-in skill stub that teaches AI coding agents how to discover sessions, open split panes, inspect buffers, and control connected Weft apps safely:

```bash
# Install the Weft skill stub (~/.agents/skills/weft/SKILL.md)
weft skill setup

# Inspect the full CLI guide printed to agents
weft skill show

# Remove the installed skill stub
weft skill remove
```
