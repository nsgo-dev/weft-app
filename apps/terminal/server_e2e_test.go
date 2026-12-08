//go:build !js && !ios && !android

package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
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
}
