// ENGMODEL-OWNER-UNIT: FU-VALIDATION-ENGINE
package validate

import (
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/labeth/engineering-model-go/internal/model"
)

// rolloutAsOf is the date the rollout tests run at.
var rolloutAsOf = time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)

// rolloutRules is a table with one rule at each maturity.
var rolloutRules = []RuleRollout{
	{Code: "x.off", Maturity: MaturityOff, Since: "v0.13"},
	{Code: "x.warn", Maturity: MaturityWarn, Since: "v0.13"},
	{Code: "x.new", Maturity: MaturityEnforceNew, Since: "v0.13"},
	{Code: "x.enforced", Maturity: MaturityEnforce, Since: "v0.13"},
}

// rolloutBundle is a model at the tier whose requirements are REQ-A and REQ-B,
// with one POA&M item of that tier, due on the date, that defers the entries.
func rolloutBundle(tier, due string, defers ...model.POAMDefer) model.Bundle {
	b := tierBundle(tier)
	b.Requirements.Requirements = []model.Requirement{{ID: "REQ-A", Text: "x"}, {ID: "REQ-B", Text: "y"}}
	b.Architecture.AuthoredArchitecture.Risks = []model.Risk{{ID: "RISK-A", Title: "existing findings"}}
	b.Architecture.AuthoredArchitecture.POAMItems = []model.POAMItem{{ID: "POAM-A", RiskRef: "RISK-A",
		Milestone: "tier:" + tier, DueDate: due, Status: "planned", Reason: "existing findings", Defers: defers}}
	return b
}

// rolloutOpts are the date and the rules of the rollout tests.
var rolloutOpts = policyOptions{asOf: rolloutAsOf, extra: rolloutRules}

// errAt is an error of the code at the path.
func errAt(code, path string) Diagnostic {
	return probe(code, path, SeverityError)
}

// rolled applies the policy with rolloutRules to one diagnostic.
func rolled(t *testing.T, b model.Bundle, in Diagnostic) []Diagnostic {
	t.Helper()
	return applyTierPolicy(b, []Diagnostic{in}, rolloutOpts)
}

// one returns the single diagnostic of a list.
func one(t *testing.T, diags []Diagnostic) Diagnostic {
	t.Helper()
	if len(diags) != 1 {
		t.Fatalf("got %d diagnostics, want 1: %+v", len(diags), diags)
	}
	return diags[0]
}

// maturityCase is the expected result of one maturity.
type maturityCase struct {
	code     string
	severity Severity
	maturity string
}

// A rule that is off reports nothing, a rule at warn reports a warning, and
// enforce-new and enforce keep the error; a finding in rollout carries its
// maturity and stable location.
// Mutation: dropping the off check of tierPolicyRun.apply or the warn cap of applyMaturity fails this test.
// TRLC-LINKS: REQ-EMG-220
func TestRolloutMaturities(t *testing.T) {
	b := rolloutBundle(model.TierProduct, "2027-01-31")
	if got := rolled(t, b, errAt("x.off", "requirements[0]")); len(got) != 0 {
		t.Fatalf("off: %+v, want nothing", got)
	}
	for _, c := range []maturityCase{
		{"x.warn", SeverityWarning, "warn"},
		{"x.new", SeverityError, "enforce-new"},
		{"x.enforced", SeverityError, ""},
		{"x.unlisted", SeverityError, ""},
	} {
		d := one(t, rolled(t, b, errAt(c.code, "requirements[0]")))
		if d.Severity != c.severity || d.Maturity != c.maturity {
			t.Errorf("%s: severity %s maturity %q, want %s %q", c.code, d.Severity, d.Maturity, c.severity, c.maturity)
		}
	}
	if d := one(t, rolled(t, b, errAt("x.warn", "requirements[0]"))); d.Location != "requirements[REQ-A]" {
		t.Errorf("warn location %q, want requirements[REQ-A]", d.Location)
	}
}

// lifecycle.raise makes a rule at warn an error again: the project opts in early.
// Mutation: dropping the raised check of applyMaturity fails this test.
// TRLC-LINKS: REQ-EMG-220
func TestRolloutWarnHonoursRaise(t *testing.T) {
	b := rolloutBundle(model.TierProduct, "2027-01-31")
	b.Manifest.Lifecycle.Raise = []string{"x.*"}
	if d := one(t, rolled(t, b, errAt("x.warn", "requirements[0]"))); d.Severity != SeverityError {
		t.Fatalf("raised warn rule: %s, want error", d.Severity)
	}
}

// ApplyTierPolicy applies the engine rollout table after the tier rows, and
// the effective severity is the lower of the two: a tier-keyed rule at warn is
// a warning at the tier where its row is an error and stays deferred where its
// row defers it.
// Mutation: dropping applyMaturity from tierPolicyRun.apply fails this test.
// TRLC-LINKS: REQ-EMG-220
func TestApplyTierPolicyAppliesTheEngineRollouts(t *testing.T) {
	const code = "requirement.orphan"
	if d := severityAt(t, tierBundle(model.TierProduct), probe(code, "p", SeverityWarning)); d.Severity != SeverityError {
		t.Fatalf("enforced %s at product: %s, want error", code, d.Severity)
	}
	saved := engineRollouts
	t.Cleanup(func() { engineRollouts = saved })
	engineRollouts = []RuleRollout{{Code: code, Maturity: MaturityWarn, Since: "v0.13"}}
	if d := severityAt(t, tierBundle(model.TierProduct), probe(code, "p", SeverityWarning)); d.Severity != SeverityWarning || d.Maturity != "warn" {
		t.Fatalf("%s at warn at product: %+v, want a warning with maturity warn", code, d)
	}
	if d := severityAt(t, tierBundle(model.TierPoC), probe(code, "p", SeverityWarning)); !d.Deferred {
		t.Fatalf("%s at warn at poc: %+v, want the deferred row kept", code, d)
	}
	if got := RuleRollouts(); len(got) != 1 || got[0].Code != code {
		t.Fatalf("RuleRollouts() = %+v", got)
	}
}

// coverCase is one finding of a rule in rollout and whether the deferred set covers it.
type coverCase struct {
	name, code, path, due string
	defer_                model.POAMDefer
	covered               bool
}

// coverCases are findings of the untiered rule x.new at enforce-new, and of
// the enforced untiered rule x.enforced.
var coverCases = []coverCase{
	{"exact path, stable", "x.new", "requirements[0].status", "2027-01-31", model.POAMDefer{Code: "x.new", Path: "requirements[REQ-A].status"}, true},
	{"exact path, as written", "x.new", "requirements[0].status", "2026-12-01", model.POAMDefer{Code: "x.new", Path: "requirements[0].status"}, true},
	{"exact ref", "x.new", "requirements[1].status", "2027-01-31", model.POAMDefer{Code: "x.new", Ref: "REQ-B"}, true},
	{"new finding", "x.new", "requirements[1].status", "2027-01-31", model.POAMDefer{Code: "x.new", Ref: "REQ-A"}, false},
	{"overdue item", "x.new", "requirements[0].status", "2026-11-30", model.POAMDefer{Code: "x.new", Ref: "REQ-A"}, false},
	{"family pattern", "x.new", "requirements[0].status", "2027-01-31", model.POAMDefer{Code: "x.*", Ref: "REQ-A"}, false},
	{"no location", "x.new", "requirements[0].status", "2027-01-31", model.POAMDefer{Code: "x.new"}, false},
	{"enforced untiered", "x.enforced", "requirements[0].status", "2027-01-31", model.POAMDefer{Code: "x.enforced", Ref: "REQ-A"}, false},
}

// A finding of a rule at enforce-new is an error only outside the deferred
// set: an honoured item's entry with its exact code and a path or ref that
// names its location defers it, although the rule is an error at every tier.
// Another location, an overdue item, a family pattern (of any rule) and an
// entry without a location defer nothing, and an enforced untiered error is
// never deferred. The same holds while lifecycle.poam_defers_pattern is
// staged at warn, when an entry that names a rule still defers an ordinary
// finding (TestPatternDefersAreStagedAtWarn): the deferred set of a rule at
// enforce-new is its exact entries.
// Mutation: dropping the enforce-new case of applyDefer fails the exact rows;
// dropping the scoped check of deferMatcher.matches fails the pattern and no-location rows;
// matching every entry for a finding of a rule at enforce-new in applyDefer fails the
// pattern and no-location rows while the pattern rule is staged.
// TRLC-LINKS: REQ-EMG-221, REQ-EMG-222, REQ-EMG-246
func TestEnforceNewDefersOnlyExactEntries(t *testing.T) {
	assertCoverCases(t, "pattern rule enforced")
	stagedAtWarn(t, patternDefersCode)
	assertCoverCases(t, "pattern rule at warn")
}

// assertCoverCases checks that the deferred set covers exactly the cover cases
// marked covered.
func assertCoverCases(t *testing.T, stage string) {
	t.Helper()
	for _, c := range coverCases {
		d := one(t, rolled(t, rolloutBundle(model.TierPoC, c.due, c.defer_), errAt(c.code, c.path)))
		deferred := d.Severity == SeverityWarning && d.Deferred && d.PoamRef == "POAM-A"
		if deferred != c.covered {
			t.Errorf("%s, %s: %+v, want deferred = %v", stage, c.name, d, c.covered)
		}
	}
}

// An uncovered error of a rule at enforce-new names in its remedy the defers
// entry that would cover it, after the rule's own remedy; the policy is
// idempotent.
// Mutation: dropping the remedy of applyMaturity fails this test.
// TRLC-LINKS: REQ-EMG-221
func TestEnforceNewRemedyNamesTheLocation(t *testing.T) {
	b := rolloutBundle(model.TierPoC, "2027-01-31")
	first := one(t, rolled(t, b, errAt("x.new", "requirements[1].text")))
	if !strings.Contains(first.Remedy, "{code: x.new, path: requirements[REQ-B].text}") {
		t.Fatalf("remedy %q does not name the entry", first.Remedy)
	}
	again := one(t, applyTierPolicy(b, []Diagnostic{first}, rolloutOpts))
	if again != first {
		t.Fatalf("second application changed %+v to %+v", first, again)
	}
	if d := one(t, rolled(t, b, errAt("x.new", ""))); !strings.Contains(d.Remedy, "cannot be deferred") {
		t.Fatalf("remedy without a location: %q", d.Remedy)
	}
	own := probe("x.new", "requirements[0]", SeverityError)
	own.Remedy = "add the data"
	if d := one(t, applyTierPolicy(b, []Diagnostic{own}, rolloutOpts)); !strings.HasPrefix(d.Remedy, "add the data; rule x.new") {
		t.Fatalf("the rule's own remedy is not kept first: %q", d.Remedy)
	}
}

// The authoring contract lists the engine rollout table, so an agent sees which
// rules are below enforce before it edits.
// Mutation: leaving RuleRollouts out of AuthoringRules fails this test.
// TRLC-LINKS: REQ-EMG-220
func TestAuthoringRulesListTheRollouts(t *testing.T) {
	var codes []string
	for _, r := range AuthoringRules().RuleRollouts {
		codes = append(codes, r.Code+"="+string(r.Maturity))
	}
	if got := strings.Join(codes, ","); got != "behavior.raised_event_unhandled=warn,behavior.raises_unknown_event=warn,behavior.transition_unreached=warn,capability.fit_missing=enforce-new,decision.draft=enforce-new,decision.draft_incomplete=enforce-new,decision.supersede_unlinked=enforce-new,decision.superseded_by_missing=enforce-new,electronics.datasheet_mismatch=warn,electronics.datasheet_missing=warn,electronics.source_quote_missing=warn,electronics.value_unsourced=warn,extension.namespace_duplicate=enforce-new,extension.target_unknown=enforce-new,ownership.owner_missing=enforce-new,ownership.owner_unresolved=enforce-new,process.flow_owner_missing=enforce-new,process.flow_version_missing=enforce-new,process.standard_edition_missing=enforce-new,process.step_group_unknown=enforce-new,qualification.condition_uncovered=warn,qualification.evidence_class_exceeds_model=warn,qualification.export_class_exceeds_product=warn,qualification.export_pending=warn,qualification.item_suspect=warn,qualification.part_not_approved=warn,qualification.part_source_unauthorised=warn,qualification.part_temperature_outside_environment=warn,qualification.requirement_unqualified=warn,strategy.initiative_owner_missing=enforce-new" {
		t.Fatalf("AuthoringRules().RuleRollouts = %s", got)
	}
}

// stagedCodes are the rules a POA&M item with a code-wide entry, no dueDate
// and no reason trips, in rollout at warn in v0.13 and v0.14 and enforced
// since v0.15.
var stagedCodes = []string{"lifecycle.poam_defers_undated", "lifecycle.poam_defers_unreasoned", patternDefersCode}

// stagedBundle is a model with one open item that trips stagedCodes.
func stagedBundle() model.Bundle {
	b := rolloutBundle(model.TierProduct, "", model.POAMDefer{Code: "requirement.orphan"})
	b.Architecture.AuthoredArchitecture.POAMItems[0].Reason = ""
	return b
}

// Bundle itself reports a rule in rollout at its maturity, so an entry point
// that gates on Bundle without the tier policy (an exporter, a generator)
// does not fail on a rule at warn: each finding is a warning with maturity
// warn; with the rule's row gone (enforced) it is an error, and a rule that
// is off reports nothing.
// Mutation: returning the diagnostics of Bundle without withRolloutMaturity
// leaves the staged findings errors and fails this test.
// TRLC-LINKS: REQ-EMG-249, REQ-EMG-220
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func TestBundleReportsRulesInRolloutAtTheirMaturity(t *testing.T) {
	stagedAtWarn(t, stagedCodes...)
	for _, code := range stagedCodes {
		requireOneAt(t, codesOf(Bundle(stagedBundle()), code), Diagnostic{Code: code, Severity: SeverityWarning, Maturity: "warn"})
	}
	saved := engineRollouts
	t.Cleanup(func() { engineRollouts = saved })
	engineRollouts = []RuleRollout{{Code: stagedCodes[0], Maturity: MaturityOff, Since: "v0.13"}}
	diags := Bundle(stagedBundle())
	if got := codesOf(diags, stagedCodes[0]); len(got) != 0 {
		t.Errorf("%s off: %+v, want nothing", stagedCodes[0], got)
	}
	for _, code := range stagedCodes[1:] {
		requireOneAt(t, codesOf(diags, code), Diagnostic{Code: code, Severity: SeverityError})
	}
}

// Bundle applies the deferred set of a rule at enforce-new as the tier policy
// does, so an exporter that gates on Bundle does not fail on a finding the
// model check accepts: with decision.acceptance_unrecorded staged at
// enforce-new (its maturity in v0.15; enforced since v0.16), an accepted tier
// decision without acceptedBy is an error at enforce-new, a deferred warning
// naming the item when an open item of the tier defers it at its path, and an
// error again when lifecycle.raise names the code or the item is overdue.
// Mutation: dropping the applyDefer call of withRolloutMaturity leaves the
// deferred finding an error and fails this test.
// TRLC-LINKS: REQ-EMG-249, REQ-EMG-221
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func TestBundleDefersAFindingOfARuleAtEnforceNew(t *testing.T) {
	pinAsOf(t, "2026-12-03")
	const code = "decision.acceptance_unrecorded"
	stagedAtEnforceNew(t, code)
	b := completeBundleAt(model.TierProduct)
	b.Architecture.Decisions[0].AcceptedBy = nil
	requireOneAt(t, codesOf(Bundle(b), code), Diagnostic{Code: code, Severity: SeverityError, Maturity: "enforce-new"})
	b.Architecture.AuthoredArchitecture.Risks = []model.Risk{{ID: "RISK-A", Title: "existing findings"}}
	b.Architecture.AuthoredArchitecture.POAMItems = []model.POAMItem{{ID: "POAM-A", RiskRef: "RISK-A", Milestone: "tier:product",
		DueDate: "2027-01-31", Status: "planned", Reason: "the owner records the acceptance",
		Defers: []model.POAMDefer{{Code: code, Path: "decisions[0].acceptedBy"}}}}
	got := codesOf(Bundle(b), code)
	requireOneAt(t, got, Diagnostic{Code: code, Severity: SeverityWarning, Maturity: "enforce-new"})
	if len(got) == 1 && (!got[0].Deferred || got[0].PoamRef != "POAM-A") {
		t.Errorf("deferred finding: %+v, want deferred by POAM-A", got[0])
	}
	requireOneAt(t, codesOf(ApplyTierPolicy(b, Bundle(b)), code), Diagnostic{Code: code, Severity: SeverityWarning, Maturity: "enforce-new"})
	raisedBundle := b
	raisedBundle.Manifest.Lifecycle = &model.ManifestLifecycle{Tier: b.Manifest.Lifecycle.Tier, Bundles: b.Manifest.Lifecycle.Bundles,
		TierDecision: b.Manifest.Lifecycle.TierDecision, Raise: []string{code}}
	requireOneAt(t, codesOf(Bundle(raisedBundle), code), Diagnostic{Code: code, Severity: SeverityError, Maturity: "enforce-new"})
	pinAsOf(t, "2027-02-01")
	requireOneAt(t, codesOf(Bundle(b), code), Diagnostic{Code: code, Severity: SeverityError, Maturity: "enforce-new"})
}

// requireOneAt fails unless got is one finding with the code, severity and
// maturity of want.
func requireOneAt(t *testing.T, got []Diagnostic, want Diagnostic) {
	t.Helper()
	var shown []Diagnostic
	for _, d := range got {
		shown = append(shown, Diagnostic{Code: d.Code, Severity: d.Severity, Maturity: d.Maturity})
	}
	if !reflect.DeepEqual(shown, []Diagnostic{want}) {
		t.Errorf("%s: %+v, want one %s with maturity %q", want.Code, got, want.Severity, want.Maturity)
	}
}
