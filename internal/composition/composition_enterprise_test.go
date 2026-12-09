// ENGMODEL-OWNER-UNIT: FU-SYSTEM-COMPOSITION
package composition

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/labeth/engineering-model-go/internal/model"
)

// copyAcmeEnterprise copies the acme enterprise example into a temporary
// workspace, applies the edit to the module repo (none when file is empty)
// and returns the manifest of the delivery module.
func copyAcmeEnterprise(t *testing.T, repo string, edit strategyEdit) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.CopyFS(dir, os.DirFS("examples/acme-enterprise")); err != nil {
		t.Fatal(err)
	}
	if edit.file != "" {
		applyStrategyEdit(t, filepath.Join(dir, "repos", repo, edit.file), edit)
	}
	return filepath.Join(dir, "repos", "delivery", "engmod.yml")
}

// A module that links to the records of an enterprise architecture library
// imports the library and checks its alias:: references against it: a
// business capability the library does not define is
// strategy.reference_unknown, one it defines but does not publish
// strategy.reference_unpublished (once for the trace link and once for the
// step that uses it), and a decision level of the roles library and a stage
// a flow realises resolve like any record.
// Mutation: dropping "enterprise" from the publication facets of validatePublication fails this test.
// TRLC-LINKS: REQ-EMG-306
func TestEnterpriseReferencesResolveAgainstTheLibrary(t *testing.T) {
	cases := []struct {
		name, repo string
		edit       strategyEdit
		want       string
	}{
		{"clean", "", strategyEdit{}, ""},
		{"unknown", "delivery", strategyEdit{"model/trace-links.yml", "to: lib::BCAP-ACME-RELEASE-MANAGEMENT", "to: lib::BCAP-ACME-NONE"}, "strategy.reference_unknown"},
		{"unpublished", "library", strategyEdit{"engmod.yml", "  - BCAP-ACME-RELEASE-MANAGEMENT\n", ""}, "strategy.reference_unpublished,strategy.reference_unpublished"},
		{"unknown decision level", "delivery", strategyEdit{"model/decisions.yml", "level: roles::DRL-ACME-TEAM", "level: roles::DRL-ACME-NONE"}, "strategy.reference_unknown"},
		{"unknown stage realised", "delivery", strategyEdit{"model/process.yml", "realizes: [lib::VS-ACME-DELIVER-CHANGE/RELEASE]", "realizes: [lib::VS-ACME-DELIVER-CHANGE/SHIP]"}, "strategy.reference_unknown"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			res, err := GenerateCompositionFromFile(copyAcmeEnterprise(t, tc.repo, tc.edit))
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
			if got := importsOf(res.Root); !strings.Contains(got, "lib=") || !strings.Contains(got, "roles=") {
				t.Fatalf("imports = %q, want the library and the roles library", got)
			}
		})
	}
}

// The enterprise and governance publication facets expose the records of
// their documents, and a part of a record is visible with its record.
// TRLC-LINKS: REQ-EMG-306
func TestEnterprisePublicationFacets(t *testing.T) {
	b, err := model.LoadBundle(filepath.Join("examples", "acme-enterprise", "repos", "library", "engmod.yml"))
	if err != nil {
		t.Fatal(err)
	}
	assertFacet(t, b, facetWant{0, "VS-ACME-DELIVER-CHANGE", "enterprise"})
	assertFacet(t, b, facetWant{1, "GR-ACME-REVIEWED-CHANGE", "governance"})
	_, _, diags := validatePublication(b, model.ManifestPublication{ID: "bad", Governance: []string{"BCAP-ACME-SOFTWARE-DELIVERY"}})
	if len(diags) != 1 || diags[0].Code != "composition.publication_unowned_id" {
		t.Fatalf("diags = %+v, want composition.publication_unowned_id", diags)
	}
}

// facetWant is an ID publication i exposes and the facet it is under.
type facetWant struct {
	i         int
	id, facet string
}

// assertFacet requires that the publication exposes the ID under the facet.
func assertFacet(t *testing.T, b model.Bundle, want facetWant) {
	t.Helper()
	p := b.Manifest.Publications[want.i]
	visible, facets, diags := validatePublication(b, p)
	if len(diags) != 0 || !visible[want.id] || facets[want.id] != want.facet {
		t.Fatalf("%s: visible %v, facets %v, diags %+v", p.ID, visible, facets, diags)
	}
}
