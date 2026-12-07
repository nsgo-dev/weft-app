//go:build !js && !ios && !android

package main

import (
	"context"
	"flag"
	"os"
	"path/filepath"
	"time"

	"github.com/nsgo-dev/terminal-app/apps/terminal/internal/state"
	"github.com/nsgo-dev/terminal-app/pkg/client"
	"github.com/nsgo-dev/terminal-app/pkg/server"
)

func launchOptions() state.Options {
	socketFlag := flag.String("socket", "", "Rex Unix socket path")
	serverFlag := flag.String("server", "", "Rex server address (unix://, tcp://, ws://, ssh://)")
	tokenFlag := flag.String("token", "", "Bearer token for remote Rex server")
	wsFlag := flag.String("ws", "", "Optional WebSocket listen address for embedded Rex server (e.g. 127.0.0.1:7502)")
	demoFlag := flag.Bool("demo", false, "Run with interactive in-process demo shell")
	standaloneFlag := flag.Bool("standalone", false, "Run with direct local PTYs without connecting to a Rex server")
	flag.Parse()

	addr := *serverFlag
	if addr == "" {
		addr = *socketFlag
	}
	if addr == "" {
		addr = os.Getenv("NSGO_REX_SERVER")
	}
	if addr == "" {
		if envSrv := os.Getenv("REX_SERVER"); envSrv != "" && !client.IsExternalRexSocket(envSrv) {
			addr = envSrv
		}
	}
	if addr == "" {
		if envSock := os.Getenv("REX_SOCKET"); envSock != "" && !client.IsExternalRexSocket(envSock) {
			addr = envSock
		}
	}
	token := *tokenFlag
	if token == "" {
		token = os.Getenv("REX_TOKEN")
	}
	wsAddr := *wsFlag
	if wsAddr == "" {
		wsAddr = os.Getenv("REX_WS")
	}

	// Default desktop behavior: connect to existing local Rex server or start an embedded persistent one
	// on the isolated nsgo-rex socket so GUI and `rex` CLI share live sessions.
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
	srv, err := server.New(server.Options{
		SocketPath: sockPath,
		WSAddr:     wsAddr,
		Token:      token,
		StateDir:   stateDir,
		Version:    "1.0.0",
	})
	if err != nil {
		return false
	}
	if err := srv.Start(context.Background()); err != nil {
		return false
	}
	return true
}
