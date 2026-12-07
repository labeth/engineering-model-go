// ENGMODEL-OWNER-UNIT: FU-MODEL-LOADER
package model

import (
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// kindRequirementYAML is a requirement with every kind field.
const kindRequirementYAML = `  - id: REQ-K
    text: When an audio block arrives, the system shall deliver the processed block.
    kind: bounded-response
    forEach: TERM-BLOCK
    deadline: {bound: 1, unit: TERM-PERIOD, clock: SM-AUDIO.cycles}
    until: EVT-DONE
    after: EVT-START
    evidence: [test, analysis]
    appliesTo: [FU-A]
`

// loadWithRequirement loads the fixture with the requirement appended to its
// requirements document.
func loadWithRequirement(t *testing.T, requirement string) (Bundle, error) {
	t.Helper()
	dir := writeV2Fixture(t, validManifest)
	path := filepath.Join(dir, "model", "requirements.yml")
	writeTestFile(t, path, readTestFile(t, path)+requirement)
	return LoadBundle(filepath.Join(dir, "engmod.yml"))
}

// A requirement loads with its kind fields; a requirement without them is a
// reaction.
// Mutation: dropping the deadline field of Requirement, or a kind from the
// CUE schema, fails the load or loses the value.
// TRLC-LINKS: REQ-EMG-275
func TestRequirementLoadsItsKindFields(t *testing.T) {
	bundle, err := loadWithRequirement(t, kindRequirementYAML)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	reqs := bundle.Requirements.Requirements
	got := reqs[len(reqs)-1]
	want := Requirement{ID: "REQ-K", Text: "When an audio block arrives, the system shall deliver the processed block.",
		Kind: "bounded-response", ForEach: "TERM-BLOCK", Deadline: &RequirementDeadline{Bound: 1, Unit: "TERM-PERIOD", Clock: "SM-AUDIO.cycles"},
		Until: "EVT-DONE", After: "EVT-START", Evidence: []string{"test", "analysis"}, AppliesTo: []string{"FU-A"}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("requirement = %+v (deadline %+v), want %+v", got, got.Deadline, want)
	}
	if kind := RequirementKindOf(reqs[0]); kind != "reaction" {
		t.Fatalf("kind of a requirement without kind = %q, want reaction", kind)
	}
}

// An evidence value that is not test, translation-validation or analysis
// fails the load and names the value; an unknown kind loads, since
// requirement.kind_unknown reports it.
// Mutation: widening the evidence enum of requirements.cue to any string
// lets proof load.
// TRLC-LINKS: REQ-EMG-275
func TestRequirementEvidenceIsAClosedList(t *testing.T) {
	_, err := loadWithRequirement(t, strings.Replace(kindRequirementYAML, "[test, analysis]", "[proof]", 1))
	if err == nil || !strings.Contains(err.Error(), "evidence") {
		t.Fatalf("evidence proof: load error %v, want one naming evidence", err)
	}
	if _, err := loadWithRequirement(t, strings.Replace(kindRequirementYAML, "kind: bounded-response", "kind: temporal", 1)); err != nil {
		t.Fatalf("kind temporal: load error %v, want none", err)
	}
}

// kindMachines are two machines that both declare busy.
var kindMachines = []Machine{
	{ID: "SM-AUDIO", Variables: []MachineVariable{{Name: "cycles", Type: "Integer"}, {Name: "busy", Type: "Boolean"}}},
	{ID: "SM-UPDATE", Variables: []MachineVariable{{Name: "busy", Type: "Boolean"}}},
}

// ResolveMachineVariable resolves MACHINE-ID.variable and the bare name of a
// variable one machine declares.
// Mutation: dropping the qualified form resolves SM-UPDATE.busy to nothing.
// TRLC-LINKS: REQ-EMG-275
func TestResolveMachineVariable(t *testing.T) {
	for ref, want := range map[string]string{"SM-AUDIO.cycles": "SM-AUDIO/cycles", "cycles": "SM-AUDIO/cycles", "SM-UPDATE.busy": "SM-UPDATE/busy"} {
		got, err := ResolveMachineVariable(kindMachines, ref)
		if err != nil || got.Machine+"/"+got.Variable.Name != want {
			t.Errorf("%s resolves to %+v, %v; want %s", ref, got, err, want)
		}
	}
}

// ResolveMachineVariable says why a reference does not resolve: a bare name
// two machines declare, an unknown variable or machine.
// Mutation: resolving a bare name to the first machine that has it accepts
// an ambiguous name.
// TRLC-LINKS: REQ-EMG-275
func TestResolveMachineVariableRefusesUnresolvedReferences(t *testing.T) {
	for ref, want := range map[string]string{"busy": "2 machines declare", "SM-AUDIO.ticks": "declares no variable", "SM-NONE.cycles": "no machine SM-NONE", "ticks": "no machine declares"} {
		if _, err := ResolveMachineVariable(kindMachines, ref); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: error %v, want one containing %q", ref, err, want)
		}
	}
}

// A deadline renders as within bound unit, clock clock.
// TRLC-LINKS: REQ-EMG-278
func TestRequirementDeadlineString(t *testing.T) {
	if got := (RequirementDeadline{Bound: 1, Unit: "TERM-PERIOD", Clock: "SM-AUDIO.cycles"}).String(); got != "within 1 TERM-PERIOD, clock SM-AUDIO.cycles" {
		t.Fatalf("deadline = %q", got)
	}
}
