// ENGMODEL-OWNER-UNIT: FU-PROCESS-EXPORTER
package process

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	gemaraproj "github.com/gemaraproj/go-gemara"
	"github.com/gemaraproj/go-gemara/fetcher"

	"github.com/labeth/engineering-model-go/internal/model"
	"github.com/labeth/engineering-model-go/internal/validate"
)

// baseFlow is a flow of two steps with a mapping.
func baseFlow() model.ProcessFlow {
	return model.ProcessFlow{ID: "PROC-A", Version: "2.1.0", Owner: "ROLE-A", Title: "A", Steps: []model.ProcessStep{
		{ID: "S1", Kind: "action", Title: "One", Outputs: []string{"ATY-A"},
			Standards: []model.StandardMapping{{Clause: "std::1.1", Relation: "contributes"}}},
		{ID: "S2", Kind: "checkpoint", Title: "Two", RAPID: &model.StepRAPID{D: []string{"ROLE-A"}}},
	}}
}

// The bump a change requires: wording is a patch, a compatible addition a
// minor change, and a changed, added, removed or reordered step, criterion,
// RAPID, branch, removed output or removed mapping a major change.
// Mutation: treating a reordered step list as unchanged fails the reorder case.
// TRLC-LINKS: REQ-EMG-271
func TestDiffFlowRequiredBump(t *testing.T) {
	cases := []struct {
		name   string
		want   Bump
		mutate func(f *model.ProcessFlow)
	}{
		{"unchanged", BumpNone, func(f *model.ProcessFlow) {}},
		{"wording", BumpPatch, func(f *model.ProcessFlow) { f.Steps[0].Title = "One, reworded" }},
		{"mapping note", BumpPatch, func(f *model.ProcessFlow) { f.Steps[0].Standards[0].Note = "why" }},
		{"new mapping", BumpMinor, func(f *model.ProcessFlow) {
			f.Steps[1].Standards = []model.StandardMapping{{Clause: "std::1.2", Relation: "satisfies"}}
		}},
		{"mapping evidence", BumpMinor, func(f *model.ProcessFlow) { f.Steps[0].Standards[0].Evidence = []string{"ATY-A"} }},
		{"new output", BumpMinor, func(f *model.ProcessFlow) { f.Steps[0].Outputs = append(f.Steps[0].Outputs, "ATY-B") }},
		{"removed output", BumpMajor, func(f *model.ProcessFlow) { f.Steps[0].Outputs = nil }},
		{"removed mapping", BumpMajor, func(f *model.ProcessFlow) { f.Steps[0].Standards = nil }},
		{"mapping relation", BumpMajor, func(f *model.ProcessFlow) { f.Steps[0].Standards[0].Relation = "satisfies" }},
		{"RAPID", BumpMajor, func(f *model.ProcessFlow) { f.Steps[1].RAPID.D = []string{"ROLE-B"} }},
		{"criterion", BumpMajor, func(f *model.ProcessFlow) {
			f.Steps[1].Exit = []model.StepCriterion{{ID: "X1", Text: "Holds", Check: model.CriterionCheck{Kind: "ci"}}}
		}},
		{"reorder", BumpMajor, func(f *model.ProcessFlow) { f.Steps[0], f.Steps[1] = f.Steps[1], f.Steps[0] }},
		{"new step", BumpMajor, func(f *model.ProcessFlow) { f.Steps = append(f.Steps, model.ProcessStep{ID: "S3", Kind: "action"}) }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			current := baseFlow()
			tc.mutate(&current)
			if got := DiffFlow(baseFlow(), current); got.Required != tc.want {
				t.Fatalf("required %s, want %s (%v)", got.Required, tc.want, got.Reasons)
			}
		})
	}
}

// The check fails a flow whose version bump is smaller than its changes
// require and passes one whose bump covers them.
// TRLC-LINKS: REQ-EMG-271
func TestCheckFlowVersions(t *testing.T) {
	cases := []struct {
		version string
		want    int
	}{{"2.1.0", 1}, {"2.2.0", 1}, {"3.0.0", 0}, {"1.0.0", 1}}
	for _, tc := range cases {
		var previous, current model.Bundle
		previous.Process.Process.Flows = []model.ProcessFlow{baseFlow()}
		changed := baseFlow()
		changed.Version = tc.version
		changed.Steps = changed.Steps[:1]
		current.Process.Process.Flows = []model.ProcessFlow{changed}
		if got := diagnosticSummary(CheckFlowVersions(previous, current)); got != versionWant[tc.want] {
			t.Fatalf("%s: %s", tc.version, got)
		}
	}
}

// versionWant is the summary of no and of one version finding.
var versionWant = []string{"", "process.flow_version_unbumped@process.flows[0].version"}

// diagnosticSummary is code@path of each diagnostic.
func diagnosticSummary(diags []validate.Diagnostic) string {
	var out []string
	for _, d := range diags {
		out = append(out, d.Code+"@"+d.Path)
	}
	return strings.Join(out, " ")
}

// Each mapped standard is one Gemara mapping document that the SDK loads:
// satisfies is implements, a confirmed mapping has High confidence and a
// proposed one Low.
// TRLC-LINKS: REQ-EMG-272
func TestGemaraMappingDocumentsLoadThroughSDK(t *testing.T) {
	docs, err := GemaraMappingDocuments(exampleProjection(t), GemaraOptions{Version: "1.0.0", Date: "2026-12-01T00:00:00Z"})
	if err != nil || len(docs) != 2 || docs[0].Name != "process-mapping-std-exq" {
		t.Fatalf("documents %d, err %v", len(docs), err)
	}
	for _, d := range docs {
		loadThroughSDK(t, d)
	}
	reqs := docs[0].Document.Mappings[gemaraIndex(t, docs[0], delivery+"::PROC-CHANGE/REQS")]
	if got := fmt.Sprintln(reqs.Relationship, reqs.Targets[0].EntryId, reqs.Targets[0].ConfidenceLevel); got != "implements 8.3.3 High\n" {
		t.Fatalf("mapping of REQS %s: %+v", got, reqs)
	}
}

// loadThroughSDK writes a document and loads it with the go-gemara SDK.
func loadThroughSDK(t *testing.T, d GemaraDocument) {
	t.Helper()
	path := filepath.Join(t.TempDir(), d.Name+".yaml")
	if err := os.WriteFile(path, []byte(d.YAML), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := gemaraproj.Load[gemaraproj.MappingDocument](context.Background(), &fetcher.File{}, path); err != nil {
		t.Fatalf("SDK load %s: %v", d.Name, err)
	}
}

// gemaraIndex is the index of the mapping of a source.
func gemaraIndex(t *testing.T, d GemaraDocument, source string) int {
	t.Helper()
	for i, m := range d.Document.Mappings {
		if m.Source == source {
			return i
		}
	}
	t.Fatalf("no mapping of %s", source)
	return -1
}

// A step group added, removed or changed, and a step that moves to another
// group, are MINOR changes of a flow: a flow that makes them needs a minor
// version bump (ADR-EMG-305).
// Mutation: dropping the step group comparison of compareStep fails the moved step case.
// TRLC-LINKS: REQ-EMG-314
func TestDiffFlowStepGroupsAreMinor(t *testing.T) {
	grouped := func(f *model.ProcessFlow) {
		f.StepGroups = []model.StepGroup{{ID: "BUILD", Title: "Build"}, {ID: "REVIEW", Title: "Review"}}
		f.Steps[0].Group, f.Steps[1].Group = "BUILD", "REVIEW"
	}
	cases := map[string]func(f *model.ProcessFlow){
		"group added": func(f *model.ProcessFlow) {
			f.StepGroups = append(f.StepGroups, model.StepGroup{ID: "SHIP", Title: "Ship"})
		},
		"group removed": func(f *model.ProcessFlow) { f.StepGroups = f.StepGroups[:1]; f.Steps[1].Group = "BUILD" },
		"group when":    func(f *model.ProcessFlow) { f.StepGroups[1].When = "a change is ready" },
		"step moved":    func(f *model.ProcessFlow) { f.Steps[1].Group = "BUILD" },
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			previous, current := baseFlow(), baseFlow()
			grouped(&previous)
			grouped(&current)
			mutate(&current)
			if got := DiffFlow(previous, current).Required; got != BumpMinor {
				t.Fatalf("required = %s, want minor", got)
			}
		})
	}
}
