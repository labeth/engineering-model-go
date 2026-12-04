// ENGMODEL-OWNER-UNIT: FU-CLI-ORCHESTRATION
package testutil

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/labeth/engineering-model-go/internal/model"
)

// ComposedModel copies the requirement links example (a system with the
// dependencies encoder and bridge, replaced by sibling checkouts through its
// engmod.work.yml) into a temporary directory, appends the given YAML list
// items to the system's behavior relationships and returns the path of the
// system manifest. The workspace of the test is the copied engmod.work.yml,
// and the lock and module cache variables are cleared (restored when the test
// ends), so the composition resolves the copied checkouts only.
// TRLC-LINKS: REQ-EMG-065, REQ-EMG-066
// ENGMODEL-LINKS: FU-CLI-ORCHESTRATION
func ComposedModel(t testing.TB, relationships string) string {
	t.Helper()
	dst := filepath.Join(t.TempDir(), "workspace")
	if err := os.CopyFS(dst, os.DirFS(filepath.Join(RepoRoot(t), "examples", "requirement-links"))); err != nil {
		t.Fatal(err)
	}
	t.Setenv(model.WorkspaceEnv, filepath.Join(dst, model.WorkspaceFileName))
	t.Setenv("ENGMOD_LOCK", "")
	t.Setenv("ENGMOD_MODULE_CACHE", "")
	system := filepath.Join(dst, "repos", "system")
	behavior := filepath.Join(system, "model", "behavior.yml")
	data, err := os.ReadFile(behavior)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(behavior, append(data, relationships...), 0o644); err != nil {
		t.Fatal(err)
	}
	return filepath.Join(system, "engmod.yml")
}
