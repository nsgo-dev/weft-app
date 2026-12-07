package protocol

import (
	"strings"
	"testing"
)

func TestPairingURIRoundTripAndVariants(t *testing.T) {
	uri := FormatPairingURI("ws://192.168.1.10:7502", "chal-1", "sec-99", "123-456", "macbook")
	if !strings.HasPrefix(uri, "weft://pair?") {
		t.Fatalf("FormatPairingURI = %q, want weft://pair?...", uri)
	}

	parsed, err := ParsePairingURI(uri)
	if err != nil {
		t.Fatalf("ParsePairingURI: %v", err)
	}
	if parsed.URL != "ws://192.168.1.10:7502" {
		t.Fatalf("URL = %q", parsed.URL)
	}
	if parsed.ChallengeID != "chal-1" || parsed.Secret != "sec-99" || parsed.Code != "123-456" || parsed.HostName != "macbook" {
		t.Fatalf("unexpected parsed URI: %+v", parsed)
	}

	cases := []struct {
		in   string
		want string
	}{
		{"ws://10.0.0.5:7502/", "ws://10.0.0.5:7502"},
		{"wss://weft.example.com:7502", "wss://weft.example.com:7502"},
		{"http://192.168.1.5:7502", "ws://192.168.1.5:7502"},
		{"https://weft.example.com", "wss://weft.example.com"},
		{"192.168.1.20:7502", "ws://192.168.1.20:7502"},
	}
	for _, tc := range cases {
		got, err := ParsePairingURI(tc.in)
		if err != nil {
			t.Fatalf("ParsePairingURI(%q): %v", tc.in, err)
		}
		if got.URL != tc.want {
			t.Fatalf("ParsePairingURI(%q).URL = %q, want %q", tc.in, got.URL, tc.want)
		}
	}

	if _, err := ParsePairingURI(""); err == nil {
		t.Fatalf("expected error for empty URI")
	}
	if _, err := ParsePairingURI("weft://other?url=ws://127.0.0.1:7502"); err == nil {
		t.Fatalf("expected error for invalid weft host")
	}
	if _, err := ParsePairingURI("ftp://127.0.0.1:21"); err == nil {
		t.Fatalf("expected error for unsupported scheme")
	}
}

func TestPairingCodeNormalizationAndDeviceID(t *testing.T) {
	if got := NormalizePairingCode(" 123-456 "); got != "123456" {
		t.Fatalf("NormalizePairingCode = %q, want 123456", got)
	}
	if got := FormatPairingCode("123456"); got != "123-456" {
		t.Fatalf("FormatPairingCode = %q, want 123-456", got)
	}
	id := NewDeviceID()
	if !strings.HasPrefix(id, PrefixDevice) {
		t.Fatalf("NewDeviceID = %q, want prefix %q", id, PrefixDevice)
	}
}
