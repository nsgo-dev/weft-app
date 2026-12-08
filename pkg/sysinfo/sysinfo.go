package sysinfo

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/nsgo-dev/weft-app/pkg/protocol"
)

// GitInfo holds lightweight repository context for a working directory.
type GitInfo struct {
	Branch string
	Dirty  bool
	Root   string
}

type cachedGit struct {
	info GitInfo
	at   time.Time
}

var (
	gitMu    sync.Mutex
	gitCache = map[string]cachedGit{}

	portMu        sync.Mutex
	portCache     []protocol.PortInfo
	portCacheTime time.Time
)

// InspectGit returns the Git branch and dirty flag for dir, cached for 4 seconds.
// It resolves normal repositories as well as linked Git worktrees (.git files).
func InspectGit(dir string) GitInfo {
	dir = strings.TrimSpace(dir)
	if dir == "" || runtime.GOOS == "ios" || runtime.GOOS == "android" || runtime.GOOS == "js" {
		return GitInfo{}
	}
	now := time.Now()
	gitMu.Lock()
	if c, ok := gitCache[dir]; ok && now.Sub(c.at) < 4*time.Second {
		gitMu.Unlock()
		return c.info
	}
	gitMu.Unlock()

	info := inspectGitUncached(dir)

	gitMu.Lock()
	if len(gitCache) > 256 {
		clear(gitCache)
	}
	gitCache[dir] = cachedGit{info: info, at: now}
	gitMu.Unlock()
	return info
}

func inspectGitUncached(dir string) GitInfo {
	root, gitDir := findGitDir(dir)
	if gitDir == "" {
		return GitInfo{}
	}
	branch := readGitBranch(gitDir)
	if branch == "" {
		return GitInfo{}
	}
	dirty := checkGitDirty(root)
	return GitInfo{Branch: branch, Dirty: dirty, Root: root}
}

func findGitDir(dir string) (root, gitDir string) {
	cur := filepath.Clean(dir)
	for {
		dotGit := filepath.Join(cur, ".git")
		fi, err := os.Stat(dotGit)
		if err == nil {
			if fi.IsDir() {
				return cur, dotGit
			}
			// Linked worktree: .git is a text file containing "gitdir: <path>".
			raw, rerr := os.ReadFile(dotGit)
			if rerr == nil {
				line := strings.TrimSpace(string(raw))
				if strings.HasPrefix(line, "gitdir:") {
					target := strings.TrimSpace(strings.TrimPrefix(line, "gitdir:"))
					if !filepath.IsAbs(target) {
						target = filepath.Join(cur, target)
					}
					return cur, filepath.Clean(target)
				}
			}
		}
		parent := filepath.Dir(cur)
		if parent == cur {
			return "", ""
		}
		cur = parent
	}
}

func readGitBranch(gitDir string) string {
	raw, err := os.ReadFile(filepath.Join(gitDir, "HEAD"))
	if err != nil {
		return ""
	}
	line := strings.TrimSpace(string(raw))
	if strings.HasPrefix(line, "ref:") {
		ref := strings.TrimSpace(strings.TrimPrefix(line, "ref:"))
		ref = strings.TrimPrefix(ref, "refs/heads/")
		ref = strings.TrimPrefix(ref, "refs/tags/")
		return ref
	}
	if len(line) >= 7 {
		return line[:7]
	}
	return line
}

func checkGitDirty(root string) bool {
	ctx, cancel := context.WithTimeout(context.Background(), 400*time.Millisecond)
	defer cancel()
	cmd := exec.CommandContext(ctx, "git", "-C", root, "status", "--porcelain=v1", "--untracked-files=no")
	out, err := cmd.Output()
	if err != nil {
		return false
	}
	return len(bytes.TrimSpace(out)) > 0
}

// ListeningPorts returns local TCP listening ports (cached for 5 seconds) suitable for
// displaying active dev servers (e.g. :3000, :5173, :8080) in the workspace sidebar.
func ListeningPorts() []protocol.PortInfo {
	if runtime.GOOS == "ios" || runtime.GOOS == "android" || runtime.GOOS == "js" || runtime.GOOS == "windows" {
		return nil
	}
	now := time.Now()
	portMu.Lock()
	if now.Sub(portCacheTime) < 5*time.Second {
		cp := append([]protocol.PortInfo(nil), portCache...)
		portMu.Unlock()
		return cp
	}
	portMu.Unlock()

	ports := collectListeningPorts()

	portMu.Lock()
	portCache = ports
	portCacheTime = now
	cp := append([]protocol.PortInfo(nil), ports...)
	portMu.Unlock()
	return cp
}

func collectListeningPorts() []protocol.PortInfo {
	switch runtime.GOOS {
	case "linux":
		if ports := parseProcNetTCP(); len(ports) > 0 {
			return ports
		}
		return parseLsofPorts()
	case "darwin":
		return parseLsofPorts()
	default:
		return nil
	}
}

func parseLsofPorts() []protocol.PortInfo {
	ctx, cancel := context.WithTimeout(context.Background(), 800*time.Millisecond)
	defer cancel()
	cmd := exec.CommandContext(ctx, "lsof", "-nP", "-iTCP", "-sTCP:LISTEN")
	out, err := cmd.Output()
	if err != nil {
		return nil
	}
	seen := map[int]bool{}
	var ports []protocol.PortInfo
	for i, line := range strings.Split(string(out), "\n") {
		if i == 0 || strings.TrimSpace(line) == "" {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 9 {
			continue
		}
		proc := fields[0]
		pid, _ := strconv.Atoi(fields[1])
		// Find the TCP address token before "(LISTEN)".
		addrToken := fields[len(fields)-1]
		if addrToken == "(LISTEN)" && len(fields) >= 10 {
			addrToken = fields[len(fields)-2]
		}
		colon := strings.LastIndex(addrToken, ":")
		if colon < 0 {
			continue
		}
		port, err := strconv.Atoi(addrToken[colon+1:])
		if err != nil || port <= 0 || seen[port] {
			continue
		}
		seen[port] = true
		ports = append(ports, protocol.PortInfo{
			Port:     port,
			Protocol: "tcp",
			Address:  addrToken[:colon],
			PID:      pid,
			Process:  proc,
		})
	}
	sort.Slice(ports, func(i, j int) bool { return ports[i].Port < ports[j].Port })
	return ports
}

func parseProcNetTCP() []protocol.PortInfo {
	seen := map[int]bool{}
	var ports []protocol.PortInfo
	for _, path := range []string{"/proc/net/tcp", "/proc/net/tcp6"} {
		raw, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		for i, line := range strings.Split(string(raw), "\n") {
			if i == 0 {
				continue
			}
			fields := strings.Fields(line)
			if len(fields) < 4 || fields[3] != "0A" { // 0A == TCP_LISTEN
				continue
			}
			_, hexPort, ok := strings.Cut(fields[1], ":")
			if !ok {
				continue
			}
			p64, err := strconv.ParseInt(hexPort, 16, 32)
			if err != nil || p64 <= 0 || seen[int(p64)] {
				continue
			}
			seen[int(p64)] = true
			ports = append(ports, protocol.PortInfo{
				Port:     int(p64),
				Protocol: "tcp",
				Address:  "127.0.0.1",
			})
		}
	}
	sort.Slice(ports, func(i, j int) bool { return ports[i].Port < ports[j].Port })
	return ports
}
