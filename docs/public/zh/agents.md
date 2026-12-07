---
title: AI Agent 集成与 OSC 7501
description: 通过 OSC 7501 程序状态协议、OSC 7577 续跑记录与 weft CLI，在 Weft 中运行、观测与编排 AI 编程 Agent。
---

现代开发工作流经常会在多个并行窗格中同时运行多个 AI 编程 Agent（如 Claude Code、Codex 或自定义自动化执行器）。Weft 将 Agent 可观测性与程序化控制作为一等公民设计，而非事后拼接的屏幕抓取脚本。

## OSC 7501：程序状态协议

Weft 内置流式 OSC 解析器（`pkg/osc`），实时拦截窗格内任意程序发出的 **OSC 7501** 序列。服务端为每个窗格记录最新状态，在 GUI 侧边栏与标签栏渲染状态指示点，并通过 `weft events` 向订阅者广播变化。

### 标准状态值

| 状态 | 含义 | 侧边栏视觉提示 |
| --- | --- | --- |
| `idle` | 进程处于提示符空闲状态，无活动任务 | 中性灰点 |
| `working` | Agent 或构建工具正在执行任务 | 呼吸闪烁琥珀点 |
| `blocked` | Agent 等待用户确认、输入或审批 | 玫瑰红提醒点（可选触发桌面通知） |
| `error` | 任务执行失败或遇到不可恢复错误 | 红色错误标识 |
| `done` | 任务已顺利完成，等待审阅 | 翠绿色完成点 |

### 协议格式

程序使用标准 BEL（`\x07`）或 ST（`\x1b\\`）终止符输出 OSC 7501 序列：

```bash
# 标记当前窗格进入运行状态并附带简短说明
printf '\033]7501;state=working;message=Running integration tests\007'

# 通知用户当前任务需要人工审批
printf '\033]7501;state=blocked;message=Approve schema migration?\007'

# 标记任务完成
printf '\033]7501;state=done;message=All 42 tests passed\007'

# 恢复为空闲状态
printf '\033]7501;state=idle\007'
```

:::note[其他内置 OSC 扩展]
除 OSC 7501 外，`pkg/osc` 同时流式解析 **OSC 0/2**（窗口/窗格标题）、**OSC 7**（实时工作目录追踪）、**OSC 9 / OSC 777**（转发至已连接客户端的原生桌面通知）以及 **OSC 7577**（续跑记录）。
:::

## OSC 7577：Agent 续跑记录

长周期编程 Agent 通常拥有可恢复的对话或会话 ID。程序可以通过 **OSC 7577** 将结构化续跑元数据绑定到所在窗格：

```bash
printf '\033]7577;tool=claude;session_id=ses_01j9abc;cwd=/Users/dev/project\007'
```

即使窗格关闭或远程主机重连，`weft block info <id> --json` 与 GUI 仍会保留最近一条续跑记录，方便你或编排脚本一键恢复对应的 Agent 会话。

## 使用 CLI 编排多 Agent 任务

每个 Weft 窗格都会向子进程环境自动注入 `WEFT_SESSION`、`WEFT_WINDOW`、`WEFT_BLOCK`、`WEFT_SOCKET` 与 `WEFT_SERVER`，Agent 和脚本可通过 `weft whoami --json` 精确感知自身所处上下文。

### 确定性执行与等待（`weft run --wait`）

告别不稳定的 `sleep` 轮询，直接在窗格中执行命令并阻塞等待退出：

```bash
PANE=$(weft split --split=right --cwd ~/project)
weft run --block "$PANE" --wait -- go test -race ./pkg/...
```

也可以针对已有 Agent 窗格专门等待 OSC 7501 状态跃迁：

```bash
weft wait "$PANE" --status done,blocked,error --timeout 10m
```

### 抓取干净的终端画面（`weft capture`）

直接从服务端的 `libghostty-vt` 状态镜像读取渲染后的纯文本，默认不夹杂原始 ANSI 转义噪音（如需保留颜色可传 `--ansi`）：

```bash
# 读取最近 80 行可见输出
weft capture blk_01j9 --lines 80

# 以 JSON 结构化方式导出含回滚缓冲区的数据
weft capture blk_01j9 --scrollback --json
```

### 订阅实时状态事件（`weft events`）

通过 NDJSON 事件流构建多 Agent 监控面板、通知中继或编排器：

```bash
weft events --filter program_status,resume_record,notification --json
```

示例事件负载：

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

## 一键安装 Agent Skill（`weft skill`）

Weft 内置了面向 AI 编程 Agent 的 Skill 指南，教会 Agent 安全地发现会话、切分窗格、读取缓冲区与控制已连接的 Weft 客户端：

```bash
# 为本地 AI 编程 Agent 安装 Weft Skill
weft skill setup

# 查看输出给 Agent 的指南内容
weft skill show

# 移除已安装的 Skill
weft skill remove
```

安装后，Agent 会自动调用 `weft whoami --json` 定位当前工作区，并通过 `weft ls`、`weft split`、`weft capture` 与 `weft wait` 高效协作，不会误触其他无关用户会话。
