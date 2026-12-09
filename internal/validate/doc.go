// ENGMODEL-OWNER-UNIT: FU-VALIDATION-ENGINE

// Package validate checks a loaded model and keys the severity of each
// finding to the life-cycle tier of the project.
//
// # Required model switches
//
// Everything the system needs in order to function is an error when it is
// absent, and the error says how to fix it (ADR-EMG-061: there is no backwards
// compatibility and there are no silent defaults). RequiredSwitches is the
// table: the switch, the code and the remedy. Each such diagnostic carries the
// remedy (the JSON field remedy; the CLIs print it on a fix: line, MCP rows
// have a remedy key). The codes are rank-0 core codes, except
// engine.check_template_stale and engine.pin_outdated, which engws check emits
// as untiered errors: no tier, lifecycle.raise or POA&M item changes or defers
// them. In the last three rows <dir>, <version> and <repo> <alias> <version>
// stand for the repository, the running engine version and the arguments of
// engws bump; the emitters fill the first two in (ADR-EMG-072). LoadBundle
// stays lenient so that tools which embed the engine can load an incomplete
// model and report it; ValidateBundle and every CLI report the errors.
// rules.required of the authoring contract lists the same table, and
// TestRequiredSwitchesHaveRemedies keeps the table and its inventory equal.
//
// # Life-cycle tier
//
// A module declares its tier in engmod.yml lifecycle (ADR-EMG-031,
// ADR-EMG-061; the fields are documented in docs/data-model.md). A model
// without lifecycle is lifecycle.missing; the library still loads it and
// applies no tier rule, so that tools can report. Every public entry
// (ValidateBundle, GenerateAsciiDoc, the trace builders, engws check, MCP)
// applies ApplyTierPolicy once to its merged diagnostics:
//
//   - A tier-keyed code gets the severity of its TierPolicy row at the project
//     tier. D (deferred) is a warning with deferred: true: evidence debt that
//     is reported and counted but never fails a check. Every tier-keyed
//     diagnostic carries requiredFrom, the tier from which it is an error.
//   - An open POA&M item with milestone "tier:<project tier>", a reason, a
//     dueDate and defers [{code, path?, ref?}] defers the diagnostics it names
//     (a warning with deferred and poamRef); naming a rank-0 code is
//     lifecycle.poam_defers_core (error). The defers are the one baseline of
//     accepted existing findings (see below).
//   - lifecycle.raise makes the named codes (or family.*) errors.
//   - The rank-0 core codes (CoreCodes: model.duplicate_id,
//     model.broken_reference, model.invalid_*, model.missing_*,
//     code.dangling_*, composition.cycle, composition.lock_*, the link
//     integrity codes, risk.acceptance_unrecorded,
//     acceptance.actor_not_person, the structural lifecycle.* codes, the
//     required-switch codes, the AI-credit and authority-evidence aviation
//     codes and composition.dependency_tier_unknown) are errors at every tier
//     and never deferred; a code the table does not key keeps its severity.
//   - Requirement links are strict from mvp whatever requirementLinks says;
//     requirementLinks: guided at mvp or above is
//     lifecycle.requirement_links_conflict (error). requirement.no_parent,
//     requirement.unsatisfied and link.aou_unverified are errors at every
//     tier with requirementLinks: strict.
//   - Only rank-0 and other untiered errors stop the AsciiDoc render
//     (RendersDespite); an error the tier policy sets fails the check, but the
//     document is still produced for reviewers (ADR-EMG-032).
//
// The codes that come with lifecycle: lifecycle.tier_decision_mismatch,
// lifecycle.requirement_links_conflict, lifecycle.poam_defers_core,
// lifecycle.invalid_tier and lifecycle.invalid_bundle (errors);
// lifecycle.requirement_unapproved (status draft or proposed),
// lifecycle.requirement_unverified (status not verified), verification.failed
// (a linked test result failed) and verification.gated_only (every linked test
// is environment gated); the safety bundle's lifecycle.aviation_profile_missing,
// lifecycle.software_level_missing, aviation.state_below_tier,
// aviation.authority_state_unevidenced and aviation.ai_actor_as_credit
// (ADR-EMG-035); and composition.dependency_below_tier (ADR-EMG-034).
// composition.dependency_tier_unknown, a dependency without a lifecycle tier,
// is a core error at every tier (ADR-EMG-073): ask the dependency's owner to
// declare lifecycle and release it. To accept a dependency below the system's
// tier, record an accepted risk with a complete acceptedBy that names the
// dependency alias in its dependencies field. engtrace --tier-gap <tier> and
// the MCP tool tier.gap list what a target tier would require.
//
// # Rule rollout and the deferred set
//
// A new rule reaches existing models in stages (ADR-EMG-095; the release
// convention is the doc comment of engineRollouts). Each rule has a Maturity;
// a rule that RuleRollouts does not list is enforced:
//
//   - off: not reported.
//   - warn: at most a warning; an error of the tier row becomes a warning, a
//     deferred row stays deferred; lifecycle.raise lifts the cap.
//   - enforce-new: the tier severity, except that a defers entry defers it,
//     even when the rule is an error at every tier: a finding is an error only
//     outside the deferred set.
//   - enforce: the tier severity and the POA&M defers of every rule
//     (tier-keyed codes and warnings only).
//
// The effective severity is the lower of the tier result and the maturity. A
// finding of a rule at warn or enforce-new carries maturity and location, and
// an uncovered error at enforce-new names in its remedy the defers entry that
// would cover it. A wrapper with rules of its own (the check tool of
// engineering-flow) passes them to ApplyTierPolicyWith. The maturity of each
// rule in each release is in CHANGELOG.md.
//
// The deferred set is the POA&M defers entries; there is no second baseline
// format. An entry names findings, never a rule, by code (the exact code;
// there is no family.* pattern), and by path (the diagnostic path as written,
// or its stable location: the path with every list position replaced by the
// ID of the item and without a line number, so requirements[3].status is
// requirements[REQ-A-007].status and internal/a.go:12 is internal/a.go, the
// location a diagnostic in rollout prints) or ref (the ID of an item on the
// stable location that the finding is at or below). An entry with a code
// pattern or without a location names a rule, not findings, and is
// lifecycle.poam_defers_pattern: it defers nothing and is an error at every
// tier. Nothing defers a core or gate code. The set is hard:
//
//   - An open item with defers needs a reason, a dueDate (the expiry) and, as
//     every item, a riskRef: without a dueDate it is
//     lifecycle.poam_defers_undated, without a reason
//     lifecycle.poam_defers_unreasoned, errors at every tier.
//   - An item past its dueDate defers nothing; with defers it is
//     lifecycle.poam_overdue, an error at every tier (without defers, an error
//     from product).
//   - An entry that matches no diagnostic of the complete check is
//     lifecycle.poam_defers_unused, an error at every tier. Bundle judges the
//     lifecycle.* entries; engws check judges every entry against its merged
//     list (validation, lint, composition, code scan, trace) with
//     UnusedDefers.
//   - enghealth check reports against the base revision, as
//     health.policy_weakened, a defers entry that names a finding no entry of
//     the same item named at the base, a later dueDate, a changed milestone
//     and a reopened item, so the set only shrinks unless an accepted
//     health.policyDecision records the growth. The entries are compared as
//     sets of findings, matched at the documents of the head (DeferCovers): an
//     entry is new only when no base entry of the item names every finding it
//     can name. Narrowing an entry (internal/a.go to internal/a.go:12, ref
//     FU-B to a path below FU-B), naming the same finding by its stable
//     location or its position, and removing an entry are no weakening;
//     widening one or adding one for another location is. An entry that names
//     a rule counts as new unless the base has the same entry. A defers path
//     names a file or a stable location, never a folder prefix: path crates/
//     defers nothing, so replacing it by entries for its files is a weakening,
//     and the message says the base entry named no finding.
package validate
