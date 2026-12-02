// ENGMODEL-OWNER-UNIT: FU-VALIDATION-ENGINE
package validate

import (
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/labeth/engineering-model-go/internal/model"
)

// baseProcessBundle is a process module without findings: two roles, a
// tool, an artifact type, two standards that share clause 1.2, a flow with
// an A2 action and a checkpoint, and a method binding.
func baseProcessBundle() model.Bundle {
	b := model.Bundle{Manifest: model.ManifestDocument{
		Module:       model.ModuleIdentity{Kind: model.ModuleKindProcess},
		Dependencies: []model.ManifestDependency{{Alias: "roles"}},
	}}
	b.Process.Process = model.ProcessModel{
		Roles: []model.ProcessRole{{ID: "ROLE-DEV", Kind: "person"}, {ID: "ROLE-BOT", Kind: "agent"}},
		Tools: []model.ProcessTool{{ID: "TOOL-GIT"}},
		ArtifactTypes: []model.ArtifactType{{ID: "ATY-PR", Owner: "TOOL-GIT",
			OpenIn: []model.ArtifactLink{{Tool: "TOOL-GIT", URL: "{repoUrl}/pull/{number}"}}}},
		Standards: []model.Standard{
			{ID: "STD-A", Edition: "1", Clauses: []model.StandardClause{{ID: "1.1"}, {ID: "1.2"}}},
			{ID: "STD-B", Edition: "2", Clauses: []model.StandardClause{{ID: "1.2"}}},
		},
		Flows: []model.ProcessFlow{{ID: "PROC-A", Version: "1.0.0", Owner: "ROLE-DEV", Steps: []model.ProcessStep{
			{ID: "S1", Kind: "action", Outputs: []string{"ATY-PR"}, Next: []string{"S2"},
				Performer: &model.StepPerformer{Role: "ROLE-BOT", Kind: "agent", Level: "A2", AcceptedBy: "ROLE-DEV"},
				Standards: []model.StandardMapping{{Clause: "STD-A/1.1", Relation: "satisfies", Evidence: []string{"ATY-PR"}}}},
			{ID: "S2", Kind: "checkpoint", RAPID: &model.StepRAPID{D: []string{"ROLE-DEV"}, R: []string{"roles::ROLE-ANY"}}},
		}}},
	}
	b.Method.Method.Bindings = []model.MethodBinding{{ID: "MB-A", Step: "PROC-A/S1", Coverage: "handled"}}
	return b
}

// processCodes runs the local pass and returns the sorted codes.
func processCodes(b model.Bundle) []string {
	var out []string
	for _, d := range ProcessDiagnostics(b) {
		out = append(out, d.Code)
	}
	sort.Strings(out)
	return out
}

// step returns a pointer to step i of the first flow.
func step(b *model.Bundle, i int) *model.ProcessStep {
	return &b.Process.Process.Flows[0].Steps[i]
}

// processRuleCases are the local rules, each a mutation of the base bundle
// and the one code it must produce.
var processRuleCases = []struct {
	name   string
	code   string
	mutate func(b *model.Bundle)
}{
	{"unknown role", "process.role_unknown", func(b *model.Bundle) { b.Process.Process.Flows[0].Owner = "ROLE-NONE" }},
	{"undeclared alias", "process.dependency_undeclared", func(b *model.Bundle) { b.Process.Process.Flows[0].Owner = "other::ROLE-X" }},
	{"no decider", "process.decider_missing", func(b *model.Bundle) { step(b, 1).RAPID = nil }},
	{"two deciders", "process.decider_multiple", func(b *model.Bundle) { step(b, 1).RAPID.D = []string{"ROLE-DEV", "roles::ROLE-ANY"} }},
	{"agent decides", "process.rapid_not_person", func(b *model.Bundle) { step(b, 1).RAPID.D = []string{"ROLE-BOT"} }},
	{"agent agrees", "process.rapid_not_person", func(b *model.Bundle) { step(b, 1).RAPID.A = []string{"ROLE-BOT"} }},
	{"A2 without acceptedBy", "process.accepted_by_missing", func(b *model.Bundle) { step(b, 0).Performer.AcceptedBy = "" }},
	{"A3 without reverse", "process.reverse_missing", func(b *model.Bundle) { step(b, 0).Performer.Level = "A3" }},
	{"unknown next", "process.step_unknown", func(b *model.Bundle) { step(b, 0).Next = []string{"S9"} }},
	{"unknown branch", "process.step_unknown", func(b *model.Bundle) {
		step(b, 1).Branches = []model.StepBranch{{Label: "no", Next: "PROC-A/S9"}}
	}},
	{"unknown subflow", "process.flow_unknown", func(b *model.Bundle) { step(b, 1).Kind, step(b, 1).Target = "subflow", "PROC-NONE" }},
	{"unknown hand-off step", "process.step_unknown", func(b *model.Bundle) { step(b, 0).Kind, step(b, 0).Target = "handoff", "PROC-A/S9" }},
	{"subflow without target", "process.target_missing", func(b *model.Bundle) { step(b, 0).Kind = "subflow" }},
	{"unknown clause", "process.clause_unknown", func(b *model.Bundle) { step(b, 0).Standards[0].Clause = "STD-A/9.9" }},
	{"ambiguous clause", "process.clause_ambiguous", func(b *model.Bundle) { step(b, 0).Standards[0].Clause = "1.2" }},
	{"unknown standard", "process.standard_unknown", func(b *model.Bundle) { step(b, 0).Standards[0].Clause = "STD-C/1.1" }},
	{"artifact type without owner", "process.artifact_type_unowned", func(b *model.Bundle) { b.Process.Process.ArtifactTypes[0].Owner = "" }},
	{"artifact type without link", "process.artifact_type_unlinkable", func(b *model.Bundle) { b.Process.Process.ArtifactTypes[0].OpenIn = nil }},
	{"unknown artifact type", "process.artifact_type_unknown", func(b *model.Bundle) { step(b, 0).Outputs = []string{"ATY-NONE"} }},
	{"unknown tool", "process.tool_unknown", func(b *model.Bundle) { b.Process.Process.ArtifactTypes[0].Owner = "TOOL-NONE" }},
	{"unknown phase", "process.phase_unknown", func(b *model.Bundle) { b.Process.Process.Flows[0].Phases = []string{"PH-NONE"} }},
	{"not applicable without reason", "process.not_applicable_unreasoned", func(b *model.Bundle) {
		b.Process.Process.Applicability = []model.StandardApplicability{{Standard: "STD-A", NotApplicable: []model.ClauseNotApplicable{{Clauses: []string{"1.2"}, Owner: "ROLE-DEV"}}}}
	}},
	{"not applicable unknown clause", "process.clause_unknown", func(b *model.Bundle) {
		b.Process.Process.Applicability = []model.StandardApplicability{{Standard: "STD-A", External: []model.ClauseExternal{{Clauses: []string{"7.7"}, Flow: "PROC-A"}}}}
	}},
	{"confirmed by an agent", "process.mapping_confirmed_by_agent", func(b *model.Bundle) {
		confirm(step(b, 0), model.MappingConfirmation{By: "ROLE-BOT", On: "2026-12-01", FlowVersion: "1.0.0", Edition: "1"})
	}},
	{"confirmation incomplete", "process.mapping_confirmation_incomplete", func(b *model.Bundle) {
		confirm(step(b, 0), model.MappingConfirmation{By: "ROLE-DEV", On: "2026-12-01"})
	}},
	{"confirmed without a record", "process.mapping_confirmation_incomplete", func(b *model.Bundle) {
		step(b, 0).Standards[0].Status = model.MappingConfirmed
	}},
	{"confirmed for another major version", "process.mapping_confirmation_stale", func(b *model.Bundle) {
		confirm(step(b, 0), model.MappingConfirmation{By: "ROLE-DEV", On: "2026-12-01", FlowVersion: "0.9.0", Edition: "1"})
	}},
	{"confirmed for another edition", "process.mapping_confirmation_stale", func(b *model.Bundle) {
		confirm(step(b, 0), model.MappingConfirmation{By: "ROLE-DEV", On: "2026-12-01", FlowVersion: "1.2.0", Edition: "0"})
	}},
	{"satisfies without evidence", "process.mapping_without_evidence", func(b *model.Bundle) { step(b, 0).Standards[0].Evidence = nil }},
	{"duplicate role", "process.duplicate_id", func(b *model.Bundle) {
		b.Process.Process.Roles = append(b.Process.Process.Roles, model.ProcessRole{ID: "ROLE-DEV", Kind: "person"})
	}},
	{"duplicate step", "process.duplicate_id", func(b *model.Bundle) { step(b, 1).ID = "S1"; step(b, 0).Next = nil }},
	{"binding of an unknown step", "method.step_unknown", func(b *model.Bundle) { b.Method.Method.Bindings[0].Step = "PROC-A/S9" }},
}

// confirm marks the first mapping of a step confirmed with the record.
func confirm(s *model.ProcessStep, r model.MappingConfirmation) {
	s.Standards[0].Status = model.MappingConfirmed
	s.Standards[0].Confirmed = &r
}

// The base process module has no finding, and each mutation of it yields
// exactly the code of its rule, with a remedy: the local rules of design
// 6.6 (roles, RAPID, automation levels, successors and targets, clauses and
// standards, artifact types, applicability, mapping confirmations, evidence,
// duplicate IDs and method steps).
// Mutation: dropping checkDecider from checkStepShape fails the no decider case.
// TRLC-LINKS: REQ-EMG-265, REQ-EMG-266, REQ-EMG-267
func TestProcessLocalRules(t *testing.T) {
	if codes := processCodes(baseProcessBundle()); len(codes) != 0 {
		t.Fatalf("base bundle has findings %v", codes)
	}
	for _, tc := range processRuleCases {
		t.Run(tc.name, func(t *testing.T) {
			b := baseProcessBundle()
			tc.mutate(&b)
			diags := ProcessDiagnostics(b)
			if len(diags) != 1 || diags[0].Code != tc.code || diags[0].Remedy == "" {
				t.Fatalf("want one %s with a remedy, got %+v", tc.code, diags)
			}
		})
	}
}

// A satisfies mapping without evidence is a warning, every other process
// finding an error.
// TRLC-LINKS: REQ-EMG-266
func TestProcessSeverities(t *testing.T) {
	if processSeverity("process.mapping_without_evidence") != SeverityWarning || processSeverity("process.role_unknown") != SeverityError {
		t.Fatal("severities of the process codes changed")
	}
}

// importedRoles is a dependency that defines a person, an agent and an
// unpublished person.
func importedRoles() map[string]ProcessImport {
	var dep model.Bundle
	dep.Process.Process.Roles = []model.ProcessRole{{ID: "ROLE-ANY", Kind: "person"}, {ID: "ROLE-AGENT", Kind: "agent"}, {ID: "ROLE-HIDDEN", Kind: "person"}}
	published := map[string]bool{"ROLE-ANY": true, "ROLE-AGENT": true}
	return map[string]ProcessImport{"roles": {Index: model.NewProcessIndex(dep), Visible: func(id string) bool { return published[id] }}}
}

// The composed pass decides only the references to dependencies: an
// imported role that is not published, does not exist or is an agent in
// rapid.D; a local finding is left to the local pass.
// Mutation: making resolve treat a local reference as in scope of the composed pass fails the local case.
// TRLC-LINKS: REQ-EMG-268
func TestProcessImportRules(t *testing.T) {
	cases := []struct {
		name, decider, want string
	}{
		{"published person", "roles::ROLE-ANY", ""},
		{"unpublished", "roles::ROLE-HIDDEN", "process.reference_unpublished"},
		{"unknown", "roles::ROLE-NONE", "process.role_unknown"},
		{"imported agent decides", "roles::ROLE-AGENT", "process.rapid_not_person"},
		{"local agent is the local pass's", "ROLE-BOT", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			b := baseProcessBundle()
			step(&b, 1).RAPID.D = []string{tc.decider}
			var codes []string
			for _, d := range ProcessImportDiagnostics(b, importedRoles()) {
				codes = append(codes, d.Code)
			}
			if got := strings.Join(codes, ","); got != tc.want {
				t.Fatalf("codes %q, want %q", got, tc.want)
			}
		})
	}
}

// A module without process or method documents gets no process finding.
// TRLC-LINKS: REQ-EMG-263
func TestProcessRulesNeedProcessDocuments(t *testing.T) {
	if diags := ProcessDiagnostics(model.Bundle{}); diags != nil {
		t.Fatalf("diagnostics %+v", diags)
	}
}

// The four modules of the process family example load and validate without
// a finding of the process rules or of the module itself.
// TRLC-LINKS: REQ-EMG-263
func TestProcessFamilyExampleValidates(t *testing.T) {
	for _, repo := range []string{"roles", "standards", "delivery", "company"} {
		b, err := model.LoadBundle(filepath.Join("..", "..", "examples", "process-family", "repos", repo, "engmod.yml"))
		if err != nil {
			t.Fatal(err)
		}
		if diags := Bundle(b); len(diags) != 0 {
			t.Errorf("%s: %+v", repo, diags)
		}
	}
}
