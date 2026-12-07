//go:build !js && !ios && !android

package main

import (
	"context"
	"flag"
	"os"
	"path/filepath"
	"time"

	"github.com/nsgo-dev/weft-app/apps/terminal/internal/state"
	"github.com/nsgo-dev/weft-app/pkg/client"
	"github.com/nsgo-dev/weft-app/pkg/server"
)

func launchOptions() state.Options {
	socketFlag := flag.String("socket", "", "Weft Unix socket path")
	serverFlag := flag.String("server", "", "Weft server address (unix://, tcp://, ws://, ssh://)")
	tokenFlag := flag.String("token", "", "Bearer token for remote Weft server")
	wsFlag := flag.String("ws", "", "Optional WebSocket listen address for embedded Weft server (e.g. 127.0.0.1:7502)")
	demoFlag := flag.Bool("demo", false, "Run with interactive in-process demo shell")
	standaloneFlag := flag.Bool("standalone", false, "Run with direct local PTYs without connecting to a Weft server")
	flag.Parse()

	addr := *serverFlag
	if addr == "" {
		addr = *socketFlag
	}
	if addr == "" {
		addr = os.Getenv("WEFT_SERVER")
	}
	if addr == "" {
		addr = os.Getenv("WEFT_SOCKET")
	}
	token := *tokenFlag
	if token == "" {
		token = os.Getenv("WEFT_TOKEN")
	}
	wsAddr := *wsFlag
	if wsAddr == "" {
		wsAddr = os.Getenv("WEFT_WS")
	}

	// Default desktop behavior: connect to existing local Weft server or start an embedded persistent one
	// on the local weft socket so GUI and `weft` CLI share live sessions.
	if addr == "" && !*demoFlag && !*standaloneFlag {
		sockPath := client.DefaultSocketPath()
		if sockPath != "" {
			if ensureLocalServer(sockPath, wsAddr, token) {
				addr = "unix://" + sockPath
			}
		}
	}

	return state.Options{
		ServerAddr:  addr,
		ServerToken: token,
		DemoMode:    *demoFlag,
	}
}

func ensureLocalServer(sockPath, wsAddr, token string) bool {
	ctx, cancel := context.WithTimeout(context.Background(), 600*time.Millisecond)
	defer cancel()
	if c, err := client.Dial(ctx, "unix://"+sockPath, client.DialOptions{Timeout: 500 * time.Millisecond}); err == nil {
		_ = c.Close()
		return true
	}

	stateDir := filepath.Dir(sockPath)
	start := func(ws string) bool {
		srv, err := server.New(server.Options{
			SocketPath: sockPath,
			WSAddr:     ws,
			Token:      token,
			StateDir:   stateDir,
			Version:    "1.0.0",
		})
		if err != nil {
			return false
		}
		return srv.Start(context.Background()) == nil
	}

	if wsAddr != "" {
		return start(wsAddr)
	}
	if start("0.0.0.0:7502") {
		return true
	}
	return start("0.0.0.0:0")
}
