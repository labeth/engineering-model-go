//go:build unix

// ENGMODEL-OWNER-UNIT: FU-QUINT-EXPORTER
package check

import (
	"context"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

// processAlive reports whether pid is a running process; a zombie that init
// has not reaped yet is dead for this purpose, and so is one init reaps
// between the signal and the read of its stat file.
func processAlive(pid int) bool {
	if syscall.Kill(pid, 0) != nil {
		return false
	}
	stat, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/stat")
	if err != nil {
		// The stat file goes away, or a read fails with ESRCH, while init
		// reaps the process: either way it is no longer running.
		return false
	}
	fields := strings.Fields(string(stat[strings.LastIndexByte(string(stat), ')')+1:]))
	return len(fields) == 0 || fields[0] != "Z"
}

// A timeout kills the whole process group: the sleeping child that holds the
// output pipes open dies with the shell, so Run returns at once instead of
// waiting for the pipes (or the WaitDelay) and no orphan keeps running.
//
// TRLC-LINKS: REQ-EMG-143
func TestExecRunnerTimeoutKillsTheWholeProcessGroup(t *testing.T) {
	shortenWaitDelay(t, 4*time.Second)
	pidFile := filepath.Join(t.TempDir(), "child.pid")
	start := time.Now()
	out, err := ExecRunner(context.Background(), Command{
		Path: "/bin/sh", Args: []string{"-c", "sleep 60 & echo $! > " + pidFile + "; wait"},
		Timeout: 300 * time.Millisecond,
	})
	if err != nil {
		t.Fatalf("a timeout is a verdict, not a start failure: %v", err)
	}
	if elapsed := time.Since(start); elapsed > 3*time.Second {
		t.Fatalf("Run blocked for %s: the child kept the pipes open", elapsed)
	}
	requireKilledByTimeout(t, out)
	pid, readErr := readPid(pidFile)
	if readErr != nil {
		t.Fatal(readErr)
	}
	if waitForExit(pid) {
		t.Fatalf("child %d outlived the timeout", pid)
	}
}

func requireKilledByTimeout(t *testing.T, out Output) {
	t.Helper()
	if !out.TimedOut || out.ExitCode != -1 || !strings.Contains(out.Stderr, "killed:") {
		t.Fatalf("output %+v", out)
	}
}

// shortenWaitDelay sets waitDelay for the test.
func shortenWaitDelay(t *testing.T, d time.Duration) {
	t.Helper()
	old := waitDelay
	waitDelay = d
	t.Cleanup(func() { waitDelay = old })
}

// readPid reads the process ID a script wrote to a file.
func readPid(path string) (int, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return 0, err
	}
	pid, _ := strconv.Atoi(strings.TrimSpace(string(data)))
	return pid, nil
}

// waitForExit waits up to two seconds for the process to end; if it is still
// running it is killed and true is returned.
func waitForExit(pid int) bool {
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if !processAlive(pid) {
			return false
		}
		time.Sleep(20 * time.Millisecond)
	}
	syscall.Kill(pid, syscall.SIGKILL)
	return true
}

// A tool that exits but leaves a child holding the pipes does not block Run
// past WaitDelay, and the leftover child is killed.
//
// TRLC-LINKS: REQ-EMG-143
func TestExecRunnerDoesNotWaitForAChildThatKeepsThePipesOpen(t *testing.T) {
	shortenWaitDelay(t, 300*time.Millisecond)
	pidFile := filepath.Join(t.TempDir(), "child.pid")
	start := time.Now()
	out, err := ExecRunner(context.Background(), Command{
		Path: "/bin/sh", Args: []string{"-c", "echo hello; sleep 60 & echo $! > " + pidFile},
	})
	if err != nil || out.ExitCode != 0 || !strings.Contains(out.Stdout, "hello") {
		t.Fatalf("out %+v err %v", out, err)
	}
	if elapsed := time.Since(start); elapsed > 3*time.Second {
		t.Fatalf("Run blocked for %s", elapsed)
	}
	pid, _ := readPid(pidFile)
	if pid > 0 && waitForExit(pid) {
		t.Fatalf("orphan %d is still running", pid)
	}
}

// The captured output of each stream is capped; the process still runs to the
// end and its exit code is kept.
//
// TRLC-LINKS: REQ-EMG-143
func TestExecRunnerCapsCapturedOutput(t *testing.T) {
	out, err := ExecRunner(context.Background(), Command{
		Path: "/bin/sh", Args: []string{"-c", "head -c 200000 /dev/zero | tr '\\000' x; echo failed >&2; exit 3"},
		MaxOutput: 1000,
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(out.Stdout) != 1000 || !out.Truncated {
		t.Fatalf("stdout %d bytes, truncated %v", len(out.Stdout), out.Truncated)
	}
	if out.ExitCode != 3 || out.TimedOut || out.Stderr != "failed\n" {
		t.Fatalf("exit %d, timed out %v, stderr %q", out.ExitCode, out.TimedOut, out.Stderr)
	}
}

// A nil environment is an empty one, never the caller's, and a missing program
// is a start failure.
//
// TRLC-LINKS: REQ-EMG-143
func TestExecRunnerStartsWithTheGivenEnvironmentOnly(t *testing.T) {
	t.Setenv("GITHUB_TOKEN", "do-not-leak")
	out, err := ExecRunner(context.Background(), Command{Path: "/bin/sh", Args: []string{"-c", `echo "[$GITHUB_TOKEN][$KEPT]"`}, Env: []string{"KEPT=yes"}})
	if err != nil || out.Stdout != "[][yes]\n" {
		t.Fatalf("out %+v err %v", out, err)
	}
	out, err = ExecRunner(context.Background(), Command{Path: "/bin/sh", Args: []string{"-c", `echo "[$GITHUB_TOKEN]"`}})
	if err != nil || out.Stdout != "[]\n" {
		t.Fatalf("a nil Env must not inherit: out %+v err %v", out, err)
	}
	if _, err := ExecRunner(context.Background(), Command{Path: "/nonexistent/quint"}); err == nil {
		t.Fatal("a missing program started")
	}
}

// Cancelling the caller's context kills the group too.
//
// TRLC-LINKS: REQ-EMG-143
func TestExecRunnerStopsWhenTheContextIsCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	time.AfterFunc(200*time.Millisecond, cancel)
	start := time.Now()
	out, err := ExecRunner(ctx, Command{Path: "/bin/sh", Args: []string{"-c", "sleep 60 & wait"}})
	if err != nil || out.ExitCode != -1 || out.TimedOut {
		t.Fatalf("out %+v err %v", out, err)
	}
	if time.Since(start) > 3*time.Second {
		t.Fatal("cancel did not stop the process")
	}
}
