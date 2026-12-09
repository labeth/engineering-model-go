// ENGMODEL-OWNER-UNIT: FU-ASCIIDOC-GENERATOR
package datamodel

import (
	"strings"
	"testing"

	"github.com/labeth/engineering-model-go/internal/model"
)

// Every record shape of the canonical schema is classified in kindTable (or
// by its document's family), every reference field names a schema field and
// known kinds, and no table entry is stale. A new kind or field fails here
// with its path.
// TRLC-LINKS: REQ-EMG-292
func TestEveryShapeIsClassified(t *testing.T) {
	if _, err := Build(); err != nil {
		t.Fatalf("the data model tables are out of step with the schema:\n%v", err)
	}
}

// Every kind is in exactly one family and that family has its picture.
// TRLC-LINKS: REQ-EMG-292
func TestEveryKindIsInOneFamily(t *testing.T) {
	m, err := Build()
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, n := range m.Nodes {
		if seen[n.Key] {
			t.Errorf("kind %s is drawn twice", n.Key)
		}
		seen[n.Key] = true
		if familyTitle(n.Family) == n.Family {
			t.Errorf("kind %s is in unknown family %q", n.Key, n.Family)
		}
	}
}

// Every requirement kind the model defines has a node in the formal picture
// that says how it is modeled.
// TRLC-LINKS: REQ-EMG-292
func TestEveryRequirementKindIsDescribed(t *testing.T) {
	m, err := Build()
	if err != nil {
		t.Fatal(err)
	}
	for _, kind := range model.RequirementKinds {
		n, ok := m.Node(requirementKindKey(kind))
		if !ok || n.Note == "" {
			t.Errorf("requirement kind %q has no described node in the behavior/formal picture", kind)
		}
	}
}

// The schema's id patterns decide which prefixes are required: the state
// machine prefix is, the requirement prefix is a convention.
// TRLC-LINKS: REQ-EMG-292
func TestEnforcedPrefixesComeFromTheSchema(t *testing.T) {
	m, err := Build()
	if err != nil {
		t.Fatal(err)
	}
	if n, ok := m.Node(kSM); !ok || !n.Enforced || n.Prefix != "SM" {
		t.Errorf("state machine node = %+v, want the enforced prefix SM", n)
	}
	if n, ok := m.Node(kREQ); !ok || n.Enforced {
		t.Errorf("requirement node = %+v, want a conventional prefix", n)
	}
}

// The generated README blocks and docs/data-model.md are current. When this
// fails, regenerate them with the update command.
// TRLC-LINKS: REQ-EMG-292
func TestReadmeDataModelIsCurrent(t *testing.T) {
	stale, err := Stale("../..")
	if err != nil {
		t.Fatal(err)
	}
	if len(stale) > 0 {
		t.Fatalf("%s out of date with the CUE schema; run %s", strings.Join(stale, ", "), UpdateCommand)
	}
}

// SpliceReadme replaces only the text between the markers and refuses a
// README without them or with markers of an unknown block.
// TRLC-LINKS: REQ-EMG-292
func TestSpliceReadme(t *testing.T) {
	readme := "intro\n" + beginMarker("a") + "\nold\n" + endMarker("a") + "\noutro\n"
	got, err := SpliceReadme(readme, []Block{{Name: "a", Content: "new\n"}})
	if err != nil {
		t.Fatal(err)
	}
	if want := "intro\n" + beginMarker("a") + "\nnew\n" + endMarker("a") + "\noutro\n"; got != want {
		t.Errorf("splice = %q, want %q", got, want)
	}
	if _, err := SpliceReadme("intro\n", []Block{{Name: "a"}}); err == nil {
		t.Error("a README without markers was accepted")
	}
	if _, err := SpliceReadme(readme, nil); err == nil {
		t.Error("a README with markers of an unknown block was accepted")
	}
}

// docs/data-model.md carries the schema comment of every kind and every
// documented field, so a rule written in the CUE schema is on the page.
// TRLC-LINKS: REQ-EMG-292
func TestReferencePrintsSchemaComments(t *testing.T) {
	m, err := Build()
	if err != nil {
		t.Fatal(err)
	}
	page := m.Reference()
	for _, n := range m.Nodes {
		for _, line := range missingLines(page, append(fieldDocRows(n), n.Doc)) {
			t.Errorf("%s: the reference lacks the schema comment %q", n.Key, line)
		}
	}
}

// missingLines returns the lines that page does not contain.
func missingLines(page string, lines []string) []string {
	var out []string
	for _, line := range lines {
		if !strings.Contains(page, line) {
			out = append(out, line)
		}
	}
	return out
}
