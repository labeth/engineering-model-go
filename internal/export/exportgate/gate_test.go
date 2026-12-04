// ENGMODEL-OWNER-UNIT: FU-CLI-ORCHESTRATION
package exportgate

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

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

// The gate validates a model as engdoc does, composed: a relationship to a
// published element of a dependency (encoder::FU-ENCODER) passes, and one to
// an element the dependency does not publish is reported once, as
// composition.unpublished_reference, not also as model.broken_reference.
// Mutation: validating the bundle without its dependencies' published
// entities, or without dropping the echoes of an unpublished reference, fails
// this test.
// TRLC-LINKS: REQ-EMG-065, REQ-EMG-066, REQ-EMG-168
// ENGMODEL-LINKS: FU-CLI-ORCHESTRATION, FU-SYSTEM-COMPOSITION
func TestValidationGateComposesTheDependencies(t *testing.T) {
	var out bytes.Buffer
	published := testutil.ComposedModel(t, "  - type: interacts_with\n    from: ACT-SYSTEM-OWNER\n    to: encoder::FU-ENCODER\n")
	if _, ok, err := ValidationGate(published, &out); err != nil || !ok {
		t.Fatalf("a reference to a published dependency element: ok=%v err=%v\n%s", ok, err, out.String())
	}

	out.Reset()
	unpublished := testutil.ComposedModel(t, "  - type: interacts_with\n    from: ACT-SYSTEM-OWNER\n    to: encoder::FU-NOT-PUBLISHED\n")
	if _, ok, err := ValidationGate(unpublished, &out); err != nil || ok {
		t.Fatalf("a reference to an unpublished dependency element: ok=%v err=%v, want refused", ok, err)
	}
	text := out.String()
	if strings.Count(text, "encoder::FU-NOT-PUBLISHED") != 1 || !strings.Contains(text, "composition.unpublished_reference") {
		t.Fatalf("want the unpublished reference reported once, as composition.unpublished_reference:\n%s", text)
	}
}
