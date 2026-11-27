// ENGMODEL-OWNER-UNIT: FU-MODEL-CHANGE
package reqdelta

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/labeth/engineering-model-go/internal/validate"
)

// splitRequirementsB is the second requirements file of the split fixture:
// one requirement of FU-AUDIT.
const splitRequirementsB = `
schemaVersion: 3
requirements:
  - id: REQ-TST-010
    text: "When request received event is received, the test system shall store audit record."
    appliesTo: [FU-AUDIT]
`

// writeSplitDeltaFixture writes the delta fixture with a second unit,
// FU-AUDIT, and the requirements split over model/requirements/a.yml (the
// FU-STORE requirements) and b.yml (the FU-AUDIT one), named by a glob.
func writeSplitDeltaFixture(t *testing.T) string {
	t.Helper()
	root := writeRequirementsDeltaFixture(t)
	edits := map[string][2]string{
		"engmod.yml":             {"requirements: [model/requirements.yml]", "requirements: [model/requirements/*.yml]"},
		"model/architecture.yml": {"      group: FG-TEST\n", "      group: FG-TEST\n    - id: FU-AUDIT\n      name: Audit\n      group: FG-TEST\n"},
		"model/catalog.yml":      {"      definition: Stores records.\n", "      definition: Stores records.\n    - id: FU-AUDIT\n      name: audit\n      definition: Keeps the audit trail.\n"},
		"model/behavior.yml":     {"      to: FU-STORE\n", "      to: FU-STORE\n    - type: contains\n      from: FG-TEST\n      to: FU-AUDIT\n"},
	}
	for rel, edit := range edits {
		path := filepath.Join(root, filepath.FromSlash(rel))
		writeFixtureFile(t, path, strings.Replace(readFixture(t, path), edit[0], edit[1], 1))
	}
	writeFixtureFile(t, filepath.Join(root, "model", "requirements", "a.yml"), fixtureRequirements)
	if err := os.Remove(filepath.Join(root, "model", "requirements.yml")); err != nil {
		t.Fatal(err)
	}
	writeFixtureFile(t, filepath.Join(root, "model", "requirements", "b.yml"), splitRequirementsB)
	return root
}

// readFixture reads a fixture file.
func readFixture(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// A delta against split requirements edits each requirement in the file
// that defines it and adds each new one to the file of its owning unit (its
// first appliesTo), writing every changed file: a.yml loses REQ-TST-002 and
// gains REQ-TST-003, b.yml gets the updated REQ-TST-010 and REQ-TST-011.
// Mutation: routing every operation to the first file puts REQ-TST-011 and
// the update of REQ-TST-010 into a.yml.
// TRLC-LINKS: REQ-EMG-215
// ENGMODEL-LINKS: FU-MODEL-CHANGE
func TestApplyRequirementsDeltaWritesTheFileOfEachRequirement(t *testing.T) {
	root := writeSplitDeltaFixture(t)
	result, err := ApplyRequirementsDelta(root, writeDelta(t, root, `
version: 1
requirements:
  add:
    - {id: REQ-TST-003, text: "When request received event is received, the test system shall count audit record.", appliesTo: [FU-STORE]}
    - {id: REQ-TST-011, text: "When request received event is received, the test system shall sign audit record.", appliesTo: [FU-AUDIT]}
  update:
    - {id: REQ-TST-010, text: "When request received event is received, the test system shall store audit record.", notes: Updated., appliesTo: [FU-AUDIT]}
  remove: [REQ-TST-002]
`))
	if err != nil || validate.HasErrors(result.Diagnostics) || len(result.Files) != 2 {
		t.Fatalf("apply: %v %+v %d files", err, result.Diagnostics, len(result.Files))
	}
	requireFileHolds(t, filepath.Join(root, "model", "requirements", "a.yml"), holds{has: []string{"REQ-TST-001", "REQ-TST-003", "# keep this requirement comment"}, lacks: []string{"REQ-TST-002", "REQ-TST-01"}})
	requireFileHolds(t, filepath.Join(root, "model", "requirements", "b.yml"), holds{has: []string{"REQ-TST-010", "Updated.", "REQ-TST-011"}, lacks: []string{"REQ-TST-00"}})
}

// holds are the texts a file must contain and must not contain.
type holds struct{ has, lacks []string }

// requireFileHolds fails unless the file contains every text of want.has
// and none of want.lacks.
func requireFileHolds(t *testing.T, path string, want holds) {
	t.Helper()
	content := readFixture(t, path)
	for i, text := range append(append([]string{}, want.has...), want.lacks...) {
		if strings.Contains(content, text) != (i < len(want.has)) {
			t.Errorf("%s: %q present is %v:\n%s", filepath.Base(path), text, i >= len(want.has), content)
		}
	}
}

// An added requirement goes into the file the delta names in file:, whatever
// its unit; a file that is not one of the requirements files, and a new unit
// of a split document without file:, are refused before anything is written.
// Mutation: ignoring file: puts REQ-TST-012 into a.yml, the file of FU-STORE.
// TRLC-LINKS: REQ-EMG-215
// ENGMODEL-LINKS: FU-MODEL-CHANGE
func TestRequirementsDeltaFileNamesTheFileOfAdditions(t *testing.T) {
	root := writeSplitDeltaFixture(t)
	add := "requirements:\n  add:\n    - {id: REQ-TST-012, text: \"When request received event is received, the test system shall copy audit record.\", appliesTo: [%s]}\n"
	if _, err := ApplyRequirementsDelta(root, writeDelta(t, root, "version: 1\nfile: model/requirements/b.yml\n"+strings.Replace(add, "%s", "FU-STORE", 1))); err != nil {
		t.Fatal(err)
	}
	requireFileHolds(t, filepath.Join(root, "model", "requirements", "b.yml"), holds{has: []string{"REQ-TST-012"}})
	add = strings.Replace(add, "REQ-TST-012", "REQ-TST-013", 1)
	for want, delta := range map[string]string{
		`delta file "model/requirements.yml" is not a file of documents.requirements`: "version: 1\nfile: model/requirements.yml\n" + strings.Replace(add, "%s", "FU-STORE", 1),
		"none defines an entity of FU-NEW: name the file (file: in the delta)":        "version: 1\n" + strings.Replace(add, "%s", "FU-NEW", 1),
	} {
		if _, err := PlanRequirementsDelta(root, writeDelta(t, root, delta)); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("want %q, got %v", want, err)
		}
	}
}
