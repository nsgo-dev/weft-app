package protocol

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"encoding/json"
	"errors"
	"io"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestResourceIDs(t *testing.T) {
	cases := []struct {
		name   string
		fn     func() string
		prefix string
	}{
		{"SessionID", NewSessionID, PrefixSession},
		{"WindowID", NewWindowID, PrefixWindow},
		{"LayerID", NewLayerID, PrefixLayer},
		{"BlockID", NewBlockID, PrefixBlock},
		{"ClientID", NewClientID, PrefixClient},
		{"HostID", NewHostID, PrefixHost},
		{"Ticket", NewTicket, PrefixTicket},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			id1 := tc.fn()
			id2 := tc.fn()
			if !strings.HasPrefix(id1, tc.prefix) {
				t.Fatalf("got %q, want prefix %q", id1, tc.prefix)
			}
			if id1 == id2 {
				t.Fatalf("expected unique IDs, got duplicate %q", id1)
			}
			raw := strings.TrimPrefix(id1, tc.prefix)
			parsed, err := uuid.Parse(raw)
			if err != nil {
				t.Fatalf("invalid uuid suffix %q: %v", raw, err)
			}
			if parsed.Version() != 7 {
				t.Fatalf("expected UUIDv7, got version %d (%q)", parsed.Version(), raw)
			}
		})
	}
}

func TestBinaryFrameRoundTrip(t *testing.T) {
	frames := []struct {
		typ     byte
		payload []byte
	}{
		{FrameData, []byte("\x1b[32mhello world\x1b[0m")},
		{FrameInput, []byte("ls -la\r")},
		{FrameResize, []byte(`{"cols":120,"rows":40,"cell_w":8,"cell_h":16}`)},
		{FrameEOF, nil},
		{FrameOK, []byte{}},
		{FrameError, []byte("permission denied")},
		{FramePing, nil},
		{FramePong, []byte("pong")},
		{FrameData, bytes.Repeat([]byte("A"), 8192)}, // exercises >4KiB write path
	}

	var buf bytes.Buffer
	for _, f := range frames {
		if err := WriteFrame(&buf, f.typ, f.payload); err != nil {
			t.Fatalf("WriteFrame(%d) failed: %v", f.typ, err)
		}
	}

	for i, want := range frames {
		gotTyp, gotPayload, err := ReadFrame(&buf)
		if err != nil {
			t.Fatalf("frame %d ReadFrame failed: %v", i, err)
		}
		if gotTyp != want.typ {
			t.Fatalf("frame %d type = %d, want %d", i, gotTyp, want.typ)
		}
		if !bytes.Equal(gotPayload, want.payload) {
			t.Fatalf("frame %d payload mismatch: got len=%d, want len=%d", i, len(gotPayload), len(want.payload))
		}
	}

	// Clean EOF after all frames consumed.
	if _, _, err := ReadFrame(&buf); !errors.Is(err, io.EOF) {
		t.Fatalf("expected io.EOF, got %v", err)
	}
}

func TestBinaryFrameGuardsAndErrors(t *testing.T) {
	// WriteFrame rejects payloads > MaxFrameSize.
	oversized := make([]byte, MaxFrameSize+1)
	if err := WriteFrame(io.Discard, FrameData, oversized); !errors.Is(err, ErrFrameTooLarge) {
		t.Fatalf("expected ErrFrameTooLarge on write, got %v", err)
	}

	// ReadFrame rejects header claiming > MaxFrameSize without reading body.
	var hdr [FrameHeaderSize]byte
	hdr[0] = FrameData
	binary.BigEndian.PutUint32(hdr[1:], uint32(MaxFrameSize+1))
	if _, _, err := ReadFrame(bytes.NewReader(hdr[:])); !errors.Is(err, ErrFrameTooLarge) {
		t.Fatalf("expected ErrFrameTooLarge on read, got %v", err)
	}

	// Truncated header -> ErrUnexpectedEOF.
	if _, _, err := ReadFrame(bytes.NewReader([]byte{FrameData, 0, 0})); !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatalf("expected ErrUnexpectedEOF on short header, got %v", err)
	}

	// Truncated payload -> ErrUnexpectedEOF.
	var shortBuf bytes.Buffer
	hdr[0] = FrameData
	binary.BigEndian.PutUint32(hdr[1:], 10)
	shortBuf.Write(hdr[:])
	shortBuf.Write([]byte("1234"))
	if _, _, err := ReadFrame(&shortBuf); !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatalf("expected ErrUnexpectedEOF on short payload, got %v", err)
	}
}

func TestResizeFrameHelpers(t *testing.T) {
	var buf bytes.Buffer
	want := ResizePayload{Cols: 132, Rows: 43, CellW: 9, CellH: 18}
	if err := WriteResizeFrame(&buf, want); err != nil {
		t.Fatalf("WriteResizeFrame: %v", err)
	}
	typ, payload, err := ReadFrame(&buf)
	if err != nil {
		t.Fatalf("ReadFrame: %v", err)
	}
	if typ != FrameResize {
		t.Fatalf("type = %d, want FrameResize", typ)
	}
	got, err := ParseResizePayload(payload)
	if err != nil {
		t.Fatalf("ParseResizePayload: %v", err)
	}
	if got != want {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestRPCMessageNDJSONRoundTrip(t *testing.T) {
	req, err := NewRequest("req-1", "session.inspect", "session:abc", map[string]any{"verbose": true})
	if err != nil {
		t.Fatalf("NewRequest: %v", err)
	}
	resp, err := NewResponse("req-1", map[string]string{"ok": "yes"})
	if err != nil {
		t.Fatalf("NewResponse: %v", err)
	}
	errResp := NewErrorResponse("req-2", NewRPCError(ErrCodeNotFound, "session not found", map[string]string{"id": "session:missing"}))
	if !strings.Contains(errResp.Error.Error(), "not_found") {
		t.Fatalf("unexpected RPCError.Error(): %q", errResp.Error.Error())
	}
	evMsg := NewEventMessage(&Event{
		Seq:       42,
		Type:      "block.status",
		SessionID: "session:abc",
		WindowID:  "window:1",
		BlockID:   "block:1",
		ClientID:  "client:1",
		Timestamp: time.Date(2026, 12, 7, 10, 0, 0, 0, time.UTC),
		Data:      json.RawMessage(`{"state":"working"}`),
	})

	var buf bytes.Buffer
	for _, m := range []*Message{req, resp, errResp, evMsg} {
		if err := WriteMessage(&buf, m); err != nil {
			t.Fatalf("WriteMessage: %v", err)
		}
	}
	// Insert blank lines to ensure ReadMessage skips them cleanly.
	buf.WriteString("\n\n")

	br := bufio.NewReader(&buf)
	got1, err := ReadMessage(br)
	if err != nil {
		t.Fatalf("ReadMessage 1: %v", err)
	}
	if got1.Type != MessageTypeRequest || got1.ID != "req-1" || got1.Method != "session.inspect" || got1.SessionID != "session:abc" {
		t.Fatalf("unexpected msg 1: %+v", got1)
	}

	got2, err := ReadMessage(br)
	if err != nil {
		t.Fatalf("ReadMessage 2: %v", err)
	}
	if got2.Type != MessageTypeResponse || got2.ID != "req-1" || string(got2.Result) != `{"ok":"yes"}` {
		t.Fatalf("unexpected msg 2: %+v", got2)
	}

	got3, err := ReadMessage(br)
	if err != nil {
		t.Fatalf("ReadMessage 3: %v", err)
	}
	if got3.Error == nil || got3.Error.Code != ErrCodeNotFound || got3.Error.Message != "session not found" {
		t.Fatalf("unexpected msg 3: %+v", got3)
	}

	got4, err := ReadMessage(br)
	if err != nil {
		t.Fatalf("ReadMessage 4: %v", err)
	}
	if got4.Type != MessageTypeEvent || got4.Event == nil || got4.Event.Seq != 42 || got4.Event.Type != "block.status" {
		t.Fatalf("unexpected msg 4: %+v", got4)
	}

	if _, err := ReadMessage(br); !errors.Is(err, io.EOF) {
		t.Fatalf("expected io.EOF at stream end, got %v", err)
	}
}

func TestSchemaJSONRoundTrips(t *testing.T) {
	now := time.Date(2026, 12, 7, 12, 34, 56, 0, time.UTC)
	prog := 0.75
	exitZero := 0

	sv := SessionView{
		Revision:       9,
		SessionID:      "session:0193",
		Label:          "dev",
		ActiveWindowID: "window:0193",
		Windows: []WindowView{
			{
				WindowID:       "window:0193",
				Label:          "main",
				FocusedBlockID: "block:a",
				ZoomedBlockID:  "",
				Muted:          false,
				Unread:         true,
				Layers: []LayerView{
					{
						LayerID:   "layer:tiled",
						Kind:      LayerKindTiled,
						Bounds:    [4]float64{0, 0, 1, 1},
						Minimized: false,
						ZIndex:    0,
						Layout: &LayoutNodeView{
							Rect:  [4]float64{0, 0, 1, 1},
							Axis:  AxisHorizontal,
							Ratio: 0.5,
							First: &LayoutNodeView{
								Rect:    [4]float64{0, 0, 0.5, 1},
								BlockID: "block:a",
							},
							Second: &LayoutNodeView{
								Rect:    [4]float64{0.5, 0, 0.5, 1},
								BlockID: "block:b",
							},
						},
						Blocks: []BlockView{
							{
								BlockID:     "block:a",
								Label:       "shell",
								CreatorName: "shell",
								Flavor:      "terminal",
								HostID:      "host:local",
								Owner:       "e-hu",
								Title:       "zsh",
								Pwd:         "/tmp",
								Exited:      true,
								ExitCode:    &exitZero,
								Status: &ProgramStatus{
									State:     ProgramStateWorking,
									ID:        "agent-1",
									Label:     "Claude",
									Message:   "Running tests",
									Progress:  &prog,
									UpdatedAt: now,
								},
								Ports:     []PortInfo{{Port: 8080, Protocol: "tcp", Address: "127.0.0.1", PID: 1234, Process: "go"}},
								Cols:      120,
								Rows:      40,
								CreatedAt: now,
							},
						},
					},
				},
			},
		},
	}

	assertRoundTrip(t, "SessionView", sv)
	assertRoundTrip(t, "ClientRecord", ClientRecord{
		ClientID:    "client:1",
		SessionID:   "session:1",
		Principal:   &Principal{ID: "u1", Name: "alice", Kind: "local", Roles: []string{"admin"}},
		Info:        ClientInfo{Name: "weft-gui", Version: "0.1.0", Platform: "darwin/arm64", Kind: "gui", Capabilities: []string{"mirror"}},
		Transport:   "unix",
		ConnectedAt: now,
	})
	assertRoundTrip(t, "WhoAmI", WhoAmI{
		ClientID:  "client:1",
		SessionID: "session:1",
		Principal: &Principal{ID: "u1", Name: "alice"},
		Info:      ClientInfo{Name: "weft-cli"},
	})
	assertRoundTrip(t, "ServerStatus", ServerStatus{
		Running:       true,
		PID:           4242,
		SocketPath:    "/tmp/weft.sock",
		ListenAddrs:   []string{"unix:///tmp/weft.sock"},
		StartedAt:     now,
		UptimeSeconds: 120,
		SessionCount:  1,
		ClientCount:   2,
		BlockCount:    3,
		Version:       ServerVersion{Version: "0.1.0", Protocol: "1"},
	})
	assertRoundTrip(t, "SessionSummary", SessionSummary{
		SessionID:      "session:1",
		Label:          "dev",
		Revision:       5,
		ActiveWindowID: "window:1",
		WindowCount:    2,
		BlockCount:     4,
		ClientCount:    1,
		CreatedAt:      now,
	})
	assertRoundTrip(t, "BlockCreatorInfo", BlockCreatorInfo{Name: "shell", Flavor: "terminal", Description: "Local PTY", BuiltIn: true})
	assertRoundTrip(t, "ActionSpec", ActionSpec{Name: "pane.split", Description: "Split focused pane", Args: map[string]any{"dir": "right"}})
	assertRoundTrip(t, "KeymapResponse", KeymapResponse{
		ActiveMode: "normal",
		Modes: []ModeSpec{
			{
				Name: "normal",
				Bindings: []KeyBindingSpec{
					{Key: "ctrl+b %", Mode: "normal", Action: "pane.split", Args: map[string]any{"dir": "right"}},
				},
			},
		},
	})
	assertRoundTrip(t, "HostConfig", HostConfig{HostID: "host:1", Name: "prod", Kind: "ssh", Address: "10.0.0.1", User: "ops", Port: 22})
	assertRoundTrip(t, "ResumeRecord", ResumeRecord{
		Command:   []string{"claude", "--resume", "abc"},
		Dir:       "/workspace",
		Env:       map[string]string{"FOO": "bar"},
		Chosen:    true,
		Trusted:   true,
		UpdatedAt: now,
	})
	assertRoundTrip(t, "TerminalNotification", TerminalNotification{Title: "Build", Body: "Done", Urgency: "normal", Timestamp: now})
	assertRoundTrip(t, "TerminalModes", TerminalModes{AltScreen: true, BracketedPaste: true, CursorVisible: true, MouseTracking: 1002, MouseSGR: true})
	assertRoundTrip(t, "ProcessInfo", ProcessInfo{PID: 99, PPID: 1, Name: "zsh", Command: "/bin/zsh", Args: []string{"-l"}, Cwd: "/tmp", User: "e-hu", State: "S"})
	assertRoundTrip(t, "MethodDoc", MethodDoc{Name: "session.list", Summary: "List active sessions", Category: "session", Examples: []string{"weft session list"}})
}

func assertRoundTrip[T any](t *testing.T, name string, in T) {
	t.Helper()
	raw, err := json.Marshal(in)
	if err != nil {
		t.Fatalf("%s marshal: %v", name, err)
	}
	var out T
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("%s unmarshal: %v", name, err)
	}
	if !reflect.DeepEqual(in, out) {
		t.Fatalf("%s round-trip mismatch:\n got: %#v\nwant: %#v", name, out, in)
	}
}
