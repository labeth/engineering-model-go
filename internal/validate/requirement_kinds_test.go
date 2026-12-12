// ENGMODEL-OWNER-UNIT: FU-VALIDATION-ENGINE
package validate

import (
	"reflect"
	"slices"
	"sort"
	"strings"
	"testing"

	"github.com/labeth/engineering-model-go/internal/model"
)

// kindTestBundle is a model at the tier with the catalog terms TERM-BLOCK
// and TERM-PERIOD, the catalog event EVT-DONE, the behavior events of
// behaviorTestBundle, the machine SM-AUDIO with the Integer variable cycles
// and the Boolean variable busy, and the requirements.
func kindTestBundle(tier string, reqs ...model.Requirement) model.Bundle {
	b := tierBundle(tier)
	b.Catalog.Catalog.DataTerms = []model.CatalogEntry{{ID: "TERM-BLOCK", Name: "block"}, {ID: "TERM-PERIOD", Name: "sample period"}}
	b.Catalog.Catalog.Events = []model.CatalogEntry{{ID: "EVT-DONE", Name: "done"}}
	audio := model.Machine{ID: "SM-AUDIO", Variables: []model.MachineVariable{{Name: "cycles", Type: "Integer", Initial: 0}, {Name: "busy", Type: "Boolean", Initial: false}}}
	b.Architecture.AuthoredArchitecture.Machines = append(b.Architecture.AuthoredArchitecture.Machines, audio)
	b.Requirements.Requirements = reqs
	return b
}

// brokenKindRequirements break each requirement kind rule once (the
// deadline three times), in the order of kindFindings.
func brokenKindRequirements() []model.Requirement {
	return []model.Requirement{
		{ID: "REQ-UNKNOWN", Text: "x", Kind: "temporal"},
		{ID: "REQ-BOUNDED", Text: "x", Kind: "bounded-response"},
		{ID: "REQ-DEADLINE", Text: "x", Kind: "bounded-response", Deadline: &model.RequirementDeadline{Bound: 0, Unit: "TERM-NONE", Clock: "SM-AUDIO.busy"}},
		{ID: "REQ-UNTIL", Text: "x", Until: "EVT-NONE"},
		{ID: "REQ-FOREACH", Text: "x", ForEach: "TERM-NONE"},
		{ID: "REQ-RELATIONAL", Text: "x", Kind: "relational"},
		{ID: "REQ-HINT", Text: "The acme system shall never publish pong."},
	}
}

// kindFindings are the code and path of each finding of brokenKindRequirements.
var kindFindings = []string{
	"requirement.kind_unknown requirements[0].kind",
	"requirement.deadline_missing requirements[1]",
	"requirement.deadline_invalid requirements[2].deadline.bound",
	"requirement.deadline_invalid requirements[2].deadline.unit",
	"requirement.deadline_invalid requirements[2].deadline.clock",
	"requirement.order_unresolved requirements[3].until",
	"requirement.foreach_unresolved requirements[4].forEach",
	"requirement.relational_evidence_missing requirements[5]",
	"requirement.kind_mismatch_hint requirements[6].text",
}

// kindCodes are the codes of the requirement kind rules.
var kindCodes = map[string]bool{
	"requirement.kind_unknown": true, "requirement.deadline_missing": true, "requirement.deadline_invalid": true,
	"requirement.order_unresolved": true, "requirement.foreach_unresolved": true,
	"requirement.relational_evidence_missing": true, "requirement.kind_mismatch_hint": true,
}

// findingsOf renders each diagnostic as "code path", sorted.
func findingsOf(diags []Diagnostic) []string {
	out := make([]string, 0, len(diags))
	for _, d := range diags {
		out = append(out, d.Code+" "+d.Path)
	}
	sort.Strings(out)
	return out
}

// Each requirement kind rule reports the requirement or field that breaks
// it, as a warning, and only that one: a valid bounded response, a reaction
// that says never with kind reaction, a relational requirement with evidence
// and the alias::ID references are not reported.
// Mutation: dropping a check of kindChecker.check, or the Integer type check
// of the clock, drops its line.
// TRLC-LINKS: REQ-EMG-276
func TestRequirementKindRulesReportEachBrokenField(t *testing.T) {
	valid := []model.Requirement{
		{ID: "REQ-OK", Text: "x", Kind: "bounded-response", ForEach: "TERM-BLOCK", Until: "EVT-DONE", After: "EVT-START",
			Deadline: &model.RequirementDeadline{Bound: 1, Unit: "TERM-PERIOD", Clock: "cycles"}},
		{ID: "REQ-REACTION", Text: "The acme system shall never publish pong.", Kind: "reaction"},
		{ID: "REQ-REL-OK", Text: "x", Kind: "relational", Evidence: []string{"test"}},
		{ID: "REQ-IMPORTED", Text: "x", ForEach: "dep::TERM-X", Until: "dep::EVT-X", Kind: "liveness"},
	}
	diags := requirementKindDiagnostics(kindTestBundle("", append(brokenKindRequirements(), valid...)...))
	want := append([]string(nil), kindFindings...)
	sort.Strings(want)
	if got := findingsOf(diags); !reflect.DeepEqual(got, want) {
		t.Fatalf("findings\n%v\nwant\n%v", got, want)
	}
	for _, d := range diags {
		if d.Severity != SeverityWarning {
			t.Errorf("%s is %s, want warning", d.Code, d.Severity)
		}
	}
}

// Validation runs the kind rules: Bundle reports them.
// Mutation: dropping requirementKindDiagnostics from appendPackageDiagnostics
// fails this test.
// TRLC-LINKS: REQ-EMG-276
func TestBundleReportsTheRequirementKindRules(t *testing.T) {
	diags := Bundle(kindTestBundle("", brokenKindRequirements()...))
	var kinds []Diagnostic
	for _, d := range diags {
		if kindCodes[d.Code] {
			kinds = append(kinds, d)
		}
	}
	want := append([]string(nil), kindFindings...)
	sort.Strings(want)
	if got := findingsOf(kinds); !reflect.DeepEqual(got, want) {
		t.Fatalf("Bundle findings\n%v\nwant\n%v", got, want)
	}
}

// The kind rules have the tier row W W W E E: an error at product and
// operational. The kind_mismatch_hint is a text heuristic and stays a
// warning at every tier.
// Mutation: a row with E at mvp, or W at product, or an E for the hint fails
// this test.
// TRLC-LINKS: REQ-EMG-276
func TestRequirementKindRulesHaveTheProductRow(t *testing.T) {
	rows := map[string][5]string{}
	for _, r := range TierPolicy() {
		rows[r.Code] = r.Severities
	}
	for code := range kindCodes {
		want := "warning,warning,warning,error,error"
		if code == "requirement.kind_mismatch_hint" {
			want = "warning,warning,warning,warning,warning"
		}
		row := rows[code]
		if got := strings.Join(row[:], ","); got != want {
			t.Errorf("tier row of %s = %s, want %s", code, got, want)
		}
	}
}

// A deadline bound counts clock ticks: a fraction is invalid, as the Quint
// generator needs a whole number from 1.
// Mutation: accepting any bound above 0 fails this test.
// TRLC-LINKS: REQ-EMG-276
func TestRequirementKindDeadlineBoundIsAWholeNumber(t *testing.T) {
	for _, bound := range []float64{0.5, 1.5, -1} {
		b := kindTestBundle("mvp", model.Requirement{ID: "REQ-FRACTION", Text: "x", Kind: "bounded-response",
			Deadline: &model.RequirementDeadline{Bound: bound, Unit: "TERM-PERIOD", Clock: "SM-AUDIO.cycles"}})
		got := findingsOf(requirementKindDiagnostics(b))
		want := "requirement.deadline_invalid requirements[0].deadline.bound"
		if !slices.Contains(got, want) {
			t.Errorf("bound %g: findings %v, want %s", bound, got, want)
		}
	}
}

// The kind rules are enforced since v0.18 (at warn in v0.16, at enforce-new
// in v0.17): a finding has its tier severity (a warning up to mvp, an error
// at product and operational, the hint a warning at every tier) and no
// maturity, and, as for every tier-keyed code, a located defers entry of an
// open POA&M item of the tier defers it to a warning.
// Mutation: keeping a rule at warn (a warning at product) or at enforce-new
// (maturity enforce-new), or not deferring a tier-keyed code, fails this test.
// TRLC-LINKS: REQ-EMG-276
func TestRequirementKindRulesAreEnforced(t *testing.T) {
	for _, tier := range []string{"mvp", "product", "operational"} {
		b := kindTestBundle(tier, brokenKindRequirements()...)
		assertKindTierSeverities(t, tier, ApplyTierPolicy(b, requirementKindDiagnostics(b)))
	}
	b := kindTestBundle(model.TierProduct, brokenKindRequirements()...)
	b.Architecture.AuthoredArchitecture.Risks = []model.Risk{{ID: "RISK-A", Title: "existing findings"}}
	b.Architecture.AuthoredArchitecture.POAMItems = []model.POAMItem{{ID: "POAM-A", RiskRef: "RISK-A",
		Milestone: "tier:" + model.TierProduct, DueDate: "2999-01-01", Status: "planned", Reason: "existing findings",
		Defers: []model.POAMDefer{{Code: "requirement.deadline_missing", Path: "requirements[1]"}}}}
	deferred := codesOf(ApplyTierPolicy(b, requirementKindDiagnostics(b)), "requirement.deadline_missing")
	if !deferredBy(deferred, "POAM-A") {
		t.Errorf("deferred requirement.deadline_missing at product: %+v, want a warning deferred by POAM-A", deferred)
	}
}

// deferredBy reports whether diags is one warning that the POA&M item defers.
func deferredBy(diags []Diagnostic, item string) bool {
	if len(diags) != 1 {
		return false
	}
	d := diags[0]
	return d.Severity == SeverityWarning && d.Deferred && d.PoamRef == item
}

// assertKindTierSeverities checks that every diagnostic is enforced (no
// maturity) with the severity of its tier row.
func assertKindTierSeverities(t *testing.T, tier string, diags []Diagnostic) {
	t.Helper()
	for _, d := range diags {
		want := SeverityWarning
		if tier != "mvp" && d.Code != "requirement.kind_mismatch_hint" {
			want = SeverityError
		}
		if d.Severity != want || d.Maturity != "" {
			t.Errorf("%s at %s: %s, maturity %q; want %s, enforced", d.Code, tier, d.Severity, d.Maturity, want)
		}
	}
}
