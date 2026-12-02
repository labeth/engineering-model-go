# Process and method documents

A module can describe the process it follows and the method that performs it today as two optional documents of its
engineering model (ADR-EMG-264): `documents.process` and `documents.method`. A repository that only describes a
process uses a module of `kind: process`, which needs the `catalog`, `decisions` and `process` documents only. A company
repository composes the released process modules of the teams with shared role and standards catalog modules, and a
process tool reads the composed result as the **process projection** (`engprocess export`).

The documents hold **definitions only**: flows, steps, roles, tools, artifact types, standards catalogs, statements of
applicability and method bindings. They never hold a run of a flow, a measurement, a person or a product identifier. A
step names the *types* of the events that start and end it, never an event.

The example `examples/process-family` has four modules: a role registry, a standards catalog of two fictional
standards, the delivery flows of a team with their method, and a company process that pins the three.

## The manifest

```yaml
schemaVersion: 3
module:
  path: models.example.com/flows/delivery@v0
  version: v0.3.0
  modelId: example-delivery
  title: Example Corp delivery flows
  introduction: The change, review and release flows of the delivery teams.
  kind: process                        # or system, software, ...: then the six system documents are required too
documents:
  catalog: [model/catalog.yml]
  decisions: [model/decisions.yml]
  process: [model/process.yml]         # optional for every kind but process
  method: [model/method.yml]           # always optional
dependencies:
  - {alias: roles, path: models.example.com/company/roles@v0, version: v0.2.0, publications: [roles]}
  - {alias: std, path: models.example.com/standards/example@v0, version: v0.1.0, publications: [catalog]}
publications:
  - {id: process, process: [PROC-CHANGE, PROC-REVIEW, PROC-RELEASE]}
  - {id: links, process: [TOOL-GIT-HOST, ATY-PULL-REQUEST]}
  - {id: method, method: [MB-CHANGE-REQS]}
lifecycle: {tier: prototype, bundles: [foundation], tierDecision: DEC-TIER-PROTOTYPE}
```

- `kind: process` requires only `catalog`, `decisions` and `process`, and has no requirement switches
  (`requirementLinks`, `lintRun.mode`). Every other module kind requires the six system documents as before.
- A publication has two more facets. `process:` lists top-level IDs of the process document: flows (a published flow
  exposes its steps), roles, tools, artifact types, standards (a published standard exposes its clauses) and phases.
  `method:` lists method bindings. The publication IDs are free; `process`, `method`, `links`, `catalog`, `roles` and
  `frame` are the names the design uses.
- A process or method reference `alias::ID` resolves the dependency it names **without a subsystem**. A module of kind
  process resolves every dependency it declares. Only what the selected publications expose is visible; the dependency
  is locked in `engmod.lock.yml` like a subsystem dependency.

## IDs and references

| Entity | ID | Reference from the same module | Reference from another module |
|---|---|---|---|
| flow | `PROC-*` | `PROC-CHANGE` | `alias::PROC-CHANGE` |
| step | local to its flow, `[A-Z0-9][A-Z0-9-]*` | `REQS` (same flow) or `PROC-CHANGE/REQS` | `alias::PROC-CHANGE/REQS` |
| criterion | local to its step | (not referenced) | |
| role | `ROLE-*` | `ROLE-DEVELOPER` | `roles::ROLE-DEVELOPER` |
| tool | `TOOL-*` | `TOOL-GIT-HOST` | `alias::TOOL-GIT-HOST` |
| artifact type | `ATY-*` | `ATY-PULL-REQUEST` | `alias::ATY-PULL-REQUEST` |
| phase | `PH-*` | `PH-CONCEPT` | `frame::PH-CONCEPT` |
| standard | `STD-*` | `STD-EXQ` | `std::STD-EXQ` |
| clause | the standard's own form (`8.3.3`, `A.8.32`, `PO.1`, `BUILD-L1`) | `8.3.3` or `STD-EXQ/8.3.3` | `std::8.3.3` or `std::STD-EXQ/8.3.3` |
| method binding | `MB-*` | (not referenced) | |

A clause reference without a standard resolves when exactly one standard of the module defines the clause; when two
do, `process.clause_ambiguous` asks for `STD-ID/CLAUSE`. A new edition of a standard is a new catalog (a new major
module path), because clause IDs change; `previous` on a clause names the clause of the previous edition.

## The process document

```yaml
schemaVersion: 3
process:
  phases:
    - {id: PH-CONCEPT, title: Concept, description: optional}
  roles:
    - {id: ROLE-DEVELOPER, title: Developer, kind: person, description: optional}   # kind: person | agent | ci
  tools:
    - {id: TOOL-GIT-HOST, title: Git hosting, url: "https://git.example.com", description: optional}
  artifactTypes:
    - id: ATY-PULL-REQUEST
      title: Pull request
      owner: TOOL-GIT-HOST                                   # the tool that owns it (required by validation)
      openIn:                                                 # link templates ...
        - {tool: TOOL-GIT-HOST, url: "{repoUrl}/pull/{number}"}
    - id: ATY-RELEASE-NOTE
      title: Release note
      owner: TOOL-GIT-HOST
      notLinkable: Kept in the release archive, which has no stable address.   # ... or the reason there is none
  standards:
    - id: STD-EXQ
      title: Example Quality Management Standard
      edition: "2024"
      href: https://standards.example.com/exq                # where the licensed copy is kept (optional)
      clauses:
        - {id: "8.3.3", title: Design inputs, group: 8 Operation, previous: "7.3.2"}   # our short title, never the text
  applicability:                                              # statements of applicability (a company module)
    - standard: std::STD-EXQ
      notApplicable:
        - {clauses: ["7.1.4"], reason: No measuring equipment., owner: roles::ROLE-QUALITY-MANAGER, agreed: true}
      external:
        - {clauses: ["9.2", "9.3"], flow: PROC-EXT-AUDIT, owner: roles::ROLE-QUALITY-MANAGER, note: optional}
  flows:
    - id: PROC-CHANGE
      title: Change from request to merged pull request
      version: 2.1.0                                          # MAJOR.MINOR.PATCH, one per flow
      owner: roles::ROLE-PROCESS-OWNER
      group: change
      purpose: Take one change from a request to a merged pull request.
      why: optional
      trigger: A request to add, change or fix something.
      outcomes: {success: Merged., failure: Stopped at the failing step.}
      phases: [frame::PH-CONCEPT]
      steps:
        - id: REQS
          title: Write the requirements
          description: optional
          kind: action               # action | decision | checkpoint | ci-check | subflow | handoff
          performer: {role: roles::ROLE-MODELER-AGENT, kind: agent, level: A2, acceptedBy: roles::ROLE-DEVELOPER}
          accountable: roles::ROLE-DEVELOPER
          inputs: [ATY-SPEC]
          outputs: [ATY-REQUIREMENT]
          doneWhen: Each requirement is a SHALL sentence with verification criteria.
          light: Each behaviour has one requirement.             # the done-when text below a tier
          applies: {from: prototype, bundles: [security]}       # tier from which it applies, bundles it applies to
          events: {start: change.step.started/reqs, end: change.step.finished/reqs}   # event types only
          next: [BUILD]
          standards:
            - clause: std::8.3.3
              relation: satisfies                              # satisfies | contributes | evidences
              evidence: [ATY-REQUIREMENT]
              status: confirmed                                # proposed (default) | confirmed | retired
              confirmed: {by: roles::ROLE-QUALITY-MANAGER, on: "2026-11-30", flowVersion: 2.1.0, edition: "2024"}
              note: optional
              applies: {from: mvp}
        - id: DECIDE
          title: The decider approves the head commit
          kind: checkpoint
          lock: true
          rapid: {R: [roles::ROLE-DEVELOPER], A: [roles::ROLE-REVIEWER], P: [], I: [roles::ROLE-MODELER-AGENT], D: [roles::ROLE-RELEASE-MANAGER]}
          entry:
            - {id: E1, text: The pull request is marked ready., check: {kind: human}}
          exit:
            - {id: X1, text: One decider approved the head commit., check: {kind: ci, rules: [policy/decider-approved], role: optional}, evidence: [ATY-PR-REVIEW], applies: {from: mvp}}
          branches:
            - {label: approved, next: RELEASE}
            - {label: changes requested, next: BUILD}
        - {id: REVIEW, title: Review the change, kind: subflow, target: PROC-REVIEW, next: [DECIDE]}
        - {id: RELEASE, title: Hand over to the release flow, kind: handoff, target: PROC-RELEASE/NOTES}
```

Every list is optional. The CUE schema (`internal/model/schema/process.cue`) is closed: an unknown field, kind or
level is a load error.

- **Performer and automation level.** `level` A0 (manual) to A4 (fully automatic). An A2 step names `acceptedBy`, the
  role that accepts the result; an A3 step says in `reverse` how its result is reversed.
- **RAPID.** Every role list is optional, but a `decision` or `checkpoint` names exactly one `D`, and every `D` and `A`
  is a role of kind person.
- **Subflow and hand-off.** A `subflow` step calls another flow (`target` a flow) and waits; a `handoff` step ends here
  and continues in another flow (`target` a flow or a step of one).

## The method document

```yaml
schemaVersion: 3
method:
  bindings:
    - id: MB-CHANGE-REQS
      title: optional
      step: PROC-CHANGE/REQS             # FLOW/STEP, or alias::FLOW/STEP of a published flow
      skills: [requirements-writing]
      agents: [modeler]
      checks: [model-check]
      ciJobs: [ci.yml#test]
      guidance: {tool: TOOL-GIT-HOST, type: ATY-REQUIREMENT, ref: docs/requirements.md}   # a link, never a copy
      coverage: handled                  # handled | partial | model-only | not-handled | out-of-scope
      gap: optional, what is not handled
      standards:                         # mappings that belong to the method, not to the process
        - {clause: std::4.4, relation: contributes, note: The flow is documented as model data.}
```

A clause about *what* maps to the step; one about *how* (a build platform, pinned tools) maps to the binding, so a
method change does not touch the process claims.

## Checks

The rules of the documents run in `validate.Bundle` (every CLI check, the Go API `ValidateBundle`) for the module's own
references and in the composition for the references into dependencies. They fire only on the opt-in documents, so they
need no rollout (`optInCodes`, docs/rule-rollout.md). Every finding has a remedy.

| Code | Severity | Finding |
|---|---|---|
| `process.role_unknown`, `process.phase_unknown`, `process.tool_unknown`, `process.artifact_type_unknown`, `process.standard_unknown`, `process.flow_unknown`, `process.step_unknown`, `method.step_unknown`, `process.clause_unknown` | error | a reference names nothing (locally or in the dependency) |
| `process.clause_ambiguous` | error | two standards define the clause; write `STD-ID/CLAUSE` |
| `process.dependency_undeclared` | error | `alias::` names no dependency of engmod.yml |
| `process.reference_unpublished` | error | the dependency has it, but no selected publication exposes it |
| `process.duplicate_id` | error | a top-level ID twice, a step twice in a flow, a criterion twice in a step, a clause twice in a standard |
| `process.decider_missing`, `process.decider_multiple` | error | a decision or checkpoint without exactly one `rapid.D` |
| `process.rapid_not_person` | error | an agent or ci role in `rapid.D` or `rapid.A` |
| `process.accepted_by_missing` | error | an A2 step without `performer.acceptedBy` |
| `process.reverse_missing` | error | an A3 step without `performer.reverse` |
| `process.target_missing` | error | a subflow or hand-off without `target` |
| `process.artifact_type_unowned` | error | an artifact type without `owner` |
| `process.artifact_type_unlinkable` | error | an artifact type without `openIn` and without `notLinkable` |
| `process.not_applicable_unreasoned` | error | a not-applicable entry without `reason` or `owner` |
| `process.mapping_confirmed_by_agent` | error | a mapping confirmed by an agent or ci role |
| `process.mapping_confirmation_incomplete` | error | `status: confirmed` without `confirmed {by, on, flowVersion, edition}` |
| `process.mapping_confirmation_stale` | error | confirmed for another major flow version or another edition: set it back to proposed |
| `process.mapping_without_evidence` | warning | a `satisfies` mapping without `evidence` |
| `process.flow_version_unbumped` | error | a flow's version bump is smaller than its changes need (`engprocess versions`, `engws release-check`) |
| `process.module_version_too_small` | error | the release tag bumps less than the largest flow change (`engws release-check`) |
| `process.module_version_conflict` | error | the composition holds one module at two versions (projection) |

A step without a method binding and a clause neither mapped, nor not applicable, nor handled by an external flow are
**gaps**, shown by the coverage and `unboundSteps`, not errors.

### Versions

Each flow has its own semantic version (design 6.5):

- **MAJOR**: a step added, removed or reordered; a step's kind, performer, accountable role, RAPID, entry or exit
  criteria, successors, branches, target, tailoring or lock changed; an input or output removed; a mapping removed or
  its relation changed.
- **MINOR**: a compatible addition (a mapping, an input or output, an event type), a changed owner, group or phase, any
  other change of a mapping.
- **PATCH**: wording (titles, descriptions, done-when and light texts, purpose, trigger, outcomes, a mapping note).

`engprocess versions --model engmod.yml --base <git ref>` compares the flows with the model at the ref (the previous
release tag) and fails with `process.flow_version_unbumped`. `engws release-check` runs the same check against the
previous release tag for a model with a process document and also requires the tag to bump at least as much as the
largest flow change (below v1 a minor tag allows a major flow change). A mapping confirmed for another major flow version
is `process.mapping_confirmation_stale`, so a MAJOR change sends the confirmed mappings of a flow back to proposed.

## Coverage

For each standard, each clause is

- **covered** when a `satisfies` mapping in scope names it,
- **partly** when only `contributes` or `evidences` mappings do,
- **n/a** when a statement of applicability marks it not applicable,
- **external** when a statement names the external flow that handles it,
- a **gap** otherwise.

The scope is every flow, or the selected flows rolled up through their `subflow` steps (transitively). Steps and mappings
whose `applies` does not hold at the selected tier (`from` above it) or bundles (none of them selected; `foundation`
always applies) do not count, nor do retired mappings, nor, with confirmed-only, proposed ones. The statements of
applicability are those of the root module.

```bash
go run ./cmd/engprocess coverage --model engmod.yml --tier mvp --bundle security \
  --flow models.example.com/flows/delivery@v0::PROC-CHANGE --standard models.example.com/standards/example@v0::STD-EXQ
```

## The process projection

`engprocess export --model engmod.yml [--out file] [--workspace off|<path>] [--lock check|write]` writes the projection
of the composed process, `engmod-process-projection/1`, as JSON. Every reference is canonical:
`<module path>::<ID>` for an entity, `<module path>::PROC-ID/STEP` for a step, `<module path>::STD-ID/CLAUSE` for a clause;
a reference that does not resolve keeps its authored text and has a diagnostic. Only what the selected publications of
each dependency expose is exported. Lists are sorted by reference and diagnostic paths are relative to the model
directory, so the export is reproducible. The command exits 1 when a diagnostic is an error.

| Key | Content |
|---|---|
| `schema` | `engmod-process-projection/1` |
| `root` | the module path of the root module |
| `modules[]` | `path`, `version`, `modelId`, `kind`, `title`, `root`, `local` (a workspace checkout), `dependencies` (alias to module path) |
| `phases[]`, `roles[]`, `tools[]` | `ref`, `module`, `id`, `title`, and `description`; a role has `kind`, a tool `url` |
| `artifactTypes[]` | `ref`, `module`, `id`, `title`, `description`, `owner`, `openIn[] {tool, url}`, `notLinkable` |
| `flows[]` | `ref`, `module`, `id`, `title`, `version`, `owner`, `group`, `purpose`, `why`, `trigger`, `outcomes {success, failure}`, `phases[]`, `steps[]` |
| `flows[].steps[]` | `ref`, `id`, `flow`, `title`, `description`, `kind`, `performer {role, kind, level, acceptedBy, reverse}`, `accountable`, `rapid {R, A, P, I, D}`, `inputs[]`, `outputs[]`, `doneWhen`, `light`, `applies {from, bundles}`, `entry[]`, `exit[]` (`{id, text, check {kind, rules, role}, evidence[], applies}`), `events {start, end}`, `next[]`, `branches[] {label, next}`, `target`, `lock`, `bindings[]` |
| `methodBindings[]` | `ref`, `module`, `id`, `title`, `step`, `skills[]`, `agents[]`, `checks[]`, `ciJobs[]`, `guidance {tool, type, ref}`, `coverage`, `gap` |
| `standards[]` | `ref`, `module`, `id`, `title`, `edition`, `href`, `description`, `clauses[] {ref, id, title, group, previous}` |
| `applicability[]` | `module`, `standard`, `notApplicable[] {clauses[], reason, owner, agreed}`, `external[] {clauses[], flow, owner, note}` |
| `mappings[]` | `source` (a step or binding), `layer` (`process` or `method`), `module`, `clause`, `standard`, `relation`, `evidence[]`, `status`, `confirmed {by, on, flowVersion, edition}`, `note`, `applies` |
| `coverage[]` | per standard: `standard`, `title`, `edition`, `counts {clauses, covered, partly, gap, notApplicable, external}`, `clauses[] {clause, id, title, group, status, mappings[] {source, layer, relation, status}, notApplicable, external}` (no filter) |
| `unboundSteps[]` | the steps no method binding names (subflow and hand-off steps excepted) |
| `diagnostics[]` | the process diagnostics of the root module and the diagnostics of the composition |

`examples/process-family/repos/company/generated/PROCESS.json` is the projection of the example; the validation gauntlet
regenerates it and fails on drift.

## Gemara mapping documents

`engprocess gemara --model engmod.yml --out-dir <dir> [--author ...] [--version ...] [--date ...]` writes one OpenSSF
Gemara mapping document per standard that has a mapping (`process-mapping-<standard>.yaml`). The source entries are the
steps and method bindings (canonical references, entry type Control), the target entries the clause IDs (entry type
Guideline), one mapping per source and relation: `satisfies` is `implements`, `contributes` is `supports`, `evidences`
is `relates-to`; a confirmed mapping has confidence High and any other Low. An OSCAL export of the mappings is not
implemented yet.

## Go API and MCP tools

The facade (`api_process.go`) has `LoadProcessProjection(manifestPath, ResolutionOptions)`, `ProjectProcessBundle`,
`BuildProcessProjection(CompositionResult)`, `BuildProcessProjectionFromBundle`, `EncodeProcessProjection`,
`ProcessCoverage(projection, ProcessCoverageOptions)`, `DiffProcessFlow`, `DiffProcessFlows`, `CheckProcessFlowVersions`,
`LargestProcessBump` and `ProcessGemaraMappingDocuments`, with the `ProcessProjection*` types; the document types are
aliases (`ProcessDocument`, `ProcessFlow`, `ProcessStep`, `MethodBinding`, `StandardMapping`, ...).

The MCP server has `process.flow` (`flowId`), `process.step` (`stepId`), `process.criteria` (`stepId`), `process.clauses`
(`stepId` or `clauseId`) and `process.coverage` (`standardId`, `flowId`, `tier`, `bundle`, `confirmedOnly`). They accept a
canonical reference, `alias::ID` of the root's dependencies or an ID that one module defines, and compose like
`composition.resolve` (lock check, module cache reuse).
