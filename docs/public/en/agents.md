---
title: AI Agent Integration & OSC 7501
description: Run, observe, and orchestrate AI coding agents in Weft using OSC 7501 program status, OSC 7577 resume records, and the weft CLI.
---

Modern development frequently runs multiple AI coding agents—such as Claude Code, Codex, or custom automated runners—across parallel panes. Weft treats agent observability and programmatic control as first-class primitives rather than screen-scraping afterthoughts.

## OSC 7501: Program Status Protocol

Weft includes a streaming OSC parser (`pkg/osc`) that intercepts **OSC 7501** sequences emitted by any program running inside a block. The server stores the latest state per block, renders live status indicators in the GUI sidebar and tab bar, and broadcasts updates over `weft events`.

### Standard Status Values

| State | Meaning | Sidebar Indicator |
| --- | --- | --- |
| `idle` | Process is waiting at a prompt with no active work | Neutral dot |
| `working` | Agent or build tool is actively executing a task | Pulsing amber dot |
| `blocked` | Agent needs user confirmation, input, or approval | Rose alert dot (+ optional notification) |
| `error` | Task failed or encountered an unrecoverable error | Red indicator |
| `done` | Task finished cleanly and is ready for review | Emerald dot |

### Wire Format

Programs emit OSC 7501 using standard BEL (`\x07`) or ST (`\x1b\\`) terminators:

```bash
# Mark current pane as working with a short human-readable summary
printf '\033]7501;state=working;message=Running integration tests\007'

# Signal that user approval is required
printf '\033]7501;state=blocked;message=Approve schema migration?\007'

# Signal completion
printf '\033]7501;state=done;message=All 42 tests passed\007'

# Clear status back to idle
printf '\033]7501;state=idle\007'
```

:::note[Additional OSC Extensions]
Alongside OSC 7501, `pkg/osc` parses **OSC 0/2** (window/block titles), **OSC 7** (live CWD tracking), **OSC 9 / OSC 777** (desktop notifications routed to connected clients), and **OSC 7577** (resume records).
:::

## OSC 7577: Agent Resume Records

Long-running coding agents often have resumable conversation or session IDs. Programs can emit **OSC 7577** so Weft attaches structured resume metadata directly to the block:

```bash
printf '\033]7577;tool=claude;session_id=ses_01j9abc;cwd=/Users/dev/project\007'
```

When a pane is closed or a host reconnects, `weft block info <id> --json` and the GUI retain the last resume record so you (or an orchestrator script) can re-launch the exact agent session in one command.

## Orchestrating Agents with the CLI

Every Weft block injects `WEFT_SESSION`, `WEFT_WINDOW`, `WEFT_BLOCK`, `WEFT_SOCKET`, and `WEFT_SERVER` into its child environment so scripts and agents can inspect their own context with `weft whoami --json`.

### Run and Wait Deterministically (`weft run --wait`)

Instead of polling with `sleep`, run a command in a pane and wait for completion:

```bash
PANE=$(weft split --split=right --cwd ~/project)
weft run --block "$PANE" --wait -- go test -race ./pkg/...
```

You can also wait specifically for an OSC 7501 state transition on an existing agent pane:

```bash
weft wait "$PANE" --status done,blocked,error --timeout 10m
```

### Capture Clean Terminal Output (`weft capture`)

Read the rendered terminal screen directly from the server's `libghostty-vt` mirror—no raw ANSI escape noise unless you pass `--ansi`:

```bash
# Last 80 lines of the visible screen
weft capture blk_01j9 --lines 80

# Structured JSON including scrollback metadata
weft capture blk_01j9 --scrollback --json
```

### Subscribe to Live Agent Events (`weft events`)

Build dashboards, notification relays, or multi-agent supervisors by streaming NDJSON events:

```bash
weft events --filter program_status,resume_record,notification --json
```

Example event payload:

```json
{
  "type": "program_status",
  "timestamp": "2026-12-07T08:21:27Z",
  "session_id": "ses_01",
  "window_id": "win_01",
  "block_id": "blk_02k4",
  "state": "blocked",
  "message": "Approve git tag v0.4.0? [y/N]"
}
```

## Installing the Agent Skill (`weft skill`)

Weft ships with a built-in skill definition that teaches AI coding agents how to discover sessions, open split panes, inspect buffers, and control connected Weft apps safely:

```bash
# Install the Weft skill stub for local coding agents
weft skill setup

# Inspect the guide printed to agents
weft skill show

# Remove the installed skill stub
weft skill remove
```

Once installed, agents automatically run `weft whoami --json` to anchor themselves in the current workspace and use `weft ls`, `weft split`, `weft capture`, and `weft wait` without touching unrelated user sessions.
