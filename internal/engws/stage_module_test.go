// ENGMODEL-OWNER-UNIT: FU-CLI-ORCHESTRATION
package engws

import (
	"path/filepath"
	"strings"
	"testing"
)

// moduleCandidate is the stage candidate of the checkout at dir, read the
// way engws stage reads it.
func moduleCandidate(t *testing.T, dir string) stageCandidate {
	t.Helper()
	checkout, warning, err := loadCheckout(dir, filepath.Base(dir))
	if err != nil || checkout == nil {
		t.Fatalf("load checkout %s: %v %s", dir, err, warning)
	}
	return stageCandidate{checkout: *checkout, version: tagFor(checkout.Manifest.Module.Version)}
}

// copyWithoutSource writes the manifest and the module file of repo, without
// its source line, to a new directory and returns it.
func copyWithoutSource(t *testing.T, repo string) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), filepath.Base(repo))
	write(t, filepath.Join(dir, "engmod.yml"), read(t, filepath.Join(repo, "engmod.yml")))
	var kept []string
	for _, line := range strings.Split(read(t, filepath.Join(repo, "cue.mod", "module.cue")), "\n") {
		if !strings.HasPrefix(line, "source:") {
			kept = append(kept, line)
		}
	}
	write(t, filepath.Join(dir, "cue.mod", "module.cue"), strings.Join(kept, "\n"))
	return dir
}

// The engine's own cue.mod/module.cue passes the module precondition of
// engws stage: it declares the module path of engmod.yml and source kind git,
// so a workspace with a checkout of the engine can be staged. The same file
// without its source field is refused with the fix.
// Mutation: removing the source field from the repository's
// cue.mod/module.cue, or dropping the source check of readModule, fails this
// test.
// TRLC-LINKS: REQ-EMG-250
// ENGMODEL-LINKS: FU-CLI-ORCHESTRATION
func TestOwnModuleFilePassesTheStagePrecondition(t *testing.T) {
	repo, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	own := moduleCandidate(t, repo)
	if err := own.readModule(); err != nil || own.source != "git" {
		t.Fatalf("own cue.mod/module.cue: source kind %q, %v; want git", own.source, err)
	}
	stripped := moduleCandidate(t, copyWithoutSource(t, repo))
	if err := stripped.readModule(); err == nil || !strings.Contains(err.Error(), "no source field (cue mod edit --source git)") {
		t.Fatalf("module file without source: %v", err)
	}
}
