// ENGMODEL-OWNER-UNIT: FU-MODEL-LOADER
package model

import (
	"path/filepath"
	"strings"
	"testing"
)

// A schema error inside a list item with an id names the item by its id and
// path, and the field: a required field the record does not write at the
// file and line of the record, a field that is not allowed at its own line.
// The CUE details stay below the summary.
// Mutation: dropping the summary, or naming the list index without the id,
// fails this test.
// TRLC-LINKS: REQ-EMG-046
func TestSchemaErrorNamesTheRecordAndTheField(t *testing.T) {
	cases := []struct{ name, standards, want string }{
		{"missing field", "  - {id: STD-A, title: A, edition: '1', clauses: []}\n  - id: STD-B\n    edition: '1'\n    clauses: []\n",
			"model/process.yml:5:5: process.standards[1] (STD-B): required field title is missing; add it to the record"},
		{"unknown field", "  - id: STD-A\n    title: A\n    edition: '1'\n    colour: red\n    clauses: []\n",
			"model/process.yml:7:5: process.standards[0] (STD-A): field colour is not allowed; remove it or check its spelling"},
		{"wrong type", "  - id: STD-A\n    title: A\n    edition: '1'\n    clauses: []\n  - id: STD-B\n    title: B\n    edition: '1'\n    clauses:\n    - {id: '4.4', title: Process approach}\n    - {id: '4.5', title: Next, previous: [x]}\n",
			"model/process.yml:13:42: process.standards[1].clauses[1] (4.5): field previous: conflicting values"},
		{"nested record", "  - id: STD-A\n    title: A\n    edition: '1'\n    clauses:\n    - {id: '4.4', titel: Process approach}\n",
			"process.standards[0].clauses[0] (4.4): field titel is not allowed"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			manifest := processFixture{"process", "  process: [model/process.yml]\n", "action", "A0"}.write(t)
			writeTestFile(t, filepath.Join(filepath.Dir(manifest), "model/process.yml"), "schemaVersion: 3\nprocess:\n  standards:\n"+tc.standards)
			_, err := LoadBundle(manifest)
			if err == nil || !strings.Contains(err.Error(), tc.want) || !strings.Contains(err.Error(), "#ProcessDocument.process.standards") {
				t.Fatalf("error %v, want a summary with %q above the CUE details", err, tc.want)
			}
		})
	}
}

// An error outside a record with an id adds no summary line.
// TRLC-LINKS: REQ-EMG-046
func TestSchemaErrorOutsideARecordHasNoSummary(t *testing.T) {
	manifest := processFixture{"process", "  process: [model/process.yml]\n", "action", "A0"}.write(t)
	writeTestFile(t, filepath.Join(filepath.Dir(manifest), "model/process.yml"), "schemaVersion: 3\nprocess:\n  colour: red\n")
	_, err := LoadBundle(manifest)
	if err == nil || strings.Contains(err.Error(), "is not allowed;") {
		t.Fatalf("error %v, want the CUE error only", err)
	}
}

// A value that none of the branches of a disjunction allows makes one
// summary line, with the value the model writes, at its line, not one line
// per branch.
// Mutation: a line per error of the field fails this test.
// TRLC-LINKS: REQ-EMG-046
func TestSchemaErrorOfADisjunctionIsOneLine(t *testing.T) {
	_, err := LoadBundle(processFixture{"process", "  process: [model/process.yml]\n", "banana", "A0"}.write(t))
	want := `field kind: the value "banana" is none of the values the schema allows`
	if err == nil || strings.Count(err.Error(), want) != 1 || strings.Contains(err.Error(), "): field kind: conflicting values") {
		t.Fatalf("error %v, want one summary line %q", err, want)
	}
}
