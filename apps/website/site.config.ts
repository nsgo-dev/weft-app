import { defineSite } from 'nsgo-website/config';

const repo = 'https://github.com/nsgo-dev/terminal-app';

const luaSnippet = `-- ~/.config/nsgo-rex/init.lua
-- Chord keymaps (tmux-style prefix)
rex.bind("ctrl+a>shift+\\", "pane.split", { direction = "right" })
rex.bind("ctrl+a>-",        "pane.split", { direction = "down" })
rex.bind("ctrl+a>h",        "pane.focus", { direction = "left" })
rex.bind("ctrl+a>l",        "pane.focus", { direction = "right" })
rex.bind("shift+cmd+z",     "pane.zoom")
rex.bind("cmd+b",           "client.sidebar.toggle")

-- Exclusive resize mode
rex.mode("repeat", { exclusive = true })
rex.bind("ctrl+a>ctrl+r", "client.mode.enter", { name = "repeat" })
rex.bind("repeat/shift+h", "pane.resize", { direction = "left", amount = 5 })
rex.bind("repeat/shift+l", "pane.resize", { direction = "right", amount = 5 })
rex.bind("repeat/escape",  "client.mode.exit")

-- Custom Lua action calling server RPC + queuing client UI actions
rex.action{
  name = "goto_session",
  title = "Go to Session by Index",
  category = "Session",
  args = { index = "integer" },
  run = function(ctx, args)
    local res = rex.call("session.list")
    local target = res and res.sessions and res.sessions[args.index]
    if target then
      rex.client.queue("session.select", { session_id = target.session_id })
    end
  end,
}`;

const cliSnippet = `# Start or connect to the persistent Rex server
rex server start

# Create a workspace session and split a right pane
SID=$(rex new --name api-refactor --cwd ~/project)
PANE=$(rex split --session "$SID" --split=right)

# Run a command and wait for exit + OSC 7501 status
rex run --block "$PANE" --wait -- go test -race ./...

# Capture clean screen output for an AI coding agent
rex capture "$PANE" --lines 80

# Stream live OSC 7501 agent status transitions
rex events --filter program_status --json`;

export default defineSite({
	languages: ['en', 'zh'],
	name: 'Rex',
	title: {
		en: 'Rex — Cross-Platform Server-Client Terminal Multiplexer',
		zh: 'Rex — 跨平台服务端-客户端终端复用器',
	},
	description: {
		en: 'A persistent, server-client terminal emulator and multiplexer built with NSGo and libghostty-vt in pure Go. Native on macOS, Linux, Windows, iOS, Android, and Web/WASM.',
		zh: '基于 NSGo 与 libghostty-vt、纯 Go 零 cgo 打造的持久化服务端-客户端终端复用器，原生覆盖 macOS、Linux、Windows、iOS、Android 与 Web/WASM。',
	},
	logo: './src/assets/logo.png',
	favicon: '/favicon.svg',
	customCss: ['./src/styles/rex.css'],
	repo,
	branch: 'main',
	path: 'apps/website',
	editLink: true,
	changelog: false,
	share: { cards: false },
	community: [
		{
			label: 'NSGo',
			note: { en: 'Cross-platform native UI engine powering Rex', zh: '驱动 Rex 的跨平台原生 UI 引擎' },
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
				items: ['docs', 'docs/quick-start'],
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
			en: 'Rex separates your persistent terminal sessions from every GUI and CLI client. Attach from desktop, mobile, browser, or AI coding agents over Unix sockets, TCP, WebSocket, or SSH.',
			zh: 'Rex 将持久化终端服务端与任意 GUI / CLI 客户端解耦。通过 Unix Socket、TCP、WebSocket 或 SSH，在桌面端、移动端、浏览器与 AI 编程 Agent 间无缝接入同一会话。',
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
					component: './src/components/RexWorkbench.tsx',
				},
				{
					type: 'features',
					id: 'features',
					eyebrow: 'Capabilities',
					title: 'Built for persistent sessions and agentic workflows',
					text: 'Every pane, split tree, scrollback buffer, and OSC signal lives on the Rex server—so closing a window never kills your work.',
					items: [
						{
							icon: 'server-bolt',
							title: 'Persistent Server-Client Daemon',
							text: 'Sessions survive GUI restarts, network drops, and device switches. Reattach instantly via live terminal mirroring.',
						},
						{
							icon: 'columns',
							title: 'Binary Split Trees & Floating Layers',
							text: 'Arbitrarily nested splits, pane zoom, focus history, undo-close recovery, and floating overlay panes.',
						},
						{
							icon: 'bot-sparkle',
							title: 'Native AI Agent Observability',
							text: 'First-class OSC 7501 status tracking (working, blocked, error, done) and OSC 7577 resume records for Claude Code, Codex, and custom agents.',
						},
						{
							icon: 'code-sparkle',
							title: 'Lua 5.1 Configuration & Modes',
							text: 'Configure chord keymaps, exclusive modal bindings, Ghostty themes, and scripted JSON-RPC actions in ~/.config/rex/init.lua.',
						},
						{
							icon: 'plug-bolt',
							title: 'Multi-Transport Connectivity',
							text: 'Connect seamlessly over Unix domain sockets, TCP, WebSocket, or SSH—complete with port forwarding and file transfer.',
						},
						{
							icon: 'shield-check',
							title: 'Pure Go, Zero cgo + libghostty-vt',
							text: 'Powered by NSGo and libghostty-vt terminal emulation with zero cgo dependencies across every desktop, mobile, and WASM target.',
						},
					],
				},
				{
					type: 'split',
					eyebrow: 'Configuration',
					title: 'Programmable Lua keymaps and modal workflows',
					text: 'Define tmux-style chords, exclusive resize modes, and automated pane actions in clean Lua 5.1—validated by rex config and inspectable with rex keymap.',
					items: [
						{
							icon: 'keyboard',
							title: 'Chord Sequences & Exclusive Modes',
							text: 'Bind multi-step chords like ctrl+a>shift+\\ or enter isolated modes such as repeat for fluid keyboard-driven pane manipulation.',
						},
						{
							icon: 'layers',
							title: 'Direct RPC & Client Action Queues',
							text: 'Invoke any server JSON-RPC method with rex.call and dispatch ordered client UI effects through rex.client.queue.',
						},
						{
							icon: 'sliders',
							title: 'Ghostty Theme Compatibility',
							text: 'Reuse your existing Ghostty color palettes alongside font, cursor, and scrollback preferences.',
						},
					],
					code: { lang: 'lua', code: luaSnippet },
				},
				{
					type: 'split',
					eyebrow: 'Automation & Agents',
					title: 'Scriptable CLI for humans and AI coding agents',
					text: 'Every GUI action is exposed through a clean JSON-capable CLI and JSON-RPC control protocol. Spawn panes, run commands, wait for completion, and capture terminal buffers deterministically.',
					items: [
						{
							icon: 'terminal',
							title: '30+ Focused Subcommands',
							text: 'From rex split and rex run --wait to rex cp, rex forward, and rex capture—every operation supports structured --json output.',
						},
						{
							icon: 'activity',
							title: 'Real-Time Event Pub/Sub',
							text: 'Subscribe to pane output, layout mutations, and OSC 7501 agent state changes with rex events and rex wait.',
						},
						{
							icon: 'bell-ring',
							title: 'One-Command Agent Skill Setup',
							text: 'Run rex skill setup so coding agents immediately discover how to orchestrate sessions, inspect panes, and report status.',
						},
					],
					code: { lang: 'bash', code: cliSnippet },
				},
				{
					type: 'cards',
					eyebrow: 'Cross-Platform',
					title: 'Six targets, one codebase',
					text: 'Built on NSGo’s native UI engine and pure Go transport stack—connect to the same persistent Rex server from any device.',
					columns: 3,
					items: [
						{ icon: 'laptop', title: 'macOS', text: 'Native Apple Silicon & Intel GUI with Unix socket and SSH support.' },
						{ icon: 'app-window', title: 'Windows', text: 'Native Windows GUI and CLI with zero-cgo pure Go builds.' },
						{ icon: 'terminal', title: 'Linux', text: 'Native Linux GUI plus lightweight headless rex server daemon.' },
						{ icon: 'smartphone', title: 'iOS', text: 'Touch-friendly session sidebar and remote SSH / WebSocket attach.' },
						{ icon: 'blocks', title: 'Android', text: 'Pure Go arm64 build connecting directly to your workstation.' },
						{ icon: 'globe', title: 'Web / WASM', text: 'Run the full Rex client in any browser over WebSocket mirroring.' },
					],
				},
				{
					type: 'end',
					logo: './src/assets/logo.svg',
					title: 'Start multiplexing with Rex',
					text: 'Launch the persistent server, open the native app, and wire up your Lua config and AI coding agents in minutes.',
					actions: [
						{ label: 'Quick Start', href: 'docs/quick-start/', variant: 'primary', icon: 'rocket' },
						{ label: 'GitHub', href: repo, variant: 'secondary', icon: 'github' },
					],
				},
			],
			zh: [
				{
					type: 'component',
					component: './src/components/RexWorkbench.tsx',
				},
				{
					type: 'features',
					id: 'features',
					eyebrow: '核心能力',
					title: '为持久化会话与 Agent 工作流而生',
					text: '每个窗格、分屏树、回滚缓冲区与 OSC 状态信号都驻留在 Rex 服务端——关闭窗口绝不中断你的工作。',
					items: [
						{
							icon: 'server-bolt',
							title: '持久化服务端-客户端架构',
							text: '会话在界面重启、网络波动或切换设备后依然存活，通过终端状态镜像秒级恢复现场。',
						},
						{
							icon: 'columns',
							title: '二分分屏树与浮动图层',
							text: '支持任意嵌套分屏、窗格缩放、焦点历史回溯、关闭撤销恢复与浮动悬浮窗格。',
						},
						{
							icon: 'bot-sparkle',
							title: '原生 AI Agent 状态可观测性',
							text: '内置 OSC 7501 程序状态（working / blocked / error / done）与 OSC 7577 续跑记录，无缝适配 Claude Code、Codex 与自定义 Agent。',
						},
						{
							icon: 'code-sparkle',
							title: 'Lua 5.1 配置与独占模式',
							text: '在 ~/.config/rex/init.lua 中编排和弦快捷键、独占模式、Ghostty 配色主题与 JSON-RPC 自动化动作。',
						},
						{
							icon: 'plug-bolt',
							title: '多传输协议接入',
							text: '原生支持 Unix Domain Socket、TCP、WebSocket 与 SSH，内置端口转发与文件传输。',
						},
						{
							icon: 'shield-check',
							title: '纯 Go 零 cgo + libghostty-vt',
							text: '基于 NSGo 与 libghostty-vt 终端仿真，全平台纯 Go 构建，无 cgo 交叉编译负担。',
						},
					],
				},
				{
					type: 'split',
					eyebrow: '配置与快捷键',
					title: '可编程的 Lua 键位与模式系统',
					text: '用简洁的 Lua 5.1 定义 tmux 风格和弦键、独占调整模式与多步脚本动作，通过 rex config 校验并用 rex keymap 随时查看。',
					items: [
						{
							icon: 'keyboard',
							title: '和弦按键与独占模式',
							text: '支持 ctrl+a>shift+\\ 等多步和弦按键，以及 repeat 等独占模式，全程不离键盘完成布局微调。',
						},
						{
							icon: 'layers',
							title: '直调 RPC 与客户端动作队列',
							text: '通过 rex.call 调用任意服务端 JSON-RPC 方法，并用 rex.client.queue 编排有序客户端操作。',
						},
						{
							icon: 'sliders',
							title: '兼容 Ghostty 主题',
							text: '直接复用 Ghostty 配色方案，配合字体、光标与回滚行数配置，开箱即用。',
						},
					],
					code: { lang: 'lua', code: luaSnippet },
				},
				{
					type: 'split',
					eyebrow: '自动化与 Agent',
					title: '面向开发者与 AI Agent 的 CLI 套件',
					text: '所有界面操作均通过 JSON-RPC 控制协议与 CLI 完整暴露。创建窗格、执行命令、等待结束并精确抓取终端屏幕内容。',
					items: [
						{
							icon: 'terminal',
							title: '30+ 精准子命令',
							text: '涵盖 rex split、rex run --wait、rex capture、rex cp 与 rex forward，全面支持 --json 结构化输出。',
						},
						{
							icon: 'activity',
							title: '实时事件发布订阅',
							text: '通过 rex events 与 rex wait 订阅窗格输出、布局变化与 OSC 7501 Agent 状态跃迁。',
						},
						{
							icon: 'bell-ring',
							title: '一键装配 Agent Skill',
							text: '运行 rex skill setup，让编程 Agent 自动学会管理会话、抓取屏幕并上报执行状态。',
						},
					],
					code: { lang: 'bash', code: cliSnippet },
				},
				{
					type: 'cards',
					eyebrow: '全平台覆盖',
					title: '六个平台，同一套代码',
					text: '依托 NSGo 原生 UI 引擎与纯 Go 传输层，任意设备都能接入同一个持久化 Rex 服务端。',
					columns: 3,
					items: [
						{ icon: 'laptop', title: 'macOS', text: '原生支持 Apple Silicon 与 Intel，直连 Unix Socket 与远程 SSH。' },
						{ icon: 'app-window', title: 'Windows', text: '原生 Windows 图形界面与 CLI，纯 Go 零 cgo 编译。' },
						{ icon: 'terminal', title: 'Linux', text: '原生桌面端与轻量级无头 rex server 守护进程。' },
						{ icon: 'smartphone', title: 'iOS', text: '适配触控的会话侧边栏，通过 SSH / WebSocket 随时接入工作站。' },
						{ icon: 'blocks', title: 'Android', text: '纯 Go arm64 构建，低延迟镜像连接远程终端。' },
						{ icon: 'globe', title: 'Web / WASM', text: '在浏览器中运行完整 Rex 客户端，通过 WebSocket 实时同步。' },
					],
				},
				{
					type: 'end',
					logo: './src/assets/logo.svg',
					title: '立即开始使用 Rex',
					text: '几分钟内启动持久化服务端、打开原生客户端，并完成你的 Lua 键位与 AI Agent 集成。',
					actions: [
						{ label: '快速开始', href: 'docs/quick-start/', variant: 'primary', icon: 'rocket' },
						{ label: 'GitHub', href: repo, variant: 'secondary', icon: 'github' },
					],
				},
			],
		},
	},
});
