// ENGMODEL-OWNER-UNIT: FU-SYSTEM-COMPOSITION
package composition

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/labeth/engineering-model-go/internal/model"
)

// strategyEdit replaces old with new in a file of the strategy module.
type strategyEdit struct{ file, old, new string }

// copyAtlasStrategy copies the atlas industries example into a temporary
// workspace, applies the edit to the strategy module (none when file is
// empty) and returns its manifest.
func copyAtlasStrategy(t *testing.T, edit strategyEdit) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.CopyFS(dir, os.DirFS("examples/atlas-industries")); err != nil {
		t.Fatal(err)
	}
	module := filepath.Join(dir, "repos", "company-strategy")
	if edit.file != "" {
		applyStrategyEdit(t, filepath.Join(module, edit.file), edit)
	}
	return filepath.Join(module, "engmod.yml")
}

// applyStrategyEdit rewrites a file with the edit.
func applyStrategyEdit(t *testing.T, path string, edit strategyEdit) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil || !strings.Contains(string(data), edit.old) {
		t.Fatalf("%s: %v, or %q not found", path, err, edit.old)
	}
	if err := os.WriteFile(path, []byte(strings.Replace(string(data), edit.old, edit.new, 1)), 0o644); err != nil {
		t.Fatal(err)
	}
}

// A module of kind strategy imports every dependency it declares and checks
// its alias:: references against them: one a dependency does not define is
// strategy.reference_unknown, one it defines but does not publish
// strategy.reference_unpublished.
// Mutation: not appending strategyReferenceDiagnostics in resolveSystem fails this test.
// TRLC-LINKS: REQ-EMG-295
func TestStrategyReferencesResolveAgainstImports(t *testing.T) {
	cases := []struct {
		name string
		edit strategyEdit
		want string
	}{
		{"clean", strategyEdit{}, ""},
		{"unknown", strategyEdit{"model/strategy.yml", "capability: orion::CAP-ORION-MISSION", "capability: orion::CAP-ORION-NONE"}, "strategy.reference_unknown"},
		{"unpublished", strategyEdit{"model/strategy.yml", "about: [orion::CAP-ORION-MISSION]", "about: [aegis::ADR-AEG-001]"}, "strategy.reference_unpublished"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			res, err := GenerateCompositionFromFile(copyAtlasStrategy(t, tc.edit))
			if err != nil {
				t.Fatal(err)
			}
			var codes []string
			for _, d := range res.Diagnostics {
				codes = append(codes, d.Code)
			}
			if got := strings.Join(codes, ","); got != tc.want {
				t.Fatalf("codes = %q, want %q", got, tc.want)
			}
			if got := importsOf(res.Root); got != "portfolio=public aegis=public orion=public" {
				t.Fatalf("imports = %q", got)
			}
		})
	}
}

// The strategy publication facet exposes the records of the strategy
// documents and refuses an ID they do not own.
// TRLC-LINKS: REQ-EMG-295
func TestStrategyPublicationFacet(t *testing.T) {
	b, err := model.LoadBundle(copyAtlasStrategy(t, strategyEdit{}))
	if err != nil {
		t.Fatal(err)
	}
	visible, facets, diags := validatePublication(b, b.Manifest.Publications[0])
	if len(diags) != 0 || !visible["GOAL-ATLAS-TRUSTED-EDGE"] || facets["INI-ATLAS-EDGE-TRUST"] != "strategy" {
		t.Fatalf("visible %v, facets %v, diags %+v", visible, facets, diags)
	}
	_, _, diags = validatePublication(b, model.ManifestPublication{ID: "bad", Strategy: []string{"REQ-NONE"}})
	if len(diags) != 1 || diags[0].Code != "composition.publication_unowned_id" {
		t.Fatalf("diags = %+v, want composition.publication_unowned_id", diags)
	}
}
