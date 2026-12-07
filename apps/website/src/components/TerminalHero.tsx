import { createSignal, For } from 'solid-js';
import type { Lang } from 'nsgo-website/config';

type Palette = 'mocha' | 'tokyo' | 'dracula' | 'light';
type AgentState = 'working' | 'blocked' | 'done' | 'idle';

interface HeroLine {
	prompt?: boolean;
	cls: string;
	text: string;
}

interface HeroTab {
	id: string;
	label: string;
	host: string;
	blockId: string;
	cwd: string;
	state: AgentState;
	statusText: { en: string; zh: string };
	lines: HeroLine[];
}

const TABS: HeroTab[] = [
	{
		id: 'claude',
		label: '1: claude',
		host: 'unix://server.sock',
		blockId: 'blk_01j9',
		cwd: '~/terminal-app',
		state: 'working',
		statusText: { en: 'working · OSC 7501', zh: '运行中 · OSC 7501' },
		lines: [
			{ prompt: true, cls: 'rex-cmd', text: 'rex new api-refactor && rex split --split=right' },
			{ cls: 'rex-dim', text: 'session:01a2f8  window:01a2f9  block:01j9 (80x24)' },
			{ prompt: true, cls: 'rex-cmd', text: 'claude "wire MirrorConn over WebSocket"' },
			{ cls: 'rex-cyan', text: '● OSC 7501  state=working  "updating pkg/client/mirror.go"' },
			{ cls: 'rex-out', text: '  ✓ implemented ResizePixels + FramePing/Pong' },
			{ cls: 'rex-ok', text: '  PASS  pkg/client   (0.31s, -race, js/wasm ok)' },
			{ cls: 'rex-ok', text: '  PASS  pkg/server   (0.44s, real PTY mirror ok)' },
			{ cls: 'rex-purple', text: '  ↻ mirror delta: 142 bytes -> 3 attached clients' },
		],
	},
	{
		id: 'cli',
		label: '2: rex cli',
		host: 'unix://server.sock',
		blockId: 'blk_01ja',
		cwd: '~/terminal-app',
		state: 'done',
		statusText: { en: 'done · exit 0', zh: '已完成 · 退出码 0' },
		lines: [
			{ prompt: true, cls: 'rex-cmd', text: 'rex run --wait -- go test -race ./pkg/...' },
			{ cls: 'rex-ok', text: 'ok  .../pkg/protocol   0.11s' },
			{ cls: 'rex-ok', text: 'ok  .../pkg/layout     0.14s' },
			{ cls: 'rex-ok', text: 'ok  .../pkg/osc        0.08s' },
			{ cls: 'rex-ok', text: 'ok  .../pkg/config     0.22s' },
			{ cls: 'rex-ok', text: 'ok  .../pkg/cli        0.39s' },
			{ cls: 'rex-cyan', text: '● OSC 7501  state=done  duration=0.94s  exit=0' },
		],
	},
	{
		id: 'remote',
		label: '3: ssh://prod',
		host: 'ssh://build-01',
		blockId: 'blk_04f2',
		cwd: '/srv/releases',
		state: 'blocked',
		statusText: { en: 'blocked · needs input', zh: '阻塞 · 等待确认' },
		lines: [
			{ prompt: true, cls: 'rex-cmd', text: 'rex -S prod forward -L 8080:127.0.0.1:8080' },
			{ cls: 'rex-ok', text: '✓ tunnel active  127.0.0.1:8080 -> prod:8080' },
			{ prompt: true, cls: 'rex-cmd', text: 'rex -S prod cp ./dist/rex.tar.gz prod:/srv/' },
			{ cls: 'rex-out', text: '  uploaded 14.2 MB over rex.data.bytes.v1 (0.4s)' },
			{ cls: 'rex-amber', text: '▲ OSC 7501  state=blocked  "Deploy v1.0.0? [y/N]"' },
			{ cls: 'rex-dim', text: '  OSC 777 notification delivered to macOS + iOS' },
		],
	},
];

const PALETTES: { id: Palette; label: string }[] = [
	{ id: 'mocha', label: 'Mocha' },
	{ id: 'tokyo', label: 'Tokyo' },
	{ id: 'dracula', label: 'Dracula' },
	{ id: 'light', label: 'Light' },
];

export default function TerminalHero(props: { lang: Lang }) {
	const isZh = () => props.lang === 'zh';
	const [tabIdx, setTabIdx] = createSignal(0);
	const [palette, setPalette] = createSignal<Palette>('mocha');

	const tab = () => TABS[tabIdx()] ?? TABS[0];

	return (
		<div class="rex-win" data-palette={palette()}>
			{/* macOS Window Chrome + Live Ghostty Theme Switcher */}
			<div class="rex-titlebar">
				<div class="rex-lights">
					<span class="rex-light red" aria-hidden="true" />
					<span class="rex-light yellow" aria-hidden="true" />
					<span class="rex-light green" aria-hidden="true" />
					<span class="rex-endpoint">rex · {tab().host}</span>
				</div>
				<div class="rex-pill-group" role="group" aria-label="Theme">
					<For each={PALETTES}>
						{(p) => (
							<button
								type="button"
								class={palette() === p.id ? 'rex-btn active' : 'rex-btn'}
								onClick={() => setPalette(p.id)}
							>
								{p.label}
							</button>
						)}
					</For>
				</div>
			</div>

			{/* Tab Strip + Live OSC 7501 Pill */}
			<div class="rex-tabs">
				<div class="rex-tab-list" role="tablist">
					<For each={TABS}>
						{(t, idx) => (
							<button
								type="button"
								role="tab"
								aria-selected={tabIdx() === idx() ? 'true' : 'false'}
								class={tabIdx() === idx() ? 'rex-tab active' : 'rex-tab'}
								onClick={() => setTabIdx(idx())}
							>
								<span class={`rex-dot ${t.state}`} aria-hidden="true" />
								<span>{t.label}</span>
							</button>
						)}
					</For>
				</div>
				<span class={`rex-badge ${tab().state}`}>
					<span class={`rex-dot ${tab().state}`} aria-hidden="true" />
					{isZh() ? tab().statusText.zh : tab().statusText.en}
				</span>
			</div>

			{/* Crisp ANSI Terminal Output */}
			<div class="rex-term-body">
				<For each={tab().lines}>
					{(line) => (
						<div class="rex-line">
							{line.prompt && <span class="rex-prompt">❯</span>}
							<span class={line.cls}>{line.text}</span>
						</div>
					)}
				</For>
				<div class="rex-line" style={{ 'margin-top': '4px' }}>
					<span class="rex-prompt">❯</span>
					<span class="rex-cursor" aria-hidden="true" />
				</div>
			</div>

			{/* Bottom Status Bar */}
			<div class="rex-statusbar">
				<div style={{ display: 'flex', 'align-items': 'center', gap: '8px' }}>
					<span class="rex-mode-tag">NORMAL</span>
					<span>{tab().blockId}</span>
					<span style={{ opacity: '0.65' }}>{tab().cwd}</span>
				</div>
				<div style={{ display: 'flex', 'align-items': 'center', gap: '10px' }}>
					<span>ctrl+a &gt; |</span>
					<span>libghostty-vt</span>
				</div>
			</div>
		</div>
	);
}
