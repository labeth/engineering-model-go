// ENGMODEL-OWNER-UNIT: FU-MODEL-LOADER
package gitmodel

// The git child of the model readers gets the hardening of the health git
// reader (internal/health/git.go, which this package cannot import): no shell,
// an allow-listed environment with the user and system configuration off, the
// repository's hooks, filesystem monitor and signature display switched off,
// a bounded run time and a bounded output. A repository read at a revision is
// data; its configuration must not run code or read the caller's secrets.

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"
)

const (
	// gitTimeout bounds a git call that returns its output.
	gitTimeout = 30 * time.Second
	// archiveTimeout bounds git archive, which streams a whole tree.
	archiveTimeout = 5 * time.Minute
	// maxGitOutput bounds the stdout of a git call.
	maxGitOutput = 64 << 20
	// maxGitStderr bounds the stderr kept for an error message.
	maxGitStderr = 64 << 10
)

// gitEnvNames is the allow-list of the git child's environment.
var gitEnvNames = []string{"PATH", "HOME", "LANG", "LC_ALL", "TMPDIR"}

// gitEnvNamesWindows are added on Windows, where git cannot start without
// them; Windows names its variables case-insensitively.
var gitEnvNamesWindows = []string{"SYSTEMROOT", "COMSPEC", "TEMP", "TMP"}

// gitEnvFor builds the environment of a git child on goos from environ: the
// allow-listed variables, no optional locks, and the user and system
// configuration off. Tokens and GIT_* overrides of the caller never reach git.
// TRLC-LINKS: REQ-EMG-244
// ENGMODEL-LINKS: FU-MODEL-LOADER
func gitEnvFor(goos string, environ []string) []string {
	names := gitEnvNames
	windows := goos == "windows"
	if windows {
		names = append(append([]string{}, names...), gitEnvNamesWindows...)
	}
	env := make([]string, 0, len(names)+3)
	for _, name := range names {
		if kv, ok := envEntry(environ, name, windows); ok {
			env = append(env, kv)
		}
	}
	return append(env, "GIT_OPTIONAL_LOCKS=0", "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1")
}

// envEntry returns the first KEY=value entry of environ whose key is name,
// compared without regard to case when fold is set.
// TRLC-LINKS: REQ-EMG-244
// ENGMODEL-LINKS: FU-MODEL-LOADER
func envEntry(environ []string, name string, fold bool) (string, bool) {
	for _, kv := range environ {
		if key, _, ok := strings.Cut(kv, "="); ok && envKeyIs(key, name, fold) {
			return kv, true
		}
	}
	return "", false
}

// envKeyIs compares an environment key with a wanted name.
// TRLC-LINKS: REQ-EMG-244
func envKeyIs(key, name string, fold bool) bool {
	return key == name || (fold && strings.EqualFold(key, name))
}

// gitArgs is the argument list of a git call in dir: the configuration that
// switches off the repository's hooks, filesystem monitor and signature
// display, then args.
// TRLC-LINKS: REQ-EMG-244
// ENGMODEL-LINKS: FU-MODEL-LOADER
func gitArgs(dir string, args []string) []string {
	return append([]string{"-C", dir, "-c", "log.showsignature=false", "-c", "core.fsmonitor=false", "-c", "core.hooksPath=/dev/null"}, args...)
}

// gitCommand is a hardened git child in dir under ctx.
// TRLC-LINKS: REQ-EMG-244
// ENGMODEL-LINKS: FU-MODEL-LOADER
func gitCommand(ctx context.Context, dir string, args []string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, "git", gitArgs(dir, args)...)
	cmd.Env = gitEnvFor(runtime.GOOS, os.Environ())
	cmd.WaitDelay = 2 * time.Second
	return cmd
}

// limitedBuffer fails a write that would grow it past its limit.
type limitedBuffer struct {
	buf   bytes.Buffer
	limit int
}

// Write appends p, or fails when the buffer would pass its limit.
// TRLC-LINKS: REQ-EMG-244
func (b *limitedBuffer) Write(p []byte) (int, error) {
	if b.buf.Len()+len(p) > b.limit {
		return 0, fmt.Errorf("git output exceeds %d bytes", b.limit)
	}
	return b.buf.Write(p)
}

// cappedBuffer keeps the first limit bytes written to it and drops the rest.
type cappedBuffer struct {
	buf   bytes.Buffer
	limit int
}

// Write keeps what fits and reports p as written.
// TRLC-LINKS: REQ-EMG-244
func (b *cappedBuffer) Write(p []byte) (int, error) {
	if room := b.limit - b.buf.Len(); room > 0 {
		b.buf.Write(p[:min(room, len(p))])
	}
	return len(p), nil
}

// Output runs a hardened git in dir and returns its stdout; a call that runs
// past gitTimeout or writes more than maxGitOutput fails.
// TRLC-LINKS: REQ-EMG-102, REQ-EMG-103, REQ-EMG-190, REQ-EMG-244
func Output(dir string, args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), gitTimeout)
	defer cancel()
	cmd := gitCommand(ctx, dir, args)
	stdout := &limitedBuffer{limit: maxGitOutput}
	stderr := &cappedBuffer{limit: maxGitStderr}
	cmd.Stdout, cmd.Stderr = stdout, stderr
	if err := cmd.Run(); err != nil {
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			err = fmt.Errorf("timed out after %s", gitTimeout)
		}
		return nil, fmt.Errorf("git %s: %v: %s", strings.Join(args, " "), err, strings.TrimSpace(stderr.buf.String()))
	}
	return stdout.buf.Bytes(), nil
}
