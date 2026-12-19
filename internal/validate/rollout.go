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

// engineRollouts is the rollout table of the engine's own rules. A rule it
// does not list is enforced. Tests swap it. A new rule, or a rule whose
// severity a release raises, must not turn every existing project red at once
// (ADR-EMG-095), so a release follows this convention:
//
//  1. A new rule ships at warn for one minor release: a row with
//     MaturityWarn and Since the next minor. The CHANGELOG entry names the
//     code, the release that promotes it and how to fix or defer a finding.
//     During that release every finding is at most a warning; a project that
//     wants it early lists the code in lifecycle.raise.
//  2. The next minor release promotes it. A rule that a POA&M item may defer
//     moves to enforce-new: every finding is an error at its tier severity
//     unless a located defers entry of an open item with a reason and a
//     dueDate defers it. A core or gate code (CoreCodes, NonDeferrableCodes)
//     goes from warn to enforce: nothing may defer it.
//  3. A later minor release enforces it: the row leaves the table and the
//     code is added to testdata/enforced-codes.txt. From then on the defers
//     of every rule apply to tier-keyed codes and warnings only.
//  4. A rule that fires only on a field a model has to opt into cannot turn
//     an existing model red and needs no rollout: it is listed in optInCodes
//     of rollout_convention_test.go with the field. So are the value checks
//     of a field new in the release, which no released model writes.
//  5. A new rank-0 code whose warning would let what it forbids pass a gate
//     ships enforced: it is listed in enforcedFromStart with the reason (only
//     acceptance.actor_not_person, ADR-EMG-230). A requirement that tightens
//     an existing rank-0 code is a new code in rollout instead, because a
//     rank-0 code cannot be staged or deferred.
//
// off is for a rule merged but not ready to report, with the same one-minor
// limit as warn. A release keeps a rule at its maturity one more minor
// release only with a recorded decision that says why (as ADR-EMG-261 did),
// and sets Since to that release. Every validation result applies the table:
// Bundle reports a rule at warn as a warning and a deferred finding of a rule
// at enforce-new as a deferred warning, so an exporter that gates on it does
// not fail on a rule in rollout (REQ-EMG-249).
// TestEngineRolloutsFollowTheReleaseConvention holds the maturities and the
// Since of every row against the CHANGELOG; TestEveryNewRuleStartsInRollout
// holds that every code literal of the engine is enforced, in the table, opt
// in or enforced from the start. The maturity of each rule in each release is
// in CHANGELOG.md.
var engineRollouts = []RuleRollout{
	// The owner and fit rules of the enterprise and governance records
	// (ADR-EMG-295, ADR-EMG-296): warnings in v0.20, so a module of reference
	// data converted from another system could clean up first; at
	// enforce-new since v0.21 with tier row WWEEE.
	{Code: "ownership.owner_missing", Maturity: MaturityEnforceNew, Since: "v0.21",
		Note: "an enterprise or governance record whose kind or level needs an owner and has none, set or inherited (ADR-EMG-295); a warning in v0.20, at enforce-new since v0.21, enforce planned for v0.22"},
	{Code: "ownership.owner_unresolved", Maturity: MaturityEnforceNew, Since: "v0.21",
		Note: "an owner of an enterprise or governance record written as text, not as a record ID (ADR-EMG-295); a warning in v0.20, at enforce-new since v0.21, enforce planned for v0.22"},
	// The supersede chain of the decisions (ADR-EMG-298): released models
	// hold superseded decisions whose successor only the text names; tier
	// row WWWEE.
	{Code: "decision.superseded_by_missing", Maturity: MaturityEnforceNew, Since: "v0.21",
		Note: "a superseded decision without supersededBy (ADR-EMG-298); a warning in v0.20, at enforce-new since v0.21, enforce planned for v0.22"},
	{Code: "decision.supersede_unlinked", Maturity: MaturityEnforceNew, Since: "v0.21",
		Note: "a supersededBy that names no decision, or one that does not name it back in supersedes (ADR-EMG-298); a warning in v0.20, at enforce-new since v0.21, enforce planned for v0.22"},
	// The accountability fields the schema no longer requires (ADR-EMG-299):
	// new codes, at warn in v0.20 and enforce-new since v0.21 with tier row
	// WWEEE; process.decider_missing keeps its error at mvp and above by its
	// new tier row, so it needs no rollout.
	{Code: "process.standard_edition_missing", Maturity: MaturityEnforceNew, Since: "v0.21",
		Note: "a standard without edition, which the schema required before (ADR-EMG-299); a warning in v0.20, at enforce-new since v0.21, enforce planned for v0.22"},
	{Code: "process.flow_version_missing", Maturity: MaturityEnforceNew, Since: "v0.21",
		Note: "a flow without version, which the schema required before (ADR-EMG-299); a warning in v0.20, at enforce-new since v0.21, enforce planned for v0.22"},
	{Code: "process.flow_owner_missing", Maturity: MaturityEnforceNew, Since: "v0.21",
		Note: "a flow without owner, which the schema required before (ADR-EMG-299); a warning in v0.20, at enforce-new since v0.21, enforce planned for v0.22"},
	{Code: "strategy.initiative_owner_missing", Maturity: MaturityEnforceNew, Since: "v0.21",
		Note: "an initiative without owner, which the schema required before (ADR-EMG-299); a warning in v0.20, at enforce-new since v0.21, enforce planned for v0.22"},
	{Code: "decision.draft", Maturity: MaturityEnforceNew, Since: "v0.21",
		Note: "a decision with status draft, which was model.invalid_decision_status before (ADR-EMG-299); a warning in v0.20, at enforce-new since v0.21, enforce planned for v0.22"},
	{Code: "decision.draft_incomplete", Maturity: MaturityEnforceNew, Since: "v0.21",
		Note: "a draft decision without date, context, decision text or consequences, which were core errors before (ADR-EMG-299); a warning in v0.20, at enforce-new since v0.21, enforce planned for v0.22"},
	// The step groups of a flow (ADR-EMG-305) and the extension document
	// (ADR-EMG-300): new codes on new fields, at warn in v0.20 like the codes
	// of ADR-EMG-299; no tier row, so at enforce-new since v0.21 an error at
	// every tier unless a POA&M defers entry defers the finding.
	{Code: "process.step_group_unknown", Maturity: MaturityEnforceNew, Since: "v0.21",
		Note: "a step whose group names no step group of its flow (ADR-EMG-305); a warning in v0.20, at enforce-new since v0.21, enforce planned for v0.22"},
	{Code: "extension.target_unknown", Maturity: MaturityEnforceNew, Since: "v0.21",
		Note: "an extension records key that names no entity of the module (ADR-EMG-300); a warning in v0.20, at enforce-new since v0.21, enforce planned for v0.22"},
	{Code: "extension.namespace_duplicate", Maturity: MaturityEnforceNew, Since: "v0.21",
		Note: "an extension namespace given twice in a module (ADR-EMG-300); a warning in v0.20, at enforce-new since v0.21, enforce planned for v0.22"},
	{Code: "capability.fit_missing", Maturity: MaturityEnforceNew, Since: "v0.21",
		Note: "a link to a business capability without fit (ADR-EMG-296); a warning in v0.20, at enforce-new since v0.21, enforce planned for v0.22"},
	// The raises rules (ADR-EMG-336) fire only on the raises field of a flow
	// step, new in v0.22; they still start at warn for one minor release, as
	// the step groups of ADR-EMG-305 did, so a project that adds raises to
	// its flows sees what it has to fix before the rules are enforced.
	// behavior.raises_unknown_event is an error at every tier from
	// enforce-new; the other two stay warnings.
	{Code: "behavior.raises_unknown_event", Maturity: MaturityWarn, Since: "v0.22",
		Note: "a raises entry of a flow step that names no behavior or catalog event (ADR-EMG-336); a warning in v0.22, enforce-new planned for v0.23"},
	{Code: "behavior.raised_event_unhandled", Maturity: MaturityWarn, Since: "v0.22",
		Note: "a raised event that no machine transition has as on (ADR-EMG-336); a warning in v0.22, enforce-new planned for v0.23"},
	{Code: "behavior.transition_unreached", Maturity: MaturityWarn, Since: "v0.22",
		Note: "a transition whose on event no flow step raises, in a model with raises (ADR-EMG-336); a warning in v0.22, enforce-new planned for v0.23"},
	// The datasheet rules (ADR-EMG-337) start at warn in v0.22: a model of
	// v0.21 with parts that carry supply pin, thermal or regulator values
	// gets datasheet_missing for each, and the other three fire on the new
	// datasheet fields. All four stay warnings once promoted.
	{Code: "electronics.datasheet_missing", Maturity: MaturityWarn, Since: "v0.22",
		Note: "a part with supply pin, thermal or regulator values and no datasheet (ADR-EMG-337); a warning in v0.22, enforce-new planned for v0.23"},
	{Code: "electronics.value_unsourced", Maturity: MaturityWarn, Since: "v0.22",
		Note: "a value group of a part with a datasheet without a source (ADR-EMG-337); a warning in v0.22, enforce-new planned for v0.23"},
	{Code: "electronics.datasheet_mismatch", Maturity: MaturityWarn, Since: "v0.22",
		Note: "a part outside the covers of its datasheet, or a symbol whose Datasheet is not its part's (ADR-EMG-337); a warning in v0.22, enforce-new planned for v0.23"},
	{Code: "electronics.source_quote_missing", Maturity: MaturityWarn, Since: "v0.22",
		Note: "a value an AI agent read from a page without its quote (ADR-EMG-337); a warning in v0.22, enforce-new planned for v0.23"},
	// The qualification rules (ADR-EMG-338) start at warn in v0.22: a model
	// that adopts the qualification document fills its matrix with warnings
	// first; qualification.reference_unknown and result_unaccepted are opt-in
	// errors from the start.
	{Code: "qualification.part_temperature_outside_environment", Maturity: MaturityWarn, Since: "v0.22",
		Note: "a part whose operating temperature range does not cover the operating temperature of a profile of its basis (ADR-EMG-338); a warning in v0.22, enforce-new planned for v0.23"},
	{Code: "qualification.item_suspect", Maturity: MaturityWarn, Since: "v0.22",
		Note: "a claimed, passed or failed qualification item whose configuration differs from the current one (ADR-EMG-338); a warning in v0.22, enforce-new planned for v0.23"},
	{Code: "qualification.requirement_unqualified", Maturity: MaturityWarn, Since: "v0.22",
		Note: "a requirement under a basis, verified by test or analysis, with no item passed on the current configuration (ADR-EMG-338); a warning in v0.22, enforce-new planned for v0.23"},
	{Code: "qualification.condition_uncovered", Maturity: MaturityWarn, Since: "v0.22",
		Note: "a profile condition neither covered by a qualification item nor tailored out (ADR-EMG-338); a warning in v0.22, enforce-new planned for v0.23"},
	{Code: "qualification.part_not_approved", Maturity: MaturityWarn, Since: "v0.22",
		Note: "a part not approved against the approved parts list of a basis (ADR-EMG-338); a warning in v0.22, enforce-new planned for v0.23"},
	{Code: "qualification.part_source_unauthorised", Maturity: MaturityWarn, Since: "v0.22",
		Note: "a part from a broker that the parts policy does not allow or no decision approves (ADR-EMG-338); a warning in v0.22, enforce-new planned for v0.23"},
	{Code: "qualification.evidence_class_exceeds_model", Maturity: MaturityWarn, Since: "v0.22",
		Note: "a record or piece of evidence held in the model above its information class (ADR-EMG-338); a warning in v0.22, enforce-new planned for v0.23"},
	{Code: "qualification.export_class_exceeds_product", Maturity: MaturityWarn, Since: "v0.22",
		Note: "a part whose export class is above the product's (ADR-EMG-338); a warning in v0.22, enforce-new planned for v0.23"},
	{Code: "qualification.export_pending", Maturity: MaturityWarn, Since: "v0.22",
		Note: "a product or part export class still pending at tier product (ADR-EMG-338); a warning in v0.22, enforce-new planned for v0.23"},
	// The 14 rows above the raises, datasheet and qualification rules went from warn (v0.20) to enforce-new in v0.21; none
	// is a core or gate code. No rule of v0.19 or earlier is below enforce.
	// model.prefix_reserved (the prefix registry of the strategy documents,
	// ADR-EMG-293), a warning in v0.17 and at enforce-new in v0.18, is
	// enforced since v0.19 and listed in testdata/enforced-codes.txt. The electronics rules (ADR-EMG-310 to
	// ADR-EMG-331) fire only on a model with the electronics document, so
	// they are opt-in codes and have no row.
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
