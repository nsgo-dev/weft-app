package protocol

import "github.com/google/uuid"

// Resource ID prefixes matching Weft wire conventions.
const (
	PrefixSession = "session:"
	PrefixWindow  = "window:"
	PrefixLayer   = "layer:"
	PrefixBlock   = "block:"
	PrefixClient  = "client:"
	PrefixHost    = "host:"
	PrefixTicket  = "ticket:"
	PrefixDevice  = "device:"
)

func newID(prefix string) string {
	id, err := uuid.NewV7()
	if err != nil {
		id = uuid.New()
	}
	return prefix + id.String()
}

// NewSessionID returns a new time-ordered session resource identifier.
func NewSessionID() string { return newID(PrefixSession) }

// NewWindowID returns a new time-ordered window resource identifier.
func NewWindowID() string { return newID(PrefixWindow) }

// NewLayerID returns a new time-ordered layer resource identifier.
func NewLayerID() string { return newID(PrefixLayer) }

// NewBlockID returns a new time-ordered block resource identifier.
func NewBlockID() string { return newID(PrefixBlock) }

// NewClientID returns a new time-ordered client resource identifier.
func NewClientID() string { return newID(PrefixClient) }

// NewHostID returns a new time-ordered host resource identifier.
func NewHostID() string { return newID(PrefixHost) }

// NewTicket returns a new time-ordered stream/data ticket identifier.
func NewTicket() string { return newID(PrefixTicket) }

// NewDeviceID returns a new time-ordered paired device resource identifier.
func NewDeviceID() string { return newID(PrefixDevice) }
