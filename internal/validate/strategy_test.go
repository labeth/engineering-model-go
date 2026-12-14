// ENGMODEL-OWNER-UNIT: FU-VALIDATION-ENGINE
package validate

import (
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/labeth/engineering-model-go/internal/model"
)

// strategyBundle loads the fictional company strategy module of the atlas
// industries example: every strategy document, no finding but one claimed
// trace link.
func strategyBundle(t *testing.T) model.Bundle {
	t.Helper()
	b, err := model.LoadBundle(filepath.Join("..", "..", "examples", "atlas-industries", "repos", "company-strategy", "engmod.yml"))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// strategyCodes runs the local pass and returns the sorted codes.
func strategyCodes(b model.Bundle) []string {
	var out []string
	for _, d := range StrategyDiagnostics(b) {
		out = append(out, d.Code)
	}
	sort.Strings(out)
	return out
}

// The example has one finding: its claimed trace link, a warning.
// TRLC-LINKS: REQ-EMG-294, REQ-EMG-297
func TestStrategyExampleIsClean(t *testing.T) {
	b := strategyBundle(t)
	diags := StrategyDiagnostics(b)
	if len(diags) != 1 || diags[0].Code != "strategy.link_claimed_only" || diags[0].Severity != SeverityWarning {
		t.Fatalf("diagnostics = %+v, want the one claimed link", diags)
	}
	for _, d := range Bundle(b) {
		if d.Severity == SeverityError {
			t.Errorf("validate.Bundle error: %s", d.Line())
		}
	}
}

// strategyRuleCases are the local rules, each a mutation of the example and
// the code it adds.
var strategyRuleCases = []struct {
	name   string
	code   string
	mutate func(b *model.Bundle)
}{
	{"duplicate ID", "strategy.duplicate_id", func(b *model.Bundle) {
		b.Measures.Measures[1].ID = b.Measures.Measures[0].ID
	}},
	{"wrong prefix", "strategy.reference_unknown", func(b *model.Bundle) { b.Needs.Needs[0].HeldBy = "GOAL-ATLAS-TRUSTED-EDGE" }},
	{"unknown record", "strategy.reference_unknown", func(b *model.Bundle) { b.Strategy.Strategies[0].Policy = "GPOL-ATLAS-NONE" }},
	{"unknown horizon bucket", "strategy.reference_unknown", func(b *model.Bundle) { b.Roadmap.Initiatives[0].Horizon = "LATER" }},
	{"unknown decision", "strategy.reference_unknown", func(b *model.Bundle) { b.Strategy.Strategies[0].Decision = "DEC-NONE" }},
	{"unknown provenance source", "strategy.reference_unknown", func(b *model.Bundle) {
		b.Strategy.Goals[0].Provenance = &model.Provenance{CreatedBy: "agent", Sources: []string{"EVD-ATLAS-NONE"}}
	}},
	{"unknown skill of a capacity plan", "strategy.reference_unknown", func(b *model.Bundle) {
		b.Capacity.Plans[0].Hours = map[string]float64{"SKILL-ATLAS-NONE": 10}
	}},
	{"undeclared alias", "strategy.dependency_undeclared", func(b *model.Bundle) {
		b.Strategy.Objectives[0].Targets[0].Capability = "nowhere::CAP-X"
	}},
	{"delivers from a need", "strategy.link_type_mismatch", func(b *model.Bundle) {
		b.TraceLinks.TraceLinks[0].From = "SN-ATLAS-REMOTE-UPDATE"
	}},
	{"link pinned to another version", "strategy.link_version_mismatch", func(b *model.Bundle) {
		b.TraceLinks.TraceLinks[0].Pinned = &model.ReqLinkPin{Version: "v0.0.9"}
	}},
	{"link to a dependency without a pin", "strategy.link_version_mismatch", func(b *model.Bundle) {
		b.TraceLinks.TraceLinks[0].Pinned = nil
	}},
	{"accepted link without reviewer", "strategy.link_review_unrecorded", func(b *model.Bundle) {
		b.TraceLinks.TraceLinks[0].ReviewedBy = ""
	}},
	{"accepted link reviewed by no actor", "strategy.link_review_unrecorded", func(b *model.Bundle) {
		b.TraceLinks.TraceLinks[0].ReviewedBy = "someone"
	}},
	{"accepted link without review date", "strategy.link_review_unrecorded", func(b *model.Bundle) {
		b.TraceLinks.TraceLinks[0].ReviewedOn = ""
	}},
	{"claimed link", "strategy.link_claimed_only", func(b *model.Bundle) { b.TraceLinks.TraceLinks[0].Status = "claimed" }},
	{"goal statement without a verb", "statement.verb_first", func(b *model.Bundle) {
		b.Strategy.Goals[0].Statement = "The trusted edge for every customer."
	}},
	{"initiative title as a gerund", "statement.verb_first", func(b *model.Bundle) {
		b.Roadmap.Initiatives[0].Title = "Signing updates for both products"
	}},
	{"goal drives an objective", "coherence.means_end", func(b *model.Bundle) {
		b.Strategy.Goals[0].Drives = []model.Drive{{To: "OBJ-ATLAS-FIELD-UPDATES"}}
	}},
	{"objective repeats its goal", "coherence.means_end", func(b *model.Bundle) {
		b.Strategy.Objectives[0].Statement = b.Strategy.Goals[0].Statement
	}},
}

// Each local rule fires on its mutation of the example, with the severity
// of its code and a remedy.
// Mutation: dropping the horizon case of localProblem fails "unknown horizon bucket".
// TRLC-LINKS: REQ-EMG-294, REQ-EMG-297, REQ-EMG-298
func TestStrategyRules(t *testing.T) {
	for _, tc := range strategyRuleCases {
		t.Run(tc.name, func(t *testing.T) {
			b := strategyBundle(t)
			tc.mutate(&b)
			hit, ok := findingOf(StrategyDiagnostics(b), tc.code, "LNK-ATLAS-002")
			if !ok {
				t.Fatalf("codes = %v, want %s", strategyCodes(b), tc.code)
			}
			if hit.Severity != strategySeverity(tc.code) || hit.Remedy == "" || hit.Path == "" {
				t.Fatalf("finding %+v: want severity %s, a remedy and a path", hit, strategySeverity(tc.code))
			}
		})
	}
}

// findingOf returns the first finding of the code whose message does not
// name skip (the claimed link the example already has).
func findingOf(diags []Diagnostic, code, skip string) (Diagnostic, bool) {
	for _, d := range diags {
		if d.Code == code && !strings.Contains(d.Message, skip) {
			return d, true
		}
	}
	return Diagnostic{}, false
}

// The heuristic and the means-end codes are warnings; the reference and
// link codes errors.
// TRLC-LINKS: REQ-EMG-297, REQ-EMG-298
func TestStrategySeverities(t *testing.T) {
	for code := range strategyRemedies {
		want := SeverityError
		if code == "strategy.link_claimed_only" || code == "statement.verb_first" || code == "coherence.means_end" {
			want = SeverityWarning
		}
		if got := strategySeverity(code); got != want {
			t.Errorf("%s: %s, want %s", code, got, want)
		}
	}
}

// Every strategy rule code has a row in RuleDocs and a remedy, so the
// generated reference lists it with its severity and remedy.
// TRLC-LINKS: REQ-EMG-292, REQ-EMG-294
func TestEveryStrategyCodeIsDescribed(t *testing.T) {
	described := map[string]string{}
	for _, d := range RuleDocs() {
		described[d.Code] = d.Severity
	}
	for code := range strategyRemedies {
		if severity, ok := described[code]; !ok || severity == "" {
			t.Errorf("%s has no RuleDocs row with its severity", code)
		}
		if StrategyRemedy(code) == "" {
			t.Errorf("%s has no remedy", code)
		}
	}
}

// VerbFirst accepts an imperative and refuses a determiner, a number, a
// gerund, a past form and a plural noun.
// TRLC-LINKS: REQ-EMG-298
func TestVerbFirst(t *testing.T) {
	cases := map[string]bool{
		"Ship signed updates": true, "Focus on the edge": true, "Access the device remotely": true, "Make it so.": true,
		"The edge": false, "Our goal": false, "3 products": false, "Signing updates": false,
		"Delivered updates": false, "Updates for all": false, "": false,
	}
	for statement, want := range cases {
		if got := VerbFirst(statement); got != want {
			t.Errorf("VerbFirst(%q) = %v, want %v", statement, got, want)
		}
	}
}

// A record of a system document with a prefix the registry gives to a
// strategy document, or reserves, is model.prefix_reserved; the rule is
// enforced since v0.19 (a warning in v0.17, enforce-new in v0.18), so it has
// no rollout row.
// Mutation: skipping the reserved entries in prefixFinding fails the POL- case.
// TRLC-LINKS: REQ-EMG-296
func TestPrefixReserved(t *testing.T) {
	for id, want := range map[string]bool{"OBJ-CUSTOMER-001": true, "POL-ACCESS": true, "TEC-RADAR": true, "REQ-A-001": false, "LNK-001": false} {
		if got := prefixFindingCodes("reqLinks", id); got != want {
			t.Errorf("%s in reqLinks: finding %v, want %v", id, got, want)
		}
	}
	if prefixFindingCodes("strategy", "GOAL-A") {
		t.Error("a goal in the strategy document is a finding")
	}
	if r, ok := rolloutIndex(nil)["model.prefix_reserved"]; ok {
		t.Errorf("model.prefix_reserved rollout = %+v, want enforced (no row)", r)
	}
	if d, _ := prefixFinding("requirements", "TEC-X"); !strings.Contains(d.Message, "reserved") {
		t.Error("the message of a reserved prefix says it is reserved")
	}
}

// prefixFindingCodes reports whether a document that defines id has one
// model.prefix_reserved finding.
func prefixFindingCodes(document, id string) bool {
	var b model.Bundle
	b.Sources = model.DocumentSources{document: {IDs: map[string]model.Position{id: {}}}}
	diags := prefixDiagnostics(b)
	return len(diags) == 1 && diags[0].Code == "model.prefix_reserved"
}

// The composed pass reports a reference to a dependency that does not
// define the ID, or does not publish it, and nothing it cannot decide.
// TRLC-LINKS: REQ-EMG-295
func TestStrategyImportDiagnostics(t *testing.T) {
	b := strategyBundle(t)
	known := map[string]bool{"CAP-ATLAS-PORTFOLIO": true, "CAP-AEGIS-MISSION": true, "CAP-ORION-MISSION": true, "ACT-PORT-EXECUTIVE": true}
	visible := map[string]bool{"CAP-ATLAS-PORTFOLIO": true, "CAP-AEGIS-MISSION": true, "ACT-PORT-EXECUTIVE": true}
	imp := StrategyImport{Known: func(id string) bool { return known[id] }, Visible: func(id string) bool { return visible[id] }}
	imports := map[string]StrategyImport{"portfolio": imp, "aegis": imp, "orion": imp}
	codes := map[string]int{}
	for _, d := range StrategyImportDiagnostics(b, imports) {
		codes[d.Code]++
	}
	if codes["strategy.reference_unpublished"] != 2 || len(codes) != 1 {
		t.Fatalf("codes = %v, want the two references to the unpublished orion capability", codes)
	}
	delete(known, "CAP-AEGIS-MISSION")
	codes = map[string]int{}
	for _, d := range StrategyImportDiagnostics(b, imports) {
		codes[d.Code]++
	}
	if codes["strategy.reference_unknown"] != 3 {
		t.Fatalf("codes = %v, want the three references to the unknown aegis capability", codes)
	}
}
