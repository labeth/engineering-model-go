// ENGMODEL-OWNER-UNIT: FU-VALIDATION-ENGINE
package validate

import (
	"fmt"
	"sort"
	"strings"

	"github.com/labeth/engineering-model-go/internal/model"
)

// Maturity is how far a rule has rolled out (ADR-EMG-095). A rule that the
// rollout table does not list is enforced.
// ENGMODEL-NOT-A-STATE: the maturity of a rule is release configuration read from a table, not a state the engine moves through at run time
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE, DO-MODEL-DIAGNOSTICS
type Maturity string

// The maturities, in the order a rule moves through them (ADR-EMG-095): off
// (the rule reports nothing), warn (every finding is at most a warning, unless
// lifecycle.raise names the code), enforce-new (a finding has its tier
// severity unless a POA&M defers entry names it, even when the rule is an
// error at every tier) and enforce (the tier severity and the POA&M defers
// of every rule).
const (
	MaturityOff        Maturity = "off"
	MaturityWarn       Maturity = "warn"
	MaturityEnforceNew Maturity = "enforce-new"
	MaturityEnforce    Maturity = "enforce"
)

// RuleRollout is one rule of a rollout table: its code, its maturity and the
// minor release that gave it that maturity (vMAJOR.MINOR).
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE, DO-MODEL-AUTHORING-CONTRACT
type RuleRollout struct {
	Code     string   `json:"code"`
	Maturity Maturity `json:"maturity"`
	Since    string   `json:"since"`
	Note     string   `json:"note,omitempty"`
}

// engineRollouts is the rollout table of the engine's own rules: a new rule
// that can fire on an existing model enters it at warn for one minor release
// (docs/rule-rollout.md, TestEngineRolloutsFollowTheReleaseConvention,
// TestEveryNewRuleStartsInRollout). A rule it does not list is enforced. Tests
// swap it.
var engineRollouts = []RuleRollout{
	{Code: "acceptance.independence_missing", Maturity: MaturityEnforceNew, Since: "v0.15",
		Note: "an accepted risk or threat scenario whose acceptedBy has no independence (ADR-EMG-230, REQ-EMG-238); a warning in v0.13 and v0.14 (ADR-EMG-261), an error at enforce-new from v0.15 unless a located defers entry defers it; enforce planned for v0.16"},
	{Code: "decision.acceptance_unrecorded", Maturity: MaturityEnforceNew, Since: "v0.15",
		Note: "an accepted DEC-TIER-* or DEC-INFO-CLASS decision without a complete acceptedBy (ADR-EMG-230); a warning in v0.13 and v0.14 (ADR-EMG-261), an error at enforce-new from v0.15 unless a located defers entry defers it; enforce planned for v0.16"},
	{Code: "verification.proof_missing", Maturity: MaturityEnforceNew, Since: "v0.15",
		Note: "a requirement with analysis realized in Rust that no Kani harness links, whether or not a machine invariant lists it (ADR-EMG-252); a warning in v0.14, enforce-new from v0.15; enforce planned for v0.16"},
	{Code: "verification.proof_unrecorded", Maturity: MaturityEnforceNew, Since: "v0.15",
		Note: "a Kani harness without a row in generated/kani/results.json (ADR-EMG-252); a warning in v0.14, enforce-new from v0.15; enforce planned for v0.16"},
	{Code: "verification.proof_stale", Maturity: MaturityEnforceNew, Since: "v0.15",
		Note: "a recorded Kani run of other crate sources than the current ones (ADR-EMG-252); a warning in v0.14, enforce-new from v0.15; enforce planned for v0.16"},
	{Code: "verification.proof_failed", Maturity: MaturityEnforceNew, Since: "v0.15",
		Note: "a Kani harness whose current recorded run failed (ADR-EMG-252); a warning in v0.14, enforce-new from v0.15 (the requirement already fails as verification.failed); enforce planned for v0.16"},
	{Code: "verification.proof_vacuous", Maturity: MaturityEnforceNew, Since: "v0.15",
		Note: "a Kani harness with no assertion or cover, or whose recorded run has unreachable own assertions or unsatisfiable covers (ADR-EMG-252); a warning in v0.14, enforce-new from v0.15; enforce planned for v0.16"},
	{Code: "verification.proof_unbounded", Maturity: MaturityEnforceNew, Since: "v0.15",
		Note: "a Kani harness that runs a loop without #[kani::unwind] or a recorded unwind bound (ADR-EMG-252); a warning in v0.14, enforce-new from v0.15; enforce planned for v0.16"},
	{Code: "verification.proof_stub_unreasoned", Maturity: MaturityEnforceNew, Since: "v0.15",
		Note: "a #[kani::stub] without a comment that says why it is sound (ADR-EMG-252); a warning in v0.14, enforce-new from v0.15; enforce planned for v0.16"},
	{Code: "verification.proof_unsafe_unproved", Maturity: MaturityEnforceNew, Since: "v0.15",
		Note: "an unsafe fn of a crate with harnesses that no harness reaches and no proof_for_contract names (ADR-EMG-252); a warning in v0.14, enforce-new from v0.15; enforce planned for v0.16"},
	{Code: "verification.proof_contract_unchecked", Maturity: MaturityEnforceNew, Since: "v0.15",
		Note: "a function with Kani contracts that no proof_for_contract harness checks (ADR-EMG-252); a warning in v0.14, enforce-new from v0.15; enforce planned for v0.16"},
	// The requirement kind rules (ADR-EMG-275): warnings first, so the models
	// that adopt the kind fields can clean up before their tier rows (an error
	// at product and operational) apply.
	{Code: "requirement.kind_unknown", Maturity: MaturityWarn, Since: "v0.16",
		Note: "a requirement kind that is not one of the five kinds (ADR-EMG-275); a warning in v0.16, enforce-new (an error at product and operational) planned for v0.17"},
	{Code: "requirement.deadline_missing", Maturity: MaturityWarn, Since: "v0.16",
		Note: "a bounded-response requirement without deadline (ADR-EMG-275); a warning in v0.16, enforce-new (an error at product and operational) planned for v0.17"},
	{Code: "requirement.deadline_invalid", Maturity: MaturityWarn, Since: "v0.16",
		Note: "a requirement deadline whose bound is not positive, whose unit is not a catalog term or whose clock is not an Integer machine variable (ADR-EMG-275); a warning in v0.16, enforce-new (an error at product and operational) planned for v0.17"},
	{Code: "requirement.order_unresolved", Maturity: MaturityWarn, Since: "v0.16",
		Note: "a requirement until or after that names no event (ADR-EMG-275); a warning in v0.16, enforce-new (an error at product and operational) planned for v0.17"},
	{Code: "requirement.foreach_unresolved", Maturity: MaturityWarn, Since: "v0.16",
		Note: "a requirement forEach that names no catalog term (ADR-EMG-275); a warning in v0.16, enforce-new (an error at product and operational) planned for v0.17"},
	{Code: "requirement.relational_evidence_missing", Maturity: MaturityWarn, Since: "v0.16",
		Note: "a relational requirement without evidence (ADR-EMG-275); a warning in v0.16, enforce-new (an error at product and operational) planned for v0.17"},
	{Code: "requirement.kind_mismatch_hint", Maturity: MaturityWarn, Since: "v0.16",
		Note: "a requirement without kind whose text says always, never, shall not, eventually or within (ADR-EMG-275); a warning in v0.16, enforce-new (an error at product and operational) planned for v0.17"},
}

// RuleRollouts returns the engine rollout table, sorted by code.
// TRLC-LINKS: REQ-EMG-220
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE, DO-MODEL-AUTHORING-CONTRACT
func RuleRollouts() []RuleRollout {
	out := append([]RuleRollout(nil), engineRollouts...)
	sort.Slice(out, func(i, j int) bool { return out[i].Code < out[j].Code })
	return out
}

// rolloutIndex maps the codes of the engine table and of extra to their rule;
// an entry of extra replaces an engine entry of the same code.
// TRLC-LINKS: REQ-EMG-220
func rolloutIndex(extra []RuleRollout) map[string]RuleRollout {
	index := map[string]RuleRollout{}
	for _, table := range [][]RuleRollout{engineRollouts, extra} {
		for _, r := range table {
			index[r.Code] = r
		}
	}
	return index
}

// withRolloutMaturity applies the maturity of the engine rules in rollout to
// the diagnostics of Bundle: a rule that is off reports nothing, an error of a
// rule at warn is a warning unless lifecycle.raise names it, and a finding of
// a rule at enforce-new that an open POA&M item of the project tier defers
// (its exact defers entries) is a deferred warning unless lifecycle.raise
// names it, so every entry point that gates on Bundle (an exporter, a
// generator) sees a rule in rollout as ApplyTierPolicy shows it; each rule is
// emitted at its own severity and the table alone stages it (REQ-EMG-249).
// ApplyTierPolicy applies the same maturity and defer again, which changes
// nothing.
// TRLC-LINKS: REQ-EMG-220, REQ-EMG-221, REQ-EMG-249
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func withRolloutMaturity(b model.Bundle, diags []Diagnostic) []Diagnostic {
	run := newTierPolicyRun(b, policyOptions{asOf: AsOf()})
	out := make([]Diagnostic, 0, len(diags))
	for _, d := range diags {
		rule := run.rules[d.Code]
		if rule.Maturity == MaturityOff {
			continue
		}
		if run.defersInBundle(d, rule) {
			run.applyDefer(&d, rule)
		}
		run.applyMaturity(&d, rule)
		out = append(out, d)
	}
	return out
}

// defersInBundle reports whether Bundle applies the deferred set to a
// finding: its rule is at enforce-new, the model has a tier, and the code is
// neither core nor raised.
// TRLC-LINKS: REQ-EMG-249
func (r *tierPolicyRun) defersInBundle(d Diagnostic, rule RuleRollout) bool {
	if rule.Maturity != MaturityEnforceNew || !r.tiered {
		return false
	}
	return !IsCoreCode(d.Code) && !raised(r.b, d.Code)
}

// applyMaturity caps the severity of a finding of a rule at warn and annotates
// the findings of rules at warn and enforce-new (Maturity, Location, and the
// remedy of an uncovered error at enforce-new).
// TRLC-LINKS: REQ-EMG-220, REQ-EMG-221
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (r *tierPolicyRun) applyMaturity(d *Diagnostic, rule RuleRollout) {
	if rule.Maturity != MaturityWarn && rule.Maturity != MaturityEnforceNew {
		return
	}
	d.Maturity, d.Location = string(rule.Maturity), r.match.stable(d.Path)
	if d.Severity != SeverityError {
		return
	}
	if rule.Maturity == MaturityEnforceNew {
		d.Remedy = withEnforceNewHint(d.Remedy, enforceNewHint(d, rule))
	} else if !raised(r.b, d.Code) {
		d.Severity = SeverityWarning
	}
}

// enforceNewHint says how an uncovered error of a rule at enforce-new can be
// deferred.
// TRLC-LINKS: REQ-EMG-221
func enforceNewHint(d *Diagnostic, rule RuleRollout) string {
	if d.Location == "" {
		return fmt.Sprintf("rule %s is enforced for new findings since %s, and a finding without a location cannot be deferred", d.Code, rule.Since)
	}
	return fmt.Sprintf("rule %s is enforced for new findings since %s; a finding that existed before can be deferred by a defers entry {code: %s, path: %s} of an open POA&M item with milestone tier:<project tier> and a dueDate, which grows the deferred set and needs a health.policyDecision",
		d.Code, rule.Since, d.Code, d.Location)
}

// withEnforceNewHint adds the hint to the remedy of the rule once: after its
// own remedy, or after "fix the finding" when it has none.
// TRLC-LINKS: REQ-EMG-221
func withEnforceNewHint(remedy, hint string) string {
	switch {
	case strings.Contains(remedy, hint):
		return remedy
	case remedy == "":
		return "fix the finding: " + hint
	}
	return remedy + "; " + hint
}

// ApplyTierPolicyWith is ApplyTierPolicy with rules of the caller in rollout
// (extra, together with the engine table), at AsOf(): for a wrapper that rolls
// out rules of its own over its merged diagnostics.
// TRLC-LINKS: REQ-EMG-220, REQ-EMG-221
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func ApplyTierPolicyWith(b model.Bundle, diags []Diagnostic, extra []RuleRollout) []Diagnostic {
	return applyTierPolicy(b, diags, policyOptions{asOf: AsOf(), extra: extra})
}
