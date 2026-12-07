package protocol

import (
	"errors"
	"fmt"
	"net"
	"net/url"
	"strings"
	"time"
)

// Pairing event types emitted on the Weft control event stream.
const (
	EventPairingOpened    = "pairing.opened"
	EventPairingRequested = "pairing.requested"
	EventPairingConfirmed = "pairing.confirmed"
	EventPairingRejected  = "pairing.rejected"
	EventPairingClosed    = "pairing.closed"
	EventPairingRemoved   = "pairing.removed"
)

// Pairing poll statuses returned by GET /pair/poll.
const (
	PairStatusPending  = "pending"
	PairStatusApproved = "approved"
	PairStatusRejected = "rejected"
	PairStatusExpired  = "expired"
)

// PairingSession represents an active time-bounded device pairing window.
type PairingSession struct {
	ChallengeID  string    `json:"challenge_id"`
	Code         string    `json:"code"`
	Endpoint     string    `json:"endpoint"`
	AltEndpoints []string  `json:"alt_endpoints,omitempty"`
	HostName     string    `json:"host_name,omitempty"`
	PairingURI   string    `json:"pairing_uri"`
	OpenedAt     time.Time `json:"opened_at"`
	ExpiresAt    time.Time `json:"expires_at"`
}

// PendingPairRequest describes a mobile/remote device waiting for host confirmation.
type PendingPairRequest struct {
	RequestID   string    `json:"request_id"`
	DeviceName  string    `json:"device_name"`
	Platform    string    `json:"platform,omitempty"`
	Code        string    `json:"code"`
	RemoteAddr  string    `json:"remote_addr,omitempty"`
	RequestedAt time.Time `json:"requested_at"`
}

// PairedDevice represents an authorized remote device persisted by the server.
// Token is omitted in public list/status responses and populated only when
// persisted on disk or immediately upon minting.
type PairedDevice struct {
	DeviceID string    `json:"device_id"`
	Name     string    `json:"name"`
	Platform string    `json:"platform,omitempty"`
	Token    string    `json:"token,omitempty"`
	PairedAt time.Time `json:"paired_at"`
	LastSeen time.Time `json:"last_seen,omitempty"`
}

// Redacted returns a copy of PairedDevice with its bearer token cleared.
func (d PairedDevice) Redacted() PairedDevice {
	d.Token = ""
	return d
}

// PairingStatus summarizes the server's current pairing window, pending request,
// and paired devices.
type PairingStatus struct {
	Open        bool                `json:"open"`
	WSAddr      string              `json:"ws_addr,omitempty"`
	LANEndpoint string              `json:"lan_endpoint,omitempty"`
	Session     *PairingSession     `json:"session,omitempty"`
	Pending     *PendingPairRequest `json:"pending,omitempty"`
	Devices     []PairedDevice      `json:"devices"`
}

// PairRequestPayload is sent by a client to POST /pair/request.
type PairRequestPayload struct {
	ChallengeID string `json:"challenge_id,omitempty"`
	Secret      string `json:"secret,omitempty"`
	Code        string `json:"code,omitempty"`
	DeviceName  string `json:"device_name"`
	Platform    string `json:"platform,omitempty"`
}

// PairRequestResponse is returned by POST /pair/request when a request is queued.
type PairRequestResponse struct {
	RequestID string `json:"request_id"`
	Code      string `json:"code"`
	HostName  string `json:"host_name,omitempty"`
	Endpoint  string `json:"endpoint,omitempty"`
}

// PairPollResponse is returned by GET /pair/poll?request_id=...
type PairPollResponse struct {
	Status   string `json:"status"`
	DeviceID string `json:"device_id,omitempty"`
	Token    string `json:"token,omitempty"`
	Endpoint string `json:"endpoint,omitempty"`
	HostName string `json:"host_name,omitempty"`
	Error    string `json:"error,omitempty"`
}

// PairingURI holds parsed fields from a weft://pair?... QR URI or raw endpoint.
type PairingURI struct {
	URL         string `json:"url"`
	ChallengeID string `json:"challenge_id,omitempty"`
	Secret      string `json:"secret,omitempty"`
	Code        string `json:"code,omitempty"`
	HostName    string `json:"host_name,omitempty"`
}

// NormalizePairingCode strips whitespace and separators from a pairing verification code.
func NormalizePairingCode(raw string) string {
	var b strings.Builder
	b.Grow(len(raw))
	for _, r := range raw {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// FormatPairingCode formats a 6-digit code as "123-456".
func FormatPairingCode(raw string) string {
	digits := NormalizePairingCode(raw)
	if len(digits) == 6 {
		return digits[:3] + "-" + digits[3:]
	}
	return digits
}

// FormatPairingURI builds a canonical weft://pair?... URI suitable for QR encoding.
func FormatPairingURI(endpoint, challengeID, secret, code, hostName string) string {
	q := url.Values{}
	if endpoint != "" {
		q.Set("url", endpoint)
	}
	if challengeID != "" {
		q.Set("challenge", challengeID)
	}
	if secret != "" {
		q.Set("secret", secret)
	}
	if code != "" {
		q.Set("code", code)
	}
	if hostName != "" {
		q.Set("host", hostName)
	}
	return "weft://pair?" + q.Encode()
}

// ParsePairingURI parses a weft://pair?... URI, or normalizes a raw ws://, wss://,
// http://, https://, or host:port endpoint into a PairingURI.
func ParsePairingURI(raw string) (*PairingURI, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, errors.New("protocol: empty pairing URI")
	}

	if strings.HasPrefix(strings.ToLower(raw), "weft://") {
		u, err := url.Parse(raw)
		if err != nil {
			return nil, fmt.Errorf("protocol: invalid pairing URI: %w", err)
		}
		if !strings.EqualFold(u.Host, "pair") && strings.Trim(u.Path, "/") != "pair" {
			return nil, fmt.Errorf("protocol: unsupported weft URI host %q (expected pair)", u.Host)
		}
		q := u.Query()
		endpoint := strings.TrimSpace(q.Get("url"))
		if endpoint == "" {
			endpoint = strings.TrimSpace(q.Get("endpoint"))
		}
		normURL, err := normalizePairingEndpoint(endpoint)
		if err != nil {
			return nil, err
		}
		challenge := strings.TrimSpace(q.Get("challenge"))
		if challenge == "" {
			challenge = strings.TrimSpace(q.Get("challenge_id"))
		}
		hostName := strings.TrimSpace(q.Get("host"))
		if hostName == "" {
			hostName = strings.TrimSpace(q.Get("host_name"))
		}
		return &PairingURI{
			URL:         normURL,
			ChallengeID: challenge,
			Secret:      strings.TrimSpace(q.Get("secret")),
			Code:        strings.TrimSpace(q.Get("code")),
			HostName:    hostName,
		}, nil
	}

	normURL, err := normalizePairingEndpoint(raw)
	if err != nil {
		return nil, err
	}
	return &PairingURI{URL: normURL}, nil
}

func normalizePairingEndpoint(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", errors.New("protocol: pairing URI missing endpoint url")
	}
	lower := strings.ToLower(raw)
	switch {
	case strings.HasPrefix(lower, "ws://"), strings.HasPrefix(lower, "wss://"):
		u, err := url.Parse(raw)
		if err != nil || u.Host == "" {
			return "", fmt.Errorf("protocol: invalid websocket endpoint %q", raw)
		}
		return strings.TrimRight(u.String(), "/"), nil
	case strings.HasPrefix(lower, "http://"):
		u, err := url.Parse(raw)
		if err != nil || u.Host == "" {
			return "", fmt.Errorf("protocol: invalid http endpoint %q", raw)
		}
		u.Scheme = "ws"
		return strings.TrimRight(u.String(), "/"), nil
	case strings.HasPrefix(lower, "https://"):
		u, err := url.Parse(raw)
		if err != nil || u.Host == "" {
			return "", fmt.Errorf("protocol: invalid https endpoint %q", raw)
		}
		u.Scheme = "wss"
		return strings.TrimRight(u.String(), "/"), nil
	default:
		if strings.Contains(raw, "://") {
			return "", fmt.Errorf("protocol: unsupported endpoint scheme in %q", raw)
		}
		if _, _, err := net.SplitHostPort(raw); err != nil {
			return "", fmt.Errorf("protocol: invalid endpoint %q: %w", raw, err)
		}
		return "ws://" + raw, nil
	}
}
