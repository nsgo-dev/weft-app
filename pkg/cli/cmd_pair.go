package cli

import (
	"context"
	"fmt"
	"strings"
	"time"

	"rsc.io/qr"
)

func (s *runState) cmdPair(ctx context.Context, args []string) error {
	sub, rest, err := s.extractLeadingCommand(args)
	if err != nil {
		return err
	}
	if sub == "" || s.global.Help {
		s.printCommandHelp("pair", nil)
		return nil
	}

	switch sub {
	case "open":
		return s.cmdPairOpen(ctx, rest)
	case "status":
		return s.cmdPairStatus(ctx, rest)
	case "confirm":
		return s.cmdPairConfirm(ctx, rest)
	case "reject":
		return s.cmdPairReject(ctx, rest)
	case "close":
		return s.cmdPairClose(ctx, rest)
	case "ls", "list":
		return s.cmdPairList(ctx, rest)
	case "remove", "rm":
		return s.cmdPairRemove(ctx, rest)
	default:
		return errUsage("unknown pair subcommand %q (expected open, status, confirm, reject, close, ls, remove)", sub)
	}
}

func (s *runState) cmdPairOpen(ctx context.Context, args []string) error {
	var ttl time.Duration
	parsed, err := s.parseCommandFlags(args, []flagDef{
		{name: "ttl", kind: flagDuration, onDur: func(d time.Duration) { ttl = d }},
	})
	if err != nil {
		return err
	}
	if s.global.Help {
		s.printCommandHelp("pair", nil)
		return nil
	}
	if len(parsed.positionals) > 0 {
		return errUsage("pair open takes no positional arguments")
	}

	c, err := s.dial(ctx)
	if err != nil {
		return err
	}
	defer c.Close()

	sess, err := c.PairingOpen(ctx, ttl)
	if err != nil {
		return err
	}
	if s.global.JSON {
		return s.writeJSON(sess)
	}

	if sess.PairingURI != "" {
		if rendered, qrErr := renderHalfBlockQR(sess.PairingURI, s.useColor()); qrErr == nil {
			fmt.Fprintln(s.stdout, rendered)
		}
	}
	fmt.Fprintf(s.stdout, "Verification code: %s\n", sess.Code)
	if sess.Endpoint != "" {
		fmt.Fprintf(s.stdout, "Endpoint:          %s\n", sess.Endpoint)
	}
	for _, alt := range sess.AltEndpoints {
		fmt.Fprintf(s.stdout, "Alt endpoint:      %s\n", alt)
	}
	if sess.HostName != "" {
		fmt.Fprintf(s.stdout, "Host:              %s\n", sess.HostName)
	}
	if sess.PairingURI != "" {
		fmt.Fprintf(s.stdout, "Pairing URI:       %s\n", sess.PairingURI)
	}
	if !sess.ExpiresAt.IsZero() {
		fmt.Fprintf(s.stdout, "Expires at:        %s\n", sess.ExpiresAt.UTC().Format(time.RFC3339))
	}
	return nil
}

func (s *runState) cmdPairStatus(ctx context.Context, args []string) error {
	parsed, err := s.parseCommandFlags(args, nil)
	if err != nil {
		return err
	}
	if s.global.Help {
		s.printCommandHelp("pair", nil)
		return nil
	}
	if len(parsed.positionals) > 0 {
		return errUsage("pair status takes no positional arguments")
	}

	c, err := s.dial(ctx)
	if err != nil {
		return err
	}
	defer c.Close()

	st, err := c.PairingStatus(ctx)
	if err != nil {
		return err
	}
	if s.global.JSON {
		return s.writeJSON(st)
	}

	stateStr := "closed"
	if st.Open {
		stateStr = "open"
	}
	fmt.Fprintf(s.stdout, "Pairing:       %s\n", stateStr)
	if st.WSAddr != "" {
		fmt.Fprintf(s.stdout, "WS listen:     %s\n", st.WSAddr)
	}
	if st.LANEndpoint != "" {
		fmt.Fprintf(s.stdout, "LAN endpoint:  %s\n", st.LANEndpoint)
	}
	if st.Session != nil {
		fmt.Fprintf(s.stdout, "Code:          %s\n", st.Session.Code)
		if !st.Session.ExpiresAt.IsZero() {
			fmt.Fprintf(s.stdout, "Expires at:    %s\n", st.Session.ExpiresAt.UTC().Format(time.RFC3339))
		}
	}
	if st.Pending != nil {
		fmt.Fprintf(s.stdout, "Pending:       %s (%s, %s) from %s\n",
			st.Pending.RequestID,
			st.Pending.DeviceName,
			fallbackDash(st.Pending.Platform),
			fallbackDash(st.Pending.RemoteAddr),
		)
	}
	fmt.Fprintf(s.stdout, "Paired count:  %d\n", len(st.Devices))
	return nil
}

func (s *runState) cmdPairConfirm(ctx context.Context, args []string) error {
	parsed, err := s.parseCommandFlags(args, nil)
	if err != nil {
		return err
	}
	if s.global.Help {
		s.printCommandHelp("pair", nil)
		return nil
	}
	if len(parsed.positionals) > 1 {
		return errUsage("pair confirm accepts at most one REQUEST_ID")
	}
	var reqID string
	if len(parsed.positionals) == 1 {
		reqID = parsed.positionals[0]
	}

	c, err := s.dial(ctx)
	if err != nil {
		return err
	}
	defer c.Close()

	dev, err := c.PairingConfirm(ctx, reqID)
	if err != nil {
		return err
	}
	if s.global.JSON {
		return s.writeJSON(dev)
	}
	fmt.Fprintf(s.stdout, "Paired device %s (%s, %s)\n", dev.DeviceID, dev.Name, fallbackDash(dev.Platform))
	return nil
}

func (s *runState) cmdPairReject(ctx context.Context, args []string) error {
	parsed, err := s.parseCommandFlags(args, nil)
	if err != nil {
		return err
	}
	if s.global.Help {
		s.printCommandHelp("pair", nil)
		return nil
	}
	if len(parsed.positionals) > 1 {
		return errUsage("pair reject accepts at most one REQUEST_ID")
	}
	var reqID string
	if len(parsed.positionals) == 1 {
		reqID = parsed.positionals[0]
	}

	c, err := s.dial(ctx)
	if err != nil {
		return err
	}
	defer c.Close()

	if err := c.PairingReject(ctx, reqID); err != nil {
		return err
	}
	if s.global.JSON {
		return s.writeJSON(map[string]any{"rejected": true, "request_id": reqID})
	}
	fmt.Fprintln(s.stdout, "Pairing request rejected.")
	return nil
}

func (s *runState) cmdPairClose(ctx context.Context, args []string) error {
	parsed, err := s.parseCommandFlags(args, nil)
	if err != nil {
		return err
	}
	if s.global.Help {
		s.printCommandHelp("pair", nil)
		return nil
	}
	if len(parsed.positionals) > 0 {
		return errUsage("pair close takes no positional arguments")
	}

	c, err := s.dial(ctx)
	if err != nil {
		return err
	}
	defer c.Close()

	if err := c.PairingClose(ctx); err != nil {
		return err
	}
	if s.global.JSON {
		return s.writeJSON(map[string]any{"closed": true})
	}
	fmt.Fprintln(s.stdout, "Pairing session closed.")
	return nil
}

func (s *runState) cmdPairList(ctx context.Context, args []string) error {
	parsed, err := s.parseCommandFlags(args, nil)
	if err != nil {
		return err
	}
	if s.global.Help {
		s.printCommandHelp("pair", nil)
		return nil
	}
	if len(parsed.positionals) > 0 {
		return errUsage("pair ls takes no positional arguments")
	}

	c, err := s.dial(ctx)
	if err != nil {
		return err
	}
	defer c.Close()

	devices, err := c.PairingList(ctx)
	if err != nil {
		return err
	}
	if s.global.JSON {
		return s.writeJSON(devices)
	}
	if len(devices) == 0 {
		fmt.Fprintln(s.stdout, "No paired devices.")
		return nil
	}
	rows := make([][]string, 0, len(devices))
	for _, d := range devices {
		paired := "-"
		if !d.PairedAt.IsZero() {
			paired = d.PairedAt.UTC().Format(time.RFC3339)
		}
		lastSeen := "-"
		if !d.LastSeen.IsZero() {
			lastSeen = d.LastSeen.UTC().Format(time.RFC3339)
		}
		rows = append(rows, []string{
			d.DeviceID,
			fallbackDash(d.Name),
			fallbackDash(d.Platform),
			paired,
			lastSeen,
		})
	}
	return s.writeTable([]string{"DEVICE ID", "NAME", "PLATFORM", "PAIRED", "LAST SEEN"}, rows)
}

func (s *runState) cmdPairRemove(ctx context.Context, args []string) error {
	parsed, err := s.parseCommandFlags(args, nil)
	if err != nil {
		return err
	}
	if s.global.Help {
		s.printCommandHelp("pair", nil)
		return nil
	}
	if len(parsed.positionals) != 1 {
		return errUsage("pair remove requires DEVICE_ID")
	}
	deviceID := parsed.positionals[0]

	c, err := s.dial(ctx)
	if err != nil {
		return err
	}
	defer c.Close()

	if err := c.PairingRemove(ctx, deviceID); err != nil {
		return err
	}
	if s.global.JSON {
		return s.writeJSON(map[string]any{"removed": deviceID})
	}
	fmt.Fprintf(s.stdout, "Removed paired device %s\n", deviceID)
	return nil
}

// renderHalfBlockQR encodes text into a compact scannable Unicode half-block QR
// string using '▀', '▄', '█', and ' ' with a 2-module quiet zone.
func renderHalfBlockQR(text string, useColor bool) (string, error) {
	code, err := qr.Encode(text, qr.L)
	if err != nil {
		return "", err
	}
	const quiet = 2
	size := code.Size
	isDark := func(x, y int) bool {
		if x < 0 || y < 0 || x >= size || y >= size {
			return false
		}
		return code.Black(x, y)
	}

	var b strings.Builder
	for y := -quiet; y < size+quiet; y += 2 {
		if useColor {
			// Crisp black foreground on bright white background regardless of terminal theme.
			b.WriteString("\x1b[30;107m")
		}
		for x := -quiet; x < size+quiet; x++ {
			top := isDark(x, y)
			bot := isDark(x, y+1)
			switch {
			case top && bot:
				b.WriteRune('█')
			case top && !bot:
				b.WriteRune('▀')
			case !top && bot:
				b.WriteRune('▄')
			default:
				b.WriteRune(' ')
			}
		}
		if useColor {
			b.WriteString("\x1b[0m")
		}
		if y+2 < size+quiet {
			b.WriteByte('\n')
		}
	}
	return b.String(), nil
}

func fallbackDash(v string) string {
	if strings.TrimSpace(v) == "" {
		return "-"
	}
	return v
}
