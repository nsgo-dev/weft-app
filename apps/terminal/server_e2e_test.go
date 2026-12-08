//go:build !js && !ios && !android

package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
	"github.com/nsgo-dev/weft-app/apps/terminal/internal/app"
	"github.com/nsgo-dev/weft-app/apps/terminal/internal/state"
	"github.com/nsgo-dev/weft-app/pkg/client"
	"github.com/nsgo-dev/weft-app/pkg/server"
)

func TestGUIConnectedToLivePersistentServerE2E(t *testing.T) {
	// Use /bin/sh so user ~/.zshrc / Powerlevel10k startup latency cannot flake PTY E2E assertions.
	t.Setenv("SHELL", "/bin/sh")
	dir, err := os.MkdirTemp("", "wefte2e-")
	if err != nil {
		t.Fatalf("MkdirTemp: %v", err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	sock := filepath.Join(dir, "r.sock")

	srv, err := server.New(server.Options{
		SocketPath: sock,
		StateDir:   dir,
		Version:    "test",
	})
	if err != nil {
		t.Fatalf("server.New: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	if err := srv.Start(ctx); err != nil {
		t.Fatalf("server.Start: %v", err)
	}
	defer func() {
		shutCtx, shutCancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer shutCancel()
		_ = srv.Shutdown(shutCtx)
	}()

	var store *state.Store
	apple := true
	a := nsgotest.Start(
		t,
		app.NewRoot(state.Options{
			ServerAddr: "unix://" + sock,
			AppleKeys:  &apple,
		}, func(s *state.Store) {
			store = s
		}),
		nsgotest.Idiom(core.IdiomDesktop),
		nsgotest.Size(1280, 800),
		nsgotest.Locale("en-US"),
	)
	if store == nil {
		t.Fatal("store was not initialized")
	}
	a.Find("id:weft-root")
	a.Find("id:terminal-active")

	// Connect an independent CLI client to the exact same persistent server
	cli, err := client.Dial(ctx, "unix://"+sock, client.DialOptions{Timeout: 3 * time.Second})
	if err != nil {
		t.Fatalf("client.Dial: %v", err)
	}
	defer cli.Close()

	sessions, err := cli.ListSessions(ctx)
	if err != nil {
		t.Fatalf("ListSessions: %v", err)
	}
	if len(sessions) == 0 {
		t.Fatal("expected at least 1 session bootstrapped by GUI on persistent server")
	}

	sessionID := sessions[0].SessionID
	view, err := cli.ViewSession(ctx, sessionID)
	if err != nil {
		t.Fatalf("ViewSession: %v", err)
	}
	if len(view.Windows) == 0 || view.Windows[0].FocusedBlockID == "" {
		t.Fatalf("expected active window with focused block, got %+v", view)
	}
	blockID := view.Windows[0].FocusedBlockID

	// Drive real PTY input from the CLI client and verify output in server capture
	if err := cli.TerminalWrite(ctx, sessionID, blockID, []byte("echo NSGO_GUI_SERVER_E2E_OK\r")); err != nil {
		t.Fatalf("TerminalWrite: %v", err)
	}

	deadline := time.Now().Add(4 * time.Second)
	var captured string
	for time.Now().Before(deadline) {
		res, err := cli.TerminalFormat(ctx, sessionID, blockID, client.TerminalFormatParams{Format: "text", Trim: true})
		if err == nil && strings.Contains(res.Content, "NSGO_GUI_SERVER_E2E_OK") {
			captured = res.Content
			break
		}
		time.Sleep(80 * time.Millisecond)
	}
	if !strings.Contains(captured, "NSGO_GUI_SERVER_E2E_OK") {
		t.Fatalf("expected echoed marker in server PTY capture, got %q", captured)
	}

	// Verify GUI mirrored terminal also received the live output from MirrorConn
	var guiText string
	deadline = time.Now().Add(4 * time.Second)
	for time.Now().Before(deadline) {
		blk := store.ActiveBlock()
		if blk != nil && blk.Terminal != nil {
			guiText = blk.Terminal.Text()
			if strings.Contains(guiText, "NSGO_GUI_SERVER_E2E_OK") {
				break
			}
		}
		time.Sleep(80 * time.Millisecond)
	}
	if !strings.Contains(guiText, "NSGO_GUI_SERVER_E2E_OK") {
		t.Fatalf("expected GUI MirrorConn terminal to display echoed marker, got %q", guiText)
	}

	assertLiveBlockEcho := func(label, marker string) {
		t.Helper()
		blk := store.ActiveBlock()
		if blk == nil || blk.Terminal == nil {
			t.Fatalf("%s: expected live non-nil Terminal backed by server PTY, got blk=%+v", label, blk)
		}
		a.Find("id:terminal-active")
		if err := cli.TerminalWrite(ctx, store.ActiveSessionID.Get(), blk.BlockID, []byte("echo "+marker+"\r")); err != nil {
			t.Fatalf("%s: TerminalWrite(%s): %v", label, blk.BlockID, err)
		}
		dl := time.Now().Add(4 * time.Second)
		for time.Now().Before(dl) {
			if strings.Contains(blk.Terminal.Text(), marker) {
				return
			}
			time.Sleep(60 * time.Millisecond)
		}
		t.Fatalf("%s: expected %q in GUI MirrorConn output, got %q", label, marker, blk.Terminal.Text())
	}

	// 1. Click New Tab (+) -> must create real server window + live PTY (never "No open panes")
	a.Press("id:toolbar-new-tab")
	assertLiveBlockEcho("new-tab", "WEFT_TAB2_LIVE_OK")

	// 2. Split Right -> must create real server block + live PTY
	scopeRun(a, store, func() {
		store.Dispatch("pane.split", map[string]any{"direction": "right"})
	})
	assertLiveBlockEcho("split-right", "WEFT_SPLIT_LIVE_OK")

	// 3. New Floating Pane -> must create real server floating layer + live PTY
	scopeRun(a, store, func() {
		store.Dispatch("pane.new_floating", nil)
	})
	assertLiveBlockEcho("floating-pane", "WEFT_FLOAT_LIVE_OK")

	// 4. Layout preset 2x2-grid -> all 4 tiled panes must have live server PTYs
	scopeRun(a, store, func() {
		store.Dispatch("layout.preset", map[string]any{"preset": "2x2-grid"})
	})
	order := store.ActiveWindow().Layout.Tiled.Tree.BlockOrder()
	if len(order) != 4 {
		t.Fatalf("2x2-grid: expected 4 panes, got %d", len(order))
	}
	for i, bid := range order {
		b := store.Blocks[bid]
		if b == nil || b.Terminal == nil {
			t.Fatalf("2x2-grid pane %d (%s): expected live Terminal, got %+v", i, bid, b)
		}
	}

	// 5. New Session -> must create real server session + live PTY
	a.Press("id:sidebar-new-session")
	assertLiveBlockEcho("new-session", "WEFT_SESSION2_LIVE_OK")

	// 6. Live server OSC 7501 block.status_changed event propagates into GUI store
	sess2ID := store.ActiveSessionID.Get()
	blk2 := store.ActiveBlock()
	_, err = cli.RawCall(ctx, "block.event", sess2ID, map[string]any{
		"block_id": blk2.BlockID,
		"event":    "osc",
		"data":     map[string]any{"data": "\x1b]7501;working;Live E2E Build\x07"},
	})
	if err != nil {
		t.Fatalf("block.event osc: %v", err)
	}
	a.WaitUntil(3*time.Second, func() bool {
		return blk2.Status.State == "working" && blk2.Status.Message == "Live E2E Build"
	})

	// 7. Split + CommitSplitRatio persists ratio to server; clean `exit 0` auto-closes split pane
	scopeRun(a, store, func() {
		store.Dispatch("pane.split", map[string]any{"direction": "right"})
	})
	a.Advance(300 * time.Millisecond)
	splitWin := store.ActiveWindow()
	splitOrder := splitWin.Layout.Tiled.Tree.BlockOrder()
	if len(splitOrder) != 2 {
		t.Fatalf("expected 2 split panes, got %d", len(splitOrder))
	}
	scopeRun(a, store, func() {
		store.SetSplitRatio(splitWin.WindowID, "", 0.35)
		store.CommitSplitRatio(splitWin.WindowID, "", 0.35)
	})
	a.WaitUntil(3*time.Second, func() bool {
		sv, err := cli.ViewSession(ctx, sess2ID)
		if err != nil || len(sv.Windows) == 0 || len(sv.Windows[0].Layers) == 0 || sv.Windows[0].Layers[0].Layout == nil {
			return false
		}
		r := sv.Windows[0].Layers[0].Layout.Ratio
		return r > 0.33 && r < 0.37
	})

	// Clean exit (exit 0) in the split pane must auto-close the split pane smoothly
	splitBlkID := splitOrder[1]
	if err := cli.TerminalWrite(ctx, sess2ID, splitBlkID, []byte("exit 0\r")); err != nil {
		t.Fatalf("TerminalWrite exit 0: %v", err)
	}
	a.WaitUntil(4*time.Second, func() bool {
		return len(splitWin.Layout.Tiled.Tree.BlockOrder()) == 1
	})
	a.Advance(300 * time.Millisecond)

	// 8. Non-zero exit on the sole remaining pane stays open with Exited recovery bar + Restart works
	soleID := splitWin.Layout.Tiled.Tree.BlockOrder()[0]
	if err := cli.TerminalWrite(ctx, sess2ID, soleID, []byte("exit 42\r")); err != nil {
		t.Fatalf("TerminalWrite exit 42: %v", err)
	}
	a.WaitUntil(4*time.Second, func() bool {
		b := store.Blocks[soleID]
		return b != nil && b.Exited && b.ExitCode == 42
	})
	a.Find("id:pane-exited-bar-" + soleID)
	a.Press("id:pane-restart-" + soleID)
	assertLiveBlockEcho("restarted-pane", "WEFT_RESTARTED_OK")
}

func TestMultiClientLiveSyncAndOnClientPerformE2E(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	sockDir, err := os.MkdirTemp("", "weft-sync-*")
	if err != nil {
		t.Fatalf("MkdirTemp: %v", err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(sockDir) })
	sock := filepath.Join(sockDir, "s.sock")
	stateDir := t.TempDir()

	srv, err := server.New(server.Options{
		SocketPath: sock,
		StateDir:   stateDir,
		ConfigPath: filepath.Join(stateDir, "init.lua"),
	})
	if err != nil {
		t.Fatalf("server.New: %v", err)
	}
	if err := srv.Start(ctx); err != nil {
		t.Fatalf("server.Start: %v", err)
	}
	t.Cleanup(func() { _ = srv.Shutdown(context.Background()) })

	var store *state.Store
	a := nsgotest.Start(
		t,
		app.NewRoot(state.Options{
			ServerAddr: "unix://" + sock,
			ConfigPath: filepath.Join(stateDir, "init.lua"),
		}, func(s *state.Store) {
			store = s
		}),
		nsgotest.Idiom(core.IdiomDesktop),
		nsgotest.Size(1280, 800),
		nsgotest.Locale("en-US"),
	)

	a.WaitUntil(3*time.Second, func() bool {
		return store != nil && len(store.Sessions) == 1 && len(store.Sessions[0].Windows) == 1
	})
	sessID := store.Sessions[0].SessionID

	// Connect an external CLI client and create a second window; GUI must live-sync it.
	cli, err := client.Dial(ctx, "unix://"+sock, client.DialOptions{Timeout: 5 * time.Second})
	if err != nil {
		t.Fatalf("dial cli: %v", err)
	}
	defer cli.Close()

	if _, err := cli.NewWindow(ctx, sessID, client.NewWindowParams{Label: "FromCLI", Command: []string{"/bin/sh"}}); err != nil {
		t.Fatalf("cli.NewWindow: %v", err)
	}
	a.WaitUntil(4*time.Second, func() bool {
		return len(store.Sessions) == 1 && len(store.Sessions[0].Windows) == 2 && store.Sessions[0].Windows[1].Label == "FromCLI"
	})

	// Locate GUI client ID and invoke ClientPerform("client.notify") from CLI -> GUI handles immediately.
	clients, err := cli.ListClients(ctx)
	if err != nil {
		t.Fatalf("ListClients: %v", err)
	}
	var guiClientID string
	for _, rec := range clients {
		if rec.Info.Kind == "gui" {
			guiClientID = rec.ClientID
			break
		}
	}
	if guiClientID == "" {
		t.Fatalf("expected connected gui client, got %+v", clients)
	}
	if _, err := cli.ClientPerform(ctx, guiClientID, sessID, "client.notify", map[string]any{"message": "CLI_PERFORM_OK"}); err != nil {
		t.Fatalf("ClientPerform client.notify: %v", err)
	}
	a.WaitUntil(3*time.Second, func() bool {
		return store.ToastMessage.Get() == "CLI_PERFORM_OK"
	})
}

func TestRealShellMultiTabEmbeddedServerNoDisconnect(t *testing.T) {
	dir, err := os.MkdirTemp("", "weftreal-")
	if err != nil {
		t.Fatalf("MkdirTemp: %v", err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	sock := filepath.Join(dir, "server.sock")

	if !ensureLocalServer(sock, "127.0.0.1:0", "") {
		t.Fatalf("ensureLocalServer failed on %s", sock)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		if c, err := client.Dial(ctx, "unix://"+sock, client.DialOptions{Timeout: time.Second}); err == nil {
			_ = c.ServerStop(ctx)
			_ = c.Close()
		}
	})

	var store *state.Store
	apple := true
	a := nsgotest.Start(
		t,
		app.NewRoot(state.Options{
			ServerAddr: "unix://" + sock,
			AppleKeys:  &apple,
		}, func(s *state.Store) {
			store = s
		}),
		nsgotest.Idiom(core.IdiomDesktop),
		nsgotest.Size(1280, 800),
		nsgotest.Locale("en-US"),
	)
	a.Find("id:terminal-active")
	for i := 0; i < 3; i++ {
		a.Press("id:toolbar-new-tab")
		time.Sleep(400 * time.Millisecond)
	}
	time.Sleep(2 * time.Second)
	for id, blk := range store.Blocks {
		if blk.Terminal == nil {
			t.Fatalf("block %s has nil terminal", id)
		}
		txt := blk.Terminal.Text()
		if strings.Contains(txt, "[Disconnected]") {
			t.Fatalf("block %s disconnected unexpectedly! text=%q", id, txt)
		}
		select {
		case <-blk.Terminal.Done():
			t.Fatalf("block %s terminal exited/disconnected! text=%q", id, txt)
		default:
		}
	}
}

func TestLocalServerCrashAutoRecoveryAndDesktopBanner(t *testing.T) {
	t.Setenv("SHELL", "/bin/sh")
	dir, err := os.MkdirTemp("", "weftrecover-")
	if err != nil {
		t.Fatalf("MkdirTemp: %v", err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	sock := filepath.Join(dir, "server.sock")

	startSrv := func() *server.Server {
		srv, err := server.New(server.Options{
			SocketPath: sock,
			StateDir:   dir,
			Version:    "test",
		})
		if err != nil {
			t.Fatalf("server.New: %v", err)
		}
		if err := srv.Start(context.Background()); err != nil {
			t.Fatalf("server.Start: %v", err)
		}
		return srv
	}

	srv1 := startSrv()
	var (
		srv2Mu    sync.Mutex
		srv2      *server.Server
		restarted atomic.Bool
	)
	defer func() {
		srv2Mu.Lock()
		s := srv2
		srv2Mu.Unlock()
		if s != nil {
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			_ = s.Shutdown(ctx)
			cancel()
		}
	}()

	var store *state.Store
	apple := true
	a := nsgotest.Start(
		t,
		app.NewRoot(state.Options{
			ServerAddr: "unix://" + sock,
			AppleKeys:  &apple,
			EnsureLocalServer: func() bool {
				srv2Mu.Lock()
				srv2 = startSrv()
				srv2Mu.Unlock()
				restarted.Store(true)
				return true
			},
		}, func(s *state.Store) {
			store = s
		}),
		nsgotest.Idiom(core.IdiomDesktop),
		nsgotest.Size(1280, 800),
		nsgotest.Locale("en-US"),
	)
	a.Find("id:terminal-active")
	oldBlockID := store.ActiveBlock().BlockID

	// Kill the first local server out from under the live GUI (simulating an older Weft.app closing).
	shutCtx, shutCancel := context.WithTimeout(context.Background(), 2*time.Second)
	_ = srv1.Shutdown(shutCtx)
	shutCancel()

	// GUI must automatically invoke EnsureLocalServer, reconnect to the respawned server,
	// and bring back a live terminal instead of staying stuck on [Disconnected].
	a.WaitUntil(5*time.Second, func() bool {
		blk := store.ActiveBlock()
		return restarted.Load() && store.ConnectionStatus.Get() == "connected" && blk != nil && blk.BlockID != oldBlockID && blk.Terminal != nil
	})
	blk := store.ActiveBlock()
	select {
	case <-blk.Terminal.Done():
		t.Fatalf("recovered block %s should be live, not exited/disconnected", blk.BlockID)
	default:
	}
}
