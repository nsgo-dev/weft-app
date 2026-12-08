package server

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/nsgo-dev/nsgo/base/terminal"
	"github.com/nsgo-dev/weft-app/pkg/agent"
	"github.com/nsgo-dev/weft-app/pkg/client"
	"github.com/nsgo-dev/weft-app/pkg/osc"
	"github.com/nsgo-dev/weft-app/pkg/protocol"
)

const (
	defaultTermCols = 80
	defaultTermRows = 24

	CreatorTerminal      = "weft.terminal"
	CreatorTerminalShell = "weft.terminal.shell"
	CreatorFS            = "weft.fs"
	CreatorFSFull        = "weft.fs.fs"
	CreatorTunnel        = "weft.tunnel"
	CreatorOnboarding    = "weft.onboarding"
	CreatorOnboard2      = "weft.onboarding.onboarding"
)

// BlockRuntime is implemented by all runtime block backends hosted inside a Weft Server.
type BlockRuntime interface {
	Flavor() string
	CreatorName() string
	FillView(view *protocol.BlockView)
	HandleMethod(ctx context.Context, srv *Server, clientID, method string, params map[string]any) (any, error)
	HandleEvent(ctx context.Context, srv *Server, clientID, eventType string, data map[string]any) (any, error)
	Close() error
}

// TerminalBlockOptions configures a new PTY-backed TerminalBlock.
type TerminalBlockOptions struct {
	BlockID    string
	SessionID  string
	WindowID   string
	SocketPath string
	Command    []string
	Dir        string
	Env        map[string]string
	Cols       int
	Rows       int
	OnEvent    func(ev protocol.Event)
}

// TerminalBlock wraps a live NSGo base/terminal PTY, streaming Mirror deltas,
// OSC metadata tracking, and terminal RPC methods.
type TerminalBlock struct {
	id         string
	sessionID  string
	windowID   string
	socketPath string
	command    []string
	createdAt  time.Time
	onEvent    func(ev protocol.Event)

	term *terminal.Terminal

	mu            sync.RWMutex
	title         string
	pwd           string
	cols          int
	rows          int
	owner         string
	exited        bool
	exitCode      *int
	status        *protocol.ProgramStatus
	resumeRecords []protocol.ResumeRecord
	notifications []protocol.TerminalNotification
	clipboard     string
	closed        bool

	oscMu     sync.Mutex
	oscParser *osc.Parser
	detector  *agent.Detector

	wakeMu   sync.Mutex
	wakers   map[chan struct{}]struct{}
	stopCh   chan struct{}
	stopOnce sync.Once
}

// NewTerminalBlock starts a real PTY terminal block backed by base/terminal.
func NewTerminalBlock(opts TerminalBlockOptions) (*TerminalBlock, error) {
	cols := opts.Cols
	if cols <= 0 {
		cols = defaultTermCols
	}
	rows := opts.Rows
	if rows <= 0 {
		rows = defaultTermRows
	}

	dir := strings.TrimSpace(opts.Dir)
	if dir == "" {
		if home, err := os.UserHomeDir(); err == nil && home != "" {
			dir = home
		}
	}
	if dir != "" {
		if abs, err := filepath.Abs(dir); err == nil {
			dir = abs
		}
	}

	env := make([]string, 0, len(opts.Env)+4)
	for k, v := range opts.Env {
		if k != "" {
			env = append(env, k+"="+v)
		}
	}
	env = append(env,
		"WEFT_BLOCK="+opts.BlockID,
		"WEFT_SESSION="+opts.SessionID,
		"WEFT_WINDOW="+opts.WindowID,
	)
	if opts.SocketPath != "" {
		env = append(env, "WEFT_SOCKET="+opts.SocketPath)
	}

	b := &TerminalBlock{
		id:         opts.BlockID,
		sessionID:  opts.SessionID,
		windowID:   opts.WindowID,
		socketPath: opts.SocketPath,
		command:    append([]string(nil), opts.Command...),
		createdAt:  time.Now().UTC(),
		onEvent:    opts.OnEvent,
		pwd:        dir,
		cols:       cols,
		rows:       rows,
		wakers:     make(map[chan struct{}]struct{}),
		stopCh:     make(chan struct{}),
	}

	b.detector = agent.NewDetector(b.handleOSCStatus)

	b.oscParser = osc.NewParser(osc.Callbacks{
		OnStatus:   b.detector.FeedExplicitStatus,
		OnProgress: b.detector.FeedOSC9Progress,
		OnResume:   b.handleOSCResume,
		OnNotification: func(n protocol.TerminalNotification) {
			b.handleOSCNotification(n)
			b.detector.FeedNotification(n)
		},
		OnDir: b.handleOSCDir,
		OnTitle: func(title string) {
			b.handleOSCTitle(title)
			b.detector.FeedTitle(title)
		},
		OnClipboard: func(text string) {
			b.mu.Lock()
			b.clipboard = text
			b.mu.Unlock()
		},
	})

	// If the block was launched directly with a coding agent command, bind it immediately.
	if len(opts.Command) > 0 {
		b.detector.FeedCommandMark(agent.MarkOutputStart, strings.Join(opts.Command, " "), 0, false)
	}

	term, err := terminal.New(terminal.Options{
		Command: opts.Command,
		Dir:     dir,
		Env:     env,
		OnOutput: func(p []byte) {
			b.FeedOSC(p)
			b.detector.FeedOutput(p)
			b.signalWakers()
		},
		OnDir: func(d string) {
			b.handleOSCDir(d)
		},
		OnTitle: func(title string) {
			b.handleOSCTitle(title)
			b.detector.FeedTitle(title)
			b.signalWakers()
		},
		OnBell: func() {
			b.detector.FeedBell()
			b.signalWakers()
		},
		OnCommandMark: func(mark terminal.CommandMark) {
			b.detector.FeedCommandMark(agent.MarkKind(mark.Kind), mark.Command, mark.ExitCode, mark.HasExitCode)
			b.signalWakers()
		},
		OnExit: func(code int) {
			b.handleExit(code)
		},
	})
	if err != nil {
		return nil, fmt.Errorf("start terminal block: %w", err)
	}
	b.term = term

	// Calling Resize immediately cancels base/terminal's 500ms initial-layout delay
	// so the PTY process starts right away with the requested grid dimensions.
	term.Resize(cols, rows)

	go b.runMonitor()
	return b, nil
}

func (b *TerminalBlock) Flavor() string      { return "terminal" }
func (b *TerminalBlock) CreatorName() string { return CreatorTerminal }

func (b *TerminalBlock) emit(typ string, payload any) {
	if b.onEvent == nil {
		return
	}
	var raw json.RawMessage
	if payload != nil {
		if encoded, err := json.Marshal(payload); err == nil {
			raw = encoded
		}
	}
	b.onEvent(protocol.Event{
		Type:      typ,
		SessionID: b.sessionID,
		WindowID:  b.windowID,
		BlockID:   b.id,
		Data:      raw,
	})
}

func (b *TerminalBlock) handleOSCStatus(st protocol.ProgramStatus) {
	b.mu.Lock()
	cp := st
	b.status = &cp
	b.mu.Unlock()
	b.emit("block.status_changed", cp)
}

func (b *TerminalBlock) handleOSCResume(rec protocol.ResumeRecord) {
	b.mu.Lock()
	b.resumeRecords = append(b.resumeRecords, rec)
	if len(b.resumeRecords) > 64 {
		b.resumeRecords = b.resumeRecords[len(b.resumeRecords)-64:]
	}
	b.mu.Unlock()
	b.emit("block.resume_recorded", rec)
}

func (b *TerminalBlock) handleOSCNotification(n protocol.TerminalNotification) {
	b.mu.Lock()
	b.notifications = append(b.notifications, n)
	if len(b.notifications) > 64 {
		b.notifications = b.notifications[len(b.notifications)-64:]
	}
	b.mu.Unlock()
	b.emit("block.notification", n)
}

func (b *TerminalBlock) handleOSCDir(dir string) {
	if dir == "" {
		return
	}
	b.mu.Lock()
	changed := b.pwd != dir
	b.pwd = dir
	b.mu.Unlock()
	if changed {
		b.emit("block.pwd_changed", map[string]any{"pwd": dir})
	}
}

func (b *TerminalBlock) handleOSCTitle(title string) {
	b.mu.Lock()
	changed := b.title != title
	b.title = title
	b.mu.Unlock()
	if changed {
		b.emit("block.title_changed", map[string]any{"title": title})
	}
}

func (b *TerminalBlock) handleExit(code int) {
	b.mu.Lock()
	if b.exited {
		b.mu.Unlock()
		return
	}
	c := code
	b.exited = true
	b.exitCode = &c
	b.mu.Unlock()

	b.signalWakers()
	b.emit("block.exited", map[string]any{"exit_code": code})
}

// FeedOSC feeds raw or mirrored terminal byte chunks into the block's OSC parser.
func (b *TerminalBlock) FeedOSC(data []byte) {
	if len(data) == 0 {
		return
	}
	b.oscMu.Lock()
	b.oscParser.Feed(data)
	b.oscMu.Unlock()
}

func (b *TerminalBlock) runMonitor() {
	// Title and exit changes arrive immediately via callbacks/Done(); this low-frequency
	// fallback ticker only tracks CWD and grid dimensions without burning idle CPU.
	ticker := time.NewTicker(250 * time.Millisecond)
	defer ticker.Stop()

	doneCh := b.term.Done()
	for {
		select {
		case <-b.stopCh:
			return
		case <-doneCh:
			b.syncFromTerminal()
			b.handleExit(b.term.ExitCode())
			return
		case <-ticker.C:
			b.syncFromTerminal()
		}
	}
}

func (b *TerminalBlock) syncFromTerminal() {
	if b.term == nil {
		return
	}
	if d := b.term.Dir(); d != "" {
		b.handleOSCDir(d)
	}
	if t := b.term.Title(); t != "" {
		b.handleOSCTitle(t)
	}
	cols, rows := b.term.Size()
	if cols > 0 && rows > 0 {
		b.mu.Lock()
		b.cols = cols
		b.rows = rows
		b.mu.Unlock()
	}
}

func (b *TerminalBlock) registerWaker() chan struct{} {
	ch := make(chan struct{}, 1)
	b.wakeMu.Lock()
	b.wakers[ch] = struct{}{}
	b.wakeMu.Unlock()
	return ch
}

func (b *TerminalBlock) unregisterWaker(ch chan struct{}) {
	b.wakeMu.Lock()
	delete(b.wakers, ch)
	b.wakeMu.Unlock()
}

func (b *TerminalBlock) signalWakers() {
	b.wakeMu.Lock()
	for ch := range b.wakers {
		select {
		case ch <- struct{}{}:
		default:
		}
	}
	b.wakeMu.Unlock()
}

func (b *TerminalBlock) FillView(view *protocol.BlockView) {
	b.syncFromTerminal()
	b.mu.RLock()
	defer b.mu.RUnlock()

	view.CreatorName = CreatorTerminal
	view.Flavor = "terminal"
	view.Owner = b.owner
	view.Title = b.title
	view.Pwd = b.pwd
	view.Exited = b.exited
	if b.exitCode != nil {
		c := *b.exitCode
		view.ExitCode = &c
	}
	if b.status != nil {
		st := *b.status
		view.Status = &st
	}
	view.Cols = b.cols
	view.Rows = b.rows
}

func (b *TerminalBlock) SetOwner(clientID string) {
	b.mu.Lock()
	b.owner = clientID
	b.mu.Unlock()
}

func (b *TerminalBlock) Owner() string {
	b.mu.RLock()
	defer b.mu.RUnlock()
	return b.owner
}

func (b *TerminalBlock) Pwd() string {
	b.syncFromTerminal()
	b.mu.RLock()
	defer b.mu.RUnlock()
	return b.pwd
}

func (b *TerminalBlock) Title() string {
	b.syncFromTerminal()
	b.mu.RLock()
	defer b.mu.RUnlock()
	return b.title
}

func (b *TerminalBlock) Command() []string {
	return append([]string(nil), b.command...)
}

func (b *TerminalBlock) WriteInput(data []byte) {
	if len(data) == 0 || b.term == nil {
		return
	}
	if b.detector != nil {
		b.detector.FeedInput(data)
	}
	b.term.Send(data)
	b.signalWakers()
}

func (b *TerminalBlock) Paste(text string) {
	if b.term == nil {
		return
	}
	if b.detector != nil && len(text) > 0 {
		b.detector.FeedInput([]byte(text))
	}
	b.term.Paste(text)
	b.signalWakers()
}

// ResizeFromClient negotiates terminal resize with ownership awareness.
// If the block has no owner, or clientID matches the owner, or force is true,
// the PTY is resized and owner is updated if previously unset.
func (b *TerminalBlock) ResizeFromClient(clientID string, cols, rows, cellW, cellH int, force bool) bool {
	if cols <= 0 || rows <= 0 || b.term == nil {
		return false
	}
	b.mu.Lock()
	if b.owner != "" && clientID != "" && b.owner != clientID && !force {
		b.mu.Unlock()
		return false
	}
	if b.owner == "" && clientID != "" {
		b.owner = clientID
	}
	b.cols = cols
	b.rows = rows
	b.mu.Unlock()

	if cellW > 0 && cellH > 0 {
		b.term.ResizePixels(cols, rows, cellW, cellH)
	} else {
		b.term.Resize(cols, rows)
	}
	b.signalWakers()
	return true
}

func (b *TerminalBlock) Size() (int, int) {
	if b.term != nil {
		if cols, rows := b.term.Size(); cols > 0 && rows > 0 {
			return cols, rows
		}
	}
	b.mu.RLock()
	defer b.mu.RUnlock()
	return b.cols, b.rows
}

func (b *TerminalBlock) Clear() bool {
	if b.term == nil {
		return false
	}
	ok := b.term.ClearScreen()
	b.term.ClearScrollback()
	b.signalWakers()
	return ok
}

func (b *TerminalBlock) Reset() {
	if b.term == nil {
		return
	}
	b.term.Reset()
	b.term.ClearScrollback()
	b.signalWakers()
}

func (b *TerminalBlock) Format(params client.TerminalFormatParams) client.TerminalFormatResult {
	cols, rows := b.Size()
	format := strings.ToLower(strings.TrimSpace(params.Format))
	if format == "" {
		format = "plain"
	}

	var content string
	switch format {
	case "ansi", "vt":
		raw := b.term.History()
		if len(raw) == 0 {
			content = b.term.Text()
		} else {
			content = string(raw)
		}
	case "html":
		plain := sliceLines(b.term.Text(), rows, params.Scrollback, params.Lines, params.Trim)
		content = "<pre class=\"weft-terminal\">" + html.EscapeString(plain) + "</pre>"
		return client.TerminalFormatResult{
			BlockID: b.id,
			Format:  format,
			Content: content,
			Cols:    cols,
			Rows:    rows,
		}
	case "json":
		plain := sliceLines(b.term.Text(), rows, params.Scrollback, params.Lines, params.Trim)
		lines := strings.Split(plain, "\n")
		encoded, _ := json.Marshal(map[string]any{
			"cols":  cols,
			"rows":  rows,
			"lines": lines,
		})
		return client.TerminalFormatResult{
			BlockID: b.id,
			Format:  format,
			Content: string(encoded),
			Cols:    cols,
			Rows:    rows,
		}
	default: // "plain", "text"
		content = b.term.Text()
	}

	content = sliceLines(content, rows, params.Scrollback, params.Lines, params.Trim)
	return client.TerminalFormatResult{
		BlockID: b.id,
		Format:  format,
		Content: content,
		Cols:    cols,
		Rows:    rows,
	}
}

func sliceLines(text string, rows int, scrollback bool, maxLines int, trim bool) string {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	lines := strings.Split(text, "\n")
	if trim {
		for i := range lines {
			lines[i] = strings.TrimRight(lines[i], " \t")
		}
		for len(lines) > 0 && lines[len(lines)-1] == "" {
			lines = lines[:len(lines)-1]
		}
	}
	if maxLines > 0 && len(lines) > maxLines {
		lines = lines[len(lines)-maxLines:]
	} else if !scrollback && maxLines == 0 && rows > 0 && len(lines) > rows {
		lines = lines[len(lines)-rows:]
	}
	return strings.Join(lines, "\n")
}

// ServeMirror streams base/terminal.Mirror frames to a connected weft.terminal.mirror.v1
// client and routes incoming FrameInput / FrameResize frames back to the PTY.
func (b *TerminalBlock) ServeMirror(ctx context.Context, conn client.DataConn, clientID string) error {
	defer conn.Close()

	if b.term == nil {
		_ = conn.WriteFrame(protocol.FrameError, []byte("terminal runtime unavailable"))
		return errors.New("terminal runtime unavailable")
	}

	mirror, err := b.term.NewMirror()
	if err != nil {
		_ = conn.WriteFrame(protocol.FrameError, []byte(err.Error()))
		return err
	}
	defer mirror.Close()

	streamCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	waker := b.registerWaker()
	defer b.unregisterWaker(waker)

	// Read client frames (input, resize, ping, EOF) concurrently.
	readDone := make(chan struct{})
	go func() {
		defer close(readDone)
		defer cancel()
		for {
			typ, payload, err := conn.ReadFrame()
			if err != nil {
				return
			}
			switch typ {
			case protocol.FrameInput:
				if len(payload) > 0 {
					b.WriteInput(payload)
				}
			case protocol.FrameResize:
				if r, err := protocol.ParseResizePayload(payload); err == nil {
					b.ResizeFromClient(clientID, r.Cols, r.Rows, r.CellW, r.CellH, false)
				}
			case protocol.FramePing:
				_ = conn.WriteFrame(protocol.FramePong, payload)
			case protocol.FrameEOF:
				return
			}
		}
	}()

	sentCols, sentRows := 0, 0
	sendResize := func(cols, rows int) error {
		var buf bytes.Buffer
		if err := protocol.WriteResizeFrame(&buf, protocol.ResizePayload{
			Cols: cols,
			Rows: rows,
		}); err != nil {
			return err
		}
		raw := buf.Bytes()
		if len(raw) < protocol.FrameHeaderSize {
			return errors.New("server: invalid encoded resize frame")
		}
		return conn.WriteFrame(raw[0], raw[protocol.FrameHeaderSize:])
	}

	sendFrame := func() (sent bool, due bool, err error) {
		for attempt := 0; attempt < 4; attempt++ {
			cols, rows := b.term.Size()
			if cols > 0 && rows > 0 && (cols != sentCols || rows != sentRows) {
				if err := sendResize(cols, rows); err != nil {
					return false, false, err
				}
				sentCols, sentRows = cols, rows
				sent = true
			}
			frame, frameDue := mirror.Frame()
			afterCols, afterRows := b.term.Size()
			if afterCols > 0 && afterRows > 0 && (afterCols != sentCols || afterRows != sentRows) {
				// A concurrent PTY resize raced with mirror.Frame(); sync the new
				// dimensions first and re-emit a clean frame for the client.
				mirror.Reset()
				continue
			}
			if len(frame) > 0 {
				sent = true
				if err := conn.WriteFrame(protocol.FrameData, frame); err != nil {
					return sent, false, err
				}
			}
			return sent, frameDue, nil
		}
		return sent, true, nil
	}

	// Send initial full snapshot immediately.
	if _, _, err := sendFrame(); err != nil {
		return err
	}

	// Adaptive polling: stay at 60Hz (16ms) during active typing/output and for a ~250ms
	// grace window afterwards, then back off smoothly up to 150ms when idle to save CPU/battery.
	// Any input, resize, title, bell, or command mark wakes the loop immediately via waker.
	idleStreak := 0
	timer := time.NewTimer(mirrorPollInterval(0))
	defer timer.Stop()

	doneCh := b.term.Done()
	for {
		select {
		case <-streamCtx.Done():
			return nil
		case <-b.stopCh:
			_ = conn.WriteFrame(protocol.FrameEOF, nil)
			return nil
		case <-doneCh:
			// Flush any final screen updates after process exit, then signal EOF.
			_, _, _ = sendFrame()
			_ = conn.WriteFrame(protocol.FrameEOF, nil)
			return nil
		case <-waker:
			idleStreak = 0
			if _, _, err := sendFrame(); err != nil {
				return err
			}
			resetTimer(timer, mirrorPollInterval(0))
		case <-timer.C:
			sent, due, err := sendFrame()
			if err != nil {
				return err
			}
			if sent || due {
				idleStreak = 0
			} else {
				idleStreak++
			}
			timer.Reset(mirrorPollInterval(idleStreak))
		}
	}
}

func mirrorPollInterval(idleStreak int) time.Duration {
	switch {
	case idleStreak < 16:
		return 16 * time.Millisecond
	case idleStreak < 32:
		return 33 * time.Millisecond
	case idleStreak < 48:
		return 80 * time.Millisecond
	default:
		return 150 * time.Millisecond
	}
}

func resetTimer(t *time.Timer, d time.Duration) {
	if !t.Stop() {
		select {
		case <-t.C:
		default:
		}
	}
	t.Reset(d)
}

func (b *TerminalBlock) HandleEvent(_ context.Context, _ *Server, clientID, eventType string, data map[string]any) (any, error) {
	switch strings.ToLower(strings.TrimSpace(eventType)) {
	case "key", "send_key":
		key := stringArg(data, "key")
		if key == "" {
			return nil, protocol.NewRPCError(protocol.ErrCodeInvalidArgument, "missing key", nil)
		}
		seq := encodeKeyFallback(key)
		if len(seq) == 0 {
			return nil, protocol.NewRPCError(protocol.ErrCodeInvalidArgument, fmt.Sprintf("unsupported key %q", key), nil)
		}
		b.WriteInput(seq)
		return map[string]any{"ok": true}, nil
	case "input", "write", "text":
		raw, err := decodeWriteData(data)
		if err != nil {
			return nil, protocol.NewRPCError(protocol.ErrCodeInvalidArgument, err.Error(), nil)
		}
		b.WriteInput(raw)
		return map[string]any{"ok": true, "bytes": len(raw)}, nil
	case "paste":
		b.Paste(stringArg(data, "text"))
		return map[string]any{"ok": true}, nil
	case "resize":
		cols := intArg(data, "cols")
		rows := intArg(data, "rows")
		cellW := intArg(data, "cell_w")
		cellH := intArg(data, "cell_h")
		applied := b.ResizeFromClient(clientID, cols, rows, cellW, cellH, boolArg(data, "force"))
		return map[string]any{"applied": applied}, nil
	case "osc":
		raw := stringArg(data, "data")
		b.FeedOSC([]byte(raw))
		return map[string]any{"ok": true}, nil
	default:
		return nil, protocol.NewRPCError(protocol.ErrCodeUnsupported, fmt.Sprintf("unsupported terminal event %q", eventType), nil)
	}
}

func (b *TerminalBlock) HandleMethod(ctx context.Context, srv *Server, clientID, method string, params map[string]any) (any, error) {
	m := strings.TrimPrefix(method, "weft.terminal.")
	m = strings.TrimPrefix(m, "terminal.")

	switch m {
	case "write":
		data, err := decodeWriteData(params)
		if err != nil {
			return nil, protocol.NewRPCError(protocol.ErrCodeInvalidArgument, err.Error(), nil)
		}
		b.WriteInput(data)
		return map[string]any{"ok": true, "bytes": len(data)}, nil

	case "send_key":
		key := stringArg(params, "key")
		if key == "" {
			return nil, protocol.NewRPCError(protocol.ErrCodeInvalidArgument, "missing key", nil)
		}
		seq := encodeKeyFallback(key)
		if len(seq) == 0 {
			return nil, protocol.NewRPCError(protocol.ErrCodeInvalidArgument, fmt.Sprintf("unsupported key %q", key), nil)
		}
		b.WriteInput(seq)
		return map[string]any{"ok": true}, nil

	case "format":
		fp := client.TerminalFormatParams{
			Format:     stringArg(params, "format"),
			Lines:      intArg(params, "lines"),
			Scrollback: boolArg(params, "scrollback"),
			Trim:       boolArg(params, "trim"),
		}
		return b.Format(fp), nil

	case "clear":
		cleared := b.Clear()
		return map[string]any{"cleared": cleared}, nil

	case "reset":
		b.Reset()
		return map[string]any{"reset": true}, nil

	case "resize":
		cols := intArg(params, "cols")
		rows := intArg(params, "rows")
		if cols <= 0 || rows <= 0 {
			return nil, protocol.NewRPCError(protocol.ErrCodeInvalidArgument, "cols and rows must be positive", nil)
		}
		cellW := intArg(params, "cell_w")
		cellH := intArg(params, "cell_h")
		force := boolArg(params, "force")
		applied := b.ResizeFromClient(clientID, cols, rows, cellW, cellH, force)
		c, r := b.Size()
		return map[string]any{"applied": applied, "cols": c, "rows": r}, nil

	case "size":
		c, r := b.Size()
		return protocol.ResizePayload{Cols: c, Rows: r}, nil

	case "modes":
		out := protocol.TerminalModes{
			AutoWrap:      true,
			CursorVisible: true,
		}
		if b.term != nil {
			m := b.term.Modes()
			out.AltScreen = m.AltScreen
			out.BracketedPaste = m.BracketedPaste
			out.ApplicationCursor = m.ApplicationCursor
			out.ApplicationKeypad = m.ApplicationKeypad
			out.FocusReporting = m.FocusEvents
			if m.MouseTracking {
				out.MouseTracking = 1
				out.MouseSGR = true
			}
			out.SynchronizedOutput = m.SynchronizedOutput
			out.KittyKeyboardFlags = m.KittyKeyboardFlags
		}
		return out, nil

	case "search":
		query := stringArg(params, "query", "text")
		if query == "" {
			return map[string]any{"matches": []map[string]any{}, "total": 0}, nil
		}
		useRegex := boolArg(params, "regex")
		caseSensitive := boolArg(params, "case_sensitive")
		limit := intArg(params, "limit")
		if limit <= 0 || limit > 500 {
			limit = 100
		}
		var re *regexp.Regexp
		if useRegex {
			pattern := query
			if !caseSensitive {
				pattern = "(?i)" + pattern
			}
			var err error
			re, err = regexp.Compile(pattern)
			if err != nil {
				return nil, protocol.NewRPCError(protocol.ErrCodeInvalidArgument, fmt.Sprintf("invalid search regex: %v", err), nil)
			}
		}
		text := ""
		if b.term != nil {
			text = b.term.Text()
		}
		needle := query
		if !caseSensitive {
			needle = strings.ToLower(needle)
		}
		lines := strings.Split(text, "\n")
		matches := make([]map[string]any, 0)
		total := 0
		for i, line := range lines {
			matched := false
			if re != nil {
				matched = re.MatchString(line)
			} else if caseSensitive {
				matched = strings.Contains(line, needle)
			} else {
				matched = strings.Contains(strings.ToLower(line), needle)
			}
			if matched {
				total++
				if len(matches) < limit {
					matches = append(matches, map[string]any{
						"line": i + 1,
						"text": strings.TrimRight(line, "\r "),
					})
				}
			}
		}
		return map[string]any{"matches": matches, "total": total}, nil

	case "pwd":
		return map[string]any{"pwd": b.Pwd()}, nil

	case "title":
		return map[string]any{"title": b.Title()}, nil

	case "process":
		var procs []protocol.ProcessInfo
		cmd := b.Command()
		name := "shell"
		cmdLine := ""
		if len(cmd) > 0 {
			name = filepath.Base(cmd[0])
			cmdLine = strings.Join(cmd, " ")
		}
		state := "running"
		b.mu.RLock()
		if b.exited {
			state = "exited"
		}
		b.mu.RUnlock()
		procs = append(procs, protocol.ProcessInfo{
			PID:     os.Getpid(),
			Name:    name,
			Command: cmdLine,
			Args:    cmd,
			Cwd:     b.Pwd(),
			State:   state,
		})
		return map[string]any{"processes": procs}, nil

	case "ports":
		return map[string]any{"ports": []protocol.PortInfo{}}, nil

	case "program_status":
		b.mu.RLock()
		st := b.status
		b.mu.RUnlock()
		if st == nil {
			return protocol.ProgramStatus{State: protocol.ProgramStateIdle}, nil
		}
		return *st, nil

	case "program_resume_records", "resume_records":
		b.mu.RLock()
		recs := append([]protocol.ResumeRecord(nil), b.resumeRecords...)
		b.mu.RUnlock()
		if recs == nil {
			recs = []protocol.ResumeRecord{}
		}
		return map[string]any{"records": recs}, nil

	case "clipboard_read":
		b.mu.RLock()
		clip := b.clipboard
		b.mu.RUnlock()
		return map[string]any{"text": clip}, nil

	case "list_dir":
		p := stringArg(params, "path")
		if p == "" {
			p = b.Pwd()
		} else if !filepath.IsAbs(p) && b.Pwd() != "" {
			p = filepath.Join(b.Pwd(), p)
		}
		return listDirResult(p)

	case "download_begin":
		p := resolveBlockPath(stringArg(params, "path"), b.Pwd())
		return srv.beginFSDownload(p, boolArg(params, "recursive"))

	case "upload_begin":
		p := resolveBlockPath(stringArg(params, "path"), b.Pwd())
		return srv.beginFSUpload(p, boolArg(params, "recursive"))

	default:
		return nil, protocol.NewRPCError(protocol.ErrCodeUnsupported, fmt.Sprintf("unknown terminal method %q", method), nil)
	}
}

func (b *TerminalBlock) Close() error {
	b.stopOnce.Do(func() {
		close(b.stopCh)
	})
	b.mu.Lock()
	if b.closed {
		b.mu.Unlock()
		return nil
	}
	b.closed = true
	b.mu.Unlock()

	b.signalWakers()
	if b.term != nil {
		return b.term.Close()
	}
	return nil
}

func resolveBlockPath(p, cwd string) string {
	p = strings.TrimSpace(p)
	if p == "" {
		return cwd
	}
	if strings.HasPrefix(p, "~/") {
		if home, err := os.UserHomeDir(); err == nil && home != "" {
			p = filepath.Join(home, p[2:])
		}
	}
	if !filepath.IsAbs(p) && cwd != "" {
		p = filepath.Join(cwd, p)
	}
	return filepath.Clean(p)
}

func decodeWriteData(params map[string]any) ([]byte, error) {
	raw := stringArg(params, "data")
	if raw == "" {
		raw = stringArg(params, "text")
	}
	if boolArg(params, "base64") {
		decoded, err := base64.StdEncoding.DecodeString(raw)
		if err != nil {
			return nil, fmt.Errorf("decode base64 data: %w", err)
		}
		return decoded, nil
	}
	return []byte(raw), nil
}

// encodeKeyFallback translates Weft named key specifications (e.g. "enter",
// "ctrl+c", "alt+x", "up", "f5") into VT/ANSI byte sequences.
// Temporary helper until NSGo exposes Terminal.SendKey (https://github.com/nsgo-dev/nsgo/issues/3055).
func encodeKeyFallback(name string) []byte {
	raw := strings.TrimSpace(name)
	if raw == "" {
		return nil
	}
	if raw == "+" {
		return []byte("+")
	}

	var ctrl, alt, shift bool
	key := raw
	if strings.HasSuffix(raw, "++") {
		prefix := raw[:len(raw)-2]
		for _, tok := range strings.Split(prefix, "+") {
			switch strings.ToLower(strings.TrimSpace(tok)) {
			case "ctrl", "control", "ctl":
				ctrl = true
			case "alt", "opt", "option", "meta":
				alt = true
			case "shift":
				shift = true
			}
		}
		key = "+"
	} else if strings.Contains(raw, "+") {
		parts := strings.Split(raw, "+")
		for _, tok := range parts[:len(parts)-1] {
			switch strings.ToLower(strings.TrimSpace(tok)) {
			case "ctrl", "control", "ctl":
				ctrl = true
			case "alt", "opt", "option", "meta":
				alt = true
			case "shift":
				shift = true
			}
		}
		key = parts[len(parts)-1]
	}

	low := strings.ToLower(strings.TrimSpace(key))
	modCode := 1
	if shift {
		modCode += 1
	}
	if alt {
		modCode += 2
	}
	if ctrl {
		modCode += 4
	}

	csiArrow := func(final byte) []byte {
		if modCode > 1 {
			return []byte(fmt.Sprintf("\x1b[1;%d%c", modCode, final))
		}
		return []byte{0x1b, '[', final}
	}
	csiTilde := func(num int) []byte {
		if modCode > 1 {
			return []byte(fmt.Sprintf("\x1b[%d;%d~", num, modCode))
		}
		return []byte(fmt.Sprintf("\x1b[%d~", num))
	}

	var seq []byte
	switch low {
	case "enter", "return", "ret", "cr":
		seq = []byte{'\r'}
	case "escape", "esc":
		seq = []byte{0x1b}
	case "tab":
		if shift {
			return []byte("\x1b[Z")
		}
		seq = []byte{'\t'}
	case "backtab":
		return []byte("\x1b[Z")
	case "backspace", "bs":
		if ctrl {
			seq = []byte{0x08}
		} else {
			seq = []byte{0x7f}
		}
	case "space", "spc":
		if ctrl {
			seq = []byte{0x00}
		} else {
			seq = []byte{' '}
		}
	case "delete", "del":
		return csiTilde(3)
	case "insert", "ins":
		return csiTilde(2)
	case "up", "arrowup":
		return csiArrow('A')
	case "down", "arrowdown":
		return csiArrow('B')
	case "right", "arrowright":
		return csiArrow('C')
	case "left", "arrowleft":
		return csiArrow('D')
	case "home":
		return csiArrow('H')
	case "end":
		return csiArrow('F')
	case "pageup", "pgup", "page_up", "page-up":
		return csiTilde(5)
	case "pagedown", "pgdn", "pgdown", "page_down", "page-down":
		return csiTilde(6)
	case "f1":
		if modCode > 1 {
			return []byte(fmt.Sprintf("\x1b[1;%dP", modCode))
		}
		return []byte("\x1bOP")
	case "f2":
		if modCode > 1 {
			return []byte(fmt.Sprintf("\x1b[1;%dQ", modCode))
		}
		return []byte("\x1bOQ")
	case "f3":
		if modCode > 1 {
			return []byte(fmt.Sprintf("\x1b[1;%dR", modCode))
		}
		return []byte("\x1bOR")
	case "f4":
		if modCode > 1 {
			return []byte(fmt.Sprintf("\x1b[1;%dS", modCode))
		}
		return []byte("\x1bOS")
	case "f5":
		return csiTilde(15)
	case "f6":
		return csiTilde(17)
	case "f7":
		return csiTilde(18)
	case "f8":
		return csiTilde(19)
	case "f9":
		return csiTilde(20)
	case "f10":
		return csiTilde(21)
	case "f11":
		return csiTilde(23)
	case "f12":
		return csiTilde(24)
	default:
		runes := []rune(key)
		if len(runes) != 1 {
			return nil
		}
		r := runes[0]
		if ctrl {
			lr := unicode.ToLower(r)
			switch {
			case lr >= 'a' && lr <= 'z':
				seq = []byte{byte(lr-'a') + 1}
			case lr == '@' || lr == ' ':
				seq = []byte{0x00}
			case lr == '[':
				seq = []byte{0x1b}
			case lr == '\\':
				seq = []byte{0x1c}
			case lr == ']':
				seq = []byte{0x1d}
			case lr == '^' || lr == '6':
				seq = []byte{0x1e}
			case lr == '_' || lr == '/':
				seq = []byte{0x1f}
			default:
				seq = []byte(string(r))
			}
		} else {
			if shift && unicode.IsLetter(r) {
				r = unicode.ToUpper(r)
			}
			seq = []byte(string(r))
		}
	}

	if alt && len(seq) > 0 {
		out := make([]byte, 0, len(seq)+1)
		out = append(out, 0x1b)
		out = append(out, seq...)
		return out
	}
	return seq
}

// Compile-time interface check.
var _ BlockRuntime = (*TerminalBlock)(nil)
var _ io.Closer = (*TerminalBlock)(nil)
