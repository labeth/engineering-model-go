# Rule rollout: the release convention

A rule that is new in a release, or an existing rule whose severity a release raises, must not turn
every existing project red at once (ADR-EMG-095). The engine rolls such a rule out through the
maturities `off`, `warn`, `enforce-new` and `enforce`, and existing findings are accepted with POA&M
defers, the one baseline of the model. The behaviour is described in the reference section
[Rule rollout and the deferred set](reference.md#rule-rollout-and-the-deferred-set); this page is the
convention a release follows.

## The convention

1. **A new rule ships at `warn` for one minor release.** Add the code to `engineRollouts` in
   `internal/validate/rollout.go` with `Maturity: MaturityWarn` and `Since: "v<major>.<next minor>"`.
   The CHANGELOG entry names the code, the release that promotes it and how to fix or defer a finding.
   During that release every finding is at most a warning; a project that wants it early lists the
   code in `lifecycle.raise`.
2. **The next minor release promotes it.** A rule that a POA&M item may defer moves to `enforce-new`:
   every finding is an error at its tier severity unless a defers entry (the exact code and a `path`
   or `ref`) of an open item with a `reason` and a `dueDate` defers it. A core or gate code (an error at every
   tier, `CoreCodes()` and `NonDeferrableCodes()`) goes from `warn` to `enforce`: nothing may defer it.
3. **A later minor release enforces it.** The code leaves `engineRollouts` and is added to
   `internal/validate/testdata/enforced-codes.txt`. From then on the POA&M defers of every rule apply
   (tier-keyed codes and warnings only); a defer of an untiered error defers nothing more.
4. **A rule that fires only on a new field a model has to opt into** cannot turn an existing model red.
   It needs no rollout: list it in `optInCodes` of `internal/validate/rollout_convention_test.go` with
   the field.
5. **A new rank-0 code whose warning would let what it forbids pass a gate** ships enforced. List it in
   `enforcedFromStart` of `internal/validate/rollout_convention_test.go` with the reason. The only one is
   `acceptance.actor_not_person` (ADR-EMG-230): an acceptance by an AI model, bot or agent is never a person's
   decision, and a warning would leave it recorded in the model as one. `acceptsFindings` is no gate input: it
   records, after the merge, an acceptance the owner gave where the block was raised (reference, Validation).

`off` is for a rule that is merged but not ready to report; it has the same one-minor limit as `warn`.

A release may keep a rule at its maturity for one more minor release only with a recorded decision that says why, and
it sets `Since` to that release, so the next release still has to promote it. v0.14 did so for the five rules of v0.13
(ADR-EMG-261, accepted): their findings need acceptance records that only the owners of the projects can write, and
the projects that consume the engine (the engineering-flow check tool and engineering-tool) moved to v0.14 with the Kani
evidence first. v0.15 promotes them as that decision says.

## What the tests hold

- `TestEngineRolloutsFollowTheReleaseConvention`: every row of `engineRollouts` is at `off`, `warn` or
  `enforce-new`, its `Since` is the latest release in `CHANGELOG.md` or the next minor, and no core or gate
  code is at `enforce-new`. When the release after `Since` adds its heading to the CHANGELOG, the row fails
  until it is promoted.
- `TestEveryNewRuleStartsInRollout`: every diagnostic code literal of the engine source (the families the
  tier policy tests scan; a literal that is a `.yml` or `.cue` file name is not a code) is an enforced code, a
  rule of `engineRollouts`, an opt-in code or a code enforced from the start; every enforced code is still
  emitted. A new code that skips the table fails the build.

## What a project does

- Read the CHANGELOG of the engine release it moves to: the rules at `warn` are the ones that become errors
  in the release after.
- Before the promotion, fix the findings, or accept the ones that existed before the rule with a POA&M item:

  ```yaml
  poamItems:
    - id: POAM-ROLLOUT-UNDATED
      riskRef: RISK-EXISTING-FINDINGS      # the accepted risk
      milestone: tier:product              # the project tier
      dueDate: '2027-03-31'                # the expiry: past it the item defers nothing and fails
      reason: 'The legacy interfaces predate the rule; their data objects are modelled by the due date.'
      status: planned
      defers:
        - {code: architecture.interface_without_data, path: 'authoredArchitecture.interfaces[IF-LEGACY]'}
  ```

  Each entry names findings, never a rule: the exact code (no `family.*`) and a `path` or `ref`. The
  `path` is the `location` the diagnostic prints in rollout; `ref` is the ID of an item on it. Adding the item is `health.policy_weakened`
  in `enghealth check` (with a health block) until an accepted `health.policyDecision` records it.
- An entry that no longer matches a finding is `lifecycle.poam_defers_unused` and an expired item is
  `lifecycle.poam_overdue`, both errors: the set only shrinks. An entry that names a rule (a code pattern, no `path`
  or `ref`) is `lifecycle.poam_defers_pattern`: at `warn` in v0.13 and v0.14 it still deferred as before (tier-keyed codes and
  warnings it covers) and was a warning; from v0.15 it defers nothing and is an error. An item with defers and no `dueDate` or no `reason` is `lifecycle.poam_defers_undated` or
  `lifecycle.poam_defers_unreasoned` (at `warn` in v0.13 and v0.14, errors at every tier from v0.15).
- The rules at `warn` in v0.13, kept at `warn` through v0.14 (ADR-EMG-261) and promoted in v0.15, are
  `lifecycle.poam_defers_undated`, `lifecycle.poam_defers_unreasoned`, `lifecycle.poam_defers_pattern` (a code pattern
  or code-wide defers entry of ADR-EMG-033; engineering-flow's `tier.mjs debt` has to write one located entry per
  finding), which are gate codes and went from `warn` to `enforce` (they left the table and are listed in
  `testdata/enforced-codes.txt`), `decision.acceptance_unrecorded` (an accepted `DEC-TIER-*` or `DEC-INFO-CLASS`
  decision without a complete `acceptedBy`; `enforce-new` from v0.15) and `acceptance.independence_missing` (an
  accepted risk or threat scenario whose `acceptedBy` has no `independence`; `enforce-new` from v0.15). A requirement that tightens an
  existing rank-0 code is a new code in rollout instead (`acceptance.independence_missing` beside
  `risk.acceptance_unrecorded`, ADR-EMG-230): a rank-0 code cannot be staged or deferred.
- The rules new at `warn` in v0.14 are the nine Kani proof rules (ADR-EMG-252, docs/kani-proofs.md):
  `verification.proof_unrecorded`, `verification.proof_stale`, `verification.proof_failed`, `verification.proof_missing`,
  `verification.proof_vacuous`, `verification.proof_unbounded`, `verification.proof_stub_unreasoned`,
  `verification.proof_unsafe_unproved` and `verification.proof_contract_unchecked`; they are at `enforce-new` from v0.15.
  A finding that existed before the promotion is accepted with a located defers entry like any other.
- The rules at `enforce-new` in v0.15 (the two acceptance rules and the nine Kani proof rules) are enforced from v0.16:
  they left the table and are listed in `testdata/enforced-codes.txt`, and a defers entry defers their findings only where
  they are tier keyed or warnings. None of them has a tier row: `decision.acceptance_unrecorded` and
  `acceptance.independence_missing` are errors at every tier that no defers entry defers, and the nine
  `verification.proof_*` rules emit warnings, which a located defers entry still defers.
- The requirement kind rules (ADR-EMG-275, [requirement-kinds.md](requirement-kinds.md)) are at `warn` in v0.16:
  `requirement.kind_unknown`, `requirement.deadline_missing`, `requirement.deadline_invalid`,
  `requirement.order_unresolved`, `requirement.foreach_unresolved`, `requirement.relational_evidence_missing` and
  `requirement.kind_mismatch_hint`. All but the hint fire only on the new opt-in fields, but they are staged all the same so
  that the models adopting the fields can clean up before their tier row (an error at product and operational) applies; the
  hint can fire on any existing requirement text. v0.17 is planned to promote them to `enforce-new`.
- The rules of the process and method documents (`process.*`, `method.*`, ADR-EMG-264, docs/process.md) fire only on
  `documents.process` and `documents.method`, which a model opts into, so they are opt-in codes and ship enforced.
- The rules of the strategy documents (`strategy.*`, `statement.verb_first`, `coherence.means_end`, ADR-EMG-292,
  [strategy.md](strategy.md)) fire only on `documents.needs`, `intelligence`, `strategy`, `measures`, `roadmap`,
  `capacity` and `traceLinks`, so they are opt-in codes and ship enforced; `strategy.link_claimed_only`,
  `statement.verb_first` and `coherence.means_end` are warnings. `model.prefix_reserved` (an ID whose prefix the
  strategy prefix registry gives to another document, or reserves) can fire on any existing model, so it is at `warn`
  in v0.17; v0.18 is planned to enforce it.
- The value checks of a field that is new in the release (the `independence` and `revision` of `acceptedBy`, an
  actor's `kind`) need no rollout: no released model writes the field.
- The load errors of the split documents (ADR-EMG-212, ADR-EMG-218) have no rollout for the project's own
  manifest: a model that does not load has no findings to stage, and the fix is one edit per kind. A published
  dependency is immutable, so a dependency manifest that names one path per kind is read as a list of that path
  permanently (composition from a registry or the module cache, git revisions; REQ-EMG-243). A dependency checkout that a
  workspace replacement provides is not published and must write lists (REQ-EMG-248).
- Every validation result applies the table: `Bundle` reports a rule at `warn` as a warning and a finding of a rule at
  `enforce-new` that a located defers entry of an open item of the tier defers as a deferred warning, so an exporter that
  gates on it does not fail on a rule in rollout or on a finding the model check accepts (REQ-EMG-249).
