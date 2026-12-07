---
title: Mobile & QR Pairing
description: Pair your iOS or Android phone with your desktop Weft server using QR codes, 6-digit verification approval, and touch-native terminal controls.
---

Weft brings your persistent desktop terminal sessions to **iOS** and **Android** with zero manual token copy-pasting. Pair your phone with your workstation in seconds over your local network or Tailscale, attach to live panes, and monitor running AI coding agents from anywhere.

## How Pairing Works

Desktop-to-mobile pairing uses a short-lived pairing session backed by a **6-digit verification code** and **per-device bearer tokens**:

1. Your desktop Weft server opens a temporary pairing session bound to your LAN or Tailscale WebSocket address.
2. Desktop Weft displays a high-contrast QR code encoding a `weft://pair?...` deep link (or prints it in the terminal via CLI).
3. Your phone scans the QR code using either the native system camera or Weft's in-app QR scanner.
4. Both screens display the same **6-digit verification code**. Once you click **Approve** on desktop, the server mints a dedicated device token for that phone and persists it securely on the device.

:::note[Short-Lived Pairing Window]
Pairing QR codes expire automatically after a short timeout. If a code expires before you scan it, click **Refresh QR** in the desktop modal or run `weft pair open` again to generate a fresh pairing challenge.
:::

## Step 1: Open Pairing on Desktop

### From the Native Desktop App

1. Open **Weft** on macOS, Linux, or Windows.
2. Open **Pair Device** from the sidebar, toolbar, or Command Palette (`Cmd/Ctrl+K` → `Pair Mobile Device`).
3. Weft automatically starts or reuses its LAN WebSocket listener and renders a scannable QR code alongside the copyable `weft://pair?...` link.

### From the CLI

You can also initiate a pairing session directly from any terminal—ideal for headless Linux workstations or SSH sessions:

```bash
# Open a pairing window and print a terminal QR code + pairing link
weft pair open
```

## Step 2: Scan on iOS & Android

You can scan the QR code in two ways:

- **Native Camera Deep Link**: Point your iPhone or Android camera directly at the QR code on your desktop screen and tap the `weft://pair?...` banner. iOS and Android open Weft straight into the pairing confirmation screen.
- **In-App QR Scanner**: Open Weft on your phone, switch to the **Devices** tab, tap **Scan QR Code**, and frame the desktop QR code.
- **Manual Fallback**: If a camera is unavailable (such as in a simulator), tap **Pair Manually** and paste the `weft://pair?...` link or enter the server address and 6-digit code.

## Step 3: Verify & Approve

After the phone scans the QR code, it submits a pairing request containing its device name:

1. Desktop Weft highlights the incoming request (**Pairing request from `<device>`**) together with the **6-digit verification code**.
2. Confirm the 6-digit code matches what is shown on your phone.
3. Click **Approve** (or **Reject** to cancel).

Once approved, the phone receives its unique per-device token, saves the desktop host in **Paired Devices**, and immediately mirrors your active Weft sessions and panes.

## Managing & Revoking Paired Devices

Every paired phone is issued its own revocable credential—revoking one device never disconnects your other phones or desktop sessions.

### From Desktop Settings

Open **Settings → Hosts / Paired Devices** (or the **Pair Mobile Device** sheet) to inspect connected devices and click **Revoke** next to any phone you want to disconnect.

### From the CLI

```bash
# List all paired devices and their IDs
weft pair list

# Revoke a specific device token immediately
weft pair remove <device-id>
```

Revoking a device immediately invalidates its bearer token and closes any active WebSocket streams using that token.

## LAN & Tailscale Connectivity

Weft mobile connects over standard WebSockets with zero cgo:

- **Same Wi-Fi / Local Network (LAN)**: Out of the box, Weft advertises your workstation's local IPv4 address. On iOS, Weft declares `NSLocalNetworkUsageDescription` and `NSAllowsLocalNetworking` so local connections work smoothly; on Android, `INTERNET` and cleartext LAN transport are configured automatically in `nsgo.yaml`.
- **Tailscale / WireGuard Overlay**: When away from your desk, run Tailscale on both your workstation and phone. Point your server listener to your Tailscale IP (or bind `0.0.0.0:7500` behind your tailnet firewall) so your phone can reattach over cellular or remote Wi-Fi without exposing ports to the public internet.

:::tip[Seamless Reattach]
Because every PTY and `libghostty-vt` screen buffer lives on your desktop `weft server`, switching between Wi-Fi and cellular (or backgrounding the phone app) never interrupts running shells or builds.
:::

## Mobile Touch Controls

The mobile client is designed for one-handed inspection and quick terminal intervention:

- **Touch Key Bar**: A dedicated accessory bar above the soft keyboard gives one-tap access to `Esc`, `Tab`, `Ctrl`, `Alt`, arrow keys, `Ctrl+C`, and common terminal shortcuts without hunting through symbol pages.
- **Quick Pane Switcher**: Jump between tiled and floating panes in the active window or switch across workspaces from the bottom **Terminal / Sessions / Devices** tabs.
- **Live OSC 7501 Status Tracking**: Every session and pane surfaces real-time agent badges (`Working`, `Blocked`, `Error`, `Done`) directly in the mobile **Sessions** list so you can spot when Claude Code, Codex, or a long test run needs input.
