//go:build ios || android

package main

import (
	"os"

	"github.com/nsgo-dev/terminal-app/apps/terminal/internal/state"
)

func launchOptions() state.Options {
	addr := os.Getenv("REX_SERVER")
	token := os.Getenv("REX_TOKEN")
	return state.Options{
		ServerAddr:  addr,
		ServerToken: token,
		DemoMode:    addr == "",
	}
}
