package protocol

import (
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
)

// Stream subprotocol identifiers for Weft binary streams.
const (
	ProtocolTerminalMirrorV1 = "weft.terminal.mirror.v1"
	ProtocolDataBytesV1      = "weft.data.bytes.v1"
)

// Binary stream frame types.
const (
	FrameData   byte = 1 // VT mirror output or file bytes
	FrameInput  byte = 2 // Terminal stdin bytes
	FrameResize byte = 3 // JSON ResizePayload {cols, rows, cell_w, cell_h}
	FrameEOF    byte = 4 // End of stream
	FrameOK     byte = 5 // Positive acknowledgement
	FrameError  byte = 6 // UTF-8 error message
	FramePing   byte = 7 // Keepalive ping
	FramePong   byte = 8 // Keepalive pong
)

// FrameHeaderSize is the fixed 5-byte binary header: [1 byte type][4 bytes big-endian length].
const FrameHeaderSize = 5

// MaxFrameSize guards against unbounded allocations when reading binary frames (16 MiB).
const MaxFrameSize = 16 << 20

// ErrFrameTooLarge is returned when a frame payload exceeds MaxFrameSize.
var ErrFrameTooLarge = errors.New("protocol: frame exceeds maximum size")

// ResizePayload is the JSON payload carried by FrameResize frames.
type ResizePayload struct {
	Cols  int `json:"cols"`
	Rows  int `json:"rows"`
	CellW int `json:"cell_w,omitempty"`
	CellH int `json:"cell_h,omitempty"`
}

// WriteFrame writes a length-prefixed binary frame:
// [1 byte frameType][4 bytes big-endian uint32 length][payload].
func WriteFrame(w io.Writer, typ byte, payload []byte) error {
	if len(payload) > MaxFrameSize {
		return ErrFrameTooLarge
	}

	var header [FrameHeaderSize]byte
	header[0] = typ
	binary.BigEndian.PutUint32(header[1:FrameHeaderSize], uint32(len(payload)))

	// Combine small writes into one Write call to minimize syscalls and partial framing.
	if len(payload) == 0 {
		_, err := w.Write(header[:])
		return err
	}
	if len(payload) <= 4096 {
		buf := make([]byte, FrameHeaderSize+len(payload))
		copy(buf[:FrameHeaderSize], header[:])
		copy(buf[FrameHeaderSize:], payload)
		_, err := w.Write(buf)
		return err
	}
	if _, err := w.Write(header[:]); err != nil {
		return err
	}
	_, err := w.Write(payload)
	return err
}

// ReadFrame reads a single length-prefixed binary frame from r.
// Returns ErrFrameTooLarge without allocating if the declared length exceeds MaxFrameSize.
func ReadFrame(r io.Reader) (byte, []byte, error) {
	var header [FrameHeaderSize]byte
	if _, err := io.ReadFull(r, header[:]); err != nil {
		return 0, nil, err
	}
	typ := header[0]
	length := binary.BigEndian.Uint32(header[1:FrameHeaderSize])
	if length > MaxFrameSize {
		return 0, nil, ErrFrameTooLarge
	}
	if length == 0 {
		return typ, nil, nil
	}
	payload := make([]byte, length)
	if _, err := io.ReadFull(r, payload); err != nil {
		return 0, nil, err
	}
	return typ, payload, nil
}

// WriteResizeFrame encodes a ResizePayload and writes it as a FrameResize frame.
func WriteResizeFrame(w io.Writer, resize ResizePayload) error {
	payload, err := json.Marshal(resize)
	if err != nil {
		return fmt.Errorf("protocol: marshal resize payload: %w", err)
	}
	return WriteFrame(w, FrameResize, payload)
}

// ParseResizePayload decodes a FrameResize JSON payload.
func ParseResizePayload(payload []byte) (ResizePayload, error) {
	var r ResizePayload
	if err := json.Unmarshal(payload, &r); err != nil {
		return ResizePayload{}, fmt.Errorf("protocol: unmarshal resize payload: %w", err)
	}
	return r, nil
}
