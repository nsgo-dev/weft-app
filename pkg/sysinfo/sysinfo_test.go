package sysinfo

import (
	"bufio"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestListeningPortHelperProcess(t *testing.T) {
	if os.Getenv("WEFT_TEST_LISTEN_HELPER") != "1" {
		return
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		fmt.Fprintf(os.Stderr, "listen failed: %v\n", err)
		os.Exit(2)
	}
	defer ln.Close()
	fmt.Printf("PORT=%d\n", ln.Addr().(*net.TCPAddr).Port)
	_, _ = io.Copy(io.Discard, os.Stdin)
	os.Exit(0)
}

func TestListeningPortsForTreesScopedAndExcludesUnrelated(t *testing.T) {
	if runtime.GOOS != "darwin" && runtime.GOOS != "linux" {
		t.Skip("POSIX process-tree port scoping test")
	}

	// Open an unrelated TCP listener in the test process itself (simulates both
	// unrelated local processes and the Weft server's own RPC/WS listener).
	unrelatedLn, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("unrelated listen: %v", err)
	}
	defer unrelatedLn.Close()
	unrelatedPort := unrelatedLn.Addr().(*net.TCPAddr).Port

	// Spawn a child process tagged with WEFT_BLOCK that listens on its own ephemeral TCP port.
	cmd := exec.Command(os.Args[0], "-test.run=^TestListeningPortHelperProcess$")
	cmd.Env = append(os.Environ(), "WEFT_TEST_LISTEN_HELPER=1", "WEFT_BLOCK=blk_test_child")
	stdin, err := cmd.StdinPipe()
	if err != nil {
		t.Fatalf("StdinPipe: %v", err)
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatalf("StdoutPipe: %v", err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatalf("start helper: %v", err)
	}
	t.Cleanup(func() {
		_ = stdin.Close()
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
	})

	sc := bufio.NewScanner(stdout)
	childPort := 0
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if strings.HasPrefix(line, "PORT=") {
			childPort, _ = strconv.Atoi(strings.TrimPrefix(line, "PORT="))
			break
		}
	}
	if childPort <= 0 {
		t.Fatalf("helper process did not report a listening port")
	}
	childPID := cmd.Process.Pid

	// 1. Explicit root tree returns ONLY childPort, attributed to blk_test_child, never unrelatedPort.
	var found bool
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		ports := ListeningPortsForTrees(map[int]string{childPID: "blk_test_child"}, 0)
		for _, pt := range ports {
			if pt.Port == unrelatedPort {
				t.Fatalf("unrelated host port %d leaked into block tree ports: %+v", unrelatedPort, ports)
			}
			if pt.Port == childPort {
				if pt.BlockID != "blk_test_child" || pt.PID != childPID {
					t.Fatalf("unexpected attribution for port %d: %+v", childPort, pt)
				}
				found = true
			}
		}
		if found {
			if len(ports) != 1 {
				t.Fatalf("expected strictly 1 scoped port (%d), got %+v", childPort, ports)
			}
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if !found {
		t.Fatalf("did not discover child listening port %d for pid %d", childPort, childPID)
	}

	// 2. Fallback parent scan discovers child via WEFT_BLOCK env and excludes parent's own unrelatedPort.
	fallbackPorts := ListeningPortsForTrees(nil, os.Getpid())
	sawChild := false
	for _, pt := range fallbackPorts {
		if pt.Port == unrelatedPort {
			t.Fatalf("parent's own listening port %d leaked into fallback descendant ports: %+v", unrelatedPort, fallbackPorts)
		}
		if pt.Port == childPort && pt.BlockID == "blk_test_child" {
			sawChild = true
		}
	}
	if !sawChild {
		t.Fatalf("expected fallback parent scan to find child port %d attributed to blk_test_child, got %+v", childPort, fallbackPorts)
	}

	// 3. Empty roots never scan the global host.
	if empty := ListeningPortsForTrees(nil, 0); len(empty) != 0 {
		t.Fatalf("expected empty ports for nil roots, got %+v", empty)
	}

	// 4. ProcessesForRoot returns the real child PID.
	procs := ProcessesForRoot(childPID)
	if len(procs) == 0 || procs[0].PID != childPID {
		t.Fatalf("expected ProcessesForRoot(%d) to include child PID, got %+v", childPID, procs)
	}
}

func TestInspectGitRepoAndWorktree(t *testing.T) {
	// Normal repo directory
	repo := t.TempDir()
	gitDir := filepath.Join(repo, ".git")
	if err := os.MkdirAll(gitDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(gitDir, "HEAD"), []byte("ref: refs/heads/feat/demo\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	sub := filepath.Join(repo, "pkg", "sub")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}

	info := InspectGit(sub)
	if info.Branch != "feat/demo" {
		t.Fatalf("expected branch feat/demo, got %+v", info)
	}
	if info.Root != repo {
		t.Fatalf("expected root %q, got %q", repo, info.Root)
	}

	// Linked worktree (.git file pointing to gitdir)
	wt := t.TempDir()
	wtGit := filepath.Join(t.TempDir(), "wt-git")
	if err := os.MkdirAll(wtGit, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(wtGit, "HEAD"), []byte("abcdef1234567890\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(wt, ".git"), []byte("gitdir: "+wtGit+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	wtInfo := InspectGit(wt)
	if wtInfo.Branch != "abcdef1" {
		t.Fatalf("expected detached SHA abcdef1, got %+v", wtInfo)
	}
}
