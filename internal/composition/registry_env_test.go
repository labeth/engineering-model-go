// ENGMODEL-OWNER-UNIT: FU-SYSTEM-COMPOSITION
package composition

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/labeth/engineering-model-go/internal/testutil"
)

// unsetCUERegistry removes CUE_REGISTRY for the test and restores it after.
func unsetCUERegistry(t *testing.T) {
	t.Helper()
	t.Setenv("CUE_REGISTRY", "")
	if err := os.Unsetenv("CUE_REGISTRY"); err != nil {
		t.Fatal(err)
	}
}

// resolvedHost is the registry host the module resolver of the engine
// gives the fixture module, and whether it gives one.
func resolvedHost(t *testing.T) (string, bool) {
	t.Helper()
	resolver, err := newModuleResolver()
	if err != nil {
		t.Fatal(err)
	}
	loc, ok := resolver.ResolveToLocation("models.atlas.example/shared-edge@v0", "v0.1.0")
	return loc.Host, ok
}

// An unset or blank CUE_REGISTRY resolves no module to a registry, where
// CUE itself would use its public registry; a set one is used as it is.
// Mutation: falling back to the environment as CUE does (no none default)
// resolves the module to registry.cue.works and fails this test.
// TRLC-LINKS: REQ-EMG-047
// ENGMODEL-LINKS: FU-SYSTEM-COMPOSITION, REF-CUE-OCI-MODULE-REGISTRY
func TestAnUnsetCUERegistryResolvesToNoRegistry(t *testing.T) {
	unsetCUERegistry(t)
	if got := cueRegistry(); got != "none" {
		t.Errorf("unset: cueRegistry() = %q, want none", got)
	}
	if host, ok := resolvedHost(t); ok {
		t.Errorf("unset: the module resolves to %s, want no registry", host)
	}
	t.Setenv("CUE_REGISTRY", "  ")
	if host, ok := resolvedHost(t); ok {
		t.Errorf("blank: the module resolves to %s, want no registry", host)
	}
	t.Setenv("CUE_REGISTRY", "127.0.0.1:5000+insecure")
	if host, ok := resolvedHost(t); !ok || host != "127.0.0.1:5000" {
		t.Errorf("a set CUE_REGISTRY is not used: %q %v", host, ok)
	}
}

// A composition with a registry dependency and no CUE_REGISTRY fetches
// nothing: the dependency is composition.module_fetch_failed, and the
// message says that no registry is set and how to name one.
// Mutation: dropping the hint, or adding it when CUE_REGISTRY is set, fails this test.
// TRLC-LINKS: REQ-EMG-047
// ENGMODEL-LINKS: FU-SYSTEM-COMPOSITION, REF-CUE-OCI-MODULE-REGISTRY
func TestAnUnsetCUERegistryFetchesNothingAndSaysSo(t *testing.T) {
	unsetCUERegistry(t)
	workspace := filepath.Join(t.TempDir(), "workspace")
	testutil.WriteParentWithOCIModule(t, workspace, testutil.OCIParent{Path: "models.atlas.example/shared-edge@v0", Version: "v0.1.0"})
	testutil.WorkspaceBoundary(t, workspace) // no workspace above TMPDIR, and no module cache of one
	res, err := GenerateCompositionFromFile(filepath.Join(workspace, "engmod.yml"))
	requireEqual(t, err, nil)
	d := firstDiag(res.Diagnostics, "composition.module_fetch_failed")
	if d == nil {
		t.Fatalf("no fetch failure without a registry: %v", res.Diagnostics)
	}
	if !strings.Contains(d.Message, "CUE_REGISTRY is not set, so the engine uses no registry") || !strings.Contains(d.Message, "registry.cue.works") {
		t.Errorf("the failure does not say how to set a registry: %s", d.Message)
	}
	t.Setenv("CUE_REGISTRY", "models.atlas.example=127.0.0.1:1+insecure")
	res, err = GenerateCompositionFromFile(filepath.Join(workspace, "engmod.yml"))
	requireEqual(t, err, nil)
	if d := firstDiag(res.Diagnostics, "composition.module_fetch_failed"); d == nil || strings.Contains(d.Message, "CUE_REGISTRY is not set") {
		t.Errorf("a set CUE_REGISTRY gets the unset hint: %v", d)
	}
}
