// ENGMODEL-OWNER-UNIT: FU-CLI-ORCHESTRATION
package exportgate

import (
	"bytes"
	"path/filepath"
	"testing"

	"strings"

	"github.com/labeth/engineering-model-go/internal/composition"
	"github.com/labeth/engineering-model-go/internal/model"
	"github.com/labeth/engineering-model-go/internal/testutil"
)

// The gate refuses a model without lifecycle and prints the fix; it passes a
// complete model and reports a model that does not load as an error.
// TRLC-LINKS: REQ-EMG-125, REQ-EMG-168
// ENGMODEL-LINKS: FU-CLI-ORCHESTRATION, FU-VALIDATION-ENGINE
func TestValidationGate(t *testing.T) {
	var out bytes.Buffer
	_, ok, err := ValidationGate(testutil.NoLifecycleModel(t), &out)
	if err != nil || ok {
		t.Fatalf("model without lifecycle: ok=%v err=%v, want refused", ok, err)
	}
	testutil.AssertRefusesWithFix(t, 1, out.String())

	dir := t.TempDir()
	testutil.WriteV2ModuleFiles(t, dir, testutil.V2Module{Path: "example.com/complete@v0", Version: "v0.1.0", ModelID: "COMPLETE", ManifestExtra: "", Architecture: "  functionalGroups:\n    - id: FG-A\n      name: A\n"})
	out.Reset()
	if _, ok, err := ValidationGate(filepath.Join(dir, "engmod.yml"), &out); err != nil || !ok {
		t.Fatalf("complete model: ok=%v err=%v\n%s", ok, err, out.String())
	}

	if _, _, err := ValidationGate(filepath.Join(dir, "missing.yml"), &out); err == nil {
		t.Fatal("a manifest that does not exist loaded")
	}
}

// The gate validates a model with its composition: an alias::ID reference to
// an entity the dependency publishes resolves (engtrace once refused it as a
// model.broken_reference that engdoc accepted), and one to an unpublished
// entity is still refused.
// Mutation: validating the bundle without the composed dependencies fails this test.
// TRLC-LINKS: REQ-EMG-065, REQ-EMG-125
// ENGMODEL-LINKS: FU-CLI-ORCHESTRATION, FU-VALIDATION-ENGINE, FU-SYSTEM-COMPOSITION
func TestValidationGateResolvesPublishedDependencyReferences(t *testing.T) {
	t.Setenv(model.WorkspaceEnv, "")
	t.Setenv(composition.LockEnv, "")
	root := t.TempDir()
	testutil.WriteInterfaceModule(t, filepath.Join(root, "iface"))
	testutil.WriteFile(t, filepath.Join(root, model.WorkspaceFileName), "schemaVersion: 3\nreplacements:\n  - module: example.com/iface@v0\n    path: ./iface\n")
	parent := filepath.Join(root, "parent")
	writeParent := func(target string) string {
		testutil.WriteV2CompositionParent(t, parent, testutil.V2Parent{Dependencies: `dependencies:
  - alias: iface
    path: example.com/iface@v0
    version: v0.1.0
    publications: [public]
`, Architecture: `  functionalGroups:
    - id: FG-P
      name: P
  functionalUnits:
    - id: FU-P
      name: P unit
      group: FG-P
  composition:
    subsystems:
      - id: SUB-IFACE
        dependency: iface
        publication: public
`})
		testutil.WriteFile(t, filepath.Join(parent, "model", "behavior.yml"), "schemaVersion: 3\nbehavior:\n  relationships:\n    - type: depends_on\n      from: FU-P\n      to: "+target+"\n")
		return filepath.Join(parent, "engmod.yml")
	}

	var out bytes.Buffer
	if _, ok, err := ValidationGate(writeParent("iface::IF-WS"), &out); err != nil || !ok {
		t.Fatalf("published reference: ok=%v err=%v\n%s", ok, err, out.String())
	}
	if strings.Contains(out.String(), "iface::IF-WS") {
		t.Fatalf("published reference reported:\n%s", out.String())
	}

	out.Reset()
	if _, ok, err := ValidationGate(writeParent("iface::IF-GONE"), &out); err != nil || ok {
		t.Fatalf("unpublished reference: ok=%v err=%v, want refused\n%s", ok, err, out.String())
	}
	if !strings.Contains(out.String(), "iface::IF-GONE") {
		t.Fatalf("unpublished reference not reported:\n%s", out.String())
	}
}
