import { createSignal, For, Show } from 'solid-js';
import type { Lang } from 'nsgo-website/config';

type AgentState = 'working' | 'blocked' | 'done' | 'idle';
type LayoutMode = 'split' | 'grid' | 'single';

interface Line {
	prompt?: boolean;
	cls: string;
	text: string;
}

interface PaneData {
	id: string;
	title: string;
	state: AgentState;
	lines: Line[];
}

interface SessionItem {
	id: string;
	name: string;
	host: string;
	state: AgentState;
	note: { en: string; zh: string };
	panes: PaneData[];
}

const INITIAL_SESSIONS: SessionItem[] = [
	{
		id: 'api-refactor',
		name: 'api-refactor',
		host: 'local',
		state: 'working',
		note: { en: 'claude · mirror.go', zh: 'claude · mirror.go' },
		panes: [
			{
				id: 'blk_01j9',
				title: 'claude — pkg/server/terminal_block.go',
				state: 'working',
				lines: [
					{ prompt: true, cls: 'weft-cmd', text: 'claude "stream Mirror.Frame() deltas to WebSocket clients"' },
					{ cls: 'weft-cyan', text: '● OSC 7501 state=working  "coalescing 16ms frame ticks"' },
					{ cls: 'weft-out', text: '  Modified pkg/server/terminal_block.go (+68 -12)' },
					{ cls: 'weft-ok', text: '  ✓ zero-cgo verified on darwin/arm64, linux/amd64, js/wasm' },
					{ cls: 'weft-dim', text: '  OSC 7577 resume record saved for auto-recovery' },
				],
			},
			{
				id: 'blk_01ja',
				title: 'zsh — orchestrator',
				state: 'done',
				lines: [
					{ prompt: true, cls: 'weft-cmd', text: 'weft ls --json | jq ".sessions | length"' },
					{ cls: 'weft-out', text: '4' },
					{ prompt: true, cls: 'weft-cmd', text: 'weft capture -b blk_01j9 --trim --lines 2' },
					{ cls: 'weft-ok', text: '  ✓ zero-cgo verified on darwin/arm64, linux/amd64, js/wasm' },
					{ cls: 'weft-dim', text: '  OSC 7577 resume record saved for auto-recovery' },
				],
			},
			{
				id: 'blk_01jb',
				title: 'weft events — OSC 7501 stream',
				state: 'idle',
				lines: [
					{ prompt: true, cls: 'weft-cmd', text: 'weft events --type block.status_changed' },
					{ cls: 'weft-cyan', text: '18:04:11  blk_01j9  working  "running go test -race"' },
					{ cls: 'weft-ok', text: '18:04:16  blk_01ja  done     "13/13 CLI tests pass"' },
					{ cls: 'weft-amber', text: '18:04:19  blk_02k4  blocked  "Approve v1.0.0 tag?"' },
				],
			},
		],
	},
	{
		id: 'release-v1',
		name: 'release-v1.0',
		host: 'local',
		state: 'blocked',
		note: { en: 'codex · awaiting approval', zh: 'codex · 等待人工确认' },
		panes: [
			{
				id: 'blk_02k4',
				title: 'codex — release checklist',
				state: 'blocked',
				lines: [
					{ prompt: true, cls: 'weft-cmd', text: 'codex "package macOS, Windows, Linux, and Web/WASM"' },
					{ cls: 'weft-ok', text: '  ✓ macos_arm64 (22.4 MB)  windows_x64  linux_x64  web' },
					{ cls: 'weft-amber', text: '▲ OSC 7501 state=blocked  "Push release tag v1.0.0? [y/N]"' },
					{ cls: 'weft-dim', text: '  Waiting for confirmation via GUI or `weft send blk_02k4 y`' },
				],
			},
			{
				id: 'blk_02k5',
				title: 'weft forward — preview tunnel',
				state: 'done',
				lines: [
					{ prompt: true, cls: 'weft-cmd', text: 'weft forward -L 4321:127.0.0.1:4321' },
					{ cls: 'weft-ok', text: '  ✓ relaying TCP over weft.data.bytes.v1 (2 active conns)' },
					{ cls: 'weft-out', text: '  GET /docs/agents/   200 OK   1.8ms' },
				],
			},
			{
				id: 'blk_02k6',
				title: 'nsgo test — visual acceptance',
				state: 'done',
				lines: [
					{ prompt: true, cls: 'weft-cmd', text: 'go tool nsgo test -target macos -activate ./apps/terminal' },
					{ cls: 'weft-ok', text: '  PASS  TestVisualAcceptanceDesktop (1.12s)' },
				],
			},
		],
	},
	{
		id: 'ssh-prod',
		name: 'ssh://build-01',
		host: 'build-01',
		state: 'done',
		note: { en: 'mirror · 11ms RTT', zh: '镜像同步 · 11ms 延迟' },
		panes: [
			{
				id: 'blk_04f1',
				title: 'build-01 — docker buildx',
				state: 'done',
				lines: [
					{ prompt: true, cls: 'weft-cmd', text: 'weft -S build-01 run --wait -- make release' },
					{ cls: 'weft-ok', text: '  ✓ built linux/amd64 + linux/arm64 static binaries' },
					{ cls: 'weft-cyan', text: '● OSC 7501 state=done  exit=0  (12.4s)' },
				],
			},
			{
				id: 'blk_04f2',
				title: 'weft cp — artifact sync',
				state: 'idle',
				lines: [
					{ prompt: true, cls: 'weft-cmd', text: 'weft cp build-01:/srv/dist/weft-linux-amd64 ./dist/' },
					{ cls: 'weft-ok', text: '  ✓ transferred 11.8 MB (sha256 verified)' },
				],
			},
			{
				id: 'blk_04f3',
				title: 'htop — 24 cores',
				state: 'idle',
				lines: [
					{ cls: 'weft-cyan', text: '  CPU  [||||||              28%]   MEM  6.2G / 32.0G' },
					{ cls: 'weft-dim', text: '  PID 4102  weft server run --ws 0.0.0.0:7502' },
				],
			},
		],
	},
];

export default function WeftWorkbench(props: { lang: Lang }) {
	const isZh = () => props.lang === 'zh';
	const [sessionId, setSessionId] = createSignal(INITIAL_SESSIONS[0].id);
	const [layout, setLayout] = createSignal<LayoutMode>('grid');
	const [focusedIdx, setFocusedIdx] = createSignal(0);
	const [paletteOpen, setPaletteOpen] = createSignal(false);
	const [extraLines, setExtraLines] = createSignal<Line[]>([]);
	const [liveStatus, setLiveStatus] = createSignal<AgentState | null>(null);

	const session = () => INITIAL_SESSIONS.find((s) => s.id === sessionId()) ?? INITIAL_SESSIONS[0];
	const visiblePanes = () => {
		const panes = session().panes;
		if (layout() === 'single') return [panes[focusedIdx()] ?? panes[0]];
		if (layout() === 'split') return panes.slice(0, 2);
		return panes;
	};

	const runPreset = (cmd: string, out: Line[], nextState?: AgentState) => {
		setExtraLines((prev) => [...prev.slice(-4), { prompt: true, cls: 'weft-cmd', text: cmd }, ...out]);
		if (nextState) setLiveStatus(nextState);
	};

	const statusLabel = (s: AgentState) => {
		if (isZh()) {
			return s === 'working' ? '运行中' : s === 'blocked' ? '等待确认' : s === 'done' ? '已完成' : '空闲';
		}
		return s;
	};

	return (
		<section class="weft-wb-section">
			<div class="weft-wb-head">
				<div class="weft-wb-eyebrow">{isZh() ? '交互式工作台预览' : 'INTERACTIVE WORKBENCH'}</div>
				<h2 class="weft-wb-title">
					{isZh() ? '像原生 IDE 一样编排所有终端与 AI 代理' : 'Orchestrate every terminal and AI agent in one workspace'}
				</h2>
				<p class="weft-wb-sub">
					{isZh()
						? '点击切换会话、分屏布局、窗格焦点或下方 CLI 快捷命令，直接体验 Weft 的持久化镜像与 OSC 7501 状态流。'
						: 'Switch sessions, toggle split layouts, open the command palette, or fire CLI commands below to preview live OSC 7501 status updates.'}
				</p>
			</div>

			<div class="weft-win" data-palette="mocha">
				{/* Top Toolbar */}
				<div class="weft-titlebar">
					<div class="weft-lights">
						<span class="weft-light red" aria-hidden="true" />
						<span class="weft-light yellow" aria-hidden="true" />
						<span class="weft-light green" aria-hidden="true" />
						<span class="weft-endpoint">
							weft · {session().name} ({session().host === 'local' ? 'unix://weft.sock' : `ssh://${session().host}`})
						</span>
					</div>
					<div class="weft-pill-group">
						<button type="button" class={layout() === 'single' ? 'weft-btn active' : 'weft-btn'} onClick={() => setLayout('single')}>
							{isZh() ? '单窗格' : 'Zoom'}
						</button>
						<button type="button" class={layout() === 'split' ? 'weft-btn active' : 'weft-btn'} onClick={() => setLayout('split')}>
							{isZh() ? '双栏分屏' : '2-Split'}
						</button>
						<button type="button" class={layout() === 'grid' ? 'weft-btn active' : 'weft-btn'} onClick={() => setLayout('grid')}>
							{isZh() ? '三窗格网格' : '3-Pane Grid'}
						</button>
						<button type="button" class={paletteOpen() ? 'weft-btn active' : 'weft-btn'} onClick={() => setPaletteOpen((v) => !v)}>
							⌘K {isZh() ? '命令面板' : 'Palette'}
						</button>
					</div>
				</div>

				{/* Sidebar + Multi-pane Workspace */}
				<div class="weft-wb-grid">
					<aside class="weft-wb-sidebar">
						<div class="weft-wb-side-label">
							<span>{isZh() ? '会话 · OSC 7501' : 'SESSIONS · OSC 7501'}</span>
							<span>{INITIAL_SESSIONS.length}</span>
						</div>
						<For each={INITIAL_SESSIONS}>
							{(item) => {
								const isActive = () => item.id === sessionId();
								const st = () => (isActive() && liveStatus() ? liveStatus()! : item.state);
								return (
									<button
										type="button"
										class={isActive() ? 'weft-wb-session active' : 'weft-wb-session'}
										onClick={() => {
											setSessionId(item.id);
											setFocusedIdx(0);
											setExtraLines([]);
											setLiveStatus(null);
										}}
									>
										<div class="weft-wb-session-row">
											<span class="weft-wb-session-name">
												<span class={`weft-dot ${st()}`} aria-hidden="true" />
												<span>{item.name}</span>
											</span>
											<span class={`weft-badge ${st()}`}>{statusLabel(st())}</span>
										</div>
										<div class="weft-wb-session-note">{isZh() ? item.note.zh : item.note.en}</div>
									</button>
								);
							}}
						</For>
					</aside>

					<div style={{ display: 'flex', 'flex-direction': 'column', 'min-width': '0' }}>
						<div class={`weft-wb-panes layout-${layout()}`}>
							<For each={visiblePanes()}>
								{(pane, idx) => {
									const isFocused = () => layout() === 'single' || focusedIdx() === idx();
									const isSpan = () => layout() === 'grid' && idx() === 0;
									const paneState = () => (idx() === 0 && liveStatus() ? liveStatus()! : pane.state);
									return (
										<div
											role="button"
											tabindex={0}
											class={`weft-pane${isFocused() ? ' focused' : ''}${isSpan() ? ' span-rows' : ''}`}
											onClick={() => setFocusedIdx(idx())}
											onKeyDown={(e) => {
												if (e.key === 'Enter' || e.key === ' ') setFocusedIdx(idx());
											}}
										>
											<div class="weft-pane-head">
												<span class="weft-pane-title">
													<span class={`weft-dot ${paneState()}`} aria-hidden="true" />
													<span>{pane.title}</span>
												</span>
												<span style={{ color: 'var(--rw-dim)' }}>{pane.id}</span>
											</div>
											<div class="weft-pane-body">
												<For each={pane.lines}>
													{(l) => (
														<div class="weft-line">
															{l.prompt && <span class="weft-prompt">❯</span>}
															<span class={l.cls}>{l.text}</span>
														</div>
													)}
												</For>
												<Show when={idx() === 0 && extraLines().length > 0}>
													<For each={extraLines()}>
														{(l) => (
															<div class="weft-line">
																{l.prompt && <span class="weft-prompt">❯</span>}
																<span class={l.cls}>{l.text}</span>
															</div>
														)}
													</For>
												</Show>
												<Show when={isFocused()}>
													<div class="weft-line" style={{ 'margin-top': '4px' }}>
														<span class="weft-prompt">❯</span>
														<span class="weft-cursor" aria-hidden="true" />
													</div>
												</Show>
											</div>
										</div>
									);
								}}
							</For>
						</div>

						{/* Interactive CLI Simulator Bar */}
						<div class="weft-cli-bar">
							<span class="weft-cli-label">{isZh() ? '试运行 CLI:' : 'Try CLI:'}</span>
							<button
								type="button"
								class="weft-cli-chip"
								onClick={() => {
									setLayout('grid');
									runPreset('weft split --split=right', [{ cls: 'weft-ok', text: '  ✓ created block:01jc (layout rebalanced)' }], 'working');
								}}
							>
								weft split --split=right
							</button>
							<button
								type="button"
								class="weft-cli-chip"
								onClick={() =>
									runPreset(
										'weft run --wait -- go test -race ./...',
										[
											{ cls: 'weft-ok', text: '  PASS  all 7 packages (0.62s)' },
											{ cls: 'weft-cyan', text: '● OSC 7501 state=done  exit=0' },
										],
										'done',
									)
								}
							>
								weft run --wait
							</button>
							<button
								type="button"
								class="weft-cli-chip"
								onClick={() =>
									runPreset(
										'weft send-key ctrl+a shift+\\',
										[{ cls: 'weft-purple', text: '  chord matched: pane.split { direction = "right" }' }],
										'working',
									)
								}
							>
								weft send-key ctrl+a
							</button>
							<button
								type="button"
								class="weft-cli-chip"
								onClick={() =>
									runPreset(
										'weft config reload',
										[{ cls: 'weft-ok', text: '  ✓ init.lua reloaded (generation 4, 38 bindings)' }],
										'done',
									)
								}
							>
								weft config reload
							</button>
						</div>
					</div>
				</div>

				{/* Command Palette Overlay */}
				<Show when={paletteOpen()}>
					<div class="weft-palette-backdrop" onClick={() => setPaletteOpen(false)}>
						<div class="weft-palette-card" onClick={(e) => e.stopPropagation()}>
							<div class="weft-palette-top">
								<span>⌘ {isZh() ? '输入命令或会话名称…' : 'Type a command or session…'}</span>
								<span class="weft-kbd">ESC</span>
							</div>
							<button
								type="button"
								class="weft-palette-item"
								onClick={() => {
									setLayout('grid');
									setPaletteOpen(false);
								}}
							>
								<span>{isZh() ? '窗格：三栏网格分屏' : 'Pane: Switch to 3-Pane Split Grid'}</span>
								<span class="weft-kbd">ctrl+a |</span>
							</button>
							<button
								type="button"
								class="weft-palette-item"
								onClick={() => {
									setLayout('single');
									setPaletteOpen(false);
								}}
							>
								<span>{isZh() ? '窗格：缩放当前窗格' : 'Pane: Zoom Active Pane'}</span>
								<span class="weft-kbd">⇧⌘Z</span>
							</button>
							<button
								type="button"
								class="weft-palette-item"
								onClick={() => {
									setSessionId('release-v1');
									setPaletteOpen(false);
								}}
							>
								<span>{isZh() ? '会话：跳转到阻塞代理 (release-v1.0)' : 'Session: Jump to Blocked Agent (release-v1.0)'}</span>
								<span class="weft-kbd">⌃2</span>
							</button>
							<button
								type="button"
								class="weft-palette-item"
								onClick={() => {
									runPreset('weft config reload', [{ cls: 'weft-ok', text: '  ✓ init.lua reloaded cleanly' }], 'done');
									setPaletteOpen(false);
								}}
							>
								<span>{isZh() ? '配置：热重载 init.lua' : 'Config: Reload init.lua'}</span>
								<span class="weft-kbd">⇧⌘,</span>
							</button>
						</div>
					</div>
				</Show>
			</div>

			{/* Architecture Sync Strip */}
			<div class="weft-arch-strip">
				<div class="weft-arch-card">
					<div class="weft-arch-card-k">01 · SERVER</div>
					<div class="weft-arch-card-v">{isZh() ? '常驻守护进程' : 'Persistent Daemon'}</div>
					<div class="weft-arch-card-d">
						{isZh() ? 'Unix / TCP / WebSocket / SSH 多协议监听，托管所有 PTY 与布局树。' : 'Owns PTYs, split trees & scrollback over Unix, TCP, WS, and SSH.'}
					</div>
				</div>
				<div class="weft-arch-card">
					<div class="weft-arch-card-k">02 · MIRROR</div>
					<div class="weft-arch-card-v">{isZh() ? '逐格实时镜像' : 'Cell-for-Cell Mirror'}</div>
					<div class="weft-arch-card-d">
						{isZh() ? '基于 libghostty-vt Mirror.Frame() 增量帧，多端同时在线零漂移。' : 'libghostty-vt delta frames keep desktop, mobile & browser in lockstep.'}
					</div>
				</div>
				<div class="weft-arch-card">
					<div class="weft-arch-card-k">03 · OSC 7501</div>
					<div class="weft-arch-card-v">{isZh() ? '原生 Agent 状态' : 'First-Class Agents'}</div>
					<div class="weft-arch-card-d">
						{isZh() ? '结构化追踪 working / blocked / error / done，无需抓取屏幕文本。' : 'Structured working, blocked, error & done states without scraping.'}
					</div>
				</div>
				<div class="weft-arch-card">
					<div class="weft-arch-card-k">04 · LUA 5.1</div>
					<div class="weft-arch-card-v">{isZh() ? '可编程快捷键' : 'Scriptable Keymaps'}</div>
					<div class="weft-arch-card-d">
						{isZh() ? 'init.lua 支持多键和弦、独占模式与自定义 RPC 动作热重载。' : 'init.lua chords, exclusive modes & RPC actions with hot reload.'}
					</div>
				</div>
			</div>
		</section>
	);
}
