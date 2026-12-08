---
title: AI Agent 集成与 OSC 7501
description: 内置 8 款 AI 编程 Agent 零配置实时检测、多信号融合、原生 Hook 安装、一键审批、OSC 7501/7577 与 CLI 编排。
---

现代开发工作流经常会在多个并行窗格中同时运行多个 AI 编程 Agent。Weft 将 Agent 状态检测、审批交互与确定性 CLI 编排直接内建在终端服务端中（`pkg/agent`、`pkg/osc`、`pkg/server`）。

## 8 款编程 Agent 零配置实时检测

无需安装插件或配置 Hook，Weft 内置的检测器（`pkg/agent`）即可实时识别并跟踪每个窗格中的 Agent 状态（`Working`、`Blocked`、`Done`、`Error`、`Idle`），同步呈现在桌面端侧边栏、窗格标题栏、标签状态点、移动端会话列表与 `weft agent status` 中。

| Agent | 标识 | 识别命令 | 检测模式 |
| --- | --- | --- | --- |
| **Claude Code** | `claude` | `claude`、`claude-code` | 零配置 + 原生 Hook（`~/.claude/settings.json`） |
| **Codex** | `codex` | `codex` | 零配置 + 原生 Hook（`~/.codex/config.toml`） |
| **Gemini CLI** | `gemini` | `gemini`、`gemini-cli` | 零配置 + 原生 Hook（`~/.gemini/settings.json`） |
| **OpenCode** | `opencode` | `opencode` | 零配置 |
| **Aider** | `aider` | `aider` | 零配置 |
| **Goose** | `goose` | `goose` | 零配置 |
| **Amp** | `amp` | `amp` | 零配置 |
| **Cursor Agent** | `cursor` | `cursor-agent` | 零配置 |

### 多信号状态融合

`pkg/agent.Detector` 按优先级将多路终端信号融合为去抖后的 `ProgramStatus` 流：

1. **显式 OSC 7501 与原生 Hook**（`weft status`、Agent Hook 或原始 OSC 7501）— 最高权威级别，带 15 秒宽限窗口，防止普通 PTY 输出覆盖显式状态。
2. **OSC 9;4 原生进度上报** — 现代 CLI 与 Agent 发出的 ConEmu/Ghostty 进度序列（5 秒宽限窗口）。
3. **OSC 9 / OSC 777 终端通知** — 将通知标题与正文分类为 `blocked`（权限/审批等待）、`error` 或 `done`。
4. **OSC 0/2 窗口标题与 Spinner 符号** — 盲文/星标旋转字符识别为 `working`，稳态完成标记（如 `✳`）切为 `done`，切回 Shell 标题则归位为 `idle`。
5. **OSC 133 命令语义标记** — 通过提示符与命令边界（`A`/`B`/`C`/`D`）追踪命令运行与退出状态。
6. **PTY 输出分类** — 流式剥离 ANSI 转义后分析启动横幅、交互式审批提示、报错与完成信号。

## 原生 Agent Hook 与一键审批

针对 **Claude Code**、**Codex** 与 **Gemini CLI**，你可以一键安装原生 Hook 以获得零延迟的精确状态切换。

### 桌面端：设置 → Agents

打开桌面端 **设置 → Agents**，即可查看全部 8 款支持 Agent 的检测状态，点击单个 **安装** 或 **全部安装**，幂等合并 Weft Hook 到 `~/.claude/settings.json`、`~/.codex/config.toml` 与 `~/.gemini/settings.json`，不会破坏你原有的用户 Hook。

### CLI Hook 与状态查询命令

```bash
# 列出全部 8 款内置支持的编程 Agent
weft agent list

# 查看所有会话中当前活跃的 Agent 状态
weft agent status
weft agent status --json

# 打印、安装、校验或卸载原生 Hook
weft agent hooks print claude
weft agent hooks install all
weft agent hooks status
weft agent hooks doctor all
weft agent hooks uninstall gemini
```

`weft agent hooks install` / `uninstall` 同时支持 `--dry-run`、`--path <file>` 与 `--bin <weft-path>` 参数。

### 桌面端 / 移动端一键审批（Approve / Deny）

当任意窗格进入 `blocked` 状态（例如等待工具执行权限或命令确认）时：

- **桌面端**：窗格标题栏在状态徽章旁直接显示内联 **允许（`y`）** 与 **拒绝（`n`）** 按钮。
- **移动端**：终端上方自动弹出 **审批快捷回复栏**，支持单手一键发送 **允许（`y↵`）**、**拒绝（`n↵`）**、`Enter ↵`、`Esc` 与 `Ctrl+C`。

## 手动上报状态（`weft status`）

自定义脚本、构建流水线或 Agent Hook 可直接调用 `weft status`。当环境中存在 `WEFT_SOCKET` 与 `WEFT_BLOCK` 时优先通过服务端 RPC 上报；否则（或显式传入 `--osc`）直接输出 OSC 7501 序列。

```bash
# 上报运行中状态，可选指定 Agent 名称与进度百分比
weft status working "Running integration tests" --agent claude --progress 40

# 上报需要用户审批
weft status blocked "Approve schema migration?" --agent codex

# 上报完成或失败
weft status done "All 42 tests passed"
weft status error "Migration failed"

# 清除状态恢复为空闲
weft status idle
weft status clear

# 强制向 stdout 输出原始 OSC 7501 序列
weft status working "Building..." --osc
```

## OSC 7501 与 OSC 7577 线协议

### 标准状态值

| 状态 | 含义 | 界面指示 |
| --- | --- | --- |
| `idle` | 进程处于提示符空闲状态，无活动任务 | 中性灰点 |
| `working` | Agent 或构建工具正在执行任务 | 琥珀色运行点 |
| `blocked` | Agent 等待用户确认、输入或审批 | 提醒徽章 + 一键允许/拒绝 |
| `error` | 任务执行失败或遇到错误 | 红色错误标识 |
| `done` | 任务已顺利完成，等待审阅 | 绿色完成点 |

### OSC 7501 协议格式

`pkg/osc` 支持 JSON、状态优先简写与键值对三种格式，使用 BEL（`\x07`）或 ST（`\x1b\\`）终止：

```bash
# JSON 格式（`weft status --osc` 默认输出）
printf '\033]7501;{"state":"working","id":"claude","message":"Running tests"}\007'

# 键值对格式
printf '\033]7501;state=blocked;message=Approve schema migration?\007'

# 状态优先简写格式
printf '\033]7501;done;All 42 tests passed\007'
printf '\033]7501;clear\007'
```

:::note[其他内置 OSC 扩展]
除 OSC 7501 外，`pkg/osc` 同时流式解析 **OSC 0/2**（标题）、**OSC 7**（实时工作目录追踪）、**OSC 9 / OSC 9;4 / OSC 777**（通知与原生进度）、**OSC 52**（剪贴板）以及 **OSC 7577**（续跑记录）。
:::

### OSC 7577：Agent 续跑记录

具备可恢复对话 ID 的程序可通过 **OSC 7577** 将结构化续跑元数据绑定到窗格：

```bash
printf '\033]7577;tool=claude;session_id=ses_01j9abc;cwd=/Users/dev/project\007'
```

可通过 `weft block inspect <id> --json` 读取已保存的续跑元数据。

## 使用 CLI 编排多 Agent 任务

每个 Weft 窗格都会向子进程注入 `WEFT_SESSION`、`WEFT_WINDOW`、`WEFT_BLOCK`、`WEFT_SOCKET` 与 `WEFT_SERVER`，Agent 和脚本可通过 `weft whoami --json` 感知自身所处上下文。

### 确定性执行与等待

```bash
# 在新窗口/窗格中执行命令并等待退出码
weft run --wait --dir ~/project -- go test -race ./pkg/...

# 或针对已有 Agent 窗格等待状态跃迁
weft wait "$PANE" --status done,blocked,error --timeout 10m
```

### 抓取干净的终端画面

直接从服务端的 `libghostty-vt` 状态镜像读取渲染后的纯文本，默认不含原始 ANSI 转义噪音（如需保留颜色可加 `--ansi`）：

```bash
weft capture blk_01j9 --lines 80
weft capture blk_01j9 --scrollback --json
```

### 订阅实时状态事件（`weft events`）

通过 NDJSON 事件流构建多 Agent 监控面板、通知中继或编排器：

```bash
weft events --type block.status_changed --json
weft events --type block.status_changed,block.resume_recorded,block.notification --json
```

`block.status_changed` 示例事件负载：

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

## 一键安装 Agent Skill（`weft skill`）

Weft 内置了面向 AI 编程 Agent 的 Skill 存根，帮助 Agent 安全地发现会话、切分窗格、读取缓冲区与控制已连接的 Weft 客户端：

```bash
# 安装 Weft Skill（~/.agents/skills/weft/SKILL.md）
weft skill setup

# 查看完整的 Agent 使用指南
weft skill show

# 移除已安装的 Skill
weft skill remove
```
