# Strategy documents

A module can hold its strategy as checked records of its engineering model (ADR-EMG-292): what its stakeholders need,
what it watches outside, the strategy kernel, the goals and measures, the roadmap, the capacity, and typed trace links
down to the capabilities of the system models that deliver them. The seven documents are optional for every module
kind. A repository that holds a strategy only uses a module of `kind: strategy`, which needs the `catalog`, `decisions`
and `strategy` documents only, has no requirement switches, and resolves every dependency it declares.

The documents hold **definitions and plans**, not a run of the plan: a need, a goal, a measure with its target, a work
package with its estimate. A measurement over time, a person or a product identifier does not belong in them. Every
record has an `id` and an `infoClass`, so a tool can tell which records it may show or send where.

The example `examples/atlas-industries/repos/company-strategy` is the fictional strategy of Atlas Industries. It links
its initiative and a need to the capabilities that the `portfolio`, `aegis` and `orion` modules of the same workspace
publish.

## The manifest

```yaml
schemaVersion: 3
module:
  path: models.atlas.example/strategy/atlas-industries@v0
  version: v0.1.0
  modelId: atlas-industries-strategy
  title: Atlas Industries Company Strategy
  kind: strategy                       # or system, software, ...: then the six system documents are required too
documents:
  catalog: [model/catalog.yml]
  decisions: [model/decisions.yml]
  needs: [model/needs.yml]             # all seven are optional for every kind; strategy is required for kind strategy
  intelligence: [model/intelligence.yml]
  strategy: [model/strategy.yml]
  measures: [model/measures.yml]
  roadmap: [model/roadmap.yml]
  capacity: [model/capacity.yml]
  traceLinks: [model/trace-links.yml]
dependencies:
  - {alias: portfolio, path: models.atlas.example/portfolio/atlas-industries@v0, version: v0.1.0, publications: [public]}
  - {alias: aegis, path: models.atlas.example/products/aegis-sentinel@v0, version: v0.1.0, publications: [public]}
publications:
  - {id: strategy, strategy: [VIS-ATLAS, GOAL-ATLAS-TRUSTED-EDGE, OBJ-ATLAS-FIELD-UPDATES, INI-ATLAS-EDGE-TRUST]}
lifecycle: {tier: prototype, bundles: [foundation], tierDecision: DEC-TIER-PROTOTYPE}
```

A publication's `strategy:` facet lists the strategy records another module may reference as `alias::ID`.

## The documents and their prefixes

Each document starts with `schemaVersion: 3`. The schemas are in `internal/model/schema/` (`needs.cue`,
`intelligence.cue`, `strategy.cue`, `measures.cue`, `roadmap.cue`, `capacity.cue`, `tracelinks.cue`, and the common
blocks in `common.cue`); the Go types are `model.NeedsDocument`, `model.IntelligenceDocument`, `model.StrategyDocument`,
`model.MeasuresDocument`, `model.RoadmapDocument`, `model.CapacityDocument` and `model.TraceLinksDocument`.

| Document | Lists | Prefixes |
| --- | --- | --- |
| `needs` | `stakeholders`, `needs`, `gaps` | `STK-`, `SN-`, `GAP-` |
| `intelligence` | `sources`, `evidence`, `signals`, `trends`, `scenarios` | `SRC-`, `EVD-`, `SIG-`, `TRD-`, `SCN-` |
| `strategy` | `visions`, `missions`, `diagnoses`, `policies` (with their `choices`), `options`, `assessments`, `strategies`, `goals`, `objectives`, `keyResults`, `increments`, `phases` | `VIS-`, `MSN-`, `DIAG-`, `GPOL-`, `CH-`, `OPT-`, `ASMT-`, `STRAT-`, `GOAL-`, `OBJ-`, `KR-`, `CINC-`, `CPH-` |
| `measures` | `measures` | `MEAS-` |
| `roadmap` | `buckets` (horizon columns, by `id`), `initiatives`, `bets`, `milestones`, `workPackages`, `handoffs` | `INI-`, `BET-`, `MS-`, `WP-`, `HO-` |
| `capacity` | `teams`, `skills`, `intervals`, `plans` | `TEAM-`, `SKILL-`, `PI-`, `CAPP-` |
| `traceLinks` | `traceLinks` | `LNK-` |

The **prefix registry** is part of the authoring contract (`engmod model authoring-contract`,
`stableIdentifiers.registry`): the prefix, record kind and documents of each record, and the prefixes reserved for
record kinds no document holds yet (`NSET-`, `MIS-`, `CRD-`, `CMP-`, `CMO-`, `TEC-`, `OPP-`, `THEME-`, `PRIN-`, `POL-`,
`INT-`, `WS-`). The registry avoids the prefixes the engine already uses elsewhere: a process phase is `PH-`, so a
capability phase is `CPH-`; a threat assumption is `ASM-` by convention, so a strategy assumption is an `ASMT-`
assessment. `LNK-` is shared with the requirement links.

The common blocks:

- `#RecordCore` is what every record carries: `id`, `infoClass`, and the optional `title`, `statement`, `owner`,
  `source`, `when`, `evidencedBy`, `provenance`, `scope`, `horizon` (a roadmap bucket) and `notes`.
- `#InfoClass` is the information class of the record: a `level` of the class ladder of the environment, and the
  optional `scheme`, `exportControl`, `owner`, `releasability` and `needToKnow`. The ladder itself is not part of the
  engine.
- `#Provenance` says who wrote the record: `createdBy` (a person or an agent), `onBehalfOf`, `agentRole`, `run` and the
  `sources` it rests on.
- `#Target` is a number to reach on a measure: `{measure: MEAS-..., op, threshold, objective, baseline, unit, due,
  conditions}`. A need's acceptance level, a key result and a leading indicator name their measure; a target without
  one does not validate.
- `#Scope` is what a record is about (`subject`, an entity of a system model, with `level` and `repo`), and
  `#PeriodDate` is a year, a month or a day (`YYYY`, `YYYY-MM`, `YYYY-MM-DD`): a target is often due in a month.
- A record that an agent writes is `proposed`; a person moves it along its status ladder (`approved` for a definition, `accepted` for evidence, `validated` for a need).

A short need, as in the example:

```yaml
needs:
  - id: SN-ATLAS-REMOTE-UPDATE
    said: We lose a day every time a sensor needs a firmware fix, because someone has to drive out to the site.
    source: SRC-ATLAS-CUSTOMER-PANEL
    heldBy: STK-ATLAS-OPERATOR
    statement: Update field devices remotely without a site visit.
    contributesTo: [GOAL-ATLAS-TRUSTED-EDGE]
    measuredBy:
      - {measure: MEAS-ATLAS-SITE-VISITS, op: "<=", threshold: 2, unit: visits per quarter}
    infoClass: {level: internal}
    status: validated
```

## Trace links

A trace link is a typed link from a record of this model to an entity of this model or to a published entity of a
dependency (`alias::CAP-...`). The types are `delivers`, `providedBy`, `advances`, `contributesTo`, `supports`,
`evidences`, `implements` and `respondsTo`. A link starts as `claimed` (proposed, by a person or a tool) and becomes
`accepted` when a person reviews it, recorded as `reviewedBy` (an actor or stakeholder of this model) and `reviewedOn`. A
link to a dependency is pinned to the dependency version it was reviewed at, like a requirement link:

```yaml
traceLinks:
  - id: LNK-ATLAS-001
    type: delivers
    from: INI-ATLAS-EDGE-TRUST
    to: portfolio::CAP-ATLAS-PORTFOLIO
    fit: partial
    status: accepted
    pinned: {version: v0.1.0}
    reviewedBy: STK-ATLAS-OPERATOR
    reviewedOn: 2026-12-08
```

`BuildEntityIndex`, `graph.search`, `graph.neighborhood`, `model.entity` and `model.list` show each strategy record
under its own kind and each trace link as an edge of type `trace_link`, with the link type as `via`.

## The rules

The rules fire only on the strategy documents, so they are opt-in codes and ship enforced (see
[rule-rollout.md](rule-rollout.md)). The local pass checks the module alone; the composed pass (`engmod compose`, the
MCP composition tools) checks the references to the dependencies it resolved.

| Code | Severity | Reports |
| --- | --- | --- |
| `strategy.duplicate_id` | error | Two records of the strategy documents with one ID. |
| `strategy.reference_unknown` | error | A reference with a prefix the field does not take, an ID that nothing in the model defines, a bucket that is not in the roadmap, a decision that is not in the decisions, or (composed) an ID the dependency does not define. |
| `strategy.dependency_undeclared` | error | `alias::ID` whose alias is not a declared dependency; a module references its own records without an alias. |
| `strategy.reference_unpublished` | error | (composed) `alias::ID` that the dependency defines but no selected publication exposes. |
| `strategy.link_type_mismatch` | error | `delivers` not from an initiative or bet to a capability, or `providedBy` not from a need to a capability. |
| `strategy.link_version_mismatch` | error | A pinned link to a dependency whose version is not the one `engmod.yml` pins. |
| `strategy.link_review_unrecorded` | error | An accepted link without `reviewedBy` (a known actor or stakeholder) and `reviewedOn`. |
| `strategy.link_claimed_only` | warning | A link nobody has accepted yet. |
| `statement.verb_first` | warning | A vision, mission, goal or objective statement, or an initiative, bet, work package or hand-off title, that does not start with a verb ("Update field devices", not "Field device updates"). The heuristic is `validate.VerbFirst`. |
| `coherence.means_end` | warning | A goal or objective that `drives` a record that is not broader (an objective drives a goal, a goal a mission or the vision) or says the same thing. |
| `model.prefix_reserved` | warn (v0.17) | An ID, in any document, with a registry prefix that belongs to another document or is reserved. |

## Moving a draft strategy into the documents

A strategy kept as loose YAML or in a tool of its own usually needs these changes before it validates:

- Add `schemaVersion: 3` to every file and list the files under `documents:` in `engmod.yml`.
- Rename prefixes that the registry gives to other records: an assumption `ASM-` becomes `ASMT-`, a capability phase
  `PH-` becomes `CPH-`.
- Turn single references that may be many into lists (`contributesTo`, a hand-off's `trace`).
- Give every target a measure (`measuredBy` with `measure: MEAS-...`) and every record an `infoClass`.
- Reference the records of the module itself without an alias, and the records of another module as `alias::ID` with
  the module declared as a dependency.
- Move the links into `traceLinks:` with `pinned: {version}`, and have a person accept the ones that hold.
