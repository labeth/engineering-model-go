// ENGMODEL-OWNER-UNIT: FU-CLI-ORCHESTRATION
package testutil

import (
	"path/filepath"
	"testing"

	"github.com/labeth/engineering-model-go/internal/model"
)

// The temporary directory of a test can lie inside a git work tree or below
// an engmod.work.yml (TMPDIR set to a directory of a checkout). A test that
// needs a directory outside any repository or a model without a workspace
// says so with these helpers, so it does not depend on what lies above
// TMPDIR.

// NoGitAbove makes git search for a repository in dir and below only: it sets
// GIT_CEILING_DIRECTORIES to the parent of dir for the test, so dir is
// outside any repository unless it holds one itself.
// TRLC-LINKS: REQ-EMG-156
func NoGitAbove(t testing.TB, dir string) {
	t.Helper()
	t.Setenv("GIT_CEILING_DIRECTORIES", filepath.Dir(dir))
}

// NoWorkspace switches the model workspace off for the test (ENGMOD_WORK=off),
// so a model is composed without a workspace even when an engmod.work.yml lies
// above the temporary directory. A test that later needs the upward search of
// its own engmod.work.yml sets ENGMOD_WORK back to "".
// TRLC-LINKS: REQ-EMG-063
func NoWorkspace(t testing.TB) {
	t.Helper()
	t.Setenv(model.WorkspaceEnv, model.WorkspaceOff)
}

// WorkspaceBoundary writes an engmod.work.yml without replacements into the
// model directory dir, so the upward workspace search of the model stops
// there instead of reaching a workspace above TMPDIR, while ENGMOD_WORK stays
// unset. Without replacements the model is composed as without a workspace:
// the lock is dir/engmod.lock.yml and the module cache dir/.engmod/modules,
// as when no workspace is found. A test that covers the defaults of an unset
// ENGMOD_WORK uses it in place of NoWorkspace.
// TRLC-LINKS: REQ-EMG-048, REQ-EMG-063
func WorkspaceBoundary(t testing.TB, dir string) {
	t.Helper()
	WriteFile(t, filepath.Join(dir, model.WorkspaceFileName), "schemaVersion: 3\nreplacements: []\n")
}
