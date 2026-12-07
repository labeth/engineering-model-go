// ENGMODEL-OWNER-UNIT: FU-CLI-ORCHESTRATION
package generate

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/labeth/engineering-model-go/internal/testutil"
	"github.com/labeth/engineering-model-go/internal/validate"
)

// engview renders a view of a model composed as engdoc does: a relationship
// to a published element of a dependency (encoder::FU-ENCODER) is no
// broken reference.
// Mutation: rendering the bundle without its dependencies' published
// entities fails this test.
// TRLC-LINKS: REQ-EMG-001, REQ-EMG-065, REQ-EMG-066
// ENGMODEL-LINKS: FU-CLI-ORCHESTRATION, FU-VIEW-PROJECTION, FU-SYSTEM-COMPOSITION
func TestGenerateFromFileComposesTheDependencies(t *testing.T) {
	manifest := testutil.ComposedModel(t, "  - type: interacts_with\n    from: ACT-SYSTEM-OWNER\n    to: encoder::FU-ENCODER\n")
	views := "schemaVersion: 3\nviews:\n  - id: VIEW-SIMULATION\n    kind: architecture-intent\n    roots: [FG-SIMULATION]\n    audience: engineering\n    abstraction: system-and-software\n"
	if err := os.WriteFile(filepath.Join(filepath.Dir(manifest), "model", "views.yml"), []byte(views), 0o644); err != nil {
		t.Fatal(err)
	}
	res, err := GenerateFromFile(manifest, "VIEW-SIMULATION")
	if err != nil {
		t.Fatalf("generate: %v\n%+v", err, res.Diagnostics)
	}
	if validate.HasErrors(res.Diagnostics) {
		t.Fatalf("unexpected errors: %+v", res.Diagnostics)
	}
}
