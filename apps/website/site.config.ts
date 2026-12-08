import { defineSite } from 'nsgo-website/config';

const repo = 'https://github.com/nsgo-dev/weft-app';

const luaSnippet = `-- ~/.config/weft/init.lua
-- Live GUI settings (weft.set is an identical alias)
weft.setting("dark_theme", "TokyoNight")
weft.setting("font_size", 13.5)
weft.setting("cursor_style", "bar")

-- Chord keymaps (tmux-style prefix)
weft.bind("ctrl+a>|", "pane.split", { direction = "right" })
weft.bind("ctrl+a>-", "pane.split", { direction = "below" })
weft.bind("ctrl+a>h", "pane.focus", { direction = "left" })
weft.bind("ctrl+a>l", "pane.focus", { direction = "right" })
weft.bind("ctrl+a>z", "pane.zoom")

-- Exclusive resize mode
weft.mode("repeat", { exclusive = true })
weft.bind("ctrl+a>r",      "client.mode.enter", { name = "repeat" })
weft.bind("repeat/h",      "pane.resize", { direction = "left", amount = 5 })
weft.bind("repeat/l",      "pane.resize", { direction = "right", amount = 5 })
weft.bind("repeat/escape", "client.mode.exit")

-- Custom Lua action (appears in Command Palette under Lua)
weft.action({
  name = "workspace.dev",
  description = "Open a side-by-side split pane",
  run = function(ctx)
    weft.client.queue("pane.split", { direction = "right" })
  end,
})`;

const cliSnippet = `# Start or connect to the persistent Weft server
weft server start

# Create a workspace session and split a right pane
SID=$(weft new --name api-refactor --cwd ~/project)
PANE=$(weft split --session "$SID" --split=right)

# Run a command in a new window and wait for exit status
weft run --wait --dir ~/project -- go test -race ./...

# Capture clean screen output and inspect live coding agents
weft capture "$PANE" --lines 80
weft agent status --json

# Stream live agent/program status transitions
weft events --type block.status_changed --json`;

export default defineSite({
	languages: ['en', 'zh'],
	name: 'Weft',
	title: {
		en: 'Weft — Cross-Platform Persistent Terminal Multiplexer',
		zh: 'Weft — 跨平台持久化终端复用器',
	},
	description: {
		en: 'A persistent, server-client terminal emulator and multiplexer built with NSGo and libghostty-vt in pure Go. Native on macOS, Linux, Windows, iOS, Android, and Web/WASM.',
		zh: '基于 NSGo 与 libghostty-vt、纯 Go 零 cgo 打造的持久化服务端-客户端终端复用器，原生覆盖 macOS、Linux、Windows、iOS、Android 与 Web/WASM。',
	},
	logo: './src/assets/logo.png',
	favicon: '/favicon.svg',
	customCss: ['./src/styles/weft.css'],
	repo,
	branch: 'main',
	path: 'apps/website',
	editLink: true,
	changelog: false,
	share: { cards: false },
	community: [
		{
			label: 'NSGo',
			note: { en: 'Cross-platform native UI engine powering Weft', zh: '驱动 Weft 的跨平台原生 UI 引擎' },
			href: 'https://nsgo.dev',
			icon: 'nsgo',
		},
		{
			label: { en: 'NSGo Telegram', zh: 'NSGo Telegram 群组' },
			note: '@nsgo_dev',
			href: 'https://t.me/nsgo_dev',
			icon: 'telegram',
		},
		{
			label: 'Awesome NSGo',
			note: { en: 'Apps, libraries, and ecosystem resources', zh: '应用、库与生态资源' },
			href: 'https://awesomensgo.dev/',
			icon: 'star',
		},
	],
	docs: {
		dir: '../../docs/public',
		sidebar: [
			{
				label: { en: 'Getting Started', zh: '快速开始' },
				items: ['docs', 'docs/quick-start', 'docs/mobile'],
			},
			{
				label: { en: 'Reference', zh: '使用参考' },
				items: ['docs/cli', 'docs/config'],
			},
			{
				label: { en: 'Agents & Architecture', zh: 'Agent 与架构' },
				items: ['docs/agents', 'docs/architecture'],
			},
		],
	},
	home: {
		status: {
			en: 'Pure Go · libghostty-vt · NSGo',
			zh: '纯 Go 零 cgo · libghostty-vt · NSGo',
		},
		headline: {
			en: ['One terminal server,', 'every screen in sync.'],
			zh: ['一个终端服务端，', '全平台实时同步。'],
		},
		lead: {
			en: 'Weft separates persistent terminal sessions from every GUI and CLI client. Attach from desktop, mobile, browser, or AI coding agents over Unix sockets, TCP, WebSocket with QR pairing, or OpenSSH stdio.',
			zh: 'Weft 将持久化终端服务端与任意 GUI / CLI 客户端解耦。通过 Unix Socket、TCP、扫码配对 WebSocket 或 OpenSSH stdio，在桌面端、移动端、浏览器与 AI 编程 Agent 间实时同步同一会话。',
		},
		actions: [
			{ label: { en: 'Quick Start', zh: '快速开始' }, href: 'docs/quick-start/', variant: 'primary', icon: 'rocket' },
			{ label: { en: 'Read the Docs', zh: '阅读文档' }, href: 'docs/', variant: 'secondary', icon: 'open-book' },
			{ label: 'GitHub', href: repo, variant: 'secondary', icon: 'github' },
		],
		chips: {
			en: ['macOS', 'Linux', 'Windows', 'iOS', 'Android', 'Web / WASM'],
			zh: ['macOS', 'Linux', 'Windows', 'iOS', 'Android', 'Web / WASM'],
		},
		visual: './src/components/TerminalHero.tsx',
		sections: {
			en: [
				{
					type: 'component',
					component: './src/components/WeftWorkbench.tsx',
				},
				{
					type: 'features',
					id: 'features',
					eyebrow: 'Capabilities',
					title: 'Built for persistent sessions and agentic workflows',
					text: 'Every pane, split tree, scrollback buffer, and agent signal lives on the Weft server—so closing a window or switching networks never interrupts your work.',
					items: [
						{
							icon: 'server-bolt',
							title: 'Multi-Client Live Sync',
							text: 'Sessions survive GUI restarts, network drops, and device switches. Attach desktop, mobile, and CLI clients simultaneously with frame-one libghostty-vt mirroring.',
						},
						{
							icon: 'bot-sparkle',
							title: '8-Agent Live Status & One-Tap Approval',
							text: 'Zero-config live detection for Claude Code, Codex, Gemini CLI, OpenCode, Aider, Goose, Amp, and Cursor Agent—plus native hooks and one-tap Approve (y) / Deny (n) on desktop and mobile.',
						},
						{
							icon: 'columns',
							title: 'Splits, Layout Presets & Vim Copy Mode',
							text: 'Binary split trees, floating overlays, Layout Presets, pane zoom, undo-close recovery, Broadcast Input, Read-Only Lock, and keyboard-driven Vim Copy Mode.',
						},
						{
							icon: 'sliders',
							title: 'Inspector, Snippets & Quick-Select',
							text: 'Inspect live terminal and OSC state in Terminal Inspector, organize tagged auto-run Command Snippets, and pick URLs or file paths with Quick-Select.',
						},
						{
							icon: 'code-sparkle',
							title: 'Lua 5.1 Config & Exclusive Modes',
							text: 'Configure live GUI settings, chord keymaps, exclusive modal bindings, Ghostty themes, and Command Palette actions in ~/.config/weft/init.lua.',
						},
						{
							icon: 'plug-bolt',
							title: 'Pure Go, Zero cgo & Multi-Transport',
							text: 'Unix sockets, TCP, desktop OpenSSH stdio (ssh -T ... weft server stdio), and WebSocket QR pairing with per-device tokens—plus weft cp and weft forward.',
						},
					],
				},
				{
					type: 'split',
					eyebrow: 'Configuration',
					title: 'Programmable Lua keymaps and live settings',
					text: 'Define live settings, tmux-style chords, exclusive resize modes, and custom Command Palette actions in Lua 5.1—validated with weft config check and inspectable with weft keymap.',
					items: [
						{
							icon: 'keyboard',
							title: 'Chord Sequences & Exclusive Modes',
							text: 'Bind chords like ctrl+a>| or enter isolated modes such as repeat with repeat/h and repeat/escape bindings.',
						},
						{
							icon: 'layers',
							title: 'Direct RPC & Client Action Queues',
							text: 'Call any server JSON-RPC method with weft.call and dispatch ordered client actions via weft.client.queue.',
						},
						{
							icon: 'sliders',
							title: 'Live GUI Settings & Ghostty Themes',
							text: 'Apply dark_theme, light_theme, font_size, cursor_style, and scrollback_mb live from init.lua without restarting.',
						},
					],
					code: { lang: 'lua', code: luaSnippet },
				},
				{
					type: 'split',
					eyebrow: 'Automation & Agents',
					title: 'Scriptable CLI for humans and AI coding agents',
					text: 'Every workspace operation is exposed through a JSON-capable CLI and JSON-RPC 2.0 control protocol. Spawn panes, run commands, inspect active agents, and capture rendered buffers deterministically.',
					items: [
						{
							icon: 'terminal',
							title: 'Complete Workspace & Agent CLI',
							text: 'From weft split, weft run --wait, and weft capture to weft status, weft agent hooks, weft pair, weft cp, and weft forward—with --json support throughout.',
						},
						{
							icon: 'activity',
							title: 'Real-Time Event Pub/Sub',
							text: 'Subscribe to pane exits, notifications, and block.status_changed transitions with weft events and weft wait.',
						},
						{
							icon: 'bell-ring',
							title: 'One-Command Hooks & Skill Setup',
							text: 'Run weft agent hooks install all for native Claude/Codex/Gemini status hooks and weft skill setup to teach coding agents the CLI.',
						},
					],
					code: { lang: 'bash', code: cliSnippet },
				},
				{
					type: 'cards',
					eyebrow: 'Cross-Platform',
					title: 'Six targets, one codebase',
					text: 'Built on NSGo’s native UI engine and pure Go transport stack—connect to the same persistent Weft server from any device.',
					columns: 3,
					items: [
						{ icon: 'laptop', title: 'macOS', text: 'Native Apple Silicon & Intel GUI with Unix socket, OpenSSH stdio, and embedded WebSocket pairing on port 7502.' },
						{ icon: 'app-window', title: 'Windows', text: 'Native Windows GUI and CLI with zero-cgo pure Go builds, OpenSSH stdio, and WebSocket pairing.' },
						{ icon: 'terminal', title: 'Linux', text: 'Native Linux GUI plus headless weft server daemon with Unix socket, TCP, WebSocket, and OpenSSH stdio.' },
						{ icon: 'smartphone', title: 'iOS', text: 'QR-paired WebSocket client with auto-reconnect, one-tap agent approval bar, Snippets, Quick-Select, and touch keys.' },
						{ icon: 'blocks', title: 'Android', text: 'Pure Go arm64 WebSocket client with QR pairing, direct ws:// token connect, Power Tools strip, and live status badges.' },
						{ icon: 'globe', title: 'Web / WASM', text: 'Run the Weft client in any browser over WebSocket mirroring.' },
					],
				},
				{
					type: 'end',
					logo: './src/assets/logo.svg',
					title: 'Start multiplexing with Weft',
					text: 'Start the persistent server, open the native app, and configure your Lua keymaps and AI coding agents in minutes.',
					actions: [
						{ label: 'Quick Start', href: 'docs/quick-start/', variant: 'primary', icon: 'rocket' },
						{ label: 'GitHub', href: repo, variant: 'secondary', icon: 'github' },
					],
				},
			],
			zh: [
				{
					type: 'component',
					component: './src/components/WeftWorkbench.tsx',
				},
				{
					type: 'features',
					id: 'features',
					eyebrow: '核心能力',
					title: '为持久化会话与 Agent 工作流而生',
					text: '每个窗格、分屏树、回滚缓冲区与 Agent 状态信号都驻留在 Weft 服务端——关闭窗口或切换网络均不中断任务。',
					items: [
						{
							icon: 'server-bolt',
							title: '多客户端实时同步',
							text: '会话在界面重启、网络波动或切换设备后持续存活。桌面端、移动端与 CLI 可同时附着，通过 libghostty-vt 镜像首帧还原现场。',
						},
						{
							icon: 'bot-sparkle',
							title: '8 款 Agent 实时监测与一键审批',
							text: '零配置检测 Claude Code、Codex、Gemini CLI、OpenCode、Aider、Goose、Amp 与 Cursor Agent，配合原生 Hook 及桌面/移动端一键允许（y）/拒绝（n）。',
						},
						{
							icon: 'columns',
							title: '分屏、布局预设与 Vim 复制模式',
							text: '支持二分分屏树、浮动图层、布局预设、窗格缩放、关闭撤销恢复、广播输入、只读锁定与全键盘 Vim 复制模式。',
						},
						{
							icon: 'sliders',
							title: '检查器、命令片段与快速选取',
							text: '在 Terminal Inspector 中实时排查终端与 OSC 状态，使用带标签与自动执行的命令片段，并用 Quick-Select 快速提取链接和路径。',
						},
						{
							icon: 'code-sparkle',
							title: 'Lua 5.1 配置与独占模式',
							text: '在 ~/.config/weft/init.lua 中编写实时生效的 GUI 设置、和弦快捷键、独占模式、Ghostty 主题与命令面板自定义动作。',
						},
						{
							icon: 'plug-bolt',
							title: '纯 Go 零 cgo 与多传输协议',
							text: '支持 Unix Socket、TCP、桌面端 OpenSSH stdio（ssh -T ... weft server stdio）以及带扫码与单设备令牌的 WebSocket，内置 weft cp 与 weft forward。',
						},
					],
				},
				{
					type: 'split',
					eyebrow: '配置与快捷键',
					title: '可编程的 Lua 键位与实时设置',
					text: '用简洁的 Lua 5.1 定义实时生效选项、tmux 风格和弦键、独占调整模式与自定义命令面板动作，通过 weft config check 校验并用 weft keymap 随时查看。',
					items: [
						{
							icon: 'keyboard',
							title: '和弦按键与独占模式',
							text: '支持 ctrl+a>| 等多步和弦按键，以及 repeat/h、repeat/escape 等独占模式绑定，不离键盘完成布局微调。',
						},
						{
							icon: 'layers',
							title: '直调 RPC 与客户端动作队列',
							text: '通过 weft.call 调用任意服务端 JSON-RPC 方法，并用 weft.client.queue 编排有序客户端操作。',
						},
						{
							icon: 'sliders',
							title: '实时 GUI 设置与 Ghostty 主题',
							text: '在 init.lua 中配置 dark_theme、light_theme、font_size、cursor_style 与 scrollback_mb，重载后立即生效。',
						},
					],
					code: { lang: 'lua', code: luaSnippet },
				},
				{
					type: 'split',
					eyebrow: '自动化与 Agent',
					title: '面向开发者与 AI Agent 的 CLI 套件',
					text: '所有工作区操作均通过支持 --json 的 CLI 与 JSON-RPC 2.0 控制协议暴露。创建窗格、执行命令、查看活跃 Agent 并确定性抓取终端画面。',
					items: [
						{
							icon: 'terminal',
							title: '完整工作区与 Agent 命令集',
							text: '涵盖 weft split、weft run --wait、weft capture、weft status、weft agent hooks、weft pair、weft cp 与 weft forward，全程支持 --json。',
						},
						{
							icon: 'activity',
							title: '实时事件发布订阅',
							text: '通过 weft events 与 weft wait 订阅窗格退出、系统通知以及 block.status_changed 状态跃迁。',
						},
						{
							icon: 'bell-ring',
							title: '一键装配 Hook 与 Agent Skill',
							text: '运行 weft agent hooks install all 安装 Claude/Codex/Gemini 原生 Hook，运行 weft skill setup 注入 CLI 指南。',
						},
					],
					code: { lang: 'bash', code: cliSnippet },
				},
				{
					type: 'cards',
					eyebrow: '全平台覆盖',
					title: '六个平台，同一套代码',
					text: '依托 NSGo 原生 UI 引擎与纯 Go 传输层，任意设备都能接入同一个持久化 Weft 服务端。',
					columns: 3,
					items: [
						{ icon: 'laptop', title: 'macOS', text: '原生支持 Apple Silicon 与 Intel，支持 Unix Socket、OpenSSH stdio 与默认 7502 端口扫码配对。' },
						{ icon: 'app-window', title: 'Windows', text: '原生 Windows 图形界面与 CLI，纯 Go 零 cgo 编译，支持 OpenSSH stdio 与 WebSocket 配对。' },
						{ icon: 'terminal', title: 'Linux', text: '原生桌面端与无头 weft server 守护进程，支持 Unix Socket、TCP、WebSocket 与 OpenSSH stdio。' },
						{ icon: 'smartphone', title: 'iOS', text: '扫码配对 WebSocket 客户端，内置自动重连、一键 Agent 审批栏、命令片段、快速选取与触控按键栏。' },
						{ icon: 'blocks', title: 'Android', text: '纯 Go arm64 WebSocket 客户端，支持扫码配对与 ws:// 直连、快捷工具条及实时状态徽章。' },
						{ icon: 'globe', title: 'Web / WASM', text: '在浏览器中运行 Weft 客户端，通过 WebSocket 实时同步终端画面。' },
					],
				},
				{
					type: 'end',
					logo: './src/assets/logo.svg',
					title: '用 Weft 开启持久化终端工作流',
					text: '几分钟内启动持久化服务端、打开原生客户端，并完成 Lua 配置与 AI 编程 Agent 接入。',
					actions: [
						{ label: '快速开始', href: 'docs/quick-start/', variant: 'primary', icon: 'rocket' },
						{ label: 'GitHub', href: repo, variant: 'secondary', icon: 'github' },
					],
				},
			],
		},
	},
});
