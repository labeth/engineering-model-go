// ENGMODEL-OWNER-UNIT: FU-SYSTEM-COMPOSITION
package composition

import (
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"cuelang.org/go/mod/modregistrytest"
	"github.com/labeth/engineering-model-go/internal/model"
	"github.com/labeth/engineering-model-go/internal/testutil"
	"github.com/labeth/engineering-model-go/internal/validate"
)

// TestCompositionResolvesCUEModule verifies that an exact CUE module version is
// fetched from an OCI registry, materialized in .engmod, and reusable offline.
// TRLC-LINKS: REQ-EMG-047, REQ-EMG-049
// ENGMODEL-LINKS: FU-SYSTEM-COMPOSITION, FU-MODEL-LOADER, REF-CUE-OCI-MODULE-REGISTRY
func TestCompositionResolvesCUEModule(t *testing.T) {
	root := t.TempDir()
	registryRoot := filepath.Join(root, "registry")
	moduleDir := filepath.Join(registryRoot, "models.atlas.example_shared-edge_v0.1.0")
	testutil.WriteOCIModuleFixture(t, moduleDir, testutil.OCIModule{Path: "models.atlas.example/shared-edge@v0", ModelID: "SHARED-EDGE", CapabilityID: "CAP-SHARED-EDGE", RequirementID: "REQ-SHARED-001"})
	registry, err := modregistrytest.New(os.DirFS(registryRoot), "")
	requireEqual(t, err, nil)
	t.Setenv("CUE_REGISTRY", registry.Host()+"+insecure")

	workspace := filepath.Join(root, "workspace")
	testutil.WriteParentWithOCIModule(t, workspace, testutil.OCIParent{Path: "models.atlas.example/shared-edge@v0", Version: "v0.1.0"})
	manifest := filepath.Join(workspace, "engmod.yml")
	res, err := GenerateCompositionFromFile(manifest)
	registry.Close()
	requireEqual(t, err, nil)
	requireOneChild(t, res)

	// The module is cached in .engmod and reusable with the registry closed.
	res, err = GenerateCompositionFromFile(manifest)
	requireEqual(t, err, nil)
	requireOneChild(t, res)
}

// requireOneChild fails the test unless the composition resolved one child
// without errors.
func requireOneChild(t *testing.T, res CompositionResult) {
	t.Helper()
	requireEqual(t, res.Root != nil && len(res.Root.Children) == 1, true)
	assertNoCompositionErrors(t, res.Diagnostics)
}

// TestCompositionUsesWorkspaceModuleReplacement verifies an authored OCI
// coordinate can resolve from a sibling repository during local development.
// TRLC-LINKS: REQ-EMG-048, REQ-EMG-049
// ENGMODEL-LINKS: FU-SYSTEM-COMPOSITION, FU-MODEL-LOADER
func TestCompositionUsesWorkspaceModuleReplacement(t *testing.T) {
	root := t.TempDir()
	moduleDir := filepath.Join(root, "repos", "shared-edge")
	testutil.WriteOCIModuleFixture(t, moduleDir, testutil.OCIModule{Path: "models.atlas.example/shared-edge@v0", ModelID: "SHARED-EDGE", CapabilityID: "CAP-SHARED-EDGE", RequirementID: "REQ-SHARED-001"})
	if err := os.MkdirAll(filepath.Join(moduleDir, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	testutil.WriteFile(t, filepath.Join(root, model.WorkspaceFileName), `schemaVersion: 3
replacements:
  - module: models.atlas.example/shared-edge@v0
    path: ./repos/shared-edge
`)
	product := filepath.Join(root, "repos", "product")
	testutil.WriteParentWithOCIModule(t, product, testutil.OCIParent{Path: "models.atlas.example/shared-edge@v0", Version: "v0.1.0"})
	if err := os.MkdirAll(filepath.Join(product, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}

	res, err := GenerateCompositionFromFile(filepath.Join(product, "engmod.yml"))
	if err != nil {
		t.Fatalf("compose replacement: %v", err)
	}
	if res.Root == nil || len(res.Root.Children) != 1 {
		t.Fatalf("expected replacement child, got %#v", res.Root)
	}
	assertNoCompositionErrors(t, res.Diagnostics)
}

// TestCompositionRejectsModuleIdentityMismatch verifies a workspace replacement
// cannot silently substitute a different published module identity.
// TRLC-LINKS: REQ-EMG-049
// ENGMODEL-LINKS: FU-SYSTEM-COMPOSITION, FU-VALIDATION-ENGINE
func TestCompositionRejectsModuleIdentityMismatch(t *testing.T) {
	root := t.TempDir()
	moduleDir := filepath.Join(root, "repos", "shared-edge")
	testutil.WriteOCIModuleFixture(t, moduleDir, testutil.OCIModule{Path: "models.atlas.example/different@v0", ModelID: "SHARED-EDGE", CapabilityID: "CAP-SHARED-EDGE", RequirementID: "REQ-SHARED-001"})
	testutil.WriteFile(t, filepath.Join(root, model.WorkspaceFileName), `schemaVersion: 3
replacements:
  - module: models.atlas.example/shared-edge@v0
    path: ./repos/shared-edge
`)
	product := filepath.Join(root, "repos", "product")
	testutil.WriteParentWithOCIModule(t, product, testutil.OCIParent{Path: "models.atlas.example/shared-edge@v0", Version: "v0.1.0"})

	res, err := GenerateCompositionFromFile(filepath.Join(product, "engmod.yml"))
	if err != nil {
		t.Fatalf("compose replacement: %v", err)
	}
	assertCompositionDiagnostic(t, res.Diagnostics, "composition.module_identity")
}

// TestCompositionRejectsWorkspaceReplacementEscape verifies local replacements
// cannot cross the workspace boundary.
// TRLC-LINKS: REQ-EMG-049
// ENGMODEL-LINKS: FU-SYSTEM-COMPOSITION, CTRL-MCP-PATH-BOUNDARY
func TestCompositionRejectsWorkspaceReplacementEscape(t *testing.T) {
	root := t.TempDir()
	workspace := filepath.Join(root, "workspace")
	outside := filepath.Join(root, "outside")
	testutil.WriteOCIModuleFixture(t, outside, testutil.OCIModule{Path: "models.atlas.example/shared-edge@v0", ModelID: "SHARED-EDGE", CapabilityID: "CAP-SHARED-EDGE", RequirementID: "REQ-SHARED-001"})
	if err := os.MkdirAll(workspace, 0o755); err != nil {
		t.Fatal(err)
	}
	testutil.WriteFile(t, filepath.Join(workspace, model.WorkspaceFileName), `schemaVersion: 3
replacements:
  - module: models.atlas.example/shared-edge@v0
    path: ../outside
`)
	product := filepath.Join(workspace, "product")
	testutil.WriteParentWithOCIModule(t, product, testutil.OCIParent{Path: "models.atlas.example/shared-edge@v0", Version: "v0.1.0"})

	res, err := GenerateCompositionFromFile(filepath.Join(product, "engmod.yml"))
	if err != nil {
		t.Fatalf("compose replacement: %v", err)
	}
	assertCompositionDiagnostic(t, res.Diagnostics, "composition.workspace_path_escape")
	requireContainsAll(t, escapeMessage(t, res.Diagnostics), strconv.Quote("../outside"), realPath(outside), realPath(workspace), "common parent")
}

// A replacement path through a symlink that leads out of the workspace is an
// escape too (the containment is checked on the resolved path), and the
// message names the path as written, where it resolves to and the workspace
// directory, with the fix: the workspace file belongs in a common parent of
// the checkouts. The rule is deliberate (REQ-EMG-049): a workspace file
// redirects every dependency, so it may only name directories below its own.
// Mutation: a message that drops the resolved path or the workspace
// directory fails this test.
// TRLC-LINKS: REQ-EMG-049
// ENGMODEL-LINKS: FU-SYSTEM-COMPOSITION, CTRL-MCP-PATH-BOUNDARY
func TestCompositionExplainsASymlinkedReplacementEscape(t *testing.T) {
	root := t.TempDir()
	workspace := filepath.Join(root, "workspace")
	outside := filepath.Join(root, "outside")
	testutil.WriteOCIModuleFixture(t, outside, testutil.OCIModule{Path: "models.atlas.example/shared-edge@v0", ModelID: "SHARED-EDGE", CapabilityID: "CAP-SHARED-EDGE", RequirementID: "REQ-SHARED-001"})
	if err := os.MkdirAll(workspace, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(workspace, "shared-edge")); err != nil {
		t.Fatal(err)
	}
	testutil.WriteFile(t, filepath.Join(workspace, model.WorkspaceFileName), `schemaVersion: 3
replacements:
  - module: models.atlas.example/shared-edge@v0
    path: ./shared-edge
`)
	product := filepath.Join(workspace, "product")
	testutil.WriteParentWithOCIModule(t, product, testutil.OCIParent{Path: "models.atlas.example/shared-edge@v0", Version: "v0.1.0"})

	res, err := GenerateCompositionFromFile(filepath.Join(product, "engmod.yml"))
	if err != nil {
		t.Fatalf("compose replacement: %v", err)
	}
	requireContainsAll(t, escapeMessage(t, res.Diagnostics), strconv.Quote("./shared-edge"), realPath(outside), realPath(workspace), "common parent")
}

// escapeMessage is the message of the composition.workspace_path_escape
// diagnostic; it fails the test when there is none.
func escapeMessage(t *testing.T, diagnostics []validate.Diagnostic) string {
	t.Helper()
	i := slices.IndexFunc(diagnostics, func(d validate.Diagnostic) bool { return d.Code == "composition.workspace_path_escape" })
	if i < 0 {
		t.Fatalf("expected composition.workspace_path_escape, got %+v", diagnostics)
	}
	return diagnostics[i].Message
}

// requireContainsAll fails the test unless the message holds every part.
func requireContainsAll(t *testing.T, message string, parts ...string) {
	t.Helper()
	for _, part := range parts {
		if !strings.Contains(message, part) {
			t.Fatalf("message %q does not name %q", message, part)
		}
	}
}

// realPath is a path with its symlinks followed.
func realPath(path string) string {
	resolved, _ := filepath.EvalSymlinks(path)
	return resolved
}

// TestCompositionRejectsNonManifestEntryPoint verifies domain documents cannot
// be used as model entry points.
// TRLC-LINKS: REQ-EMG-049
// ENGMODEL-LINKS: FU-SYSTEM-COMPOSITION, FU-VALIDATION-ENGINE
func TestCompositionRejectsNonManifestEntryPoint(t *testing.T) {
	_, err := GenerateCompositionFromFile(filepath.Join("model", "architecture.yml"))
	if err == nil {
		t.Fatal("expected architecture domain document entry point to be rejected")
	}
}
