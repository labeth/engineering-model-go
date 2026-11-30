// ENGMODEL-OWNER-UNIT: FU-MODEL-LOADER
package model

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"strings"
	"testing"
)

const legacyBehaviorHead = "schemaVersion: 3\nbehavior:\n"

const legacyMachinesBlock = `  machines:
    - id: SM-A
      owner: FU-A
      initial: STATE-A
      states:
        - {id: STATE-A}
        - {id: STATE-B}
      transitions:
        - {id: TR-A, from: STATE-A, to: STATE-B}
`

// A behavior document with a states list, a transitions_to relationship or a
// triggered_by relationship fails to load with the schema error of any field
// or value the schema does not allow, at the file and line of the field: the
// retired vocabulary has no message of its own (REQ-EMG-218).
// Mutation: putting a states list back into #BehaviorModel loads the first
// two cases.
// TRLC-LINKS: REQ-EMG-139, REQ-EMG-218
// ENGMODEL-LINKS: FU-MODEL-LOADER
func TestLoadBundleRejectsRemovedStateVocabularyAsNotAllowed(t *testing.T) {
	cases := map[string]struct {
		behavior string
		want     string
	}{
		"states list":       {legacyBehaviorHead + "  states:\n    - {id: STATE-A, name: A}\n" + legacyMachinesBlock, "behavior.states: field not allowed"},
		"empty states list": {legacyBehaviorHead + "  states: []\n", "behavior.states: field not allowed"},
		"transitions_to":    {legacyBehaviorHead + legacyMachinesBlock + "  relationships:\n    - {type: writes, from: FU-A, to: DO-A}\n    - {type: transitions_to, from: STATE-A, to: STATE-B}\n", "behavior.relationships.1.type"},
		"triggered_by":      {legacyBehaviorHead + legacyMachinesBlock + "  relationships:\n    - {type: triggered_by, from: STATE-A, to: EVT-A}\n", "behavior.relationships.0.type"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := loadMachineFixture(t, c.behavior)
			if err == nil || !strings.Contains(err.Error(), c.want) || !strings.Contains(err.Error(), "model/behavior.yml:") {
				t.Fatalf("want a schema error containing %q at model/behavior.yml:<line>, got %v", c.want, err)
			}
			if strings.Contains(err.Error(), "v0.11.0") {
				t.Fatalf("the retired vocabulary has no message of its own, got %v", err)
			}
		})
	}
}

// A document with machines, guarded_by and the other supported relationship
// kinds loads; so does a document with only a machines block.
// Mutation: rejecting every relationship whose from is a state loads neither.
// TRLC-LINKS: REQ-EMG-139
// ENGMODEL-LINKS: FU-MODEL-LOADER
func TestLoadBundleAcceptsMachinesAndGuardedBy(t *testing.T) {
	behavior := legacyBehaviorHead + legacyMachinesBlock +
		"  relationships:\n    - {type: writes, from: FU-A, to: DO-A}\n    - {type: guarded_by, from: STATE-B, to: CTRL-A}\n"
	bundle, err := loadMachineFixture(t, behavior)
	if err != nil {
		t.Fatal(err)
	}
	if got := bundle.Architecture.AuthoredArchitecture.MachineStates(); len(got) != 2 {
		t.Fatalf("machine states = %+v", got)
	}
	if _, err := loadMachineFixture(t, legacyBehaviorHead+legacyMachinesBlock); err != nil {
		t.Fatal(err)
	}
}

// The schema no longer lists transitions_to and triggered_by as relationship
// kinds, and a document handed to the strict decoder directly (without the
// pre-check) rejects the old fields.
// Mutation: restoring either kind to #SupportedMappingKind fails the first case.
// TRLC-LINKS: REQ-EMG-139
func TestSchemaDoesNotListRemovedStateVocabulary(t *testing.T) {
	dir := writeV2Fixture(t, validManifest)
	path := filepath.Join(dir, "model", "behavior.yml")
	for _, source := range []string{
		legacyBehaviorHead + "  relationships:\n    - {type: transitions_to, from: FU-A, to: FU-A}\n",
		legacyBehaviorHead + "  states:\n    - {id: STATE-A}\n",
	} {
		writeTestFile(t, path, source)
		var document BehaviorDocument
		err := validateCanonicalParts([]DocumentPart{{Path: path, Data: []byte(source)}}, &document)
		if err == nil || !strings.Contains(err.Error(), "CUE schema validation failed") {
			t.Fatalf("the schema must reject %q, got %v", source, err)
		}
	}
}

// LegacyStateVocabulary finds the first removed field, ignores documents it
// cannot parse and documents without the removed vocabulary.
// TRLC-LINKS: REQ-EMG-139
func TestLegacyStateVocabulary(t *testing.T) {
	for source, want := range map[string]string{
		legacyBehaviorHead + "  states: []\n": "behavior.states",
		legacyBehaviorHead + "  relationships:\n    - {type: guarded_by, from: A, to: B}\n    - {type: triggered_by}\n": "behavior.relationships[1].type",
		legacyBehaviorHead + legacyMachinesBlock: "",
		"behavior: [unterminated":                "",
		"":                                       "",
	} {
		if got, _, found := LegacyStateVocabulary([]byte(source)); got != want || found != (want != "") {
			t.Fatalf("LegacyStateVocabulary(%q) = %q, %v; want %q", source, got, found, want)
		}
	}
}

// TRLC-LINKS: REQ-EMG-139
func TestStripLegacyStateVocabularyKeepsTheRestOfTheDocument(t *testing.T) {
	source := []byte(`schemaVersion: 3
behavior:
  states:
  - id: STATE-A
    name: A
  events:
  - id: EVT-X
    name: X
  relationships:
  - type: transitions_to
    from: STATE-A
    to: STATE-A
  - type: triggered_by
    from: STATE-A
    to: EVT-X
  - type: guarded_by
    from: STATE-A
    to: CTRL-Y
`)
	out, err := StripLegacyStateVocabulary(source)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, found := LegacyStateVocabulary(out); found {
		t.Fatalf("legacy vocabulary survived:\n%s", out)
	}
	text := string(out)
	requireFragments(t, text, fragmentExpectation{[]string{"EVT-X", "guarded_by", "CTRL-Y"}, true})
	requireFragments(t, text, fragmentExpectation{[]string{"name: A", "transitions_to", "triggered_by"}, false})
}

// fragmentExpectation lists fragments that must all be present in a text, or
// all absent.
type fragmentExpectation struct {
	fragments []string
	present   bool
}

// requireFragments reports every fragment whose presence in text differs from
// the expectation.
func requireFragments(t *testing.T, text string, want fragmentExpectation) {
	t.Helper()
	for _, fragment := range want.fragments {
		if strings.Contains(text, fragment) != want.present {
			t.Errorf("stripped document has present=%v for %q:\n%s", !want.present, fragment, text)
		}
	}
}

// TRLC-LINKS: REQ-EMG-139
func TestStripLegacyStateVocabularyLeavesMachineDocumentsUntouched(t *testing.T) {
	source := []byte("schemaVersion: 3\nbehavior:\n  machines: []\n")
	out, err := StripLegacyStateVocabulary(source)
	if err != nil || string(out) != string(source) {
		t.Fatalf("got %q, %v", out, err)
	}
}

// The former State alias of MachineState is gone from the model package and
// from the engmodel facade: no compatibility name for the removed free state
// list remains (ADR-EMG-038, ADR-EMG-230; no backwards compatibility, owner
// decision, 2026-11-27).
// Mutation: adding type State = MachineState back to types.go fails it.
// TRLC-LINKS: REQ-EMG-237
// ENGMODEL-LINKS: FU-MODEL-LOADER
func TestNoStateAliasRemains(t *testing.T) {
	for _, path := range []string{"types.go", filepath.Join("..", "..", "model_api.go")} {
		file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(file, func(n ast.Node) bool {
			if spec, ok := n.(*ast.TypeSpec); ok && spec.Name.Name == "State" {
				t.Errorf("%s declares the removed alias State", path)
			}
			return true
		})
	}
}
