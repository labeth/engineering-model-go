# Changelog

All notable changes to this project are documented here. The format is based on
[Keep a Changelog](https://keepachangelog.com/), and the project aims to follow
semantic versioning.

## [Unreleased]

## [0.22.0] — 2026-12-19: flow step raises and replay, datasheet records, hardware qualification

A minor release, breaking for a model whose POA&M defers entries defer findings of the three untiered rules it promotes.
The 14 rules at `enforce-new` since v0.21 are enforced (ADR-EMG-095): a finding of `process.step_group_unknown`,
`extension.target_unknown` or `extension.namespace_duplicate` that a POA&M defers entry deferred in v0.21 is an error, so
fix those findings before moving an engine pin to v0.22.0. The authoring contract stays `engineering-model.authoring.v12`;
the new fields (raises, datasheets and value sources, the qualification document) are optional, and an engine of v0.21.0
or older rejects a model that writes them, so move the engine pin before a model uses them.

### Added

- **A flow step states the events it raises, and the machines can be replayed along a flow (ADR-EMG-336,
  REQ-EMG-368 to REQ-EMG-373).** A flow step gains the optional `raises` list, the events (`EVT-*`, of
  `behavior.events` or `catalog.events`) that happen with the step, usually one, in the order they happen
  (`FlowStep.Raises`; omitted from YAML and JSON when empty, so the output of a model without it does not change).
  The composition qualifies the raises of a composed flow with the alias and checks an `alias::EVT` entry of a
  project step (`composition.unpublished_reference`); a raises entry counts as a use of the event for
  `behavior.event_unused`. The authoring contract stays `engineering-model.authoring.v12`, but an engine of v0.21.0
  or older rejects a step with `raises`: move the engine pin before a model writes it.
  - *Replay (Go API).* `engmodel.ReplayFlow(bundle, flowID, path)` starts every machine at its initial state and,
    for each event a step of the path raises, takes in each machine the transition from its current state whose
    `on` is the event. Each step gives the state of every machine before and after it, the transitions taken (event,
    machine, transition, from, to and the guard, which is not evaluated) and findings: `event_unhandled` (no
    transition of any machine is on the event), `event_ignored` (the machine has transitions on the event, none from
    its current state) and `transition_ambiguous` (several from the state; the first in model order is taken).
    `engmodel.FlowPath(bundle, flowID, FlowChoices{Start, Ways})` gives the path of the ways chosen at the forks (the
    step a way leads to, its `when`, `otherwise` or an onError step). Both read the model only.
  - *Rules, at `warn` in v0.22* (`engineRollouts`, ADR-EMG-095; enforce-new planned for v0.23; list a code in
    `lifecycle.raise` to have it at its own severity now). Each fires only on a raises entry, so a model without
    raises reports nothing new:
    - `behavior.raises_unknown_event`, an error at every tier once promoted: a raises entry that names no behavior
      or catalog event. Name a declared event, or declare it.
    - `behavior.raised_event_unhandled`, a warning: a raised event that no machine transition has as `on`. Add the
      transition, or drop the event from raises when no machine reacts to it.
    - `behavior.transition_unreached`, a warning, only in a model one of whose flow steps has a raises entry: a
      transition whose `on` event no flow step raises. Raise the event in the step where it happens, or remove the
      transition.

- **Datasheet records, and a source on each datasheet-derived value of a part (ADR-EMG-337, REQ-EMG-374 to
  REQ-EMG-381).** The electronics document gains the optional `datasheets`, records `DS-*` of the documents part
  values come from (`kind` datasheet, errata, reference_manual, app_note, standard or tool_export; `title`,
  `manufacturer`, `number`, `revision`, `date`, `url` and/or `file`, `sha256`, `covers`). A part names its
  `datasheet` and `docs`; each `supplyPins` entry, `thermal`, `regulator` and `i2c` takes the optional `source`
  {`doc` (default the part's datasheet), `page` (the PDF page index), `label`, `ref`, `row`, `quote`, `fromGraph`,
  `by` (human, ai or tool), `agent`, `verified` {`by`, `on`}}. The existing fields keep their meaning, and the JSON of
  a part without the new fields does not change. The authoring contract stays `engineering-model.authoring.v12`, but
  an engine of v0.21.0 or older rejects the fields: move the engine pin before a model writes them.
  - *Go API.* `ElectronicsModel.Datasheets`, `Datasheet`, `Part.Datasheet`, `Part.Docs`, `ValueSource`,
    `ValueVerified` and `engmodel.PartValueSources(bundle)`: each value group of each part with its path, source, the
    record it names and its evidence (`verified`: a tool's source or one a person verified; `unverified`; `assumed`:
    no source). It reads the model only.
  - *Rules, at `warn` in v0.22* (`engineRollouts`, ADR-EMG-095; enforce-new planned for v0.23), all warnings:
    - `electronics.datasheet_missing`: a part without `datasheet` with supply pin, thermal or regulator values whose
      source names no doc. A model of v0.21 with such parts reports one per part: name the datasheet record.
    - `electronics.value_unsourced`: a value group of a part with a datasheet without a source.
    - `electronics.datasheet_mismatch`: a part whose datasheet's `covers` its `mpn` matches none of, or, read with
      the schematic, a symbol whose `Datasheet` property names neither the `url` nor the `file` of its part's record.
    - `electronics.source_quote_missing`: a source with `by: ai`, not `fromGraph`, without a `quote`.
  - *Only a person verifies a value.* `electronics.source_verified_not_person`, an error at every tier on the new
    `verified` field (opt-in, no rollout): a `verified.by` that is an AI model, a bot, an agent login or an agent
    actor. `model.patch` refuses to write `verified` at any depth.
  - The planned next steps (the operating, absolute-maximum and characteristics values with their conditions, the
    circuit requirements of a datasheet and the checks that read them, and the quote checked against the pinned PDF)
    are listed in ADR-EMG-337.

- **Hardware qualification: certification bases, profiles and a qualification matrix tied to configurations
  (ADR-EMG-338, REQ-EMG-390 to REQ-EMG-400).** The optional `qualification` document (`documents.qualification`)
  holds `ladders` {`infoClass`, `exportClass`} (the organisation's classes, low to high), certification bases
  `CB-*` (the product, normally a hardware item of `kind: lru`; obligation, domain, authority, standards with editions
  and profiles, safety, workmanship, derating and parts policies, export determination and the current `baseline`
  {revision, firmware, enclosure}), profiles `ENV-*` (environment, emc or power, with conditions per standard clause:
  procedure, category, phase, a `quantity` only for a temperature, altitude or supply transient a check reads, a
  `levelRef` for everything else, `ports`, `applicable: false` with a `reason`), qualification items `QI-*` (a stable
  identity of requirements, condition, method, `board` or product scope, `port` and sensitivity `family`, with `runs`
  per configuration: `status` planned, claimed, passed, passed_with_deviation or failed, `by` {person, agent or tool},
  evidence pinned by revision, `acceptedBy`), deltas `DELTA-*` (a person's disposition of suspect items) and
  `sensitivity` rows `SENS-*` that an owner accepts. Suspect and carried over are derived, never written: a run is
  current when nothing in its item's scope changed since it ran (the product revision, firmware and enclosure
  against the baseline; each board's revision and the sha256 of its release `manifest.json`). A part takes
  `tempRangeC` {param, min, max, source, minSource, maxSource} (it moves onto the datasheet operating values of
  ADR-EMG-337 once they exist), `qualification` {grade, standard, screening, approval, channel, finish} and a
  structured `export`; a board `ambientMinC` and `internalRiseC`; a hardware interface `external`; a standard clause
  `family`. The authoring contract stays `engineering-model.authoring.v12`, but an engine of v0.21.0 or older rejects
  the document and the fields: move the engine pin before a model writes them. `examples/qualification` holds a
  small qualified unit and a shared module of standard catalogs (clause IDs and short titles of our own only).
  - *Go API.* `engmodel.BuildQualificationMatrix(bundle)`: each item with its runs, its state on the current
    configuration, what changed since a suspect result, the dispositions the accepted sensitivity rows propose, and
    the derived temperature envelope of each basis; `engmodel.QualificationDiagnostics(bundle)`.
  - *Rules, opt-in on the new document, errors at every tier:* `qualification.reference_unknown` (a field that names
    no record of a kind it takes) and `qualification.result_unaccepted` (a passed, passed_with_deviation or failed
    run without the complete acceptance of a person; an agent actor is `acceptance.actor_not_person`).
  - *Rules, at `warn` in v0.22* (`engineRollouts`, ADR-EMG-095; enforce-new planned for v0.23; tier row WWWEE unless
    noted): `qualification.part_temperature_outside_environment` (a part range that does not cover the operating
    temperature of a basis plus the internal rise, with the derived envelope and the parts that limit it),
    `qualification.item_suspect`, `qualification.requirement_unqualified` (a requirement verified by test or analysis
    that no passing and no suspect item settles), `qualification.condition_uncovered`,
    `qualification.part_not_approved`, `qualification.part_source_unauthorised`,
    `qualification.evidence_class_exceeds_model` (an error at every tier: content above the `Information class:` of
    DEC-INFO-CLASS held in the model instead of as an `xref`), `qualification.export_class_exceeds_product` and
    `qualification.export_pending` (a warning at tier product and operational). A model without the document
    reports nothing new.

### Changed

- **Breaking: the 14 rules at `enforce-new` since v0.21 are enforced (ADR-EMG-095).** As the v0.21 notes planned,
  they left the rollout table and are listed in `testdata/enforced-codes.txt`. Findings no longer carry
  `maturity: enforce-new` or a `location`, and their remedy no longer names a defers entry; the rollout table
  (`ruleRollouts` of the authoring contract) holds only the rules of v0.22.
  - Tier row WWEEE (a warning at poc and prototype, an error from mvp): `ownership.owner_missing`,
    `ownership.owner_unresolved` and `capability.fit_missing` (ADR-EMG-295, ADR-EMG-296), and
    `process.standard_edition_missing`, `process.flow_version_missing`, `process.flow_owner_missing`,
    `strategy.initiative_owner_missing`, `decision.draft` and `decision.draft_incomplete` (ADR-EMG-299). Fix a finding
    as the v0.21 notes say: name the owner as a record ID, the `fit` of the link, the standard's `edition`, the flow's
    `version` and `owner` or the initiative's `owner`, or write the missing parts of a draft and then decide it.
  - Tier row WWWEE (an error at product and operational): `decision.superseded_by_missing` and
    `decision.supersede_unlinked` (ADR-EMG-298). Fix a finding by naming the successor in `supersededBy` and listing the
    superseded decision in the successor's `supersedes`.
  - For these 11 tier-keyed rules nothing changes for a project that moves its pin: a finding keeps its tier severity,
    and a `defers` entry of an open POA&M item of the project tier still defers it to a warning, as for every tier-keyed
    code.
  - No tier row, an error at every tier: `process.step_group_unknown` (ADR-EMG-305), `extension.target_unknown` and
    `extension.namespace_duplicate` (ADR-EMG-300). A POA&M `defers` entry no longer defers a finding of them: an entry
    `{code: extension.target_unknown, path: …}` that deferred one in v0.21 now defers nothing, and the finding is an
    error. Fix a finding by naming a step group of the flow or adding it, by keying the extension data by an ID of the
    module, or by merging the two extensions of the namespace, then remove the entry.

### Model

- The repository owner accepted ADR-EMG-336 and approved REQ-EMG-368 to REQ-EMG-373 on 2026-12-19 and reviewed pull
  request #77; REQ-EMG-368 to REQ-EMG-373 are verified, with their linked tests and the RED checks of
  `scripts/red-checks/REQ-EMG-368.json` to `REQ-EMG-373.json` (`engws status-suggest`).
- The repository owner accepted ADR-EMG-337 and approved REQ-EMG-374 to REQ-EMG-381 on 2026-12-19 and reviewed pull
  request #78; REQ-EMG-374 to REQ-EMG-381 are verified, with their linked tests and the RED checks of
  `scripts/red-checks/REQ-EMG-374.json` to `REQ-EMG-381.json` (`engws status-suggest`).
- The repository owner accepted ADR-EMG-338 and approved REQ-EMG-390 to REQ-EMG-400 on 2026-12-19 and reviewed pull
  request #79; REQ-EMG-390 to REQ-EMG-400 are verified, with their linked tests and the RED checks of
  `scripts/red-checks/REQ-EMG-390.json` to `REQ-EMG-400.json` (`engws status-suggest`).
- The notes of REQ-EMG-347, REQ-EMG-348, REQ-EMG-352, REQ-EMG-354, REQ-EMG-357 and REQ-EMG-359 and the verification
  criteria of REQ-EMG-347, REQ-EMG-354, REQ-EMG-357 and REQ-EMG-359 say the enforce stage of the promoted rules (a
  tier-keyed finding that a POA&M defers entry defers to a warning, an untiered one an error that none defers); the
  repository owner approved these amendments on 2026-12-19, recorded in the notes.

### Tests

- The tests that held the `enforce-new` stage of the promoted rules hold `enforce`: no rollout row, the code listed in
  `testdata/enforced-codes.txt`, findings without maturity, a defers entry that defers a tier-keyed finding and does
  not defer an untiered one (`TestEnterpriseRulesAreEnforced`, `TestAccountabilityRulesFollowTheTier`,
  `TestExtensionRulesAreEnforced`, `TestProcessStepGroupIsEnforced`). `TestEnforcedEnterpriseRulesCarryNoMaturity`
  runs each library case of an enforced rule at mvp, so `ownership.owner_unresolved`, `decision.supersede_unlinked` and
  `strategy.initiative_owner_missing` are held by a behaviour test and not only by the table. The RED checks of REQ-EMG-357 and REQ-EMG-359 name
  the renamed test.

## [0.21.0] — 2026-12-18: conditions of flow ways, stack layers and placements, block designators

A minor release, breaking for Go consumers and for a model with findings of the rules it promotes. `FlowStep.Next` is
a list of ways, `FlowNext` (ADR-EMG-334): read the step IDs with `Next.Steps()`. The 14 rules at `warn` since v0.20 are at
`enforce-new` (ADR-EMG-095): fix their findings, or defer the ones that exist with a located POA&M defers entry, before
moving an engine pin to v0.21.0. The authoring contract stays `engineering-model.authoring.v12`; the new fields
(designators, conditions of flow ways, stack layers, continuum tiers and placements) are optional, and an engine of
v0.20.1 or older rejects a model that writes them, so move the engine pin before a model uses them.

### Added

- **A block states the reference designators of the parts it owns (ADR-EMG-333, REQ-EMG-361).** The
  electronics block gains the optional `designators` list (U1, J4, R1), so a reader of the model finds the block, and
  the hardware item or functional unit it realizes, of the connector a port names without reading KiCad or guessing
  from the buses that pass through it. The Go model gives the block of a designator,
  `ElectronicsModel.BlockOfDesignator(board, designator)` and `Block.HasDesignator`, and the block of a port's
  connector, `ElectronicsModel.PortBlock(port)` (its board from `ElectronicsModel.PortBoard(port)`: a port without a
  board has one only in a model of one board); the lists may be partial, so a designator no block states may still
  have a block in KiCad. The internal `model.IsConnectorDesignator` is the one definition of a connector reference (J,
  P or CN) and is now shared with `electronics.connector_pin_unmapped`. The authoring contract stays
  `engineering-model.authoring.v12`, but an engine of v0.20.1 or older rejects a block with `designators`: move the
  engine pin before a model writes the field. Four new codes, all opt-in on the
  new field, so they need no rollout and a model written before it reports nothing new at any tier:
  - `electronics.designator_duplicate`, an error at every tier: a designator that two blocks of one board state, or
    one block twice. Remove it from one of them.
  - `electronics.designator_block_mismatch`, an error at every tier, from the schematic: a designator that is no
    symbol of the board, or whose symbol is in another block (its own `EM_BLOCK`, else its sheet's). State it in the
    block that holds the symbol.
  - `electronics.designator_unused`, a warning at every tier: a connector designator that no port of the board names.
    Add the ports of the connector, or drop the designator. An IC or a passive needs no port.
  - `electronics.port_designator_unowned`, tier row WWWEE (a warning up to mvp, an error at product and operational):
    a port whose connector no block of its board states, on a board where a block states designators. Add the
    connector to its block's `designators`. A board whose blocks state none is not asked.

- **Flow steps state the condition of each way out, and units their layer, tiers and placement (ADR-EMG-334,
  ADR-EMG-335, REQ-EMG-362 to REQ-EMG-367).** Model fields for the views of the engineering tool; every field is
  optional, a model without them reports nothing new at any tier, and every new code is opt-in on its field, so none
  needs a rollout. The authoring contract stays `engineering-model.authoring.v12`, but an engine of v0.20.1 or older
  rejects a model that writes them: move the engine pin first. With the Go API change under Changed, this is a minor
  release.
  - *Conditions of a fork (ADR-EMG-334).* A `next` entry of a flow step is a step ID, as before, or a way with its
    condition: `{to: led-switched, when: led on or led off}`, or `{to: line-answered, otherwise: true}` for the way
    taken when no other condition holds; a `when` that is empty or only spaces is refused. A flow view labels each
    way with its condition. Three codes: `behavior.flow_condition_single_way` (a warning: a condition on the one way
    out of a step), `behavior.flow_condition_duplicate` (an error: two ways of a step with the same `when`, or two
    `otherwise`) and `behavior.flow_condition_partial` (a warning: a way without a condition at a fork where another
    way has one).
  - *Layers and deployment (ADR-EMG-335).* A functional unit states what is intrinsic to the product: `stackLayer`
    (hardware, hal, os, middleware or application; the cloud side reads hardware, IaaS, PaaS, services, SaaS),
    `deployableTo` (the LF Edge continuum tiers it can run on: constrained-device, smart-device, on-prem-dc,
    access-edge, regional-edge, central-dc) and `defaultContinuum`. Where it runs is the deployment of the project:
    deployment targets and hardware items state their `continuum` (a hardware item also its `stackLayer`), and
    `architecture.deployment` holds `placements` (`{place: units or groups, on: hosts}`, one ID or a list) outside a
    variant and in named `variants` (`{id, title, description, default, placements}`). A group places every unit of
    it, a composing project places `alias::FU-*` and `alias::FG-*` on its own hosts, and the `deployed_to`
    relationships and `hosts` lists count as placements outside a variant. `engmodel.UnitPlacements(bundle, variant)`
    composes a bundle with dependencies read-only (the lock is checked, never written, and cached modules are reused)
    and gives each unit's hosts, tiers and source (placement, default or none), the units of the dependencies
    included; a composition with an error finding other than one of the lock is an error that names its findings. A referenced element states its `continuum` or `with-users`; a software
    interface names the hardware interfaces (buses or network links) that carry it in `carriedBy`. Errors:
    `model.invalid_continuum`, `model.invalid_stack_layer`, `model.invalid_interface_carrier`,
    `architecture.placement_unknown`, `architecture.placement_host_unknown`, `architecture.variant_duplicate` and
    `architecture.variant_default_multiple`. Warnings: `architecture.placement_not_deployable` (a unit placed outside
    its `deployableTo`), `architecture.layer_hardware_unit` and `architecture.hardware_item_above_hal`. A placement
    of an `alias::` ID that no publication of the dependency shows is `composition.unpublished_reference`.

### Changed

- **Breaking for Go consumers: `FlowStep.Next` is a `FlowNext` (`[]FlowWay{To, When, Otherwise}`), not `[]string`
  (ADR-EMG-334).** Read the step IDs with `Next.Steps()` and the condition of each way from its `FlowWay`
  (`Condition()`, `Conditional()`); write a literal with `engmodel.NextSteps("a", "b")`. JSON and YAML write a way
  without a condition as its step ID, so the output of a model without conditions is unchanged; a JSON consumer of
  the bundle or of an MCP result sees `{"to", "when"}` or `{"to", "otherwise": true}` once a model writes a
  condition.
- **Breaking: the 14 rules at `warn` since v0.20 are at `enforce-new` (ADR-EMG-095).** As the v0.20 notes planned,
  they go from `warn` to `enforce-new`; none is a core or a non-deferrable code, so none goes straight to `enforce`. A
  finding now has its tier severity, and a rule without a tier row is an error at every tier, unless a located POA&M
  defers entry defers it. Findings carry `maturity: enforce-new`, and `enforce` is planned for v0.22.
  - Tier row WWEEE (a warning at poc and prototype, an error from mvp): `ownership.owner_missing`,
    `ownership.owner_unresolved` and `capability.fit_missing` (ADR-EMG-295, ADR-EMG-296), and
    `process.standard_edition_missing`, `process.flow_version_missing`, `process.flow_owner_missing`,
    `strategy.initiative_owner_missing`, `decision.draft` and `decision.draft_incomplete` (ADR-EMG-299). Fix a finding
    by naming the owner as a record ID (`ROLE-`, `ORG-`, `TEAM-`, `ACT-` or `STK-`), the `fit` of the link, the
    standard's `edition`, the flow's `version` and `owner` or the initiative's `owner`, or by writing the missing
    date, context, decision text and consequences of a draft and then deciding it (a decided decision without them
    is a core error).
  - Tier row WWWEE (an error at product and operational): `decision.superseded_by_missing` and
    `decision.supersede_unlinked` (ADR-EMG-298). Fix a finding by naming the successor in `supersededBy` and listing the
    superseded decision in the successor's `supersedes`.
  - No tier row, an error at every tier: `process.step_group_unknown` (ADR-EMG-305), `extension.target_unknown` and
    `extension.namespace_duplicate` (ADR-EMG-300). Fix a finding by naming a step group of the flow or adding it, by
    keying the extension data by an ID of the module, or by merging the two extensions of the namespace.

  Defer a finding that existed before with a `defers` entry `{code: <code>, path: <the location of the finding>}` (or
  `ref: <an item ID on the location>`) of an open POA&M item with milestone `tier:<project tier>`, a `reason` and a
  `dueDate`; a growing deferred set needs a `health.policyDecision`.

### Model

- The repository owner accepted ADR-EMG-333 and approved REQ-EMG-361 on 2026-12-17 and reviewed pull request #74;
  REQ-EMG-361 is verified, with its linked tests and the RED checks of `scripts/red-checks/block-designators.json`
  (`engws status-suggest`).
- The repository owner accepted ADR-EMG-334 and ADR-EMG-335 and approved REQ-EMG-362 to REQ-EMG-367 on 2026-12-18
  and reviewed pull request #75; REQ-EMG-362 to REQ-EMG-367 are verified, with their linked tests and the RED checks
  of `scripts/red-checks/REQ-EMG-362.json` to `REQ-EMG-367.json` (`engws status-suggest`).
- The notes of REQ-EMG-347, REQ-EMG-348, REQ-EMG-352, REQ-EMG-354, REQ-EMG-357 and REQ-EMG-359 and the verification
  criteria of REQ-EMG-354, REQ-EMG-357 and REQ-EMG-359 say the maturity of the promoted rules (an error at the tier
  severity that a located POA&M defers entry defers); these amendments are for the owner to review with this
  release.

### Tests

- The tests that held the `warn` stage of the promoted rules hold `enforce-new`: a finding is an error at its tier
  severity with `maturity: enforce-new`, and a located defers entry of an open POA&M item defers it to a warning
  (`TestEnterpriseRulesAreEnforcedForNewFindings`, `TestExtensionRulesAreEnforcedForNewFindings`,
  `TestProcessStepGroupIsEnforcedForNewFindings`, `TestAccountabilityRulesFollowTheTier`). The RED checks of REQ-EMG-357 and REQ-EMG-359 name the renamed test.

## [0.20.1] — 2026-12-15: `engws check` runs the node check wrapper

A patch release. No schema or authoring contract change: the authoring contract stays `engineering-model.authoring.v12`,
and no rule changes maturity (the rules at `warn` since v0.20 stay there; their promotion is still planned for v0.21).
The published contract of this repository's model has a minor impact (realizing requirements of CAP-EMG-SYSTEM-COMPOSITION
and CAP-EMG-ELECTRONICS added or changed), which in v0.x is a patch. Use `engws` v0.20.1 to run `engws check` over
checkouts that ship `.github/engmod-check.mjs`, and move an engine pin to v0.20.1 when a project runs `engkicad release`.

### Model

- ADR-EMG-332 (no CUE registry unless `CUE_REGISTRY` names one) and REQ-EMG-360 (the `CUE_REGISTRY` hint of a module
  fetch failure) with the threat scenario, attack vector, control, mitigation and verification of registry module
  requests. ADR-EMG-332, REQ-EMG-360 and the amendments of REQ-EMG-180 and REQ-EMG-181 were accepted or approved
  under the AI decides option (ADR-EMG-301) and are listed as `acceptance.ai_decided` for a person to audit.
- The AI decides option of the tier decision, with the risk record RISK-AI-DECIDES.
- `health.policyDecision` is DEC-HEALTH-REGISTRY-2026-12-15, and POAM-REGISTRY-DEFAULT-2026-12-15 defers the open
  verification of the registry control.

### Fixed

- **`engws check` runs the node check wrapper of the current engineering-flow template (REQ-EMG-180, ADR-EMG-072
  point 5).** The default exec mode looked only for the Go directory `.github/engmod-check`, so every project from the
  engineering-flow template 0.19 and later, which ships `.github/engmod-check.mjs` instead, was
  `engine.check_template_stale` and only `engws check --in-process` passed. A `.github/engmod-check.mjs` whose source
  names `--workspace-root` is now the repository's own check: it runs with `node` in the checkout, with the arguments
  and the allowlisted environment of the Go route, and wins over a Go directory. The Go directory is still used for
  older projects, and a checkout with neither check that takes the flag is still `engine.check_template_stale`.
  `ENGFLOW_TOOLS_HOME`, the machine cache of the tools the wrapper runs, joins the environment allowlist of both routes
  (REQ-EMG-068). `engine.pin_outdated` reads only the Go directory's `go.mod` and is not reported for the wrapper
  (REQ-EMG-181; comparing the pin of the wrapper's tools is an open item of ADR-EMG-072). A check that cannot start,
  such as the wrapper with no `node` on `PATH`, now fails its checkout with the start error instead of an empty line.
  The remedy of `engine.check_template_stale` reads "install the current check template (`.github/engmod-check.mjs`)",
  and the architecture model gains the check wrapper as a referenced element with its command-line interface.
- **`engws stage --serve` refuses a `file:` or `inline:` `CUE_REGISTRY` (REQ-EMG-080).** It merges route lists, and a
  registry configuration cannot be merged with routes, so the printed `CUE_REGISTRY` was not one CUE can parse. It is
  now refused before anything is staged; `engws stage` without `--serve` prints no `CUE_REGISTRY` and still runs.
- **`engkicad release` writes no manifest its own checks refuse (REQ-EMG-330).** The release checks read at most 4096
  files, sources and model records together. The writer stopped listing package files at 4096 without an error and did
  not count the sources and records. A larger package or manifest is now refused before the swap, and the previous
  package stays. A package that an earlier engine wrote past the limit has a manifest the release checks cannot read, so a
  rerun refuses to remove it: remove that release folder by hand before the rerun.

### Tests

- REQ-EMG-064: with `CUE_REGISTRY` unset, a warm module cache is reused in lock check mode and in the default write
  mode, and `ENGMOD_MODULE_CACHE=refresh` and lock regeneration fail with `composition.module_fetch_failed` and its
  `CUE_REGISTRY` hint.

## [0.20.0] — 2026-12-14: enterprise architecture kinds, release manifest v2 and no public CUE registry by default

### Added

- **Enterprise architecture documents (ADR-EMG-294, accepted; REQ-EMG-344 to REQ-EMG-346).** Two optional record
  documents hold the generic kinds of an enterprise architecture as checked records over `#RecordCore`: `enterprise`
  (`capabilityMaps` BCM-, `businessCapabilities` BCAP- with a level 1 to 6, a map, a parent and an operating model,
  `valueStreams` VS- with stages, `dataDomains` DD-, `orgUnits` ORG-, `applications` APP-) and `governance`
  (`obligations` OBL-, `principles` PRIN-, `policies` POL- with clauses, `guardrails` GR-, `decisionLevels` DRL-).
  A stage or clause is a part of its record, referenced as `VS-X/STAGE` or `POL-X/1` (`#PartRef`). `#RecordCore` gains
  `extRef` (the identity of a record in its source tool, `system:kind:ref`) and `xrefs`; an owner is `#OwnerRef` (a
  ROLE-, ORG-, TEAM-, ACT- or STK- record). `#Standard` gains `origin`, `owner`, `status`, `standardisation` and
  `extRef`; `#Decision` gains `authority` (`level`, `decider`), `supersedes` and `supersededBy`; `#DataObject` gains
  `domain`; a team may name an org unit as parent and an objective a business capability as target. Go types in
  `internal/model/enterprise_types.go`; the records join the strategy index and its reference checks.
- **Module kind `library`.** Reference data other modules depend on and link to: it needs only `catalog` and
  `decisions`, has no requirement switches and imports every dependency. Publications gain the `enterprise:` and
  `governance:` facets; a part is visible with its record (REQ-EMG-349). See the fictional workspace
  `examples/acme-enterprise` (a roles library with no dependencies, an enterprise architecture library that depends on
  it, and a delivery team that links to both with pinned trace links).
- **Owner, fit and supersede rules, in rollout at `warn` since v0.20 (REQ-EMG-347, REQ-EMG-348, REQ-EMG-352).**
  `ownership.owner_missing` (a record whose kind or level needs an owner names none, set or inherited from a parent
  business capability), `ownership.owner_unresolved` (an owner written as text) and `capability.fit_missing` (a link to
  a business capability says no fit) have tier row WWEEE (ADR-EMG-295, ADR-EMG-296); `decision.superseded_by_missing`
  and `decision.supersede_unlinked` have tier row WWWEE (ADR-EMG-298). All five are warnings in v0.20; promotion to
  `enforce-new` is planned for v0.21. Fix a finding by naming the owner, the fit or the successor, or defer it with a
  POA&M item; `lifecycle.raise` makes it an error now.
- **Enterprise records in the entity index, MCP and the Go facade (REQ-EMG-350, REQ-EMG-351).** `BuildEntityIndex`,
  `model.entity` and `model.list` return the records under their kinds; `graph.search` matches an `extRef` and returns
  it. `enterprise_api.go` aliases the record types with `ExtRef`, `XRef`, `DecisionAuthority`, `ModuleKindLibrary`,
  `HasRecordDocuments`, `OwnerPrefixes`, `EnterpriseDiagnostics` and `EnterpriseRemedy`.
- **Links of other documents to the enterprise records (ADR-EMG-299, accepted; REQ-EMG-353).** A strategy `serves` one
  record or a list; an option is `about` records; a goal `dependsOn` capabilities (`CAP-`, `BCAP-`) and is `realizedBy`
  policies (`POL-`); `motivatedBy` takes an obligation (`OBL-`); an objective says its `measure` in words; a process flow
  `realizes` value stages (`VS-X/STAGE`); a step `uses` capabilities, `follows` guardrails and `cites` whole standards; a
  value stage's `entry`, `exit` and `value` take one text or a list; decisions, standards, flows, phases, roles, tools and artifact
  types take an `infoClass`. An owner written as an ID is a checked reference on every record.
- **Accountability rules keyed by the tier, in rollout at `warn` since v0.20 (REQ-EMG-354).**
  `process.standard_edition_missing`, `process.flow_version_missing`, `process.flow_owner_missing`,
  `strategy.initiative_owner_missing`, `decision.draft` and `decision.draft_incomplete`, tier row WWEEE. Fix a finding by
  writing the field or deciding the draft, or defer it with a POA&M item; promotion to `enforce-new` is planned for v0.21.
- **Fields of the enterprise and governance records (ADR-EMG-302 to ADR-EMG-304 and ADR-EMG-306, accepted; REQ-EMG-355, REQ-EMG-356).**
  A value stream gains `category`, `group`, `valueProposition` and `stakeholders`; a value stage `extRef`, `refines`
  (stages of other value streams, `VS-X/STAGE` or `alias::VS-X/STAGE`, a checked reference) and `stakeholders`; a data
  domain `classes`, `home`, `scopes`, `markings`, `includes`, `excludes`, `concepts`, `why`, `createdBy` and `usedBy`
  (capabilities, `CAP-` or `BCAP-`, checked references), `placement` (`places`, `groups`), `platform`, `openQuestions`
  and `schemeMappings`; an application `userBase` and `applicationTypeReview`; an obligation `area`, `why`, `sources`
  (`#SourceLink`), `dates` (`#KeyDate`), `basis`, `confirmation` and `asks`. A reference that names nothing is
  `strategy.reference_unknown`.
- **Step groups of a process flow (ADR-EMG-305, accepted; REQ-EMG-357).** A flow gains `stepGroups` (`id`, `title`,
  `when`) and a step `group`. New rule `process.step_group_unknown` (a step whose group the flow does not define), in
  rollout at `warn` since v0.20, enforce-new planned for v0.21; fix it by naming a group of the flow or adding the group.
  A step group ID given twice is `process.duplicate_id`; a changed step group or a step moved to another group is a
  MINOR change of the flow version.
- **Extension document (ADR-EMG-300, accepted; REQ-EMG-358, REQ-EMG-359).** `documents.extensions`, optional for every
  module kind, keeps data a module's own tools need beside the model (colours, layout, ordering, code labels): per
  `namespace`, `module` data and `records` keyed by the ID of an entity of the module. The values pass through
  unchanged as `Bundle.Extensions` (`ExtensionDocument`); the engine never interprets them. New rules
  `extension.target_unknown` (a records key that names no entity of the module) and `extension.namespace_duplicate`, in
  rollout at `warn` since v0.20, enforce-new planned for v0.21; fix a finding by keying the data by an ID of the module or
  merging the two extensions. Extensions are not part of publications yet.

### Changed

- **The prefix registry gives `PRIN-` and `POL-` to the governance document**; they are no longer reserved. The
  decisions of this repository record the supersede chain of ADR-EMG-030.
- **The schema no longer requires `edition` of a standard, `version` and `owner` of a flow or `owner` of an initiative**
  (ADR-EMG-299); the accountability rules above report them, warnings in v0.20 and, once promoted, warnings below mvp
  and errors from mvp (tier row WWEEE). `decision.status`
  takes `draft`: a draft is not asked for a date, context, text or consequences as a core error but by
  `decision.draft_incomplete`. `process.decider_missing` gains tier row WWEEE: a warning below mvp, an error from mvp as
  before.
- **`capability.fit_missing` asks only trace links.** An application's `supports` may state a fit but need not.
- **Consumers upgrade first (ADR-EMG-294).** An engine before v0.20.0 rejects the new enterprise, governance and
  extension documents, the new decision, standard, data object, link, record, infoClass and step-group fields and the
  decision status `draft`, and requires a
  flow version and owner, a standard edition and an initiative owner. A project raises every engine pin to v0.20.0
  before a dependency publishes a release that uses them or leaves those fields out, and a producer states the minimum
  engine version in its release notes.
- **An owner ID of a strategy record is now resolved**; the atlas strategy example names `portfolio::ACT-PORT-EXECUTIVE`.
- **The release manifest is `engkicad-release/2` (ADR-EMG-324 as amended, R5).** `engkicad release` writes `manifest.json`
  with `model`: the sha256 of each variant of the board and of each part its BOM lines name, besides the files and
  sources. A part or variant edited after the release is `electronics.release_stale`, which names `part PART-…` or
  `variant …`, a record the model no longer has or a variant the manifest lacks. A package of format
  `engkicad-release/1` is still read: it has no model records, so the checks hold it as in v0.19, and a rerun of
  `engkicad release` replaces it with a format 2 package. A part a BOM line names that the model lacks is recorded with
  an empty hash, so adding it to the model later is a change, and a manifest of format 1 that carries model records is
  `release_incomplete`. A new field of the manifest is a new format version, and readers keep the old one; the hash is
  taken over the JSON form of the part or variant record, so a change of that form is a new format version too. Readers
  upgrade first: an engine before this release reads a format 2 package as `release_incomplete` and refuses to rerun
  over it, so a project moves every engine pin of its checks before it writes a format 2 package.
- **The electronics outputs have their own trigger (R12).** REQ-EMG-327, REQ-EMG-330 and REQ-EMG-338 are triggered by
  the new event `EVT-ELECTRONICS-OUTPUT-REQUESTED` (`engkicad bom`, `release` and the contract generators), with the flow
  `FLOW-ELECTRONICS-OUTPUTS` on `IF-CLI-ENGKICAD`, instead of the generation run. The notes of REQ-EMG-330 say how a
  rerun replaces a package.
- **No public CUE registry by default (REQ-EMG-047, REQ-EMG-064, REQ-EMG-068, REQ-EMG-080).** CUE resolves modules from
  its public registry (`registry.cue.works`) when `CUE_REGISTRY` is unset, and for every module that a `CUE_REGISTRY` of
  prefix routes only does not name; the engine no longer does. An unset or blank `CUE_REGISTRY` is `none`, and a
  `CUE_REGISTRY` of prefix routes only gets `none` as its default registry. A `file:` or `inline:` configuration is used
  as written; CUE still gives one without a `defaultRegistry` its public registry, so name it there (`none` for no
  registry). With no registry for a module, a dependency that is not replaced by a workspace checkout and that the module
  cache does not reuse (not cached, `ENGMOD_MODULE_CACHE=refresh`, or lock regeneration with `ENGMOD_WORK=off`) is
  `composition.module_fetch_failed`; with `CUE_REGISTRY` unset or blank its message says so and how to set it; lock check
  mode reuses a cached module without comparing its digest with a registry. To fetch from a registry, set `CUE_REGISTRY`
  (for example to `registry.cue.works` or the project's registry). The `engws` publication check resolves with the same
  default, and `engws stage --serve` ends the printed `CUE_REGISTRY` in `none` when the current one names no default, so
  a module that is not staged is not fetched from the public registry. A project whose engine pin is older keeps CUE's
  fallback until it moves the pin.

### Fixed

- **`quint verify` of a machine with one state (REQ-EMG-141, ADR-EMG-045 (12)).** `engquint` emitted the state of a
  one-state machine as a sum type with one constructor (`type State = | X`), which Apalache 0.62.4 cannot type-check once
  an action assigns it: `quint verify` failed with an internal error while `quint run` passed. The state of such a
  machine is now a string, `type State = str` with `pure val X: State = "X"`, so guards, effects, `in_state`,
  invariants and witnesses read as before. Modules of machines with two or more states are byte-identical. A committed
  one-state module is drift until `engquint generate` rewrites it.
- **A rerun of `engkicad release` removes only paths inside the release folder (REQ-EMG-330).** A previous manifest
  that lists an absolute path or a path whose `..` climbs out of the folder is refused and nothing is removed, as before. The swap now opens the
  release folder through an `os.Root` of the model folder and lists, removes, and renames through it, so a symlink put in
  inside the release folder after the check cannot lead a removal out of it, and none at it or above it out of the
  model folder; the manifest is removed last, and a failed swap returns no manifest and removes its staging folder
  through the same root. In v0.19.0 the files were removed by absolute path.

## [0.19.0] — 2026-12-12: KiCad electronics designs and board simulators

### Added

- **Board simulators (ADR-EMG-329 to ADR-EMG-331, REQ-EMG-339 to REQ-EMG-343).** The electronics document gains
  `simulators` (`SIM-`): per board a firmware emulator (`kind: firmware_emulator`, the real firmware binary on an emulated
  MCU) or a host board model (`kind: host_model`, the application on the host against simulated devices behind the HAL),
  either code of the project (`source: project`, `unit`) or an external tool (`source: external`, `tool` with `name`,
  `version` and `digest`, `config`, `covers`); parts gain `firmwareVisible`. The code of an in-project simulator carries
  `ENGMODEL-SIMULATES: <BRD-ID>: <part>, <part>`, which `internal/codescan` reads. Six new codes:
  `electronics.simulator_missing`, `simulator_part_uncovered`, `simulator_unit_missing` and `simulator_config_missing`
  (tier row D D W E E: not asked at poc and prototype, a warning at mvp, an error from product),
  `simulator_external_unpinned` (W W W E E) and `simulator_marker_unknown` (an error). A part needs a simulator when the
  firmware sees it: a fitted IC that is no rail regulator and is on a hardware interface, has an I2C address or shares a
  signal net with another such IC. `engkicad check` reports them; the code index has `simulator` items and the trace
  matrix a `simulators` row per simulator.
- **Generated hardware contract (ADR-EMG-328, REQ-EMG-336 to REQ-EMG-338).** `engkicad c`, `go`, `ts`, `py` and `sv`
  write the constants of the hardware interfaces (speeds, ports, I2C addresses) to `electronics.generate.c`, `.go`,
  `.ts`, `.py` and `.sv`, next to `engkicad rust`; `engkicad rules` also writes the `rules` path of each board, and
  `--check` fails on drift. Each generated file carries `ENGMODEL-OWNER-UNIT` (`electronics.generate.ownerUnit`) and
  `ENGMODEL-GENERATED: engkicad <subcommand>`, and each interface section `ENGMODEL-LINKS` with the HWIF ID and its data
  objects. A generated file is the contract and never the implementation: `architecture.interface_one_sided` still fires
  when only a generated file links an interface. Hardware interfaces gain `dataObjects`. Three new codes:
  `electronics.generated_marker_foreign` (the marker on a hand-written file or of another subcommand),
  `architecture.interface_data_unlinked` and `architecture.interface_data_undeclared` (tier row W W W E E). The code
  scanner reads the markers of a Rust module, a grouped Go var block, an exported TypeScript const and a SystemVerilog
  package; `.sv` files are scanned only for a model with the electronics document, so a model without it gets no new
  finding. The generators validate the electronics document first and write nothing on an error.
- **Electronics design package (ADR-EMG-323 to ADR-EMG-327, REQ-EMG-323 to REQ-EMG-335).** A board gains `pcb`,
  `project`, `rules`, `bom`, `revision`, `ambientC`, `variants` and `release`; parts gain `footprint`, `value`,
  `alternates`, `lifecycleDecision`, `thermal` and `regulator`; rails gain `board` and `supply`; ports gain `board`;
  hardware signals gain `openDrain`; verifications gain `measure`, `waivers` and the kind `release`; the document gains
  `mates`. The checks read the `.kicad_pcb` (footprint parity with the symbols and parts, pad nets, copper layers,
  outline), the kicad-cli DRC JSON report (unrouted, violation and schematic parity items at a tier-set severity, with
  waivers), the `.kicad_pro` net classes against the NC records, the kicad-cli BOM export of each variant, the variants,
  the release package against its manifest, the power tree with LDO dropout and junction temperature, pull-ups, decoupling,
  connector pin maps, board-to-board mates and constraint reasons (a constraint without reasons now loads and is
  `electronics.constraint_unreasoned`), with 27 new `electronics.*` codes. Constraints are `kicad_rule` trace items.
  `engkicad check` applies the tier policy. `engkicad bom` writes the normalized BOM `engkicad-bom/1` (JSON and CSV);
  `engkicad release` runs the kicad-cli exports of a board and writes `manifest.json` (`engkicad-release/1`); a rerun
  removes only the files the previous manifest of the same board lists, and the model folder or a folder with a source
  of the board is refused.
- **Electronics document (ADR-EMG-310, REQ-EMG-310 to REQ-EMG-322).** `documents.electronics` is a new optional document
  that models a KiCad design: boards (`BRD-`), blocks that own sheets (`BLK-`), ports that put an interface signal on a
  connector pin (`PORT-`), rails with a load budget (`RAIL-`), net classes (`NC-`), layout constraints with their reasons
  (`CON-`), parts with their identity, supply ratings and I2C address (`PART-`) and verifications (`VER-`: erc, drc,
  netlist, simulation, test, inspection). Hardware interfaces gain `speedHz` and `signals`; requirements gain
  `kind: parametric` with a `quantity` (`requirement.quantity_missing` follows the requirement kind tier row).
- **KiCad checks.** `internal/kicad` reads the `.kicad_sch` hierarchy (s-expressions) and the kicadxml netlist, inside the
  model folder, without symlinks and within limits (8 MiB per file, 512 sheet files, 32 levels, 256 nested lists, 4 Mi
  nodes). Connectivity comes from the netlist only. `internal/electronics` checks the design against the model through the
  sheet and symbol properties `EM_BLOCK`, `EM_IF`, `EM_REQ`, `EM_PART`, `MPN` and `Manufacturer`, with 23 `electronics.*`
  codes, each with a remedy and a rule doc in `docs/reference.md` (sheet and symbol ownership, marker links, swapped
  connector pins, interface nets, power inputs off a rail, rail budgets, supply voltages and parametric rail
  requirements, duplicate I2C addresses, part identity, stale netlists and stale generated files). They fire only on a
  model with the document, so none needs a rollout.
- **`engkicad`.** `engkicad check` prints the findings (exit 1 on an error); `engkicad rules` writes the `.kicad_dru` of
  the layout constraints and `engkicad rust` the Rust constants of the hardware interfaces (one `Pin` per port, named by
  port ID, and one address per I2C part); `--check` fails when a committed file drifts.
- **Hardware in the trace.** A block with parts is a `kicad_sheet` code item that implements the requirements allocated to
  it, and a symbol with a marker or a port a `kicad_symbol` item; the `VER-` verifications join the verification checks
  (erc and drc from the kicad-cli JSON report). A model with the document gets `interfaces` in the trace matrix, one row
  per hardware interface with its hardware, its software (code with `ENGMODEL-LINKS: HWIF-...`, Rust included) and a
  status, and `architecture.interface_one_sided` (tier row W W W E E) for an interface that only one side implements.
  Models without the document produce the same outputs as before.

### Changed

- **Breaking: `model.prefix_reserved` is enforced (ADR-EMG-293, ADR-EMG-095).** At `warn` in v0.17 and at `enforce-new`
  in v0.18, it left the rollout table and is listed in `testdata/enforced-codes.txt`, as the v0.18 notes planned. It is
  an error at every tier without a tier row, so a POA&M `defers` entry no longer defers a finding of it: an entry
  `{code: model.prefix_reserved, path: …}` that deferred one in v0.18 now defers nothing. Fix a finding by renaming the
  ID with a prefix of its own kind (the prefix registry, `stableIdentifiers.registry` of the authoring contract, lists
  the prefixes the strategy documents own or reserve). Findings no longer carry `maturity: enforce-new`, and the
  rollout table (`ruleRollouts` of the authoring contract) is empty.
- **The electronics rules need no rollout (ADR-EMG-095).** The new codes of ADR-EMG-310 to ADR-EMG-331 (`electronics.*`,
  `architecture.interface_one_sided`, `architecture.interface_data_unlinked`, `architecture.interface_data_undeclared`,
  `model.invalid_hardware_data_object` and `requirement.quantity_missing`) fire only on a model with
  `documents.electronics`, on the hardware interface fields or on `kind: parametric`, which no earlier release had, so
  they ship at the tier rows their decisions set and not at `warn`. A model without the electronics document gets the
  results of v0.18, and its SystemVerilog files are not scanned.

## [0.18.0] — 2026-12-11: the AI decides option

### Added

- **The AI decides option (ADR-EMG-301, REQ-EMG-301 to REQ-EMG-304).** The accepted tier decision that
  `lifecycle.tierDecision` names may hold the lines `AI decides: yes` and `AI decides risk: RISK-<ID>`. When that risk is
  accepted by a person (status `accepted` or response `accept`, with a complete, resolving `acceptedBy`), an AI agent may
  accept a decision with `acceptedBy` `{actor: <the agent>, date, statement: <rationale and options considered>, role:
  ai-decides, independence: same-model}` and approve a requirement (status `approved` with a notes line
  `AI approved: <agent> <YYYY-MM-DD>`). Each such record is `acceptance.ai_decided`, a warning that lists it for a person
  to audit. Even with the option on, an AI agent never accepts a risk, a threat scenario, a `DEC-TIER-*` or
  `DEC-INFO-CLASS` decision or a decision whose text has an `AI decides` line: those stay `acceptance.actor_not_person`,
  as does an AI acceptance without `role: ai-decides`; an AI-decided acceptance with a person's independence is
  `model.invalid_acceptance`. A bot account and an actor of kind `system` are not AI agents. The option has three
  states. Turned off by an explicit `AI decides: no` line, records dated on or before the tier decision's acceptance
  date are `acceptance.ai_decided_while_off` (warning, review them), and later or undated ones do not count
  (`acceptance.actor_not_person`, or `lifecycle.requirement_unapproved` for a requirement). Never on (no `AI decides`
  line, another value, or `AI decides: yes` whose risk is not, or no longer, accepted by a person), no record of an AI
  agent counts, whatever its date: each stays `acceptance.actor_not_person`, so a model that never opted in keeps the
  rule of earlier releases. To turn the option off and keep the records made while it was on, write `AI decides: no`
  and have the person accept the tier decision again. Both new codes fire only on records a model opts into, so they
  need no rollout. `AcceptanceRefs.Resolves` stays person-only: a `decisionRef` to an
  AI-decided decision resolves no risk acceptance.

### Changed

- **Breaking: `model.prefix_reserved` is at `enforce-new` (ADR-EMG-293, ADR-EMG-095).** At `warn` in v0.17, it is an
  error at every tier unless a located POA&M defers entry defers the finding, as the v0.17 notes planned. It is neither
  a core nor a non-deferrable code, so it goes from `warn` to `enforce-new`, not straight to `enforce`. Fix a finding
  by renaming the ID with a prefix of its own kind (the prefix registry, `stableIdentifiers.registry` of the authoring
  contract, lists the prefixes the strategy documents own or reserve), or defer one that existed before with a
  `defers` entry `{code: model.prefix_reserved, path: <the location of the finding>}` of an open POA&M item with
  milestone `tier:<project tier>`, a `reason` and a `dueDate`. Findings carry `maturity: enforce-new`; `enforce` is
  planned for v0.19.
- **Breaking: the seven requirement kind rules are enforced (ADR-EMG-275, ADR-EMG-095).** `requirement.kind_unknown`,
  `requirement.deadline_missing`, `requirement.deadline_invalid`, `requirement.order_unresolved`,
  `requirement.foreach_unresolved`, `requirement.relational_evidence_missing` and `requirement.kind_mismatch_hint`, at
  `enforce-new` in v0.17, left the rollout table and are listed in `testdata/enforced-codes.txt`, as the v0.17
  convention planned. Each keeps its tier row: the six resolution codes are errors at product and operational and
  warnings up to mvp; `requirement.kind_mismatch_hint` stays a warning at every tier. Fix a finding by correcting the
  kind fields the code names (a known `kind`, a `deadline` for a bounded response, a catalog or behavior event in
  `until` and `after`, a catalog term in `forEach`, `evidence` for a relational requirement) or, for the hint, by
  setting the kind the text states or `kind: reaction`. They are tier-keyed codes, so a located POA&M defers entry
  (`{code: requirement.deadline_missing, ref: REQ-…}`) of an open item of the project tier still defers a finding, as
  for any tier-keyed code; the deferred set is no longer limited to findings of a rule at `enforce-new`. Findings no
  longer carry `maturity: enforce-new`.

## [0.17.1] — 2026-12-09: the strategy API

### Added

- **Strategy API (REQ-EMG-300).** The root package `engmodel` exports the strategy record types of `Bundle` as aliases in
  `strategy_api.go` (`NeedsDocument`, `StrategyDocument`, `Goal`, `RoadmapDocument`, `TraceLink` and the others, with the
  shared `InfoClass`, `Provenance`, `Target`, `Scope` and `RecordCore`), so another Go module can name and read the
  strategy records. It wraps the engine's strategy code: `HasStrategyDocuments`, `NewStrategyIndex` (`StrategyIndex`,
  `StrategyRecord`, `StrategyRef`), `StrategyPrefixes` and `PrefixRuleOf` (`PrefixRule`), `VerbFirst`, `StrategyRemedy`
  and `StrategyImportDiagnostics` (`StrategyImport`), with the constants `ModuleKindStrategy`, `TraceLinkDelivers`,
  `TraceLinkProvidedBy`, `WantBucket` and `WantDecision`. No validation rule changes.
- **Facade aliases of the health, machine and code coverage types.** `model_api.go` adds `ManifestHealth`,
  `HealthBaseline`, `HealthThreshold`, `HealthOverride`, `HealthWaiver`, `HealthGuide`, `HealthCodeDoc`, `Machine`,
  `MachineState`, `MachineTransition`, `MachineVariable`, `MachineInvariant`, `MachineGuide`, `MachineOperatorDoc`,
  `CodeCoverage` and `CodeExemption`, which `Bundle` and `AuthoringContract` reached without an alias. A facade test now
  walks the model roots and fails when a reachable engine type has no root alias.

## [0.17.0] — 2026-12-09: strategy documents and a README and reference generated from the schema

### Added

- **Strategy documents (ADR-EMG-293, REQ-EMG-293 to REQ-EMG-299).** Seven optional documents hold the strategy of a module
  as checked records: `needs`, `intelligence`, `strategy`, `measures`, `roadmap`, `capacity` and `traceLinks`, each with
  its CUE schema and Go types (`model.NeedsDocument` and the others), over the common blocks `#RecordCore` (every record
  has `id` and `infoClass`), `#InfoClass`, `#Provenance`, `#Target`, `#Scope` and `#PeriodDate`. A module of
  `kind: strategy` needs only `catalog`, `decisions` and `strategy`, has no requirement switches and composes over the
  system models it links to; publications gain the `strategy:` facet. The schema comments in `internal/model/schema/` describe the
  records and rules; see the new fictional module `examples/atlas-industries/repos/company-strategy`. The README's
  Strategy family and `docs/data-model.md` draw the 35 strategy record kinds and their reference fields, generated from
  `#StrategyDocument` and the other strategy definitions (`go run ./cmd/engdatamodel`); a picture leaves out the
  references of the common fields (`source`, `evidencedBy`, `provenance.sources`, `scope.subject`, `horizon`), which
  `docs/data-model-full.md` draws.
- **Strategy rules, opt-in.** `strategy.duplicate_id`, `strategy.reference_unknown` (a wrong prefix or an ID nothing
  defines), `strategy.dependency_undeclared`, `strategy.reference_unpublished` (composed pass), `strategy.link_type_mismatch`,
  `strategy.link_version_mismatch` and `strategy.link_review_unrecorded` are errors; `strategy.link_claimed_only`,
  `statement.verb_first` and `coherence.means_end` are warnings. They fire only on the strategy documents. Each code,
  and `model.prefix_reserved`, has its row in `validate.RuleDocs` and its remedy in `validate.StrategyRemedy`, so
  `docs/reference.md` lists them.
- **Prefix registry.** The authoring contract lists, in `stableIdentifiers.registry`, the prefix, record kind and
  documents of every strategy record and reserves `NSET-`, `MIS-`, `CRD-`, `CMP-`, `CMO-`, `TEC-`, `OPP-`, `THEME-`, `PRIN-`,
  `POL-`, `INT-` and `WS-`. `model.prefix_reserved` reports an ID with a registry prefix outside its document; it is at
  `warn` in v0.17.
- **Strategy in the entity index and MCP.** `BuildEntityIndex` lists the strategy records under their own kinds and
  each trace link as an edge of type `trace_link` (via the link type), also to a dependency capability; `graph.search`,
  `model.entity` and `model.list` return them.

### Changed

- **Breaking: the authoring contract is `engineering-model.authoring.v12`**, `DocumentKinds` lists the strategy
  documents and the Bundle holds them. The aviation example renames `OBJ-CUSTOMER-001` and `GAP-COVERAGE-001` to
  `AOBJ-CUSTOMER-001` and `CGAP-COVERAGE-001`, whose prefixes the registry gives to the strategy documents.

- **A short, approachable README.** The README now explains the project in pictures: the data model by family, how
  it fits a larger agentic engineering ecosystem, what you get and a verified quick start. The full technical
  reference moved to [docs/reference.md](docs/reference.md).
- **`docs/` holds only generated files (REQ-EMG-292).** `go run ./cmd/engreference` writes
  [docs/reference.md](docs/reference.md) from the code: every described diagnostic with its severity by tier and
  remedy, the required model switches, the tier policy, the rule rollout, the schema versions, every command with the
  text it prints for `-h` and the MCP tools; and `docs/health-report.schema.json`, the published copy of the schema
  `internal/health` embeds. `-check` (run by `scripts/validate-all.sh`) fails on a stale file, and
  `TestDocsHoldsOnlyGeneratedFiles` on any file in `docs/` that no generator writes. The hand-written guides moved into
  the CUE schema comments (printed by `docs/data-model.md`), the package docs (`go doc`), the `-h` text of every command
  and decision consequences. Every command answers `-h` with exit status 0 and a guide. Go API: `validate.RuleDocs`,
  `mcp.Server.Tools`.
- **`engmcp` works with common MCP clients without a bridge (REQ-EMG-007).** It reads newline-delimited JSON-RPC, the
  stdio transport of the MCP specification, besides `Content-Length` framed messages, and answers each message in the
  framing it came in (the 8 MiB limit applies to both). An `initialize` request without
  `initializationOptions.modelPath` loads `engmod.yml` of the directory the server was started in when it is a regular
  file (not a symlink); an explicit `modelPath` still wins, and without either the server has no model as before. Go
  API: `mcp.Server.SetDefaultModelPath`.
- **The seven requirement kind rules are at `enforce-new` (ADR-EMG-275, ADR-EMG-095).** `requirement.kind_unknown`,
  `requirement.deadline_missing`, `requirement.deadline_invalid`, `requirement.order_unresolved`,
  `requirement.foreach_unresolved` and `requirement.relational_evidence_missing`, at `warn` in v0.16, are errors at product and
  operational unless a located POA&M defers entry defers the finding (`{code: requirement.deadline_missing, ref:
  REQ-…}`), as the v0.16 notes planned. They fire only on the opt-in kind fields, so a model that writes
  none is unchanged. `requirement.kind_mismatch_hint` is at `enforce-new` too, but its tier row is a warning at every tier,
  so it stays a warning: set the kind the text states, or `kind: reaction`. Findings carry `maturity: enforce-new`.
- **`enghealth` passes `GIT_CEILING_DIRECTORIES` to git (REQ-EMG-156).** The git child of the code health check still gets
  an allow-listed environment only; the ceiling is added because it can only stop git from searching above the
  directories it lists, never point it at another repository. A model directory below a home directory that is itself
  a git work tree is then reported as not a git repository when the ceiling says so.

### Fixed
- **`engdoc` creates its output directory (REQ-EMG-003).** `--out generated/ARCHITECTURE.adoc` failed in a fresh checkout
  until `generated/` existed. `engdoc` (`--out`, `--decisions-out`) and `engtrace`, `engnaf`, `engoscal`, `engsysml`,
  `engstruct`, `engdragon` and `englobster` now create the directories above an output file
  (`cliflags.WriteOutputFile`); `engview`, `engtrlc`, `engair`, `enggemara`, `engquint` and `engprocess` already did.
- **A schema error names the record and the field (REQ-EMG-046).** A missing required field in one list item, such as
  a `#Standard` without `edition`, was reported as `#ProcessDocument.process.standards.1.edition: incomplete value`
  with schema positions only. The load error now starts with one line per field in error inside a list item with an `id`: the
  file and line (of the field, or of the item for a field it does not write), the item path and id and what is wrong
  (a value that none of the values of an enumeration matches is one line with that value, not one per branch),
  `model/process.yml:18:5: process.standards[1] (STD-EXSEC): required field edition is missing; add it to the
  record`, above the CUE details. The load stays strict: a document that does not decode is still not loaded, as the
  schema is closed and the runtime types have no partial record to report findings on.
- **The tests no longer depend on what lies above `TMPDIR`.** Fifteen tests in `cmd/enghealth`, `internal/composition`,
  `internal/engws`, `internal/health`, `internal/integration` and `internal/mcp` failed when `TMPDIR` was inside a git work
  tree or below an `engmod.work.yml`, and the composition tests among them wrote their module caches into that
  workspace's `.engmod/modules`. They now say what they need with `testutil.NoGitAbove` (`GIT_CEILING_DIRECTORIES`),
  `testutil.NoWorkspace` (`ENGMOD_WORK=off`) and `testutil.WorkspaceBoundary` (an `engmod.work.yml` without
  replacements in the model directory, for the tests of an unset `ENGMOD_WORK`), or set `HOME` for the `engws` root
  search. `go test ./...` passes with `TMPDIR` set to a directory of a checkout inside a model workspace.

### Model

- REQ-EMG-286 writes `kind: reaction`: it says *within* about the deadline checks it generates, not about its own response
  time, so it no longer gets `requirement.kind_mismatch_hint`.

## [0.16.0] — 2026-12-07: requirement kinds and C/C++ trace markers

### Added

- **Requirement kinds beyond EARS reactions (ADR-EMG-275, REQ-EMG-275 to REQ-EMG-279, issue #36).** A requirement takes the
  optional fields `kind` (`reaction`, the default when absent, `invariant`, `bounded-response`, `liveness` or `relational`),
  `forEach` (a catalog term), `deadline {bound, unit, clock}` (a positive number, a catalog term and an `Integer` machine
  variable, `MACHINE-ID.variable` or the bare name of the one machine variable that has it), `until` and `after` (catalog or
  behavior events) and `evidence` (`test`, `translation-validation`, `analysis`). The EARS text stays the source and
  ears-lint-go is unchanged; every field is optional, so every existing model stays valid. See
  [docs/requirement-kinds.md](docs/requirement-kinds.md).
- **Seven requirement kind rules, in rollout at `warn` in v0.16.** `requirement.kind_unknown`, `requirement.deadline_missing`,
  `requirement.deadline_invalid`, `requirement.order_unresolved`, `requirement.foreach_unresolved`,
  `requirement.relational_evidence_missing` and `requirement.kind_mismatch_hint` (a requirement without `kind` whose text says
  always, never, shall not, eventually or within; `kind: reaction` answers it). Their tier row is W W W E E; while at `warn`
  they are warnings at every tier (`lifecycle.raise` lifts the cap), and v0.17 is planned to promote them to `enforce-new`,
  which makes them errors at product and operational. A model whose texts say one of the hint words gets the hint as a
  warning in this release.
- **`behavior.requirement_unmodeled` knows the kinds.** A `kind: invariant` requirement needs a machine invariant that lists it
  (`appliesTo` does not count, and a model without a machine is asked too); a `kind: relational` requirement is exempt.
- **Outputs.** `requirements.get` returns the fields and the effective `kind`; the architecture document lists them in the
  requirement section; `TRACE-MATRIX.json` rows carry `kind`, `forEach`, `deadline`, `until`, `after` and `evidence`; each is
  left out when the requirement does not write it. Go API: `engmodel.RequirementDeadline`, `engmodel.RequirementKindOf` and the
  `RequirementKind*` and `RequirementEvidence*` constants; `internal/model` adds `ResolveMachineVariable` for the Quint
  generator.
- **Quint checks for the requirement kinds (issue #36, REQ-EMG-285 to REQ-EMG-291).** `engquint` generates a check for
  each requirement kind (the fields of the entry above; docs/requirement-kinds.md):
  `kind: invariant` is checked by the `inv_` val of the machine invariant that lists it; `kind: bounded-response` adds
  the clock its `deadline.clock` names (a step counter when the machine has no such variable), a deadline monitor
  `dl_<req>` and the check `deadline_<req>`, run and verified like an invariant; `kind: liveness` becomes the temporal
  property `live_<req>` under weak fairness of `step`, which `engquint check` verifies with `quint verify
  --backend=tlc` (TLC from the jar of the pinned Apalache distribution, no download; Apalache cannot check fairness)
  and reports as `not checked in run mode` in run mode; `forEach` quantifies the checks over its catalog set;
  `until` and `after` add the scope history `sc_<req>`, and the requirement's invariants hold inside the scope only;
  `kind: relational` generates no Quint and is reported as such. `engquint generate` and `engquint check` print what
  covers each such requirement (`QuintRequirementCheck`). A model whose requirements use none of these fields
  generates byte-identical modules.
- **C and C++ trace markers (REQ-EMG-010).** The code scan reads `.c` with the C grammar and `.h`, `.hh`, `.hpp`,
  `.hxx`, `.cc`, `.cpp`, `.cxx` with the C++ grammar: `TRLC-LINKS`, `ENGMODEL-LINKS`, `TRACE-ID`, `TRACE-PART-OF` and
  `ENGMODEL-OWNER-UNIT` in `//` and `/* */` comments attach to the following function definition (`Class::method`,
  templates, in-class members, operators, destructors) or named class/struct/union/enum. Function definitions with a
  body require `TRLC-LINKS` like the functions of the other languages; files under `tests/` are test-only and
  file-level verification sources. Syntax the grammar cannot read outside a function body (macros, compiler
  extensions) is the warning `code.parse_error` at its line. Declarations carry the language `c` or `cpp` (`DeclarationLanguageForPath`). `enghealth` does
  not read C or C++ (`LanguageForPath` is unchanged).

### Changed

- The authoring contract is `engineering-model.authoring.v11`: the requirement field set gains the kind fields, the field set
  `requirementDeadline` and the enums `requirement.kind` and `requirement.evidence` are new.
- **Breaking: the two acceptance rules and the nine Kani proof rules are enforced (ADR-EMG-230, ADR-EMG-252,
  docs/rule-rollout.md).** `decision.acceptance_unrecorded`, `acceptance.independence_missing`,
  `verification.proof_unrecorded`, `verification.proof_stale`, `verification.proof_failed`, `verification.proof_missing`,
  `verification.proof_vacuous`, `verification.proof_unbounded`, `verification.proof_stub_unreasoned`,
  `verification.proof_unsafe_unproved` and `verification.proof_contract_unchecked`, at `enforce-new` in v0.15, left the
  rollout table and are listed in `testdata/enforced-codes.txt`, as the v0.15 notes planned. None of them has a tier row.
  The two acceptance rules are errors at every tier, poc to operational, and a located POA&M defers entry no longer defers
  them: a model with an accepted `DEC-TIER-*` or `DEC-INFO-CLASS` decision without a complete `acceptedBy`, or an accepted
  risk or threat scenario whose `acceptedBy` has no `independence`, now fails the model check until the owner records the
  acceptance. The nine Kani proof rules emit warnings at every tier, which a located defers entry still defers, so their
  findings do not fail a model. Findings no longer carry `maturity: enforce-new`.

### Fixed

- A marker in a one-line block comment (`/* TRLC-LINKS: REQ-X-1 */`) no longer keeps the closing `*/` in its last value.
- A `TRLC-LINKS` value may have several segments before its number (`REQ-YD-HLR-001`), as model requirement ids and
  the verification scan already allow; before, the code scan reported it as `code.invalid_trlc_link`. The C source
  of the DAL-C example is now scanned and links its two requirements this way.
- **`behavior.requirement_unmodeled` also asks complex EARS requirements (REQ-EMG-172).** A requirement the EARS lint
  classifies as complex and whose parse has a While clause (precondition) or a When or If clause (trigger), such as
  `While ..., when ...`, `Where ..., when ...` or `Where ..., if ...`, is at least as stateful as an event-driven or
  state-driven one and must now be modeled by a machine too. A complex requirement of Where clauses only is a feature
  and stays exempt; a lone `If ..., then ...` (unwanted behaviour) is unchanged. Models with such requirements and no
  machine coverage get new warnings (errors at the top tier).
- **`engtrace`, `engview` and the exporters validate the model composed, as `engdoc` does (REQ-EMG-065,
  REQ-EMG-066).** The validation gate of `engtrace`, `engair`, `englobster`, `engquint` and `engtrlc`
  (`exportgate.ValidationGate`) and the view generation of `engview` validated the bundle without its dependencies,
  so a reference to a published dependency element (`sdk::IF-SDK-HAL` in a relationship such as `depends_on` or
  a flow step, also through a workspace replacement) was a
  `model.broken_reference` and `engtrace` exited 1 before writing the matrix, while `engdoc` accepted the same model.
  They now resolve the composition and validate against the dependencies' published entities
  (`composition.ValidateComposed`, moved out of the AsciiDoc generator); an unpublished reference is reported once,
  as `composition.unpublished_reference`.
- **A relative `--code-root` is relative to the current directory (REQ-EMG-010).** The CLIs passed it to the library,
  which resolves a relative code root against the model directory, so `engdoc --model model/engmod.yml --code-root .`
  scanned `model/` only and silently reported none of the code findings (`code.owner_unresolved`,
  `code.unit_unlinked`, ...), and a code root that did not exist fell back to the module root. `engdoc`, `engtrace`,
  `engoscal` and `enggemara` now resolve it against the current directory and stop with status 2 when it does not
  exist. The library options keep their model-relative meaning.
- **`composition.workspace_path_escape` explains itself (REQ-EMG-049).** A workspace replacement must stay inside the
  directory of `engmod.work.yml`, with symlinks followed; this is deliberate, since the workspace file redirects every
  dependency. The message now names the path as written, where it resolves, the workspace directory and the fix (put
  the workspace file in a common parent of the checkouts), and the README says why a workspace file in `/tmp` or a
  checkout reached through a symlink out of the workspace is refused.
- **A marker block attaches to every named Rust item (REQ-EMG-010).** The Rust scanner knew functions, structs and
  impl blocks only, so `TRLC-LINKS`/`ENGMODEL-LINKS` above an `enum` (above or below its `#[derive(..)]`), a `static`,
  a `const`, a `type` alias, a `union` or a `trait` was reported as `code.trace_unattached` and linked nothing. These
  items are now declarations a marker attaches to (none of them requires `TRLC-LINKS`), as
  docs/code-linking-best-practices.md already listed.
- **`engkani` reads a check whose name holds spaces (REQ-EMG-254, REQ-EMG-257).** A check of the code under proof
  such as `<u8 as core::ops::Add>::add.arithmetic_overflow.1` did not match the check line pattern, so its
  `Status: UNREACHABLE` line was read as the status of the check before it, and a passing harness assertion was
  reported as vacuous. The check name now runs to the end of the line.

### Model

- REQ-EMG-275 to REQ-EMG-279 and REQ-EMG-285 to REQ-EMG-291 are implemented and deferred for the human review by
  POAM-HUMAN-REVIEW-2026-12-07, recorded by the accepted policy decision DEC-HEALTH-HUMAN-REVIEW-2026-12-07, which
  `health.policyDecision` names.

## [0.15.1] — 2026-12-04: deferral fixes

### Model

- `DEC-TIER-OPERATIONAL` records the repository owner's acceptance of 2026-11-13 (`acceptedBy`), so POA&M item POAM-DECISION-ACCEPTANCE-2026-12-03 is removed; the owner reviewed the 41 requirements the review of 2026-12-03 marked clean (DEC-REQUIREMENT-REVIEW-2026-12-03).

### Fixed

- The stable location of a finding now also drops a list of line numbers (`crates/x/src/y.rs:12,34,56` becomes
  `crates/x/src/y.rs`), as it already did for `:line` and `:line:column`. Before, a located `defers` entry for a file
  matched a `code.missing_trlc_link` finding only while that file had exactly one unlinked function, so per-file
  deferrals broke whenever a line moved (REQ-EMG-221).
- **`enghealth check` compares the POA&M defers as sets of findings (REQ-EMG-223).** A defers entry of the head was
  compared with the base as written, so rewriting it to name fewer or the same findings (a file narrowed to a line of
  it, an item's position instead of its stable location, a path below a ref) was reported as `health.policy_weakened`.
  An entry is now new only when no entry of the same item at the base names every finding it can name, with the
  matching that defers a finding (`validate.DeferCovers`, at the documents of the head); widening an entry or adding
  one for another location is still a weakening, removing one never is. The message counts `entry(ies)`, not
  `diagnostic(s)`. A defers `path` names a file or a stable location, never a folder prefix: replacing `path: dir/`
  by entries for its files stays a weakening, and its message now says that the base entry named no finding.

## [0.15.0] — 2026-12-03: process and method documents

A breaking change for Go consumers, and for a model with findings of the rules this release promotes: the authoring
contract is `engineering-model.authoring.v10`. The new rules fire only on the new opt-in documents, so they need no rollout.
The fourteen rules at `warn` since v0.14 are promoted (docs/rule-rollout.md): the three POA&M gate codes are enforced, the two
acceptance rules and the nine Kani proof rules are at `enforce-new`. Fix their findings, or defer the ones that exist with
a located POA&M defers entry, before moving an engine pin to `v0.15.0`.

### Added

- **Process and method documents (ADR-EMG-264, REQ-EMG-263, REQ-EMG-264).** `documents.process` and `documents.method`
  are optional documents of every module, with closed CUE schemas (`schema/process.cue`, `schema/method.cue`): flows
  `PROC-*` with a version per flow, steps local to their flow (`FLOW/STEP`, `alias::FLOW/STEP`) of kind action, decision,
  checkpoint, ci-check, subflow or handoff with a performer (role, kind person, agent or ci, level A0 to A4, acceptedBy,
  reverse), RAPID, inputs and outputs, criteria with checker and evidence, event types, successors, branches, target,
  lock and standards mappings; roles `ROLE-*`, tools `TOOL-*`, artifact types `ATY-*` with owner and link templates,
  standards `STD-*` with clauses in the standard's own form, phases `PH-*`, statements of applicability; method bindings
  `MB-*` with skills, agents, checks, CI jobs, guidance, coverage, gap and method mappings. A module of `kind: process`
  needs only `catalog`, `decisions` and `process` and has no requirement switches. See `docs/process.md`.
- **Process publications and imports (REQ-EMG-268).** Publications gain the `process:` and `method:` facets; a process
  or method reference to a dependency resolves it without a subsystem (a module of kind process resolves every
  dependency), publishes it through the union of its selected publications and locks it. `ComposedSystem.Imports` holds
  the imports.
- **Process rules with remedies (REQ-EMG-265 to REQ-EMG-267).** The checks of the process design (6.6):
  `process.role_unknown`, `process.dependency_undeclared`, `process.reference_unpublished`, `process.decider_missing`,
  `process.decider_multiple`, `process.rapid_not_person`, `process.accepted_by_missing`, `process.reverse_missing`,
  `process.step_unknown`, `process.flow_unknown`, `process.target_missing`, `process.clause_unknown`,
  `process.clause_ambiguous`, `process.standard_unknown`, `process.artifact_type_unowned`,
  `process.artifact_type_unlinkable`, `process.artifact_type_unknown`, `process.tool_unknown`, `process.phase_unknown`,
  `process.not_applicable_unreasoned`, `process.mapping_confirmed_by_agent`, `process.mapping_confirmation_incomplete`,
  `process.mapping_confirmation_stale`, `process.duplicate_id`, `method.step_unknown` (errors) and
  `process.mapping_without_evidence` (warning). They fire only on the opt-in documents (`optInCodes`).
- **Coverage per standard (REQ-EMG-269).** Each clause is covered, partly, gap, n/a or external from the mappings and the
  statements of applicability, rolled up through subflows and filtered by tier, bundles and confirmed mappings.
- **`engprocess` and the process projection (REQ-EMG-270, REQ-EMG-272).** `engprocess export` writes
  `engmod-process-projection/1` (modules, phases, roles, tools, artifact types, flows with steps, method bindings,
  standards with clauses, applicability, mappings, coverage, unbound steps, diagnostics; every reference canonical,
  `<module path>::ID`); `engprocess coverage` writes the coverage; `engprocess gemara` one Gemara mapping document per
  standard. `examples/process-family` is a four-module example whose projection the gauntlet regenerates.
- **Flow versions (REQ-EMG-271).** `engprocess versions --base <ref>` and `engws release-check` report
  `process.flow_version_unbumped` for a flow whose version bump is smaller than its changes need, and release-check
  `process.module_version_too_small` for a tag that bumps less than the largest flow change.
- **Go API and MCP tools (REQ-EMG-273, REQ-EMG-274).** `LoadProcessProjection`, `ProjectProcessBundle`,
  `BuildProcessProjection`, `EncodeProcessProjection`, `ProcessCoverage`, `DiffProcessFlow`, `DiffProcessFlows`,
  `CheckProcessFlowVersions`, `ProcessGemaraMappingDocuments` and the `ProcessProjection*` types; the MCP tools
  `process.flow`, `process.step`, `process.criteria`, `process.clauses` and `process.coverage`.

### Changed

- **Breaking for Go consumers:** `model.ResolveDocumentFiles` takes the module kind; the CUE manifest schema requires
  the system documents by module kind; `AuthoringContract` is `engineering-model.authoring.v10` with the process
  document kinds, publication sections and prefixes (`PROC`, `ROLE`, `ATY`, `TOOL`, `MB`, `STD`, `PH`).
- **Breaking: the POA&M gate codes are enforced (ADR-EMG-095, ADR-EMG-261).** `lifecycle.poam_defers_undated`,
  `lifecycle.poam_defers_unreasoned` and `lifecycle.poam_defers_pattern`, at `warn` in v0.13 and v0.14, go from `warn` to
  `enforce` (a gate code is never deferred, so they skip `enforce-new`): they leave `RuleRollouts()` and are errors at every
  tier. An open POA&M item with defers needs a `dueDate` and a `reason`, and **a defers entry with a code pattern
  (`family.*`) or without a `path` or `ref` defers nothing any more**: write one entry per finding with the exact code and a
  `path` (the `location` of the finding) or a `ref`. A model that relied on a code-wide entry sees the findings it covered
  again.
- **Breaking: the acceptance rules are at `enforce-new` (ADR-EMG-230, ADR-EMG-261).** `decision.acceptance_unrecorded` (an
  accepted `DEC-TIER-*` or `DEC-INFO-CLASS` decision without a complete `acceptedBy`) and `acceptance.independence_missing`
  (an accepted risk or threat scenario whose `acceptedBy` has no `independence`), at `warn` in v0.13 and v0.14, are errors
  unless a located defers entry defers them (`{code: decision.acceptance_unrecorded, ref: DEC-TIER-…}`). The fix is the
  record of the person who accepted: `acceptedBy` with `actor`, `date`, `statement` (or `decisionRef`) and `independence`;
  an agent never writes it. `enforce` is planned for v0.16.
- **Breaking: the nine Kani proof rules are at `enforce-new` (ADR-EMG-252).** `verification.proof_unrecorded`,
  `verification.proof_stale`, `verification.proof_failed`, `verification.proof_missing`, `verification.proof_vacuous`,
  `verification.proof_unbounded`, `verification.proof_stub_unreasoned`, `verification.proof_unsafe_unproved` and
  `verification.proof_contract_unchecked`, at `warn` in v0.14, are errors at their tier severity unless a located defers
  entry defers them (docs/kani-proofs.md). `enforce` is planned for v0.16.
- **`Bundle` applies the deferred set of a rule at `enforce-new` (REQ-EMG-249).** A finding of a rule at `enforce-new` that an
  exact defers entry of an open POA&M item of the project tier defers is a deferred warning naming the item in `Bundle`, as
  in `ApplyTierPolicy`, so an exporter or generator that gates on `Bundle` (NAF, SysML, OSCAL, Structurizr, Threat Dragon)
  no longer fails on a finding the model check accepts. Before, only the `warn` cap applied there; no engine rule was at
  `enforce-new` until this release.
- The examples record the acceptance of their `DEC-TIER-MVP` decisions (`acceptedBy` of `@example-owner`), so they stay
  green under `decision.acceptance_unrecorded`.

### Model

- `DEC-TIER-OPERATIONAL` of this repository has no `acceptedBy`: POA&M item POAM-DECISION-ACCEPTANCE-2026-12-03 (due
  2027-01-31) defers its `decision.acceptance_unrecorded` by `ref`, as ADR-EMG-261 states, until the owner records the
  acceptance. ADR-EMG-261 records the promotion. The item grows the deferred set against the base revision; `enghealth check`
  accepts it under the accepted `DEC-HEALTH-HUMAN-REVIEW-2026-12-03` that `health.policyDecision` names, whose text records
  only POAM-HUMAN-REVIEW-2026-12-03, so the owner reviews this item with the release (or records the acceptance, which
  removes it).

## [0.14.1] — 2026-12-02: Kani proof soundness fixes

A patch release. No model or contract change: the authoring contract stays `engineering-model.authoring.v9`. A requirement
whose only passing Kani harnesses are vacuous is no longer `proved`, and `verification.proof_missing` (still at `warn`) can
now report Rust-realized requirements that a machine invariant lists. Move an engine pin to `v0.14.1` when a project has
Kani harnesses.

### Fixed

- **A vacuous Kani run no longer proves a requirement (REQ-EMG-253, REQ-EMG-257).** A current successful run of a
  harness that states no property, or whose run has an unsatisfiable cover or an unreachable assertion or cover of its
  own (assumptions that exclude every input), now has the harness result `vacuous` instead of `pass`. It is no evidence:
  the requirement is not `proved` and gets no `analysis` evidence method. Before, only the `verification.proof_vacuous`
  warning showed it, and the requirement counted as proved.
- **`verification.proof_missing` no longer skips requirements a machine invariant lists (REQ-EMG-256).** Quint
  evidence proves the modeled machine, not the Rust code that realizes the requirement, so a Rust-realized requirement
  with `analysis` needs a linked harness either way. The rule is still in rollout at `warn`.
- The `engkani` binary is no longer tracked in the repository and is ignored like the other tool binaries.

## [0.14.0] — 2026-12-01: Kani proofs as verification evidence, and the workspace fixes of the composed check

A minor release below v1. No breaking change for a model: the authoring contract stays `engineering-model.authoring.v9`
(no model field changes; the rules text and `ruleRollouts` grow). Every new rule is in rollout at `warn`, so no existing
project turns red. The Go API adds `TraceProofRef`, `TraceProofCovers` and the proof fields of `TraceRow`, `TraceSummary` and
`TraceDelegatedStatus`. It replaces the unreleased 0.13.1: its two fixes are part of this release. Move an engine pin to
`v0.14.0` when a project has Kani harnesses or a workspace stages a checkout of the engine.

### Added

- **Kani harnesses are verification of kind proof (ADR-EMG-252, REQ-EMG-252).** A function with `#[kani::proof]` or
  `#[kani::proof_for_contract(f)]` (also through `#[cfg_attr(kani, ..)]`) is a harness: a test entry point with
  `Symbol.Proof`, never implementation. Items under `#[cfg(kani)]` (outer, or inner `#![cfg(kani)]`) are test-only.
  `#[kani::requires]`, `#[kani::ensures]` and `#[kani::modifies]` of a production function stay production code and are
  recorded as its contracts (`Symbol.Contracts`, `Declaration.Contracts`). Before, a harness counted as production code,
  so a requirement it proved showed as implemented, not verified. Code health counts harnesses as test code.
- **Proof-linked and proved in the trace (REQ-EMG-253).** The harnesses of a Rust file verify through one check of kind
  `proof` (`VER-INF-PROOF-*`). A trace row lists its harnesses under `proofs` with their result (`pass`, `failed`, `stale`,
  `unrecorded`), the verdict, check counts, covers and unwind bound of the run, and sets `proofLinked`; it is `proved`
  (with `analysis` in `evidenceMethods`) only when a linked harness has a current passing recorded run. The summary counts
  `proofLinked` and `proved` (left out when zero); a dependency requirement verified only by harnesses has the delegated
  status `proof-linked`. MCP `trace.matrix` returns the fields; `tests.forRequirement` lists the harnesses under `proofs`,
  apart from the tests.
- **`engkani record` writes the Kani run record (REQ-EMG-254).** It parses the output of one `cargo kani` run of one crate
  (Kani 0.68, regular and terse format) and writes `generated/kani/results.json` (schema `engmod-kani-results/1`): one row
  per harness with crate, harness path, file and line, verdict, checks, failed and unreachable checks, covers, failed
  descriptions, vacuous checks, the unwind bound (attribute or `--default-unwind`) and the sha256 of the crate sources. It
  never runs Kani. Exit 1 when a harness failed (recorded), 2 for usage errors and cut logs. `engkani` is its own command,
  as `engquint` is for Quint.
- **Record checks (REQ-EMG-255) and `verification.proof_missing` (REQ-EMG-256).** `verification.proof_unrecorded` (no row),
  `verification.proof_stale` (the crate changed since the run) and `verification.proof_failed` (the current run failed; the
  requirement then also fails as `verification.failed`, which names the harness). `verification.proof_missing`: a
  requirement with `analysis` realized in Rust that no harness links and no machine invariant lists; it replaces the
  `kani.proof_missing` of the engineering-flow check tool.
- **Proof quality rules (REQ-EMG-257 to REQ-EMG-260).** `verification.proof_vacuous` (no assertion or cover, or an
  unsatisfiable cover or unreachable own assertion in the run), `verification.proof_unbounded` (a loop without
  `#[kani::unwind]` or a recorded bound), `verification.proof_stub_unreasoned` (a `#[kani::stub]` without a soundness
  comment), `verification.proof_unsafe_unproved` (an `unsafe fn` of a crate with harnesses that no harness reaches) and
  `verification.proof_contract_unchecked` (contracts no `proof_for_contract` checks). How to write a harness that counts:
  [docs/kani-proofs.md](docs/kani-proofs.md).
- **All nine `verification.proof_*` codes are in rollout at `warn`** (`RuleRollouts()`); `enforce-new` is planned for v0.15.
  A project fixes the findings or defers the existing ones with located POA&M defers entries before then.

### Changed

- **Product and operational apply the same engineering rules: a stale exception entry is an error at product (ADR-EMG-263,
  proposed).** `health.baseline_stale`, `code.exemption_unused` and `code.state_suppression_unused` (an entry of a health
  baseline, of `codeCoverage.exempt` or an `ENGMODEL-NOT-A-STATE` comment that matches nothing) were a warning at product and
  an error at operational; their row is now `WWWEE`, an error at product as at operational. Operational adds only deployment
  and operation. **A product model with such an entry fails the check after the upgrade**; the fix is to remove the entry. The
  other rows that are a warning at product and an error at operational are unchanged and listed in ADR-EMG-263 for a later
  decision.
- **The facade `LoadBundle` attaches the CODE identifier index (REQ-EMG-262).** The root `LoadBundle` read the documents
  only, so `ValidateBundle` of its bundle rejected every `CODE-*` reference (`sourceRefs`, mappings, control verifications)
  that the engine's own check accepts, and a consumer had to call `GenerateFromFile(manifest, "")` for the engine's verdict.
  It now attaches the lazily built index of the model's code scope, as every generator of the engine does, so
  `LoadBundle` and `ValidateBundle` give the engine's result. The index is built on the first `CODE-*` reference validated.
  No public name is added (`WithCodeIndex` stays internal: one call gives the validated bundle, and a consumer cannot forget
  a second step). A bundle of `LoadBundleAtRef` or one built in memory has no index, as before.
- **The five rules of v0.13 stay at `warn` through v0.14 (ADR-EMG-261).** `lifecycle.poam_defers_undated`,
  `lifecycle.poam_defers_unreasoned`, `lifecycle.poam_defers_pattern`, `decision.acceptance_unrecorded` and
  `acceptance.independence_missing` were planned to be promoted in v0.14; their findings need acceptance records and
  located defers entries that only the owners can write, so the promotion moves to v0.15 (enforce for the three lifecycle
  codes, enforce-new for the two acceptance codes). Their `since` is v0.14; docs/rule-rollout.md allows such an extension
  only with a recorded decision.

### Fixed

- **A checkout of the engine can be staged (REQ-EMG-250).** The repository's own `cue.mod/module.cue` had no `source` field, so
  `engws stage` refused a workspace with a checkout of the engine (`cue.mod/module.cue has no source field`), as `cue mod publish`
  does. It now declares `source: kind: "git"`, and a test holds that the file passes the stage precondition. The README module
  example shows the field. The engine writes no module file for a project; a project's own module file still needs the field
  (`cue mod edit --source git`).
- **`engws sync` and `engws status` name the checkouts they assumed published (REQ-EMG-251).** A clean checkout at its tag
  whose version the registry cannot answer (no `CUE_REGISTRY`, a route to `none`, a failing registry) still counts as published,
  so an offline developer is not forced into local mode; before, sync then printed only `0 local` and the registry note. Now one
  line names each such checkout with its module path and tag and the fix: `note: publication not checked, assumed published and
  not local: <repo> (<module> <tag>), …; run engws sync --all to use the local checkouts (engws pin <repo> for one), or set
  CUE_REGISTRY to a registry engws can reach`. A local checkout is never named; with `--all`, or a registry that answers, there is
  no such line. The help and the README section on `engmod.work.yml` describe `sync --all`, `pin` and `unpin`.
- **The untagged reason names a release tag that is not the model version (REQ-EMG-261).** A checkout whose HEAD carries a
  release tag other than `v<module.version>` (a model version that lags the release or Go module tag) is local, as before;
  its reason now names the tag it is at and the fix (`set module.version to the released version or tag the release
  v<module.version>`), so a consumer that pins the release tag knows why it composes the published module and not the
  checkout. Text only.

### Model

- REQ-EMG-250 to REQ-EMG-262 are new, implemented with linked tests and RED checks of their mutations
  (`scripts/red-checks/engws-module-sync.json`, `scripts/red-checks/kani-proofs.json`,
  `scripts/red-checks/facade-code-index.json`). ADR-EMG-252 (Kani proof evidence) and ADR-EMG-261 (the extended warn stage)
  are accepted by the owner; ADR-EMG-263 (the stale exception rows) is proposed. The interface `IF-CLI-ENGKANI` and the data
  object `DO-KANI-RUN-RECORD` are new. The requirements stay implemented until a person reviews them: POA&M item
  POAM-HUMAN-REVIEW-2026-12-01 defers their `lifecycle.requirement_unverified`, and the accepted
  DEC-HEALTH-HUMAN-REVIEW-2026-12-01, which `health.policyDecision` names, records the growth of the deferred set for
  `enghealth check`.

## [0.13.0] — 2026-11-30: Split model documents, staged rule rollout and acceptance records

A minor release below v1 (a minor bump allows a contract change). **Breaking for every model and Go consumer:** `documents.<kind>` in `engmod.yml` must be a list (`requirements: [model/requirements.yml]`); the `Bundle.*Path` fields are replaced by `Bundle.Sources`; the authoring contract is `engineering-model.authoring.v9`. Published dependencies that still name one path per document keep loading. New rules start at `warn` in this release (see `docs/rule-rollout.md`); `acceptance.actor_not_person` is enforced from this release. Move every engine pin to `v0.13.0` together with the manifest change.

### Added

- **New rules roll out in stages (ADR-EMG-095, REQ-EMG-220 to REQ-EMG-225).** Each rule has a maturity: `off`, `warn`,
  `enforce-new` or `enforce`. `RuleRollouts()` (and `rules.ruleRollouts` of the authoring contract) lists the rules below
  `enforce`; every other rule is enforced. The effective severity is the lower of the tier result and the maturity: `warn`
  caps an error at a warning unless `lifecycle.raise` names the code; at `enforce-new` a finding is an error only outside the
  deferred set, its POA&M defers entries, which defer it even when the rule is an error at every tier. A finding in rollout carries `maturity` and `location`. A wrapper with rules
  of its own passes them to `ApplyTierPolicyWith`. Release convention (docs/rule-rollout.md, held by
  `TestEngineRolloutsFollowTheReleaseConvention` and `TestEveryNewRuleStartsInRollout`): a new rule that can fire on an
  existing model ships at `warn` for one minor release, the next minor promotes it to `enforce-new` (`enforce` for a core or
  gate code), a later minor enforces it.
- **The POA&M defers are the baseline of accepted existing findings.** There is no second format. A defers entry names
  findings by their **stable location** (the path with list positions replaced by item IDs and without a line number): `path`
  is the path as written or its stable location, and `ref` is the ID of any item on it (before: a requirement only).
  `UnusedDefers` is exported, and `engws check` judges every defers entry against its merged list.
- **`lifecycle.poam_defers_undated` and `lifecycle.poam_defers_unreasoned`** (new, in rollout at `warn` in this release,
  errors at every tier from v0.14): an open POA&M item with defers and no `dueDate`, or no `reason`. A POA&M item has a new
  field `reason`: why the deferred findings are accepted until the `dueDate`. Set both.
- **`acceptance.independence_missing`** (new, in rollout at `warn` in this release, `enforce-new` from v0.14): the
  `acceptedBy` of an accepted risk or threat scenario has no `independence`. Add `independence: author` (the person who
  accepted wrote what they accept) or `independence: other-person`, or defer an existing finding with a POA&M item before
  v0.14. The rank-0 `risk.acceptance_unrecorded` does not ask for it, so an existing accepted risk is not an error at once.
- **An architecture actor takes an optional `kind`**: `person`, `agent` or `system`. An acceptance by an `ACT-*` actor of kind
  `agent` or `system` is `acceptance.actor_not_person`.
- **Published dependency manifests are read as published** (REQ-EMG-243). The composition reads every published dependency
  (OCI fetch, module cache) with `LoadPublishedBundle` / `LoadPublishedCanonicalBundle`: a dependency released before documents
  were lists names one path per kind and still composes, permanently, because a published version is immutable. The dependency
  confinement reads such an entry the same way. A project's own `engmod.yml` and a dependency checkout that a workspace
  replacement provides must write lists (REQ-EMG-248: a local checkout is not a published version). Upgrade order: an engine
  before this release cannot read a dependency release that writes lists, so a consumer moves its engine pin first (ADR-EMG-212).

### Changed

- **Breaking: acceptance records name a person, an independence and a revision (ADR-EMG-230, ADR-EMG-238, REQ-EMG-230 to 245).**
  `acceptedBy` (`AcceptanceRecord`) gains `independence` (required: `author` or `other-person`, the values of a person on an
  approval line; the review values `same-model` and `other-model` are `model.invalid_acceptance` in an acceptance), `role` and
  `revision` (a full 40 or 64 hexadecimal git commit or tree SHA). Every accepted risk and threat scenario must add
  `independence` (`acceptance.independence_missing`, at `warn` in this release). An invalid `independence` or `revision` is
  `model.invalid_acceptance`. `actor` is the person who accepted (an `ACT-*` actor, an `@login` or a name): an AI model id
  (also `qwen*`, `cursor`, `o3`, `devin-ai`, `kimi-k2`), a provider/model form, a bot account or an `@login` with a bot or agent
  word (`@ci-bot`), an engineering-flow agent (also written `@ef-implementer`), an agent actor ID or an `ACT-*` actor of kind
  `agent` or `system` is the new rank-0 error `acceptance.actor_not_person`. It is enforced from this release, with no `warn`
  stage: an acceptance by an AI model, bot or agent is never a person's decision, and a warning would leave it recorded as one.
- **Breaking: an acceptance counts only when it can be relied on.** `AcceptanceRefs.Resolves` takes the risk: a risk with an
  `owner` counts only when the owner accepted it, a risk with `acceptsFindings` only with a `revision`, and a `decisionRef` only
  through a decision whose own `acceptedBy` resolves. The Gemara policy (`risks.accepted`) and the accepted scopes and
  dependencies of the tier policy read it.
- **`model.patch` never records an acceptance**: it refuses a `set`, `append` or `remove` under `acceptedBy`, a value that
  carries one, and `status: accepted` or `response: accept` at any depth of a field path or a value, on any entity (a person
  records an acceptance themselves). `unset` of `acceptedBy` is allowed.
- **Decisions take `acceptedBy`.** An accepted `DEC-TIER-*` or `DEC-INFO-CLASS` decision without a complete record is the new
  rule `decision.acceptance_unrecorded` (an error, reported as a warning while in rollout) at `warn` in this release (ADR-EMG-095, `RuleRollouts()`) and at
  `enforce-new` from v0.14; `lifecycle.raise` can raise it now. A tool that creates a project may record the acceptance of
  the person who answered the tier question; the engine checks the record and writes none.
- **A risk can record an accepted block.** `acceptsFindings` lists the codes of the blocks the owner accepted as the risk (for
  example a missing human review); the acceptance holds for `acceptedBy.revision` only, which is then required. It is a record
  written after the merge of an acceptance the owner gave where the block was raised (the revision is the head they accepted,
  the review of the change that adds it is the evidence), not an input a gate reads: a revision cannot name itself.
- MCP `model.entity` returns decisions by ID with their record; `DECISIONS.adoc` shows `Accepted by` and `Acceptance statement`, and
  the architecture document a `Risk Acceptance` table.
- **Breaking: removed compatibility shims (REQ-EMG-237).** The `State` alias of `MachineState` is gone from `internal/model` and the root
  package (use `MachineState`); `engws bump` no longer warns about a consumer that pins an engine below v0.10.0 and `BumpResult`
  has no `Warnings` field.
- **Breaking: a model document may be split over files** (ADR-EMG-212, REQ-EMG-212 to REQ-EMG-217). Each
  `documents.<kind>` of `engmod.yml` is a list of paths or globs, read as one document: write
  `requirements: [model/requirements.yml]` (one file) or `requirements: [model/requirements/*.yml]` (one file per
  unit). A single path is refused with the fix. The files merge key by key and list by list; an id defined in two
  files and a scalar key set in two files are load errors that name both files and lines. In the Go API the
  document path fields of `Bundle` (`ArchitecturePath`, `RequirementsPath`, `DesignPath`, `ReqLinksPath`, ...) are
  replaced by `Bundle.Sources` (`Files(kind)`, `EntityFile(kind, id)`, `Entity(id)`), `DocumentReferences`
  fields are `[]string`, and `RequirementsDeltaResult.YAML` is replaced by `Files` (one per changed requirements
  file). Edits go to the file that defines the entity; a new requirement goes to the delta's `file:` or the file
  of its first `appliesTo` unit. `model.diagnose` takes the path of one file of a split document. The authoring
  contract is `engineering-model.authoring.v9` and lists the `files` of each document. New: `engws normalize`
  (`--ref`, `--against`, `--merged-out`), `CanonicalModel` and `WriteMergedModel`. The requirements change lock
  is `.requirements.engchange.lock` in the model root.

- **Breaking: removed fields are schema errors** (ADR-EMG-218, REQ-EMG-218). `pinned.fingerprint`, contract
  `ref`, `composition.allocations` (and the `Allocation` type), `behavior.states` and the relationship types
  `transitions_to` and `triggered_by` fail the load with `field not allowed` at their file and line. The codes
  `model.pinned_fingerprint_removed`, `model.provides_ref_removed` and `model.allocations_removed` are gone.

- **Breaking: the requirements and the design come only from the manifest** (ADR-EMG-212). `engdoc` drops `--requirements` and
  `--design`; `engtrace`, `engtrlc`, `engoscal` and `enggemara` drop `--requirements`; the MCP server ignores the
  `requirementsPath` and `designPath` initialization options and has no mode without `modelPath`. In the Go API
  `BuildTraceMatrixFromFiles(manifest, codeRoot)` loses the requirements path, `TraceFiles`, `GemaraFiles` and `OSCALAROptions`
  lose `RequirementsPath`, `GenerateAsciiDocFromFiles(AsciiDocFiles{...}, o)` becomes `GenerateAsciiDocFromFile(manifest, o)`,
  `GenerateTRLCRequirementsFromFile` takes the manifest (default package `requirements`), and `LoadRequirements` and `LoadDesign`
  are removed. A second path to the same document could only ever name one file of it.
- **A defers entry names findings, never a rule, staged.** An entry needs the exact code and a `path` or `ref`. A code
  pattern (`family.*`) or an entry without a location is the new gate code `lifecycle.poam_defers_pattern`, in rollout at
  `warn` in this release: it still defers what it deferred before (the pattern as a code prefix, tier-keyed codes and
  warnings only, never the findings of a rule at `enforce-new`) and is reported as a warning. From v0.14 it is enforced: such
  an entry defers nothing and is an error at every tier. Replace a pattern or code-wide entry with one entry per finding
  (`path` is the `location` of the finding) before v0.14, or list the code in `lifecycle.raise` to enforce it now. A pattern
  naming a core or gate code is reported as `lifecycle.poam_defers_pattern`, not as `lifecycle.poam_defers_core`.
- **Breaking: stale and expired defers are errors at every tier.** `lifecycle.poam_defers_unused` (a defers entry that
  matches no finding) was a warning below operational; `lifecycle.poam_overdue` of an item with defers was a warning below
  product. Both have been warnings at the lower tiers since v0.10, so their warn stage has run. An overdue item without
  defers keeps its rows. Remove the entries that match nothing, and complete an item or renew its `dueDate` (a later date is
  `health.policy_weakened` in `enghealth check` until a `health.policyDecision` records it).
- **The authoring contract is `engineering-model.authoring.v9`**, one bump from v8 for every change of this release. v9 lists
  the `files` of each document instead of one path (ADR-EMG-212); refuses the removed decode-only fields (ADR-EMG-218); and adds
  `rules.ruleRollouts`, the `maturity` and `location` of a diagnostic in rollout, the stable-location `path` and any-entity
  `ref` of a POA&M defers entry (exact code and a location, no pattern), the POA&M `reason`, and
  `lifecycle.poam_defers_undated`, `lifecycle.poam_defers_unreasoned` and `lifecycle.poam_defers_pattern` (ADR-EMG-095); and adds `independence`, `role` and
  `revision` of `acceptedBy` (`independence`: `author` or `other-person`), `acceptedBy` of a decision, `acceptsFindings` of a
  risk, `decision.acceptance_unrecorded`, `acceptance.independence_missing` and `acceptance.actor_not_person` (ADR-EMG-230), and
  the `kind` of an actor (ADR-EMG-238). The `State` alias is gone.

- **A document file must stay inside the model root**: a document file that resolves outside the directory of `engmod.yml`
  through a symlink is a load error (`resolves outside the model root`), as `model.patch` already refused to write one. A
  documents match that cannot be read (permission denied) is a load error, not a file left out, and the dependency
  confinement reports an entry it cannot check as `composition.dependency_path_escape` and does not load the dependency.
- **Every validation result shows a rule in rollout at its maturity** (REQ-EMG-249): `Bundle` applies the engine rollout table
  itself, so an exporter or generator that gates on it (NAF, SysML, OSCAL, Structurizr, Threat Dragon, the view generator)
  does not fail on a rule at `warn`. Each rule is emitted at its own severity; the table alone stages it.
- **The git reads of a model at a revision are hardened** like the health git reader (`contract-diff`, `model-diff`,
  `normalize --ref`, `release-check`): an allow-listed environment with the user and system git configuration off, the
  repository's hooks, fsmonitor and signature display off, a time bound and an output bound. The model files are read with
  `git cat-file blob` (no textconv driver), and a checkout at a revision writes no path with a `.git` segment (any case,
  trailing dots or spaces).

- **The CUE schema has one file per model document** (`internal/model/schema/`): `manifest.cue` (engmod.yml), `workspace.cue`
  (engmod.work.yml), `catalog.cue`, `requirements.cue`, `architecture.cue`, `behavior.cue`, `assurance.cue`, `compliance.cue`,
  `views.cue`, `decisions.cue`, `aviation.cue` and `reqlinks.cue`, each with the types only that document uses; types shared by
  several documents are in `common.cue`. `domain_documents.cue`, `semantic.cue` and `design.cue` are gone. Only the place of each
  definition changed: the exported schema and every diagnostic on the example models are identical. The authoring contract names
  the new schema file of each document.

## [0.12.0] — 2026-11-15: Tool-support APIs, requirement structure and architecture interface rules

A minor release below v1 (a minor bump allows a contract change). The model schema stays at version 3 and the authoring contract
at `engineering-model.authoring.v8`; the schema only relaxes (two pairs that were errors are now valid). What a model, a
dependent or a check template must do:

- **New errors at the two highest tiers.** `architecture.dependency_without_interface` and `architecture.interface_without_data`
  are errors at product and operational (warnings at poc, prototype and mvp and without `lifecycle`). A model of tier product or
  operational that was clean at v0.11.0 fails with them until each dependency goes through an interface and each local interface
  carries data in a flow. A POA&M item can defer them (they are tier keyed, not a policy gate code).
- **Engine pin.** `engine.pin_outdated` is an error when the `.github/engmod-check/go.mod` of a repository pins an engine older
  than the running one: every repository that runs `engws check` with v0.12.0 must move its pin to `v0.12.0`
  (`go get github.com/labeth/engineering-model-go@v0.12.0`).
- **Published requirement text changed.** The text of the published requirements `REQ-EMG-*` of the engine's model changed (61
  check requirements, see below) and `CAP-EMG-GO-API` is a new published capability. A dependent that links to a contract item of
  this model (`engws review-links`) sees `version_mismatch` at its next check: run `engws review-links`, then `engws bump`, and
  review each changed item before accepting.
- **Moved internals.** The loader that reads a model at a git ref moved from `internal/engws` to `internal/gitmodel`; nothing
  under `internal/` is public, the root package is.
- **Breaking: the Go facade takes request structs (ADR-EMG-088).** Eleven exported functions of the root package with four or five
  parameters were replaced, not duplicated, by forms with at most three parameters (no old signature remains). Every caller must
  change; a build error names the call. New root types: `AsciiDocInputs`, `AsciiDocFiles`, `GemaraFiles`, `GemaraEvalRun`,
  `SysMLInterchangePaths`, `TraceFiles` (aliases of the internal request structs). `engws contract-diff` compares published model
  items, not Go symbols, so it reports no extra impact; the minor bump below v1 is what carries the change.

  | Old call | New call |
  | --- | --- |
  | `GenerateAsciiDocFromFiles(arch, req, design, opts)` | `GenerateAsciiDocFromFiles(AsciiDocFiles{Architecture: arch, Requirements: req, Design: design}, opts)` |
  | `GenerateAsciiDoc(bundle, req, design, opts)` | `GenerateAsciiDoc(AsciiDocInputs{Bundle: bundle, Requirements: req, Design: design}, opts)` |
  | `GenerateGemaraEvaluationLogFromFiles(arch, req, codeRoot, opts)` | `GenerateGemaraEvaluationLogFromFiles(GemaraFiles{ArchitecturePath: arch, RequirementsPath: req, CodeRoot: codeRoot}, opts)` |
  | `GenerateGemaraEvaluationLog(bundle, req, codeRoot, opts)` | `GenerateGemaraEvaluationLog(bundle, req, GemaraEvalRun{CodeRoot: codeRoot, Options: opts})` |
  | `GenerateGemaraOSCALAssessmentResultsFromFiles(arch, req, codeRoot, opts)` | `GenerateGemaraOSCALAssessmentResultsFromFiles(GemaraFiles{ArchitecturePath: arch, RequirementsPath: req, CodeRoot: codeRoot}, opts)` |
  | `GenerateGemaraOSCALAssessmentResults(bundle, req, codeRoot, opts)` | `GenerateGemaraOSCALAssessmentResults(bundle, req, GemaraEvalRun{CodeRoot: codeRoot, Options: opts})` |
  | `ExportSysMLV2Project(arch, projectDir, kpar, sysand)` | `ExportSysMLV2Project(arch, SysMLInterchangePaths{Directory: projectDir, KPAR: kpar, Sysand: sysand})` |
  | `VerifySysMLV2RoundTrip(arch, kpar, reopenedDir, sysand)` | `VerifySysMLV2RoundTrip(arch, SysMLInterchangePaths{Directory: reopenedDir, KPAR: kpar, Sysand: sysand})` |
  | `BuildTraceMatrixFromFilesWith(model, req, codeRoot, opts)` | `BuildTraceMatrixFromFilesWith(TraceFiles{ModelPath: model, RequirementsPath: req, CodeRoot: codeRoot}, opts)` |
  | `TierGapFromFiles(model, req, codeRoot, target)` | `TierGapFromFiles(TraceFiles{ModelPath: model, RequirementsPath: req, CodeRoot: codeRoot}, target)` |
  | `TierGapFromFilesWith(model, req, codeRoot, target, opts)` | `TierGapFromFilesWith(TraceFiles{ModelPath: model, RequirementsPath: req, CodeRoot: codeRoot}, target, opts)` |

  Known callers outside this repository: `cicd/engmod-check` (`main.go`, `docs.go`) of engineering-flow, `internal/server/api_flow.go`
  of the engineering tool and the `.github/engmod-check` template call `GenerateAsciiDoc`, `BuildTraceMatrixFromFilesWith` and `TierGapFromFiles(With)`; each adapts when
  its engine pin moves to `v0.12.0` (the pin check `engine.pin_outdated` already requires that move).

### Release tooling and evidence

- `scripts/validate-all.sh` runs example generation, the Quint check, the SysML validation and the format validation under `timeout`
  (`ENGMOD_STEP_TIMEOUT` seconds, default 3600), so a stalled external tool fails the gate with a message; the code health check
  also looks for `origin/master` and `master` as its default base revision (it skipped silently on a repository whose trunk is `master`).
- `TestDeeplyNestedSourcesDoNotCrashOrStall` no longer fails on a loaded machine: the 4 MiB case sets a parse timeout of three
  minutes, so it tests the depth refusal and not the speed of the machine.
- `REQ-EMG-207` and `REQ-EMG-208` have status `verified`: 27 mutations of the two rules, their tier rows, the schema relaxations and
  the remedy registration were run with `red-check.mjs` and every one failed an assertion.
- `REQ-EMG-189` to `REQ-EMG-206` (entity index, model diff, code lookup, catalog usage and the Go facade over them) have status
  `verified` and no longer need a POA&M defer: root-package tests (`api_diff_test.go`, `api_trace_test.go`, `api_reqlinks_test.go`,
  `api_composition_test.go`, `api_catalog_test.go`, `api_validate_test.go`, `api_code_test.go`) call every public function through the
  facade and assert each criterion of the requirement, and the mutations in `scripts/red-checks/` (about 130, two or more per requirement)
  were each RED with a failed assertion. `scripts/red-checks/run.sh` reproduces the evidence on any tree.

### Public Go API added for tools (root package `github.com/labeth/engineering-model-go`)

Used by the engineering tool; all are thin facades over `internal/` packages and carry trace markers (ADR-EMG-079, 080, 081).

- Entity index and model diff: `BuildEntityIndex(Bundle) (EntityIndex, error)`, `DiffEntityIndexes(from, to EntityIndex) EntityDiff`,
  `DiffTraceMatrices(from, to TraceMatrix) TraceDelta`, `DiffModels(ModelDiffRequest) (ModelDiff, error)`,
  `LoadBundleAtRef(repo, ref string) (Bundle, error)`; types `Entity`, `EntityReference`, `EntityIndex`, `EntityChange`,
  `EntityDiff`, `TraceDelta`, `TraceStatusChange`, `ModelDiffRequest` (`Repo`, `From`, `To`, `Trace`), `ModelDiff`; constants
  `EntityEdgeField`, `EntityEdgeMention`, `EntityEdgeContains`, `EntityEdgeRelationship`.
- Code lookup: `ListCodeDeclarations(Bundle, root string) ([]CodeDeclaration, error)`, `CodeDeclarationsOf(relPath string,
  src []byte) ([]CodeDeclaration, error)`, `FindCodeDefinitions(declarations, fromPath, name) []CodeDeclaration`; type
  `CodeDeclaration`. A Go spec declares its own names only: the type a declaration is defined as (`type Beta int`, `var a, b Beta`)
  is no declaration (found by the facade test of `REQ-EMG-199`).
- Catalog: `CatalogUsage(Bundle) ([]CatalogTermUsage, error)`; type `CatalogTermUsage`.
- No schema field was added; the signature changes of eleven existing functions are listed under Breaking at the top of this entry.
- `cue.mod/module.cue` is added so the engine's model module (`github.com/labeth/engineering-model-go/model@v0`) can be composed
  from a workspace checkout (without it a consumer reported `composition.module_identity`).

### The Go facade is a modelled, published interface (ADR-EMG-081 to 084, REQ-EMG-194 to 206)

- Seven `go-library` interfaces `IF-GO-*` (model loading, validation, entity index and diff, trace, code lookup, composition,
  requirement links), eleven data objects, four consumer flows with `ACT-GO-CONSUMER`, the machine `SM-GO-BUNDLE-SESSION` (checked
  with Quint), the published capability `CAP-EMG-GO-API` and the requirements that realize it. A consumer composes the model and
  references `alias::IF-GO-...` instead of a free-text referenced element. ADR-EMG-082 to 084 (the Go interface scope and three
  language gaps) are recorded as proposed for the owner; none is implemented. The facade requirements are verified by the root-package tests
  and the red checks listed above.

### A dependency names its interface and an interface carries data (ADR-EMG-085 and 086, REQ-EMG-207 and 208)

- New `architecture.dependency_without_interface`: a relationship of type `depends_on`, `calls`, `publishes`, `subscribes`, `reads`, `writes`, `streams`, `implements` or `interacts_with` between two architectural elements (functional unit, functional group, actor, referenced element, hardware item, `alias::ID` element of a composed dependency) of which neither end is an interface. A local interface counts when it has an owner (`interface.owner`, else the unit that `contains` it), a composed `alias::IF-*` is a published one, and two hardware items count as joined by a `hardwareInterfaces` entry. Containment, other relationship types, a relationship from an element to itself and data object or deployment target ends are not asked. The message names the type, both ends, the relationship path and the fix. Write the dependency as a relationship to the interface (`calls FU-A -> IF-B`); an interface end stands for its owner, as in the engineering tool.
- New `architecture.interface_without_data`: a local software interface that no flow step names in `interfaceRef` together with a data object in `dataRefs`, `dataIn` or `dataOut`. The flow's own `dataRefs`, relationships, `schemaRef` and names do not count; an interface nothing uses is asked all the same; a composed `alias::IF-*` is checked in its own model.
- Both codes are tier keyed with the new row `WWWEE`: a warning at poc, prototype and mvp, an error at product and operational (the owner asked for errors on the two highest tiers; the warning below is the engine's reading of "the rest"), a warning without lifecycle, and deferrable by a POA&M item like every tier-keyed code. `README.md` lists both in the tier table and the diagnostics table; the authoring contract has the two rules.
- The schema changed in two places so the rule can be met: `interacts_with` may go from an actor to an interface (`model.invalid_interaction` and the pair table), and an interface may be owned by a referenced element, for the interface an external tool or specification offers (`model.invalid_interface_owner` now says "a functional unit, or a referenced element").
- The asciidoc functional collaboration and group dependency diagrams draw a `depends_on` that ends at an interface to the interface's owner, so the diagrams keep their edges.
- The engine's own model now meets both rules: 28 dependencies go through an interface (five Go package interfaces `IF-GO-PKG-*` and nine interfaces of external tools and specifications), 14 command line interfaces and the new ones carry data in `FLOW-ARTIFACT-EXPORT` and `FLOW-ENGINE-INTEGRATIONS`, with 12 new data objects. The dependency of `FU-VALIDATION-ENGINE` on the Go toolchain is now the dependency of `FU-CLI-ORCHESTRATION` (engws is the code that runs `go`).

### Every source file scores 10.0 unless the baseline lists it (ADR-EMG-087, REQ-EMG-209 and 210)

Added to this release (`[0.12.0]`, not `[Unreleased]`) because it ships in the same release pull request.

- New `health.file_below_floor`, reported by `enghealth scan` for each source file (tests included) whose score, after the waivers, is below the floor 10.0 and that no baseline entry covers, and by `enghealth check` for each changed file at the head. Tier row `WWWEE` (`WWEEE` with the safety bundle): a warning at poc, prototype and mvp, an error at product and operational, a warning without a tier; no POA&M item defers it, like `health.regression`. The message names the file, its score, the floor, the three largest deductions with function and line and the fix.
- A file is covered when a baseline entry names a finding of it that the scan found; a stale entry covers nothing and a file whose every finding is waived scores 10.0. The baseline is the explicit list of exceptions and can only shrink (`health.baseline_stale`), so a new file, or a file with no entry, has to be clean at once, and with an empty baseline every file does. The report carries `floor`, `summary.belowFloor` and `summary.floorCovered` (the files left to burn down); the text summary prints the three numbers. `docs/health-report.schema.json` knows the new fields.
- `health.floor` in the manifest (a number from 1.0 to 10.0, `model.invalid_health_floor` outside it, default 10.0) lowers the floor; lowering it against the base revision is `health.policy_weakened` (aspect `floor`), recorded only by an accepted `policyDecision`. The authoring contract stays `engineering-model.authoring.v8` (an optional field and a new code, no removal).
- `enghealth check` lists the files under `belowFloor` (JSON), as results of the rule `health.file_below_floor` (SARIF) and in the text summary, adds `floorLevel`, and fails where the code is an error. Downstream effect: a repository at product or operational that has a baseline passes unchanged (every file below 10.0 that the baseline covers is only counted); one with no baseline fails for each changed file below 10.0, and at poc, prototype and mvp every file below 10.0 that the baseline does not cover is a warning.
- Requirements of the engine's model: `REQ-EMG-209` (scan) and `REQ-EMG-210` (check) are published with `CAP-EMG-CODE-HEALTH`.
- **The engine's own repository is at the floor.** Every one of its 568 scanned source files, tests included, scores 10.0 at tier operational and `model/health-baseline.json` has no entry (it was written again by `enghealth baseline write`, which is the only way the baseline shrinks; `enghealth baseline write --check` and `enghealth scan --fail-on-error` pass, and `enghealth check` against `v0.11.0` and `origin/master` reports no regression and no `health.policy_weakened`). The refactoring behind it changed no behavior: functions were split under the limits (cyclomatic 7, 49 lines, nesting 2, one bump, two boolean operators, three parameters, no primitive obsession), apart from the breaking facade change above. `REQ-EMG-211`, the requirement of this repository itself ("every source file scores 10.0 at tier operational", derived from the owner's request, not published), is `verified` by `TestEveryRepositoryFileScoresTen` (`cmd/enghealth`) and four red-check mutations (`scripts/red-checks/repository-floor.json`); no POA&M item defers it.

### Requirement structure of the engine's own model

- The trigger "model updated event is received" of 61 check requirements is now "model check is requested" (catalog event `EVT-MODEL-CHECK-REQUESTED`, `FLOW-MODEL-CHECK`, `DO-MODEL-DIAGNOSTICS`); eight requirements are written as system properties (for example REQ-EMG-012) and thirteen rejections or failure cases as `If ... then` requirements with catalog conditions. Five workflows gain a flow (`FLOW-MODEL-CHECK`, `FLOW-MCP-TOOL-CALL`, `FLOW-WORKSPACE-SYNC`, `FLOW-SPEC-DELTA`, `FLOW-EXAMPLE-VALIDATION`) and the engws CLI an interface (`IF-CLI-ENGWS`). The 14 POA&M items of `behavior.requirement_unmodeled` are closed. Requirement text changed, so a link to a published contract item of this model needs review at the next bump.

### Entity index and model diff (ADR-EMG-079, REQ-EMG-189 to 191)

- `BuildEntityIndex` lists every authored entity of a model (kind, documents, parent, fields) and the references between entities (field, mention, contains, relationship) in a deterministic order.
- `DiffModels`, `DiffEntityIndexes` and `DiffTraceMatrices` report what changed between two git revisions of a model, or a revision and the working tree: entities added, removed and changed by field, and the requirements that gained code or a test or became or stopped being orphans.
- `engws model-diff <from-ref> [<to-ref>] [--repo DIR] [--json] [--no-trace]` exposes it. The loader that reads a model at a git revision moved from `internal/engws` to `internal/gitmodel`; `engws` keeps thin wrappers.

### Declaration index and catalog usage (ADR-EMG-080, REQ-EMG-192, 193)

- `ListCodeDeclarations`, `CodeDeclarationsOf` and `FindCodeDefinitions` list every named declaration of the code scope (including each name of a grouped Go block) and rank the candidates a use may refer to.
- `CatalogUsage` lists each catalog term with the requirements that name it and the entities that reference it.

## [0.11.0] — 2026-11-13: State machines, code health, required model switches and consistency checks

**Breaking release, no compatibility path** (owner instruction: "i dont want any backwards compatabillity in the model yet, it should always require a full upgrade"). A model, a lock, a check template or an engine pin that is not current is an error that names its remedy, never a mode that still works. The authoring contract is `engineering-model.authoring.v8`.

### Model schema version 3 (ADR-EMG-077)

- The model schema version is 3: every manifest and domain document carries `schemaVersion: 3`, and a document with another number is `model.unsupported_schema_version` with the remedy that names 3. `engws release-check` reports `release.schema_version_not_bumped` for a release whose CHANGELOG entry says Breaking release and whose manifest has the same version as the previous release tag. The composition lock keeps its own version.

### Required model switches (ADR-EMG-060, 061, 066, 072, 074, 076)

- `lifecycle` (tier, bundles, tierDecision), `requirementLinks`, `lintRun.mode`, the `health` block from tier product, `schemaVersion` and the model id are required; each absence is an error with a `fix:` line (`lifecycle.missing`, `model.requirement_links_missing`, `lint.mode_missing`, `health.block_missing`, `model.unsupported_schema_version`, ...). The legacy state vocabulary is gone.
- A composition lock whose schema version is not current (`composition.lock_schema_outdated`), a repository check template that cannot take the workspace root (`engine.check_template_stale`, `engws check` no longer falls back to the library unless `--in-process`) and an engine pin older than the running engine (`engine.pin_outdated`) are errors.
- `composition.dependency_tier_unknown` is an error at every tier; `aviation.tool.incomplete_credit_assessment` and `aviation.derived.incomplete_safety_feedback` are errors from mvp; `catalog.term_unreferenced` is an error from product.
- `engtrlc` and `englobster` now require `--model` and every exporter runs the validation gate and prints the `fix:` line.

### Code health (ADR-EMG-046 to 059)

- `enghealth` scans the code of a model with a tree-sitter engine (complexity, size, nesting, bumpy road, conditionals, arguments, assertions), scores files, writes `engmod-health/1` JSON and SARIF, keeps a baseline of accepted debt that can only shrink (`engmod-health-baseline/1`), compares with a base revision (`enghealth check`, including the model level policy: tier, bundles, lint mode, POA&M defers, accepted tier decisions) and reports `health.policy_weakened`. Debt is an error from product.

### Consistency checks (ADR-EMG-056, 069)

- `code.owner_unresolved`, `code.model_link_kind_mismatch`, `behavior.requirement_unmodeled`, `behavior.machine_unverified`, `code.unit_unlinked`, `code.machine_unlinked`, `code.interface_unlinked`, `code.state_unlinked`, `code.transition_unlinked`, `code.event_unlinked`, `code.flow_unlinked`, `code.data_unlinked` and the machine element requirement links (`requirements` on states, transitions and events with `behavior.state_unlinked`, `behavior.transition_unlinked`, `behavior.event_unlinked`); `codeCoverage.exempt` records an element deliberately not implemented. Stacked `ENGMODEL-LINKS` lines accumulate.

### POA&M and gate hardening (ADR-EMG-064, 068)

- A POA&M item expires by its `dueDate` (`lifecycle.poam_overdue`); a defers entry can name a requirement with `ref` and one that matches nothing is `lifecycle.poam_defers_unused`; the policy gate codes (`health.policy_weakened`, `health.regression`, `health.baseline_stale`, `health.waiver_unused`, `verification.failed`) can never be deferred. Model strings are escaped in diagnostic output.

### Removed (ADR-EMG-073, 075)

- Every MCP argument alias (a former name is rejected as an unknown argument that names the canonical one), the duplicate tool `entities.list`, `engws --allow-suspect`, `engoscal --out`, the fields `BaseCatalogRef` and `Compatibility` and the trace summary counters `verified` and `linksSuspect`.
- **`pinned.fingerprint` and `contract.provides[].ref`** (REQ-EMG-184, ADR-EMG-075, removal plan phase 4).
  A link that carries `pinned.fingerprint` is the untiered error `model.pinned_fingerprint_removed`
  (remedy: delete it and pin the dependency version only); a `contract.provides` entry that carries `ref` is
  the untiered error `model.provides_ref_removed` (remedy: name the realizing requirement with `realizes`).
  They replace the warnings `link.fingerprint_deprecated` and `contract.ref_deprecated`. The fields still
  decode so the error names them; nothing reads or writes them: `engws review-links` keeps a fingerprint,
  `engws migrate-links` only reports either field, the facade function `ContractCapabilityRefs` is gone and
  `RealizedContractItems` takes no refs. An allocation resolves to the one requirement of the subsystem that
  realizes the target (it used to read the entry's `ref`). The two `requires` ref lines of the Atlas examples
  are deleted; they were read by nothing.


### State machines and Quint (earlier entries of this release)

Quint behavior verification (ADR-EMG-037 to ADR-EMG-045, REQ-EMG-135 to
REQ-EMG-149). **Breaking release, no compatibility path**: state behavior is modeled with
`behavior.machines` only.

### Added

- **State machines** (REQ-EMG-135, REQ-EMG-137, ADR-EMG-037): `behavior.machines[]` with `id`
  (`SM-*`), `owner` (a functional unit), `initial`, typed `variables` (`Integer`, `Boolean`,
  `String`, each with an `initial` value), `states` (`STATE-*` IDs, optional `final: true`),
  `transitions` (`TR-*`: `from`, `to`, optional `on` naming a `behavior.events` event, optional
  `guard` and `effect` strings) and `invariants` (`INV-*`: `requirements`, a Boolean `expr`). Guards,
  effects and invariants use the operators `and or not implies == != < <= > >= + - *`, `:=`, `;`
  and `in_state(STATE-ID)`.
- **Machine validation** (REQ-EMG-138, ADR-EMG-039, ADR-EMG-043). Errors at every tier:
  `behavior.transition_unknown_event`, `behavior.expression_unknown_variable`,
  `behavior.expression_type`, `behavior.in_state_foreign`, `behavior.final_state_has_transitions`;
  projection keeps reporting a missing or unresolved `initial` (`semantic.invalid_machine`) and
  expression syntax errors (`semantic.invalid_expression`). Machine, state, transition and invariant
  IDs join `model.duplicate_id`.
- **Advisory machine diagnostics, tier keyed** (REQ-EMG-140): `behavior.machine_deadlock`,
  `behavior.transition_nondeterministic`, `behavior.transition_no_trigger` and
  `behavior.invariant_unlinked` follow the hygiene row (deferred at poc and prototype, warning at mvp
  and product, error at operational), like `behavior.state_unreachable`. `TierPolicy()`, the README
  table and the authoring contract list them.
- Authoring contract: field sets `machine`, `machineVariable`, `machineState`,
  `machineTransition` and `machineInvariant`; `guarded_by` accepts a machine or a machine state as
  its source. `model.AuthoredArchitecture.MachineStates()` lists all machine states.
- The `state-lifecycle` view is driven by machines: a machine ID as root selects its states, each
  transition is a `transition` edge (label `TR-ID on EVT [guard] / effect`) and the event a state
  waits for an `on_event` edge; both are view-only `includeMappings` values. The Mermaid output
  format is unchanged.

### Formal verification with Quint

- **`engquint generate`** (REQ-EMG-141, REQ-EMG-142, REQ-EMG-149, ADR-EMG-040): one deterministic
  Quint module per machine in `generated/quint/` (state sum type, `v_`-prefixed variables, an
  explicit assignment of every variable in every action, `lastTransition` carrying the `TR-*` ID,
  one `val inv_*` per invariant and a reachability witness per state). The generated files are
  committed and covered by the artifact freshness gate; stale generated files are removed.
- **`engquint check`** (REQ-EMG-143 to REQ-EMG-145, ADR-EMG-041): `quint run --backend=typescript`
  once per invariant (never the default Rust backend, which downloads at run time), a witnesses run
  per machine, and `quint verify` against a pinned, pre-installed Apalache 0.62.4 with Java 21
  (`--mode run|verify|both`). A zero-length trace is an error, a deadlock at the initial state a
  warning, and a counterexample is reported as the ordered `TR-*` IDs. Exit 0 pass, 1 violation,
  drift, stale or vacuous result, 2 setup error. Results go to `generated/quint/results.json` (with
  the `.qnt` sha256, quint version, bounds and seed) and a sha-verified evidence file
  `test-results/quint-formal.json`.
- **Evidence** (REQ-EMG-146 to REQ-EMG-148, ADR-EMG-042): a passing, current formal result is
  `analysis` evidence in the trace matrix (`evidenceMethods`, `formal` on a row); a failing one makes
  the requirement failed, never unverified; a stale one (the `.qnt` no longer matches its recorded
  sha256) counts as no evidence and warns `verification.formal_stale`. Requirement-keyed formal
  entries in the Gemara evaluation log, `formalResults` and `formalGaps` in the MCP
  `verification.status` and `verification.gaps`, and authoring contract
  `engineering-model.authoring.v3` with a `machines` section.
- **SysML export of machines** (REQ-EMG-137): a machine is exported as a state definition with
  `entry`, `accept`/`if`/`do` transitions and `constraint` invariants, accepted by the official
  parser. `in_state` has no SysML expression form: such a guard, effect or invariant is exported as
  a comment with the warning `sysml.machine_construct_commented`.
- **Toolchain** (ADR-EMG-044): `scripts/install-quint-toolchain.sh` installs the pinned quint 0.33.1
  (npm lockfile, `--ignore-scripts`) and the sha256-checked Apalache tarball; CI installs them and
  `scripts/validate-all.sh` runs generate and check for every model with machines
  (`ENGMOD_QUINT_SKIP_EXTERNAL=1` skips the check locally).

- `engws release-check` and `contract-diff` read an earlier tag's contract with the retired state
  vocabulary stripped (ADR-EMG-045), so the first release after the removal can be tagged; a model
  being worked on is still refused.

### Removed (breaking)

- `scripts/lifecycle-golden-self.sh` (ADR-EMG-045): v0.9.0 cannot load a model with machines.
- `behavior.states`, the relationship types `transitions_to` and `triggered_by` (events handled in a
  state), `model.AuthoredArchitecture.States`, `model.BehaviorModel.States`, the `engineering.state`
  semantic projection of legacy states and the `semantic.legacy_lifecycle_attachment` warning.
  `model.State` stays as a deprecated alias of `model.MachineState`. The `model.invalid_transition`
  and `model.invalid_trigger` checks go with the relationship types.
- A behavior document that still has them fails to load (and `transitions_to` / `triggered_by` in an
  in-memory model are `model.unknown_mapping_type`) with
  `behavior.states was removed in v0.11.0: model state behavior with behavior.machines (see ADR-EMG-038)`
  or, for a relationship, `behavior.relationships[N].type (transitions_to) was removed in v0.11.0: ...`.
  There is no adapter, no opt-in mode and no automatic migration.
- `behavior.state_unreachable` no longer treats the first declared state as initial and no longer
  needs a transition elsewhere in the model: it works on machines, from the machine's `initial`
  state; its path is `authoredArchitecture.machines[i].states[j]`. `behavior.event_unused` counts
  the `on` of a machine transition as a use.

### Migration

1. Group the states of one behavior into a machine: `machines: [{id: SM-X, owner: FU-OWNER,
   initial: STATE-FIRST, states: [...]}]`; keep the `STATE-*` IDs, so requirements, flows and views
   still resolve. Move each state's `id`, `name` and `description` into `states`.
2. Replace each `transitions_to` relationship by a `transitions` entry (`id: TR-*`, `from`, `to`);
   put the causing event of the state's `triggered_by` or of the transition description into `on`
   (the event must stay in `behavior.events`), and write conditions and data updates as `guard`
   and `effect` strings. Delete the `triggered_by` relationships.
3. Mark terminal states `final: true` and keep `guarded_by` relationships: their source may now
   be the machine or one of its states.
4. In `model/views.yml`, replace `transitions_to` and `triggered_by` in `includeMappings` by
   `transition` and `on_event`, and use the machine ID (or the state IDs) as `roots`.
5. Run `engdoc`; fix `behavior.machine_deadlock`, `behavior.transition_no_trigger`,
   `behavior.state_unreachable` and the other findings before raising the tier.

## [0.10.0] — 2026-11-05: Life-cycle tier, tier policy, POA&M defers, composition and DO-178C floors

Planned as v0.10.0: life-cycle tier (tiered development guidance, Phase 2 engine side;
ADR-EMG-031 to ADR-EMG-036, REQ-EMG-124 to REQ-EMG-134). A model without `lifecycle` gives
byte-identical diagnostics, documents and trace matrices to v0.9.0.

### Added

- **Manifest `lifecycle`** (REQ-EMG-124, ADR-EMG-031): `engmod.yml` `lifecycle: {tier, bundles?,
  tierDecision?, raise?}` with tiers `poc < prototype < mvp < product < operational` and bundles
  `foundation | safety | security` (default `[foundation]`). `tierDecision` must name an accepted
  `DEC-TIER-*` whose `Tier:` and `Bundles:` lines agree (`lifecycle.tier_decision_mismatch`, error).
  `schemaVersion` stays 2. An engine older than v0.10.0 rejects the key: upgrade users before a
  dependency adds it (`engws bump` warns, REQ-EMG-126).
- **Engine tier policy** (REQ-EMG-125): `TierPolicy()`, `TierPolicyMarkdown()`, `ApplyTierPolicy`,
  `EffectiveTier`, `CoreCodes`, `IsCoreCode`, `TierKeyed`. Every public entry (`ValidateBundle`,
  `GenerateAsciiDoc`, the trace builders, `engws check`, MCP) applies it once to its merged list. A
  tier-keyed code is deferred (a warning with `deferred: true`), a warning or an error at the project
  tier, with `requiredFrom`; `lifecycle.raise` makes codes errors. Rank-0 core codes never change.
  `Diagnostic` gains `deferred`, `requiredFrom` and `poamRef` (all omitempty). Strict code linking
  (`code.missing_trlc_link`, `code.invalid_trlc_link`, `code.scan_failed`) is a warning below product
  and an error from product.
- **Requirement links strict from mvp** (REQ-EMG-127): the effective mode is the maximum of
  `requirementLinks` and the tier default; `requirementLinks: guided` at mvp or above is
  `lifecycle.requirement_links_conflict` (error). `EffectiveRequirementLinkMode` is exported.
- New codes with `lifecycle` (REQ-EMG-128): `lifecycle.requirement_unapproved`,
  `lifecycle.requirement_unverified`, `verification.failed`, `verification.gated_only`, and with the
  safety bundle `lifecycle.aviation_profile_missing` and `lifecycle.software_level_missing`.
- **POA&M `defers`** (REQ-EMG-129, ADR-EMG-033): `poamItems[].defers: [{code, path?}]`; an open item
  with `milestone: "tier:<project tier>"` defers the named diagnostics (warning, `deferred`,
  `poamRef`); naming a rank-0 code is `lifecycle.poam_defers_core` (error).
- **Composition tier rules** (REQ-EMG-126, ADR-EMG-034): `composition.dependency_below_tier`
  (unless a risk with a recorded acceptance names the dependency alias in its new `dependencies`
  field, or the composing subsystem in `appliesTo`) and
  `composition.dependency_tier_unknown`; `CompositionTierDiagnostics`. `engws bump` warns when the
  new dependency release declares `lifecycle` and the consumer's check pins an older engine.
- **DO-178C floors and AI credit** (REQ-EMG-132, REQ-EMG-133, ADR-EMG-035), safety bundle:
  `aviation.state_below_tier` (plans planned at mvp, reviewed from product; executions executed and
  the level's coverage metric from product; everything accepted at operational),
  `aviation.authority_state_unevidenced` and `aviation.ai_actor_as_credit` (a registered
  engineering-flow agent as reviewer, producer, verifier or approver; `AIAgentNames`). Optional
  `lifecycleData[].rationale` lets `not-applicable` satisfy a floor.
- **Tier gap** (REQ-EMG-134): `engtrace --tier-gap <tier>`, MCP `tier.gap {target}` and
  `TierGapFromFiles(With)`: blocking findings with code and `requiredFrom`, counts by code, aviation
  records below the target floor and dependencies below the target tier. No life-cycle objective IDs.
- Authoring contract (REQ-EMG-131): `tierPolicy`, enums `lifecycle.tier` and `lifecycle.bundles`,
  field sets `lifecycle` and `poamDefer`, and field rules for the tier and the POA&M binding.
- **Risk `dependencies`** (REQ-EMG-126, ADR-EMG-034, ADR-EMG-036 deviation 6 resolved): risks
  gain an optional `dependencies: [alias]` field naming `engmod.yml` dependency aliases; an alias
  that is not declared is `model.invalid_risk_dependency` (error, rank 0). An accepted risk listing
  the alias waives `composition.dependency_below_tier`, whose message now names both forms, alias
  first.
- `scripts/lifecycle-golden-self.sh` compares this repository's own outputs with the v0.9.0 engine.

### Changed

- **D15 extended** (REQ-EMG-130, ADR-EMG-032): with `lifecycle`, an error the tier policy sets
  fails the check but does not stop the AsciiDoc render; untiered errors still do.
- With `lifecycle`, the aviation state codes `aviation.lifecycle.missing_category`,
  `aviation.tool.incomplete_credit_assessment` and `aviation.derived.incomplete_safety_feedback` no
  longer fail the load; they are tier-keyed validation diagnostics. Structural aviation codes stay
  load-fatal. Without `lifecycle` the load is unchanged.
- `.engflow/` is left out of the MCP repository index and the composition module digest.
- ADR-EMG-022 and ADR-EMG-028 are amended by ADR-EMG-031.

## [0.9.0] — 2026-11-04: Version-pinned link review, model.patch, MCP family repo, status-suggest

### Changed

- **Requirement links are reviewed by version, not by fingerprint** (D23, ADR-EMG-030;
  REQ-EMG-094/095/097/100/101/104/105/106/107, REQ-EMG-109 retired). A link is
  `{id, parent | evidence, child, pinned: {version}, status, rationale?, reviewedBy?, reviewedOn?}`:
  published versions are immutable, so the pinned version is the review record.
  - The check compares no content: `link.version_mismatch` when the pin differs from
    `engmod.yml`, `link.broken` when the item is gone at the published pin. A dependency
    resolved from a workspace replacement raises no link finding (state `local`), so editing a
    child checkout never churns its users. `link.suspect` and `link.fingerprint_outdated` are
    removed; diagnostics name the link ID only.
  - `engws bump` compares each link between the pinned and the new published version by
    meaning (item kind, text and criteria; each realizer's text and criteria; not status,
    notes, criticality, methods, appliesTo, title or tags): same meaning moves the pin,
    otherwise the old pin stays for review. One line per link (`--show` adds the text). The
    bump is now always written; exit 1 when a link needs review unless `--allow-review`
    (`--allow-suspect` stays as an alias). An unresolvable pinned version is left for review.
  - `engws review-links` lists version-mismatched, broken and claimed links one line each with
    the change by ID; `--show` adds the parent text and the item before and after. It composes
    with the workspace off and verifies cached modules against the registry digest, so a
    re-staged version is refetched. `--accept` writes the dependency pin (no fingerprint) and
    re-evaluates the link, exiting 1 when it still does not pass.
  - `engws migrate-links` writes allocations to an assumption of use as `evidence` links and
    removes every recorded fingerprint (count printed).
  - Trace summary: new `linksNeedReview` and `linksVersionMismatch`; `linksSuspect` is a
    deprecated alias of `linksVersionMismatch`. MCP `links.list` adds `needsReview` and `local`
    and drops the fingerprints; `links.suspect` (name kept) lists the links needing review with
    `before`, `after` and `changes`. AsciiDoc Contract Items no longer print a fingerprint.
  - Facade: `ContractItemFingerprint`, `CanonicalContractItem`, `ContractItemFingerprintVersion`,
    `ContractItemCanonicalVersion`, `SuspectLinkMessage`, `OutdatedLinkMessage`,
    `LinkStateSuspect` and `LinkStateFingerprintOutdated` are removed; `ContractItemMeaning`,
    `SameContractItemMeaning`, `ContractItemMeaningChanges` and `LinkStateLocal` are added.
  - Examples (`requirement-links`, `coffee-fleet-ota-cloud-sample`, `atlas-industries`) record no
    fingerprints.

### Deprecated

- `pinned.fingerprint` in `model/req-links.yml` (REQ-EMG-118): accepted for one release,
  ignored, reported as `link.fingerprint_deprecated` (warning); `engws migrate-links` removes it.

### Added

- `engws status-suggest [--repo DIR] [--tree HASH] [--json]` (REQ-EMG-122): prints the status
  each requirement earns from this tree's evidence (implemented: code linked; verified: also an
  ungated, non-benchmark test link and a RED line in `.engflow/red-checks.jsonl` for the
  working-tree hash naming it) and each control verification (pass when every requirement it
  names is verified). Writes nothing; the owner approves the changes.
- `verification.benchmark_only` (warning, REQ-EMG-121): a requirement whose
  `verificationCriteria` name a number and whose only linked tests are benchmarks (Go
  `Benchmark*`, Rust `#[bench]`, now detected as a test entry point); the trace row gets
  `benchmarkOnly`. Criterion and JS bench files are not classified.
- MCP `repo` argument (REQ-EMG-120, D24): the model-reading tools (`model.diagnose`,
  `model.patch`, `trace.matrix`, `links.*`, `requirements.*`, `gemara.*` and others) take an
  optional `repo`, a family member checkout inside the workspace root, so one server answers
  for every member. The workspace is resolved on every call (with the upward search's trust
  check), so a server started before `engws sync` wrote `engmod.work.yml` sees it; `repo` is
  confined to the root after symlinks and must hold `engmod.yml`.
- `engws link add [--repo DIR] (--parent REQ | --evidence REQ[,REQ]) <alias::CAP-…|alias::AOU-…>
  [--rationale TEXT]` (REQ-EMG-119): writes a claimed link pinned to the dependency version after
  checking the parent and that the child is published at that version; refuses duplicates;
  creates `model/req-links.yml` and `documents.reqLinks` when missing.

- MCP `model.patch` (REQ-EMG-113, ADR-EMG-029): edit one model entity by stable ID
  (`{document, id, set, unset, append, remove, write}`) with line-preserving YAML edits,
  validate the whole model like `model.diagnose` and return `valid`, `diagnostics`, a unified
  diff `patch` and `written`. It is the one MCP tool that writes: only with `write: true`, only
  a valid result, only a manifest document inside the model root (not `engmod.yml` or the
  requirement link file), atomically keeping the file mode. `internal/yamledit` gains
  `FindByID`, `SetPath`, `UnsetPath`, `AppendPath`, `RemovePath`, `UnifiedDiff` and
  `WriteFileAtomic`.
- Authoring contract field types (REQ-EMG-115): `rules.fieldTypes` gives each field of every
  `fieldSets` kind as `{name, type, of?}` (`string`, `bool`, `int`, `list<string>`,
  `list<object>`, `object`, `map<string,string>`; `of` names the kind of an object field),
  derived from the strict-decoding types. New field rules state the flow step `ref` and
  unique-step-ID rules, the exact `catalog.term_unreferenced` rule and the exclude forms.
- `risk.acceptance_by_decision_only` (warning, REQ-EMG-116): an `acceptedBy` of a risk or threat
  scenario with a `decisionRef` but no `statement`; record the owner's own words on the risk.
- Assurance consistency warnings (REQ-EMG-117): `risk.severity_inconsistent` (one
  likelihood × impact pair rated with two severities across threat scenarios),
  `controlVerification.risk_control_unlinked` (a verification's risk does not list its control)
  and `threat.attack_vector_missing` (a threat scenario without `attackVectorRef` while others
  have one). The Atlas `shared-compliance-baseline` example now lists
  `CTRL-COMP-PERSONNEL-SCREENING` on `RISK-COMP-RETAINED-ACCESS`.
- `expr.unknown_term` and `catalog.<role>_unresolved` name the term and the catalog section it
  belongs in, from its clause position (REQ-EMG-123): `unknown term "pump starts" in
  expression; add it to catalog.events (or an alias of an existing entry)`.

### Fixed

- MCP code tools scan the check's code scope (REQ-EMG-114): `coverage.strictStatus`,
  `files.for*`, `*.implementations`, `tests.*` and `code.contextForTask` now leave out
  git-ignored files, `inferenceHints.exclude` paths and nested modules
  (`codescan.ScanCodeScope`), so git-ignored build output no longer fails
  `coverage.strictStatus` while the check passes.
- `inferenceHints.exclude` accepts `dir`, `dir/`, `dir/*`, `dir/**` and `./dir` alike (each
  leaves the whole directory out). A pattern the scan cannot apply (absolute, `..`, `**` other
  than a trailing `/**`, malformed) is the new error `model.invalid_exclude_pattern`, which names
  the accepted forms.

## [0.8.0] — 2026-11-03: Child-to-parent requirement links across composed models

### Added

- Requirement links across composed models (REQ-EMG-090 to REQ-EMG-099, REQ-EMG-108 to
  REQ-EMG-112; ADR-EMG-022 to ADR-EMG-028; design in
  `docs/requirement-links.md`):
  - `requirements[].realizes` names the local contract items (`CAP-*` capabilities,
    `AOU-*` assumptions of use) a requirement exists to deliver; `contract.assumptions`
    (`id`, `text`, `verificationCriteria`) declares assumptions of use, published and
    imported (`alias::AOU-*`) like capabilities.
  - `engmod.yml` `requirementLinks: strict | guided` (default `guided`) and the optional
    document `documents.reqLinks` (`model/req-links.yml`, CUE schema `reqlinks.cue`) with
    `reqLinks: [{id, parent, child, evidence, pinned: {version, fingerprint}, status,
    rationale, reviewedBy, reviewedOn}]`.
  - Upward trace (D22, ADR-EMG-028): no model can know it is top level, so every
    requirement traces through a capability. `requirement.no_parent` is reported unless the
    requirement (a) `realizes` a local capability or assumption of use, (b) is the `parent`
    of a link to a dependency's capability, or (c) is `derived: true` with
    `derivedRationale`; the message names these three options. Stakeholder `sourceRefs` do
    not count and there is no top-level exemption. The trace `unparented` count follows the
    rule, and `parents` lists only the realized items. A system publishes its own
    capabilities so a system above can link to them.
  - Validation: `requirement.no_parent`, `requirement.realizes_unknown`,
    `contract.unrealized` (warning), `contract.realizer_unpublished`, `contract.ref_deprecated`
    (warning), `composition.allocation_deprecated` (warning), `link.parent_unknown`,
    `link.child_unpublished`, `link.version_mismatch`, `link.claimed_only` (warning),
    `model.invalid_requirement_links`. The composed check adds `link.suspect`,
    `link.broken`, `link.child_unpublished` and `link.aou_unverified`; trace integrity adds
    `requirement.unsatisfied`. `requirement.no_parent`, `link.aou_unverified` and
    `requirement.unsatisfied` are errors in strict mode and warnings in guided mode, where
    guided applies them only to a model that publishes contract items or has links.
  - Root facade: types `ContractItem`, `ContractItemRealizer`, `ContractItemKind`,
    `LinkState`, `LinkStatus`, `LinkReason`, `LinkDependency`, `LinkUse`, `ReqLink`,
    `ReqLinkPin`, `ReqLinksDocument`, `ContractAssumption`, `TraceLinkRef`; functions
    `ContractItemFingerprint`, `ContractItemFingerprintVersion`, `CanonicalContractItem`,
    `ContractItemsFromBundle`, `PublishedContractItems`, `RealizedContractItems`,
    `ContractCapabilityRefs`, `ContractNonItemReason`, `SortedContractItemRealizers`,
    `EvaluateRequirementLinks`, `RequirementLinkDiagnostics`, `SuspectLinkMessage`,
    `OutdatedLinkMessage`, `LinkDependencies`, `WorkspaceLinkUsers`, `RequirementLinkMode`;
    constants `ContractItemCanonicalVersion`, `LinkState*`, `LinkReason*`,
    `RequirementLinksStrict`/`Guided`, `ReqLinkClaimed`/`Accepted`. The fingerprint is
    `sha256:v1:<hex>` of the canonical form of a contract item with its realizing requirements
    (item id, kind, text, criteria; realizer id, text, notes, criteria, sorted verification
    methods, criticality, status), pinned by a golden test; another form is reported as
    `link.fingerprint_outdated`. Link evaluation: unchanged, suspect, broken,
    version_mismatch, child_unpublished, unresolved, fingerprint_outdated.
  - Validation also reports `link.review_unrecorded` (an accepted link without a model actor
    in `reviewedBy` or a calendar `reviewedOn`) and `link.parent_missing` (a capability link
    without `parent`).
  - Example `examples/requirement-links/` with three strict repositories (child-a, child-b,
    system) resolved offline through `engmod.work.yml`.
- Requirement link tooling in `engws` (REQ-EMG-100 to REQ-EMG-104; decisions D8 and on in
  `docs/requirement-links.md`):
  - `engws bump <repo> <alias> <version> [--allow-suspect]` evaluates the consumer's links on
    the alias at the new version and prints each as unchanged, suspect or broken. Unchanged
    links move `pinned.version` to the new version; suspect and broken links keep their pin
    and fingerprint (never re-stamped). A suspect or broken link aborts the bump with every
    file restored, the requirement link file and the lock included, unless `--allow-suspect`.
  - `engws review-links [--repo DIR] [--json]` lists suspect, broken and version-mismatched
    links with the parent requirement text and the child item and its realizing requirements
    before (at the link's pinned version, from the module cache or registry; "not available
    offline" otherwise) and after (exit 1 when any). `--accept LNK-ID --by ACT-ID --rationale
    TEXT` writes the current fingerprint, the dependency pin, `reviewedBy`, `reviewedOn`, the
    rationale and `status: accepted`, editing only those lines; an unknown actor or a broken
    link is refused. The fingerprint is that of the published dependency at its pin (composed
    with the workspace off), never of a workspace checkout.
  - `engws contract-diff <from-ref> <to-ref> [--repo DIR] [--json]` compares the published
    contract items of the model at two git refs (added, removed, changed text or realizers,
    unchanged) and states the semver impact: a removed capability, a changed capability text
    ("treated as major"), an added or changed assumption of use are major; a removed
    assumption, an added capability or realizer-only changes are minor; else patch.
  - `engws release-check [--repo DIR] [--tag vX.Y.Z]` reports `dependency.unreleased_pin` for a
    pre-release or pseudo-version in `engmod.yml` or `engmod.lock.yml`, and
    `contract.semver_too_small` when the tag's bump over the previous release (the nearest
    release tag in the commit's history, `git tag --merged`) is smaller than the contract diff
    requires (in v0.x a breaking change needs a minor bump). Exit 0 ok, 1 findings, 2 usage
    or IO error. CI runs it on every `v*` tag push (`release-check` job).
  - `engws migrate-links [--repo DIR] [--dry-run]` converts each `composition.allocations` entry
    into a claimed link in `model/req-links.yml` (`LNK-<REQ>-<ALIAS>`, the dependency pin, the
    current fingerprint, or `""` with a note when the dependency cannot be resolved), adds
    `documents.reqLinks`, removes the converted allocations, keeps (and names) an allocation
    whose target is an interface or other non-item contract entry (D13), turns each capability
    `contract.provides[].ref` into `realizes` and prints the requirements left with
    `requirement.no_parent`. Other lines are kept; a second run changes nothing; a failed
    write restores every file.
  - Every `engws` command accepts its flags after the positional arguments.
- Requirement links in the trace (REQ-EMG-105): trace matrix rows carry `parents` (realized
  contract items, qualified on published rows, or stakeholder `sourceRefs`), `children` (a
  system requirement's linked child items and their realizing requirements), `links` with their
  state and `satisfiedBy: links`: a system requirement without code or tests of its own is
  implemented (and test linked) when every realizing requirement of every linked item is, in
  its own repository, and is no longer an orphan, through accepted, unchanged links only (a
  claimed or changed link gives `satisfiedBy: links-unreviewed` and does not count). The summary counts `linksSuspect`,
  `linksBroken`, `linksClaimed` and `unparented`; MCP `trace.matrix` returns them, also with
  `summaryOnly`. Root facade: `TraceLinkRef`.
- MCP requirement link tools (REQ-EMG-106): `links.list`, `links.suspect`, `links.review`
  (returns the `engws review-links --accept` command and the link file patch; writes nothing)
  and `requirements.parents`; `requirements.get` adds `parents`, `links` and `children`.
- AsciiDoc requirement link chapters (REQ-EMG-107): "Requirement Links" in a model with links
  (requirement → link with state and review status → child item → realizing requirements
  with their implementation and test status in the child; assumptions of use with their
  evidence; suspect, broken and claimed links marked) and "Contract Items" in a model that
  publishes items (text, realizing requirements, fingerprint). "Used By" is opt-in
  (`AsciiDocOptions.UsedBy`, `engdoc --used-by`) and needs an active workspace whose sibling
  checkouts link the items (`WorkspaceLinkUsers`, computed at render time, replacements
  outside the workspace and siblings naming paths outside their directory skipped); do not
  commit such a render into the child. `link.*` findings and the strict-mode
  `requirement.no_parent`, `requirement.unsatisfied` and `contract.realizer_unpublished` no
  longer stop the render; `engdoc` still exits 1 on them. Dependency text is rendered without
  AsciiDoc passthrough.
- `pinned.fingerprint` may be `""` (a link migrated before its item could be fingerprinted).
- Compatibility (ADR-EMG-027): upgrade the engine of every using system to v0.8.0 before a
  dependency publishes a release that uses `realizes` or `contract.assumptions`.
- A dependency `version` may be a Go-style pseudo-version (`v1.2.4-0.20261102103400-abcdef123456`).

### Changed

- The upward search for `engmod.work.yml` refuses a world-writable file or one owned by
  another user (name it with `ENGMOD_WORK=<path>` to use it anyway).
- `requirement.orphan` diagnostics carry the path `requirements[<ID>]`.
- engws keeps the permission bits of the files it rewrites; `contract-diff` writes its
  temporary model copy 0700/0600.

### Fixed

- A requirement imported from a dependency publication (OSCAL assessment results enrich the
  bundle with requirements) keeps its `realizes` qualified with the dependency alias and is not
  checked against the importing model's contract (`requirement.realizes_unknown`).
- Examples: `coffee-fleet-ota-cloud-sample` (with its subsystems) and every
  `atlas-industries` repository are migrated to requirement links (`engws migrate-links`):
  no `composition.allocations` or contract `ref` remain, every child requirement realizes a
  capability or is derived; the coffee fleet system publishes its own capabilities
  (`CAP-COFFEE-FLEET-TELEMETRY`, `-OTA`, `-AUDIT`) that its unlinked requirements realize. The
  Atlas links are accepted; the coffee fleet links stay `claimed` as the migration writes them.

### Deprecated

- `composition.allocations` and `contract.provides[].ref`: still read for this release; use
  `reqLinks` and `realizes`.

## [0.7.0] — 2026-11-02: Assurance and acceptance diagnostics; engws go.work replaces; gated tests; fresh MCP renders

### Added

- Assurance link diagnostics (REQ-EMG-082): `threat.verification_missing` (warning at a threat
  scenario's `verificationRefs` that omit a control verification its mitigations reference or
  that names it in `threatScenarioRefs`), `mitigation.verification_control_mismatch` (error at a
  mitigation `verificationRefs` entry whose control verification verifies another control) and
  `verification.unlinked` (warning at a `method: test` control verification with status `pass`
  or `partial` and no `verificationRefs`).
- `gemara.control_needs_review` (REQ-EMG-083): a warning at each control without a control
  verification, which the Gemara evaluation log marks Needs Review, naming another control's
  verification when that is its only evidence. Validation reports it, so `engdoc`, `engtrace`
  and `model.diagnose` show it without rendering Gemara.
- Trace markers in non-code artifacts (REQ-EMG-084): `# TRLC-LINKS:`, `# ENGMODEL-LINKS:` and
  `# ENGMODEL-OWNER-UNIT:` in `Dockerfile`, `Containerfile`, `*.Dockerfile` and `*.Containerfile`,
  and the same markers in Markdown HTML comments (`<!-- TRLC-LINKS: REQ-… -->`) outside code
  fences. The file implements the linked requirements under its `CODE-<PATH>` identifier; the
  markers are optional and never raise `code.missing_trlc_link`.
- README: building needs cgo (tree-sitter); static-link recipe
  `-tags netgo,osusergo -ldflags '-linkmode external -extldflags -static'`.
- Owner acceptance records (REQ-EMG-085): optional `acceptedBy: {actor, date, statement,
  decisionRef}` on risks and threat scenarios (Go type `AcceptanceRecord`, CUE schema).
  `risk.acceptance_unrecorded` (error at `acceptedBy`) for a risk with `status: accepted` or
  `response: accept`, or a threat scenario with `status: accepted`, that lacks an actor, a
  date, and a statement or decisionRef; `model.invalid_acceptance` (error) for an actor that is
  no actor, a date that is no YYYY-MM-DD calendar date, or a decisionRef that is no decision or
  a decision whose status is not `accepted`; `risk.acceptance_not_owner` (warning) when the
  accepting actor is not the risk's `owner`; `risk.accept_while_open` (warning) for
  `response: accept` with `status: open`. The record is an authored claim: the checks make it
  complete and consistent, and review of the diff that adds it is what shows the owner gave it.
- Threat scenarios, mitigations and control verifications in the engine's own model for
  `go.work` generation from untrusted checkouts, artifact parsing of untrusted repository files
  and false acceptance claims.
- `engws sync` writes `replace <module> <version> => ./<dir>` into the family `go.work` for each
  version of a workspace Go module that any checkout requires, so unpublished family modules
  build (REQ-EMG-086). A `go.mod` module path that fails `module.CheckPath` (for example a quoted
  path with a line break) skips that checkout's Go module, and an invalid require is ignored,
  each with a warning, so neither reaches `go.work`.
- The authoring contract rules (`validate.AuthoringRules`, MCP `model.authoringContract`) add
  `fieldSets` (the YAML fields each entity kind accepts, from the strict-decoding types) and
  `publicationSections` (decisions cannot be published), and field rules for
  `boundaryCrossing`/`trustBoundaryRef`, what `behavior.event_unused` counts, the
  `lint.multiple_responses` field-list exemption, the strict EARS system term and acceptance
  records (REQ-EMG-087).
- Environment-gated tests (REQ-EMG-088): a Go test that skips depending on an environment
  variable or `testing.Short()` is gated: one of its first three statements is an `if` that
  reads `os.Getenv`/`os.LookupEnv` or calls `testing.Short()` and whose body calls `t.Skip`,
  `t.Skipf` or `t.SkipNow`. A gate in a later statement or in a helper is not detected.
  Trace rows whose every linked test is gated carry `gated` and `gates`; the summary adds
  `gatedOnly` and `gatedOnlyRequirements` (still counted in `testLinked`), also in MCP
  `trace.matrix`.

### Fixed

- The MCP server renders every tool call from the model files on disk (REQ-EMG-089). It
  previously kept the model loaded at `initialize`, so a call right after an edit (for example
  `gemara.policy` after changing a risk) returned the old result until the client initialized
  again. It now fingerprints this module's model files (the manifest, its documents, and the
  lock and workspace files next to it) and reloads when they change; a reload that fails is the
  call's error (-32001). Edits in a sibling checkout that the workspace resolves a dependency
  from are not detected: re-send `initialize` after them.

### Changed

- **Breaking:** `risk.acceptance_unrecorded` is a new error. A model with a risk at
  `status: accepted` or `response: accept`, or a threat scenario at `status: accepted`, fails
  validation until it has `acceptedBy` (actor, date, statement or decisionRef) from its owner.
- **Breaking:** the Gemara policy lists a risk under `risks.accepted` only when it has a
  complete, resolving `acceptedBy` record and status `accepted`, or response `accept` with a
  status other than `open`; `CheckGemaraModelConsistency` checks the same rule (REQ-EMG-085).
- **Breaking:** authored risk and threat scenario IDs must not contain `::` (schema error);
  `alias::ID` is reserved for entities imported by composition.
- **Breaking:** existing `TRLC-LINKS` markers in Markdown HTML comments and in Dockerfile `#`
  comments now count as implementation of the linked requirements, and an invalid or dangling
  one is now an error (`code.invalid_trlc_link`, `code.dangling_requirement_link`). The engine's
  own `docs/sysml-v2-superset-plan.md` marker for REQ-EMG-038/039 is removed: a plan document is
  not their implementation.
- Markdown marker scanning closes a fence only on a fence of the same character that is at
  least as long (CommonMark) and ignores lines indented four or more columns; artifact files
  are split on bytes (a line longer than 1 MiB no longer stops the scan) and only regular files
  up to 512 KiB are read.
- `gemara.control_needs_review` also warns at a control whose verifications need review (for
  example `partial`) and none failed, so it warns at exactly the controls the evaluation log
  marks Needs Review; both use one status mapping (REQ-EMG-083).
- `publicationSections` in the authoring contract is derived from the manifest publication
  type's fields.
- The authoring contract defines `triggered_by` (state → event) as an event handled within the
  state; the event that enters a state belongs to `transitions_to` (its description, or a
  `semantics.relationships` transition with `triggers`). `behavior.event_unused` says so.
- The engine's own model lists its threat scenarios' control verifications and links
  `VER-MCP-PATH-BOUNDARY` to REQ-EMG-008.

## [0.6.0] — 2026-10-30: Behavior, catalog and verification diagnostics; engws stage; engspec

### Added

- Behavior warnings: `behavior.event_unused` (an event in no `triggered_by` relationship,
  transition trigger or flow), `behavior.state_unreachable` (with transitions in the model, a
  state other than the first declared, initial one that no transition enters) and
  `behavior.flow_step_no_onerror` (a `boundaryCrossing: true` step without `onError`), each at
  the entity's field path (REQ-EMG-070).
- `catalog.name_has_operator`: one warning at the catalog name or alias that contains a
  standalone `and`, `or`, `not`, a comma or a parenthesis, instead of the unresolved-term
  diagnostics on every requirement that uses it (REQ-EMG-071).
- `controlVerifications[].verificationRefs` names the tests that verify a control (inferred
  `CODE-<PATH>--<NAME>` IDs of test declarations or requirement IDs);
  `model.invalid_control_verification_ref` rejects other entries. `verification.status_stale`
  warns when those tests exist but the control verification status is unset or `not-run`, or a
  threat mitigation that references it is unset or `planned`; `engdoc`/`GenerateAsciiDoc` and
  the trace matrix report it (REQ-EMG-073).

### Changed

- `lint.multiple_responses` is no longer reported when the only conjunctions follow a single
  response verb inside a `with`, `including` or `of` field list ("…shall publish one world
  state message with UTC time, latitude, longitude and altitude"); genuine double responses
  are still reported (REQ-EMG-072).
### Added (multi-repository staging and spec rendering)

- `engws stage [--version-from manifest|tag] [--serve] [--addr]` publishes every checkout
  under the workspace root, in dependency order, into `<root>/.engmod/staging` without
  writing inside any checkout: `registry/<module path>/` holds each CUE module as an OCI
  image layout with the content `cue mod publish` would push (source kind `git`: committed
  files only, with VCS metadata), and `goproxy/` is a GOPROXY file tree
  (`<module>/@v/<version>.{info,mod,zip}`, `list`) for each checkout with `go.mod`. A dirty
  checkout (or, with `--version-from tag`, one whose HEAD lacks tag `v<module.version>`)
  stops staging; version skew between a consumer pin and the staged version is warned
  about. CUE has no file-based registry, so `--serve` loads the layouts into an in-memory
  read-only OCI registry on a loopback address and prints `CUE_REGISTRY` routes for the
  staged modules (merged with the current value), `GOPROXY=file://…/goproxy,off`,
  `GONOPROXY=none`, `GONOSUMDB`, `GOWORK=off` and `ENGMOD_WORK=off`, so the pre-push gate can
  run against the staged family before anything is pushed (REQ-EMG-080).
- `engmodel.RenderSpecDelta`, `RenderSpecDeltaFromModel` and the `engspec` CLI render
  OpenSpec spec delta markdown from model requirements (`--ids` or `--prefix`,
  `--capability`, `--modified`): one `### Requirement:` per requirement with the line
  `<ID>: <model text>` (shall/must as SHALL/MUST, so it passes `openspec validate --strict`
  and starts with the model text) and one scenario from `verificationCriteria`, WHEN/THEN
  shaped when the criteria are (REQ-EMG-081).
- `cuelabs.dev/go/oci/ociregistry` (already an indirect dependency through `cuelang.org/go`)
  is now a direct requirement.

## [0.5.0] — 2026-10-30: Root package is the public API; focused internal packages

### Changed (breaking)

- The Go packages `model`, `validate`, `codemap`, `view`, `render/{diagramstyle,mermaid,svg}`
  and `mcp` moved under `internal/`; the root package `engmodel` is the only public Go API.
  It re-exports the model types (`engmodel.Bundle`, `engmodel.Requirement`, ...) and loader
  functions (`LoadBundle`, `LoadCanonicalBundle`, `FindWorkspace`, ...) in `model_api.go`, and
  the validation types and functions in `validate_api.go`. Renamed on the way:
  `validate.Bundle` → `engmodel.ValidateBundle`, `validate.Rules` → `engmodel.ValidationRules`.
  Migrate `model.X` and `validate.X` to `engmodel.X`.
- `model/` holds only this repository's own engineering model YAML. The embedded CUE schema is
  now `internal/model/schema/`; the authoring contract reports schema paths as
  `internal/model/schema/*.cue`.
- The implementation of the root package moved into focused `internal/` packages; the
  repository root holds only the public facade (`doc.go`, `model_api.go`, `validate_api.go`
  and `api_*.go`), which re-exports every previously exported name (types as aliases,
  constants, error variables and functions with unchanged signatures). Importers of
  `engmodel.X` need no change; importers of the former `model`, `validate`, `codemap`,
  `view`, `render/*` and `mcp` package paths must move to `engmodel`. Final layout:
  `internal/{model,validate,codemap,view,render/*,composition,codescan,trace,reqlint,
  reqdelta,generate,asciidoc,export/*,mcp,engws,cliflags,sysmlmetamodel,textutil,testutil}`
  plus the test-only `internal/integration`; `layering_test.go` enforces that imports point
  down the layers and that only `cmd/*`, `internal/mcp` and `internal/engws` import the root.
- The exporters moved to one package per format under `internal/export/` (`gemara`, `oscal`,
  `sysml`, `structurizr`, `threatmodel`, `naf`, `trlc`, `lobster`, `airborne`); the root
  facade keeps their public names.
- Assets moved next to their package: `templates/asciidoc.tmpl` → `internal/asciidoc/templates/`,
  the Structurizr and TRLC templates → `internal/export/{structurizr,trlc}/templates/`,
  `tools/sysml/metamodel-*.json` → `internal/export/sysml/metamodel/` (the `sysmlmetamodel`
  defaults follow), `testdata/threat-dragon-schemas/` →
  `internal/export/threatmodel/testdata/threat-dragon-schemas/`.
  The SysML toolchain pins moved to `scripts/sysml-toolchain.env`. No top-level `templates/`,
  `tools/` or `testdata/` remain.
- Inferred code IDs of the moved files change with their path (`CODE-TRACE-MATRIX-GO--...` →
  `CODE-INTERNAL-TRACE-TRACE-MATRIX-GO--...`); generated trace outputs change once. The SysML
  coverage evidence names the new paths. Gemara evaluation-log steps, which go-gemara names
  after the Go step function, now read
  `github.com/labeth/engineering-model-go/internal/export/gemara.gemaraInferredStep`.

## [0.4.0] — 2026-10-30: Path-derived code scope, honest trace and Gemara output, local multi-repository models

Code references derived from repository paths, fixes from field use of the trace, MCP and Gemara outputs,
and multi-repository support from a multi-repository spike: everything runs locally (CLIs, `engws`, a
per-checkout stdio MCP server) and dependencies come from the OCI registry into the local cache.

### Changed (breaking)

- Code is scanned from the module root (git working tree root, or the manifest directory
  when nested under another module) minus git-ignored files, nested modules and the new
  `inferenceHints.exclude` globs. `inferenceHints.codeSources` is removed and rejected
  with `model.code_sources_removed`.
- Inferred declaration IDs are path-qualified: `CODE-<PATH>--<NAME>` instead of
  `CODE-<NAME>`, so same-named declarations in different files no longer collide.
- `referencedElements` must describe artifacts outside the repository: a local or
  `file:` uri is rejected (`model.referenced_element_local_uri`), and a mutable uri needs
  a `version` unless it is pinned to a commit or doi.
- A requirement `appliesTo` naming an unknown local ID is
  now the error `requirement.invalid_applies_to` in model validation (it was only checked for
  requirements deltas); `alias::ID` entries stay with composition.
- An `alias::ID` reference in a model without composition (no dependency publishes it) is
  now the error `composition.unpublished_reference`; it used to pass until a parent composed the model.

### Added

- Every in-scope file gets a referenceable `CODE-<PATH>` ID. Authored references to
  `CODE-*` IDs are resolved during validation (unknown → broken reference, collisions →
  `model.ambiguous_code_reference`); the code index is only built when one is used.
- **Workspace selection** (REQ-EMG-063): `ENGMOD_WORK=off` ignores every `engmod.work.yml`;
  `ENGMOD_WORK=<path>` uses that file only. `model.FindWorkspaceWith`, `engmodel.ResolutionOptions`, and
  `--workspace=off|<path>` on `engtrace`, `engdoc`, `enggemara`, `engoscal`, `engmcp`.
- **Lock policy** (REQ-EMG-064): with workspace replacements active the committed `engmod.lock.yml` is never
  written; the resolved lock goes to `engmod.lock.local.yml`. `ENGMOD_LOCK=check` / `--lock=check` compares
  with the committed lock and reports `composition.lock_missing`, `composition.lock_invalid` or
  `composition.lock_mismatch` (missing, extra or changed dependency; changed digest after a moved tag).
- **Qualified references** (REQ-EMG-065): validation and the trace resolve `alias::ID` against the published
  entities of selected dependencies, including ownership (FU group, interface owner, trust boundary parent,
  risk/threat/verification owners) and view roots. An unpublished reference is one
  `composition.unpublished_reference` error with its field path.
- **Composition diagnostics** (REQ-EMG-066): `GenerateAsciiDoc` returns them and composes once per call
  (`AsciiDocOptions.Composition` reuses a result). `composition.unsatisfied_require` is an error at the root of
  a `kind: system` composition; `composition.allocation_target_not_contract` warns on non-contract targets.
- **Delegated status** (REQ-EMG-067): delegated trace rows carry `delegatedStatus` with the target
  requirement's status in its repository; the summary adds `delegatedImplemented` and `delegatedTestLinked`.
- **`cmd/engws`** (REQ-EMG-068): `status`, `sync`, `pin`, `unpin`, `skew`, `check`, `bump` for a workspace of
  checkouts; local only. `sync` writes `engmod.work.yml` and `go.work` in the workspace root, `pin`/`unpin`
  write `.engws.yml` there, and `bump` writes inside the consumer checkout (`engmod.yml`, `go.mod`, `go.sum`,
  `engmod.lock.yml`).
- **MCP output paths** (REQ-EMG-069): every tool response and tool error is scrubbed of absolute paths (whole
  path matches only), JSON-RPC errors included: project paths become relative, workspace paths `workspace:<dir>/…`, the home directory `~`.
- **MCP read-only defaults** (REQ-EMG-069): `engmcp` sets `ENGMOD_LOCK=check` and `ENGMOD_MODULE_CACHE=reuse` unless
  set, so no composing tool (exporters included) writes the lock or contacts the registry with a warm cache.
- **MCP authoring help** (REQ-EMG-069): `model.complete` (local and imported IDs, catalog terms, enum values,
  relationship types) and `model.diagnose` (validate one document's edited content in memory).
- `CheckGemaraModelConsistency`: compares rendered dispositions and risk treatment with the model;
  `gemara.validate` returns `modelConsistencyErrors` and is `valid: false` on any. Adds REQ-EMG-062.
- `model.authoringContract` returns `rules`: allowed enums, every allowed relationship type/from/to pair and
  field rules, built from the validator's own tables (`validate.AuthoringRules`).
- `gemara.validate` checks cross references across the rendered set (`crossReferenceErrors`, `valid`).
- Requirement `lintWaivers: [{code: lint.*, reason}]`; waived warnings are suppressed, errors never are, and a
  waiver without a reason is rejected.
- `validate.DedupeDiagnostics` for callers that merge diagnostic lists.

### Changed

- **Trace:** the summary adds `testLinked` (equal to `tested`). `verified` is **deprecated**: it stays as an
  alias of `testLinked` for existing callers, because a linked test is not a verification. `trace.matrix`
  over MCP now reports `tested`, `testLinked` and `passed`, and accepts `summaryOnly` (`true` or `"true"`) to
  return only the summary and diagnostics.
- **Gemara enforcement log:** an action is `Enforced` only for a `completed` POA&M item and `Tolerated` only
  for an accepted one; `planned`, `in-progress`, `deferred` and unset items are `Undetermined`. The aggregate
  is `Undetermined` while any item is unresolved (it was `Enforced` for planned work).
  An action is rendered only for a POA&M item whose risk has a control verification in the evaluation log
  (Gemara requires every action to cite an assessment); other items are reported as
  `gemara.enforcement_unjustified`, and no enforcement log is written when none qualifies.
- **Gemara policy:** `risks.mitigated` lists only `closed` risks; `risks.accepted` lists risks with status
  `accepted` or response `accept`. Open and mitigating risks are in neither list (Gemara has no other bucket
  or notes field) and the export diagnostic `gemara.policy_risks_untreated` names them.
- **Gemara metadata:** the default `metadata.author` (the generator) is typed `Software`, not `Human`;
  `GemaraExportOptions.AuthorType` overrides it.
- `catalog.term_unreferenced` counts a term as referenced when its name or alias appears in any authored
  model text other than its own entry (requirement notes, verification criteria and rationale, other
  catalog entries, architecture/behavior/assurance/compliance/views/decisions text). The message now says
  "is not referenced anywhere in the model".
- `golang.org/x/text` v0.39.0 (GO-2026-5970); `golang.org/x/tools` v0.47.0 follows.
- **Trace:** only test entry points verify a requirement (Go `Test/Benchmark/Fuzz/Example`, Rust `#[test]`-like
  functions including inside `#[cfg(test)]` modules, Python `test_*`). `TRLC-LINKS` on helpers, fakes and
  fixtures in test code raise `verification.helper_link` instead of counting. Rust `#[cfg(test)]` code is no
  longer counted as implementation. The summary adds `tested` and `passed` and each row a `result`
  (`passed`/`failed`/`not-run`); `verified` equals `tested` for compatibility. The CSV gains a `result` column.
- **Gemara contacts and adherence:** policy contacts come from model owners ("not set" otherwise); no automated
  gate or continuous evaluation is claimed unless the model supports it; the default risk appetite is disclosed and
  `max-severity` left unset; the enforcement log cites only evaluation-log entries that exist; mapping-reference
  ids match artifact ids.
- A resolved dependency's code scope (delegated status, REQ-EMG-067) is its own module directory — the
  workspace checkout or the module cache entry — minus its `inferenceHints.exclude` globs, never the
  consumer repository around it; a dependency with no code there reports `not-available`.

### Fixed

- `files.owner` and `interfaces.matchFromCode` read only the `ENGMODEL-OWNER-UNIT` marker, not the first unit
  id mentioned anywhere in the file; `files.owner` adds `ownerKnown` and `markerLine`.
- `catalog.term_unreferenced` reports only terms used nowhere in the model.
- **Multi-repository acceptance run fixes:**
  - `engws check` runs a repository's own `.github/engmod-check` with `GOWORK` set to its
    `.github/engmod-check/go.work` when that file exists (a deliberately local engine) and `off` otherwise;
    the workspace root `go.work` is never inherited (`engws.ToolGoWork`).
  - `engws sync` writes a root `go.work` that uses every checkout with `go.mod`, not only the local ones, so
    `go test` and `go run` work in every checkout. `status`/`skew` report a consumer `go.mod` require of a
    checkout's Go module at another version than the checkout's tag as `SKEW <consumer> go:<module> ...`.
  - `engws bump` updates `go.sum` with the `go.mod` require (`go get module@version`, `GOWORK=off`, the user's
    `GOPROXY`/`GOFLAGS`), so `GOWORK=off go test` passes; any failure restores `engmod.yml`, `go.mod` and
    `go.sum`.
  - The module cache no longer masks a moved tag (REQ-EMG-064): `ENGMOD_MODULE_CACHE=refresh`
    (`ResolutionOptions.ModuleCache`, `engws check --refresh`) re-fetches every dependency; lock
    regeneration (write mode with `ENGMOD_WORK=off`, as in `engws bump`) always re-fetches; lock check mode
    compares each cached module's manifest digest with the registry (one lookup per dependency; offline it
    reuses the cache) and re-fetches a moved tag, which then fails as `composition.lock_mismatch`.
  - `model.diagnose` checks the submitted content's `alias::ID` references and composition: dependencies
    resolve from the real project, the root system is the in-memory bundle
    (`engmodel.GenerateCompositionForBundle`, also used by `GenerateAsciiDoc` and the trace matrix), so an
    unpublished reference in the content is reported for the document and a broken reference on disk that
    the content fixes is not.
  - MCP `trace.matrix` returns each delegated row's `delegatedStatus` and the summary's
    `delegatedImplemented` and `delegatedTestLinked` (also with `summaryOnly`).
  - Composition diagnostics located in a fetched dependency name it as `module@version:path` instead of the
    `.engmod/modules/<hash>` cache path; `composition.lock_mismatch` names `module@version` without the
    major suffix twice (`nats-interface@v0.1.0`, not `nats-interface@v0@v0.1.0`).
  - `engws check --all` no longer warns that `engmod.work.yml` lacks the unchanged checkouts it checks on
    purpose.
- Stacked `TRLC-LINKS` lines above one declaration accumulate.
- **Security review fixes:**
  - Dependency confinement (REQ-EMG-049): a resolved dependency (registry module or workspace replacement)
    whose manifest names a document, `inferenceHints.runtimeSources` entry or `inferenceHints.exclude` glob that is absolute
    or resolves (after symlinks) outside the dependency module is rejected as
    `composition.dependency_path_escape`, naming the alias and field, before any of its documents is read; no
    content of the target reaches a diagnostic. The root model's own paths are unchanged.
  - Module zips (REQ-EMG-047): a zip entry that is not a regular file or directory (a symlink) fails the
    fetch; `..` and absolute entries (rejected by `modzip.Unzip`) and a blob whose bytes do not match its
    digest (rejected by the OCI client) are covered by tests.
  - `engws check` runs each checkout's own `.github/engmod-check` with an allowlisted environment (`PATH`,
    `HOME`, Go, CUE, proxy, certificate, XDG, `DOCKER_CONFIG`, `CI`, `ENGMOD_*`); API keys and other
    credentials are no longer passed. The help and the check output state that every checkout under the
    root is trusted code and name `--in-process` as the choice for untrusted checkouts.
  - `engws` root search stops below `$HOME` (never `$HOME` or an ancestor) and refuses a world-writable
    root unless `--root` names it; every command prints the root first (`skew` on stderr).
  - `engws sync` skips with a warning a checkout whose `module.path` is not a valid major-qualified CUE
    module path or whose directory name is outside `[A-Za-z0-9._-]`, so neither reaches the work files.
  - `engws bump` validates the Go module path (`golang.org/x/mod/module.CheckPath`) before `go get`.
  - MCP `composition.resolve` returns `resolvedDirectory` (also in provenance) relative to the workspace
    root, or `module@version` for module cache entries, never an absolute path
    (`CompositionResult.DisplayDir`).
  - MCP read tools never write the lock and work offline (REQ-EMG-069): `model.complete`, `model.diagnose`,
    `composition.resolve` and `trace.matrix` resolve with `ENGMOD_LOCK=check` unless `ENGMOD_LOCK` is set and
    with the new explicit `ENGMOD_MODULE_CACHE=reuse` / `ModuleCacheReuse` (cache reused in every lock mode)
    unless `ENGMOD_MODULE_CACHE` is set, so a call makes no registry request with a warm cache. Verifying the
    cache against the registry stays with the CLI/CI check path (`ENGMOD_LOCK=check`). `model.complete` lists
    imported IDs also while the lock is missing or stale.
  - `ENGMOD_LOCK=check` with workspace replacements active warns `composition.lock_check_skipped` instead of
    skipping the lock comparison silently (REQ-EMG-064).
  - Qualified-reference validation ignores `schemaRef`, `catalogRef` and `href` (paths and URLs, e.g. an IPv6
    URL with `::`); prose fields were already ignored and are now covered by a test (REQ-EMG-065).
  - `engws check` in-process: the pre-REQ-EMG-065 enrichment fallback (`library, enriched`) is removed.

- Keep Manhattan and requirement alignment matrices in single scalable vector figures; keep system boundary and decomposition figures together during pagination.

### Added

- Python declaration tracing with decorator-aware attachment, qualified nested names,
  parser-based comment isolation, syntax diagnostics and Python test-file discovery.

- JavaScript trace extraction for named functions, methods and directly bound
  function expressions in JavaScript, ES modules and CommonJS sources.
- Lexical Verilog module trace extraction, with diagnostics for unresolved macros
  and malformed module boundaries; this does not perform HDL elaboration.
- Individual-file inference roots and JavaScript/Verilog test-source discovery.
- Hardware and hardware-interface view nodes, validated endpoint references,
  allocation relationships and trust-boundary membership.

### Fixed

- Reduce publication edge-label crowding with wider authored/requirement flowchart
  spacing and numbered long deployment relationships with complete description tables.

- Keep test-only requirement links separate from production implementation.
- Preserve distinct source identities when separately scanned files share a name
  and declaration location, while deduplicating overlapping scan roots.
- Keep authored view scope and limitations in publications, distinguish repeated
  view kinds, and preserve complete diagrams without splitting them into panels.
- Improve hardware labels, SVG routing, evidence-table wrapping and requirement
  coverage graphs for readable publications.

## [0.2.0] — Schema-v2 domain documents

This release introduces a breaking model input contract. `engmod.yml` is the
only entry point and declares module identity, exact dependencies,
publications, inference hints, and all eight schema-v2 domain-document paths.
Architecture, behavior, assurance, compliance, views, catalog, requirements,
and decisions are authored separately under `model/`.

### Added

- **Gemara is now a first-class rendering** of the model (OpenSSF Gemara,
  https://gemara.openssf.org), built with the official `go-gemara` SDK types and
  validated against the published Gemara CUE schemas. All 13 Gemara artifact types
  are produced: L1 Vector/Principle/Guidance catalogs, L2 Capability/Threat/Control
  catalogs, L3 Risk catalog + Policy, L5 Evaluation Log, L6 Enforcement Log,
  L7 Audit Log, Mapping Document, and Lexicon.
- New `cmd/enggemara` CLI (writes every produced artifact; optional `--oscal-catalog-out`
  / `--oscal-ar-out` Gemara→OSCAL bridge).
- New library entry points (`GenerateGemara*`, `GenerateGemaraEvaluationLog*`,
  `GenerateGemaraOSCAL*`).
- 13 new MCP tools: `gemara.controlCatalog`, `gemara.threatCatalog`, `gemara.riskCatalog`,
  `gemara.vectorCatalog`, `gemara.capabilityCatalog`, `gemara.principleCatalog`,
  `gemara.guidanceCatalog`, `gemara.policy`, `gemara.lexicon`, `gemara.mappingDocument`,
  `gemara.auditLog`, `gemara.enforcementLog`, `gemara.evaluationLog`, plus `gemara.validate`.
- A `Gemara GRC Model` chapter appended to the generated `ARCHITECTURE.adoc`.
- `scripts/validate-gemara.sh` (`cue vet` against the Gemara schemas) and
  `docs/gemara-rendering.md`.
- Self-model additions: `FU-GEMARA-EXPORTER`, `REQ-EMG-015`, `FEAT-GEMARA-EXPORT`,
  authored `risks`/`poamItems`/`threatMitigations`, and ADRs `ADR-EMG-003`…`ADR-EMG-007`.
- **New `cmd/engtrace` CLI and `TRACE-MATRIX.json` traceability matrix** — emits a
  machine-readable traceability matrix (JSON and CSV) with a per-requirement status
  rollup (implemented / verified / delegated / orphan), resolved code references, and
  delegations. The CLI exits non-zero when any code trace link is dangling.
- **System-of-systems composition** — a model may reference downward subsystems either
  from local subdirectories or from external git repositories (cloned into a
  `.engmod/subsystems` cache). Composition enforces a workspace boundary, acyclicity, and
  `provides`/`requires` contract bindings, with diagnostics `composition.cycle`,
  `composition.out_of_workspace`, `composition.missing_ref`, `composition.clone_failed`,
  `composition.unsatisfied_require`, and `composition.untraceable_delegation`.
- **Hardware items and HW/SW interfaces** — model hardware items plus ICD/IRS interfaces
  carrying DO-254 DAL safety levels, part numbers, suppliers, and buses
  (ARINC429 / CAN / SPI / I2C / ethernet / cellular); rendered into `ARCHITECTURE.adoc`.
- **Requirement delegation** — a parent requirement delegates to a subsystem contract
  entry (no tiers). A delegation without a specific target raises
  `composition.untraceable_delegation`, and a delegation counts against the
  `requirement.orphan` check.
- **CI validation gauntlet** — `scripts/validate-all.sh`, wired into
  `.github/workflows/ci.yml`. Strict gates: `go build`, `engdoc` with zero errors,
  `engtrace` with zero dangling links, and artifact-freshness drift detected via `git diff`
  on `ARCHITECTURE.adoc` / `DECISIONS.adoc` / `TRACE-MATRIX.json`. Best-effort gates:
  Gemara `cue vet`, Structurizr DSL (behind `ENGMOD_VALIDATE_STRUCTURIZR=1`), and TRLC.

### Changed (behavioral)

- **Code-linking scanner now attaches markers to package-level `var`/`const` declarations**
  (`codemap/scan.go`; see `ADR-EMG-007`). Consequences:
  - `TRLC-LINKS`/`ENGMODEL-LINKS` markers placed before a package `var`/`const` now
    **link** instead of producing a `code.trace_unattached` warning — so some existing
    warnings disappear.
  - Scan output (and the inferred-code sections of generated docs) **gains** the linked
    `var`/`const` symbols.
  - **No previously-passing model fails**: `var`/`const` are not trace-*required*, so no
    new `code.missing_trlc_link` errors are introduced. Only functions/methods remain
    trace-required.
  - Consumers relying on `var`-marker warnings as a lint signal should note that
    markers before `var`/`const` are now considered valid placements.
- The generated `ARCHITECTURE.adoc` gains a trailing `Gemara GRC Model` chapter. Existing
  chapters are unchanged; consumers that assert an exact document structure should expect
  the additional chapter.
- **Trace-link integrity is now enforced as hard errors.** `TRLC-LINKS` markers must
  resolve to a requirement and `ENGMODEL-LINKS` markers to a model element (code links are
  scoped to the nearest enclosing model root); unresolved markers raise
  `code.dangling_requirement_link` / `code.dangling_model_link`, which fail the `engdoc`
  zero-error gate and make `engtrace` exit `1`. Functions/methods remain trace-required
  (`code.missing_trlc_link`), requirements with internal-only links raise
  `requirement.internal_link`, and untraced requirements raise the `requirement.orphan`
  warning.
- **Composition and delegation are validated.** Subsystem references are checked for
  workspace containment, acyclicity, and satisfied `provides`/`requires` bindings, emitting
  the `composition.*` diagnostics listed above; delegations without a resolvable target are
  rejected (`composition.untraceable_delegation`).

### Dependencies

- Added: `github.com/gemaraproj/go-gemara`, `github.com/defenseunicorns/go-oscal`,
  `github.com/goccy/go-yaml`, `github.com/santhosh-tekuri/jsonschema` (and transitive deps).
  Library consumers will pull these into their dependency graph. No dependency was removed.

## [0.0.1] — Baseline

Initial tagged baseline prior to the Gemara GRC rendering work.
