// ENGMODEL-OWNER-UNIT: FU-SYSTEM-COMPOSITION
package composition

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/labeth/engineering-model-go/internal/model"
	"github.com/labeth/engineering-model-go/internal/testutil"
	"github.com/labeth/engineering-model-go/internal/validate"
)

const confinementSecret = "TOP-SECRET-CREDENTIAL-7f3a"

// TRLC-LINKS: REQ-EMG-049
func assertNoSecret(t *testing.T, diags []validate.Diagnostic) {
	t.Helper()
	for _, d := range diags {
		if strings.Contains(d.Message, confinementSecret) || strings.Contains(d.Path, confinementSecret) {
			t.Fatalf("diagnostic leaks the content of a file outside the module: %+v", d)
		}
	}
}

// TRLC-LINKS: REQ-EMG-049
func escapeDiagnostics(diags []validate.Diagnostic) []validate.Diagnostic {
	var out []validate.Diagnostic
	for _, d := range diags {
		if d.Code == "composition.dependency_path_escape" {
			out = append(out, d)
		}
	}
	return out
}

// A workspace replacement whose document is a symlink to a file outside the
// replacement checkout is rejected the same way, after resolving symlinks.
// Mutation: comparing the lexical path instead of the symlink-resolved path
// fails this test.
// TRLC-LINKS: REQ-EMG-049, REQ-EMG-017
// ENGMODEL-LINKS: FU-SYSTEM-COMPOSITION, CTRL-MCP-PATH-BOUNDARY, DEP-LOCAL-WORKSPACE
func TestWorkspaceReplacementSymlinkedDocumentIsConfined(t *testing.T) {
	t.Setenv(model.WorkspaceEnv, "")
	t.Setenv(LockEnv, "")
	root := t.TempDir()
	outside := filepath.Join(t.TempDir(), "secret.yml")
	testutil.WriteFile(t, outside, "schemaVersion: 3\ncatalog:\n  "+confinementSecret+": leaked\n")
	moduleDir := filepath.Join(root, "repos", "shared-edge")
	testutil.WriteOCIModuleFixture(t, moduleDir, testutil.OCIModule{Path: "models.atlas.example/shared-edge@v0", ModelID: "SHARED-EDGE", CapabilityID: "CAP-SHARED-EDGE", RequirementID: "REQ-SHARED-001"})
	catalog := filepath.Join(moduleDir, "model", "catalog.yml")
	if err := os.Remove(catalog); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, catalog); err != nil {
		t.Fatal(err)
	}
	testutil.WriteFile(t, filepath.Join(root, model.WorkspaceFileName), "schemaVersion: 3\nreplacements:\n  - module: models.atlas.example/shared-edge@v0\n    path: ./repos/shared-edge\n")
	product := filepath.Join(root, "repos", "product")
	testutil.WriteParentWithOCIModule(t, product, testutil.OCIParent{Path: "models.atlas.example/shared-edge@v0", Version: "v0.1.0"})

	res, err := GenerateCompositionFromFile(filepath.Join(product, "engmod.yml"))
	if err != nil {
		t.Fatal(err)
	}
	assertNoSecret(t, res.Diagnostics)
	got := escapeDiagnostics(res.Diagnostics)
	if len(got) != 1 || !strings.Contains(got[0].Message, "documents.catalog") || !strings.Contains(got[0].Message, "resolves outside the dependency module") {
		t.Fatalf("want one documents.catalog escape, got %+v", res.Diagnostics)
	}
}

// The root model keeps its own loader behaviour: a root exclude glob that
// leaves the model directory is not a composition error.
// Mutation: applying the dependency confinement to the root model fails
// this test.
// TRLC-LINKS: REQ-EMG-049
// ENGMODEL-LINKS: FU-SYSTEM-COMPOSITION, FU-MODEL-LOADER
func TestRootModelPathsAreNotDependencyConfined(t *testing.T) {
	t.Setenv(model.WorkspaceEnv, "")
	t.Setenv(LockEnv, "")
	root := t.TempDir()
	testutil.WriteOCIModuleFixture(t, filepath.Join(root, "repos", "shared-edge"), testutil.OCIModule{Path: "models.atlas.example/shared-edge@v0", ModelID: "SHARED-EDGE", CapabilityID: "CAP-SHARED-EDGE", RequirementID: "REQ-SHARED-001"})
	testutil.WriteFile(t, filepath.Join(root, model.WorkspaceFileName), "schemaVersion: 3\nreplacements:\n  - module: models.atlas.example/shared-edge@v0\n    path: ./repos/shared-edge\n")
	product := filepath.Join(root, "repos", "product")
	testutil.WriteParentWithOCIModule(t, product, testutil.OCIParent{Path: "models.atlas.example/shared-edge@v0", Version: "v0.1.0"})
	manifest := filepath.Join(product, "engmod.yml")
	data, err := os.ReadFile(manifest)
	if err != nil {
		t.Fatal(err)
	}
	testutil.WriteFile(t, manifest, string(data)+"inferenceHints:\n  exclude:\n    - ../shared-src/**\n")
	res, err := GenerateCompositionFromFile(manifest)
	if err != nil {
		t.Fatal(err)
	}
	if got := escapeDiagnostics(res.Diagnostics); len(got) != 0 {
		t.Fatalf("root model paths must not be dependency-confined: %+v", got)
	}
	assertNoCompositionErrors(t, res.Diagnostics)
}

// The confinement fails closed: a documents entry of a dependency whose
// match it cannot stat (a directory that may be listed but not searched) is
// reported as an escape that says it cannot be checked, and the dependency is
// not loaded; the error is never dropped.
// Mutation: dropping the unchecked case of checkDocumentPattern reports no
// escape and fails this test.
// TRLC-LINKS: REQ-EMG-245, REQ-EMG-049
// ENGMODEL-LINKS: FU-SYSTEM-COMPOSITION, CTRL-MCP-PATH-BOUNDARY, DEP-LOCAL-WORKSPACE
func TestDependencyDocumentThatCannotBeCheckedIsNotLoaded(t *testing.T) {
	t.Setenv(model.WorkspaceEnv, "")
	t.Setenv(LockEnv, "")
	root := t.TempDir()
	lockedDependencyCatalog(t, filepath.Join(root, "repos", "shared-edge"))
	testutil.WriteFile(t, filepath.Join(root, model.WorkspaceFileName), "schemaVersion: 3\nreplacements:\n  - module: models.atlas.example/shared-edge@v0\n    path: ./repos/shared-edge\n")
	product := filepath.Join(root, "repos", "product")
	testutil.WriteParentWithOCIModule(t, product, testutil.OCIParent{Path: "models.atlas.example/shared-edge@v0", Version: "v0.1.0"})
	res, err := GenerateCompositionFromFile(filepath.Join(product, "engmod.yml"))
	if err != nil {
		t.Fatal(err)
	}
	got := escapeDiagnostics(res.Diagnostics)
	if len(got) != 1 || !strings.Contains(got[0].Message, "documents.catalog") || !strings.Contains(got[0].Message, "cannot be checked") {
		t.Fatalf("want one documents.catalog escape that cannot be checked, got %+v", res.Diagnostics)
	}
	if res.Root == nil || len(res.Root.Children) != 0 {
		t.Fatalf("the dependency must not be loaded: %+v", res.Root)
	}
}

// lockedDependencyCatalog writes the shared-edge module at moduleDir with its
// catalog named by a glob in a directory that may be listed but not
// searched, so the confinement cannot stat the match.
func lockedDependencyCatalog(t *testing.T, moduleDir string) {
	t.Helper()
	testutil.WriteOCIModuleFixture(t, moduleDir, testutil.OCIModule{Path: "models.atlas.example/shared-edge@v0", ModelID: "SHARED-EDGE", CapabilityID: "CAP-SHARED-EDGE", RequirementID: "REQ-SHARED-001"})
	manifest := filepath.Join(moduleDir, "engmod.yml")
	data, err := os.ReadFile(manifest)
	if err != nil || !strings.Contains(string(data), "[model/catalog.yml]") {
		t.Fatalf("fixture: no catalog entry (%v):\n%s", err, data)
	}
	testutil.WriteFile(t, manifest, strings.Replace(string(data), "[model/catalog.yml]", "[model/catalo*.yml]", 1))
	locked := filepath.Join(moduleDir, "model")
	if err := os.Chmod(locked, 0o600); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(locked, 0o700) })
	if _, err := os.Stat(filepath.Join(locked, "catalog.yml")); err == nil {
		t.Fatal("fixture: a file of a directory without search permission can be read (running as root?)")
	}
}
