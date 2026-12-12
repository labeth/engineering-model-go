// ENGMODEL-OWNER-UNIT: FU-SYSTEM-COMPOSITION
package composition

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"cuelang.org/go/mod/modregistrytest"
	"github.com/labeth/engineering-model-go/internal/model"
	"github.com/labeth/engineering-model-go/internal/testutil"
)

// oneItemList is a documents entry written as a list of one path.
var oneItemList = regexp.MustCompile(`(?m)^(  (?:catalog|requirements|architecture|behavior|assurance|compliance|views|decisions)): \[(model/[^,\]]+)\]$`)

// writeReleasedManifest rewrites the engmod.yml of the module at dir in the
// form released before documents were lists: one path per kind.
func writeReleasedManifest(t *testing.T, dir string) {
	t.Helper()
	path := filepath.Join(dir, "engmod.yml")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	released := oneItemList.ReplaceAllString(string(data), "$1: $2")
	if released == string(data) || !strings.Contains(released, "\n  catalog: model/catalog.yml\n") {
		t.Fatalf("fixture: no documents list to rewrite:\n%s", data)
	}
	testutil.WriteFile(t, path, released)
}

// A published dependency is immutable: a module released before documents
// were lists (one path per kind) still composes from the OCI registry and
// from the module cache, while the project's own manifest in that form is
// refused with the fix. The one-path entry of a dependency is confined to
// its module like a list (TestPublishedOnePathDocumentIsConfined).
// Mutation: loading a dependency with LoadCanonicalBundle fails the
// composition with composition.load_failed.
// TRLC-LINKS: REQ-EMG-243
// ENGMODEL-LINKS: FU-SYSTEM-COMPOSITION, FU-MODEL-LOADER, REF-CUE-OCI-MODULE-REGISTRY
func TestPublishedDependencyWithOnePathDocumentsComposes(t *testing.T) {
	t.Setenv(model.WorkspaceEnv, "")
	t.Setenv(LockEnv, "")
	root := t.TempDir()
	// An empty workspace file of its own keeps the module cache in root: a
	// workspace file above the temporary directory would give the test a
	// shared cache, whose entry may not be the released form.
	testutil.WriteFile(t, filepath.Join(root, model.WorkspaceFileName), "schemaVersion: 3\n")
	registryRoot := filepath.Join(root, "registry")
	moduleDir := filepath.Join(registryRoot, "models.atlas.example_shared-edge_v0.1.0")
	testutil.WriteOCIModuleFixture(t, moduleDir, testutil.OCIModule{Path: "models.atlas.example/shared-edge@v0", ModelID: "SHARED-EDGE", CapabilityID: "CAP-SHARED-EDGE", RequirementID: "REQ-SHARED-001"})
	writeReleasedManifest(t, moduleDir)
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
	res, err = GenerateCompositionFromFile(manifest)
	requireEqual(t, err, nil)
	requireOneChild(t, res)

	writeReleasedManifest(t, workspace)
	if _, err := model.LoadBundle(manifest); err == nil || !strings.Contains(err.Error(), "fix: write catalog: [model/catalog.yml]") {
		t.Fatalf("the project's own one-path manifest must be refused with the fix: %v", err)
	}
}

// The one-path documents entry of a dependency is confined to its module
// like a list entry: a catalog symlinked outside it is one escape, and no
// diagnostic carries the outside content.
// Mutation: not reading the manifest through DocumentListManifest in
// dependencyPathEscapes reports no escape.
// TRLC-LINKS: REQ-EMG-243, REQ-EMG-049
// ENGMODEL-LINKS: FU-SYSTEM-COMPOSITION, CTRL-MCP-PATH-BOUNDARY, DEP-LOCAL-WORKSPACE
func TestPublishedOnePathDocumentIsConfined(t *testing.T) {
	t.Setenv(model.WorkspaceEnv, "")
	t.Setenv(LockEnv, "")
	root := t.TempDir()
	outside := filepath.Join(t.TempDir(), "secret.yml")
	testutil.WriteFile(t, outside, "schemaVersion: 3\ncatalog:\n  "+confinementSecret+": leaked\n")
	moduleDir := filepath.Join(root, "repos", "shared-edge")
	testutil.WriteOCIModuleFixture(t, moduleDir, testutil.OCIModule{Path: "models.atlas.example/shared-edge@v0", ModelID: "SHARED-EDGE", CapabilityID: "CAP-SHARED-EDGE", RequirementID: "REQ-SHARED-001"})
	writeReleasedManifest(t, moduleDir)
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
	if got := escapeDiagnostics(res.Diagnostics); len(got) != 1 || !strings.Contains(got[0].Message, "documents.catalog") || !strings.Contains(got[0].Message, "resolves outside the dependency module") {
		t.Fatalf("want one documents.catalog escape of the one-path entry, got %+v", res.Diagnostics)
	}
}

// A dependency that a workspace replacement provides is a local checkout,
// not a published version: its manifest is read strictly like the project's
// own, so one that names one path per document fails the composition with
// the fix, while the same module from the registry composes
// (TestPublishedDependencyWithOnePathDocumentsComposes).
// Mutation: loading a replaced dependency with LoadPublishedCanonicalBundle
// composes it and fails this test.
// TRLC-LINKS: REQ-EMG-248
// ENGMODEL-LINKS: FU-SYSTEM-COMPOSITION, FU-MODEL-LOADER, DEP-LOCAL-WORKSPACE
func TestWorkspaceReplacementIsLoadedStrictly(t *testing.T) {
	t.Setenv(model.WorkspaceEnv, "")
	t.Setenv(LockEnv, "")
	root := t.TempDir()
	moduleDir := filepath.Join(root, "repos", "shared-edge")
	testutil.WriteOCIModuleFixture(t, moduleDir, testutil.OCIModule{Path: "models.atlas.example/shared-edge@v0", ModelID: "SHARED-EDGE", CapabilityID: "CAP-SHARED-EDGE", RequirementID: "REQ-SHARED-001"})
	testutil.WriteFile(t, filepath.Join(root, model.WorkspaceFileName), "schemaVersion: 3\nreplacements:\n  - module: models.atlas.example/shared-edge@v0\n    path: ./repos/shared-edge\n")
	product := filepath.Join(root, "repos", "product")
	testutil.WriteParentWithOCIModule(t, product, testutil.OCIParent{Path: "models.atlas.example/shared-edge@v0", Version: "v0.1.0"})
	res, err := GenerateCompositionFromFile(filepath.Join(product, "engmod.yml"))
	requireEqual(t, err, nil)
	requireOneChild(t, res)

	writeReleasedManifest(t, moduleDir)
	res, err = GenerateCompositionFromFile(filepath.Join(product, "engmod.yml"))
	requireEqual(t, err, nil)
	var failed []string
	for _, d := range res.Diagnostics {
		if d.Code == "composition.load_failed" && strings.Contains(d.Message, "fix: write catalog: [model/catalog.yml]") {
			failed = append(failed, d.Message)
		}
	}
	if len(failed) != 1 || (res.Root != nil && len(res.Root.Children) != 0) {
		t.Fatalf("a replaced one-path manifest must fail the load with the fix: %+v", res.Diagnostics)
	}
}
