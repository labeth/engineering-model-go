// ENGMODEL-OWNER-UNIT: FU-ASCIIDOC-GENERATOR
package asciidoc

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/labeth/engineering-model-go/internal/model"
)

// requirementDetail is the section of the requirement in the traceability
// appendix, up to its coverage heading.
func requirementDetail(doc, id string) string {
	section := doc[strings.Index(doc, "==== "+id+"\n"):]
	return section[:strings.Index(section, "===== Requirement-to-Unit-to-Evidence Coverage")]
}

// The section of a requirement shows the kind fields it authors as a labeled
// list after its text; a requirement without them shows none.
// Mutation: dropping KindFields from the requirement section, or the range
// over it in the template, drops the lines.
// TRLC-LINKS: REQ-EMG-278
// ENGMODEL-LINKS: FU-ASCIIDOC-GENERATOR
func TestRequirementSectionsShowTheKindFields(t *testing.T) {
	bundle := model.Bundle{ManifestPath: filepath.Join(t.TempDir(), "engmod.yml"), Manifest: model.ManifestDocument{SchemaVersion: model.CurrentSchemaVersion}, Architecture: model.ArchitectureDocument{
		Model:                model.ModelMeta{ID: "m", Title: "m"},
		AuthoredArchitecture: model.AuthoredArchitecture{FunctionalGroups: []model.FunctionalGroup{{ID: "FG-A", Name: "Group"}}, FunctionalUnits: []model.FunctionalUnit{{ID: "FU-A", Name: "Unit", Group: "FG-A"}}},
	}}
	bundle.Catalog.Catalog.Systems = []model.CatalogEntry{{ID: "SYS-UNIT", Name: "unit", Definition: "The unit."}}
	reqs := model.RequirementsDocument{Requirements: []model.Requirement{
		{ID: "REQ-K", Text: "The unit shall answer.", Kind: "bounded-response", AppliesTo: []string{"FU-A"},
			Deadline: &model.RequirementDeadline{Bound: 1, Unit: "TERM-PERIOD", Clock: "SM-AUDIO.cycles"}, Evidence: []string{"test", "analysis"}},
		{ID: "REQ-PLAIN", Text: "The unit shall log.", AppliesTo: []string{"FU-A"}},
	}}
	res, err := Generate(Inputs{Bundle: schemaV2TestBundle(bundle), Requirements: schemaV2TestRequirements(reqs), Design: schemaV2TestDesign(model.DesignDocument{})}, Options{})
	if err != nil {
		t.Fatalf("generate: %v %+v", err, res.Diagnostics)
	}
	want := " shall answer.\n\nKind:: bounded-response\nDeadline:: within 1 TERM-PERIOD, clock SM-AUDIO.cycles\nEvidence:: test, analysis\n"
	if got := requirementDetail(res.Document, "REQ-K"); !strings.Contains(got, want) {
		t.Fatalf("section of REQ-K:\n%s\nwant it to hold:\n%s", got, want)
	}
	if got := requirementDetail(res.Document, "REQ-PLAIN"); strings.Contains(got, "::") {
		t.Fatalf("section of a requirement without kind fields has a labeled list:\n%s", got)
	}
}
