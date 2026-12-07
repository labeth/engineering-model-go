# Requirement kinds

EARS describes the shape of one reaction: `While` is a state guard, `When` an event, `If ... then` an
error transition, `Where` a feature and the response an effect. Many important properties are not one
reaction: an invariant (always, never), a bounded response (within one sample period), a scope that ends
(until the image is verified) or an order (after a patch load), liveness (eventually completes), a relation
between two runs (the same inputs give a byte-identical map file) and a quantification (for every memory
block). The requirement kinds (ADR-EMG-275) say which property a requirement states, so the engine can ask
for the right model and, later, generate the right check.

The EARS text stays the human-readable source and ears-lint-go is unchanged. The kinds are optional fields
of a requirement; a requirement without them is a reaction, so every existing model stays valid.

## Fields

```yaml
requirements:
  - id: REQ-EX-001
    text: The toolchain shall never place the stack, the pmdata section and the data section in one internal memory block.
    kind: invariant            # reaction (default) | invariant | bounded-response | liveness | relational
    forEach: TERM-MEMORY-BLOCK # optional: a catalog term
  - id: REQ-EX-002
    text: When an audio block arrives, the firmware shall deliver the processed block.
    kind: bounded-response
    deadline: {bound: 1, unit: TERM-SAMPLE-PERIOD, clock: SM-AUDIO.cycles}
  - id: REQ-EX-003
    text: While the firmware is in update mode, when an update request arrives, the firmware shall answer it.
    until: EVT-IMAGE-VERIFIED  # optional: the event that ends the While scope
    after: EVT-PATCH-LOADED    # optional: the event that has to happen first
  - id: REQ-EX-004
    text: When the user requests a map file, the toolchain shall write the same map file for the same inputs.
    kind: relational
    evidence: [test, translation-validation]
```

| Field | Value | Checked by |
|---|---|---|
| `kind` | `reaction` (the default when absent), `invariant`, `bounded-response`, `liveness` or `relational` | `requirement.kind_unknown` (any other text loads, so a model written for a later kind still loads) |
| `forEach` | a catalog entry ID (any catalog group) | `requirement.foreach_unresolved` |
| `deadline.bound` | a positive number | `requirement.deadline_invalid` |
| `deadline.unit` | a catalog entry ID (for example `TERM-SAMPLE-PERIOD`) | `requirement.deadline_invalid` |
| `deadline.clock` | an `Integer` machine variable: `MACHINE-ID.variable`, or the bare name when exactly one local machine declares it | `requirement.deadline_invalid` |
| `until`, `after` | a catalog event ID or a behavior event ID | `requirement.order_unresolved` |
| `evidence` | a list of `test`, `translation-validation`, `analysis` | the CUE schema (any other value fails the load) |

An `alias::ID` reference (an imported term, event or variable) is not resolved locally; an imported
`alias::REQ-*` requirement is checked in its own model.

## Engine behaviour per kind

| Kind | What models it | Checks of this release |
|---|---|---|
| `reaction` | a machine transition or an `appliesTo` machine, state, transition, event or flow | `behavior.requirement_unmodeled` for an event-driven, state-driven or stateful complex text, as before |
| `invariant` | a machine invariant of `behavior.yml` whose `requirements` list the requirement; `appliesTo` does not count | `behavior.requirement_unmodeled` when no machine invariant lists it, also in a model without a machine (the author opted in with the kind) |
| `bounded-response` | a machine and its `deadline` | `requirement.deadline_missing` without `deadline`; the reaction check as for a reaction |
| `liveness` | a temporal property (eventually, with declared fairness), checked in verify mode only | the reaction check as for a reaction |
| `relational` | the evidence named in `evidence` (tests, translation validation, SMT), never a single machine | exempt from `behavior.requirement_unmodeled`; `requirement.relational_evidence_missing` without `evidence` |

`forEach`, `until` and `after` apply to any kind. A requirement without `kind` whose text says *always*,
*never*, *shall not*, *eventually* or *within* gets `requirement.kind_mismatch_hint`, which suggests the
kind; an explicit kind, `reaction` included, is the author's answer and silences it. Retired and rejected
requirements are not asked for the hint.

## Diagnostics and tier policy

| Code | Reported at | Rule |
|---|---|---|
| `requirement.kind_unknown` | `requirements[i].kind` | a kind that is none of the five |
| `requirement.deadline_missing` | `requirements[i]` | a `bounded-response` requirement without `deadline` |
| `requirement.deadline_invalid` | `requirements[i].deadline.bound`, `.unit`, `.clock` | a bound that is not positive, a unit that is not a catalog term, a clock that is missing, unknown, ambiguous or not `Integer` |
| `requirement.order_unresolved` | `requirements[i].until`, `requirements[i].after` | an event that is neither a catalog nor a behavior event |
| `requirement.foreach_unresolved` | `requirements[i].forEach` | a catalog term the catalog does not define |
| `requirement.relational_evidence_missing` | `requirements[i]` | a `relational` requirement without `evidence` |
| `requirement.kind_mismatch_hint` | `requirements[i].text` | no `kind`, and the text says always, never, shall not, eventually or within |

Each is a warning of `validate.Bundle`. The tier row is `W W W E E`: a warning up to mvp and an error at
product and operational, so at tier product an invariant or bounded-response requirement has to be covered
by a machine invariant or a deadline and a relational one by evidence. The rules roll out in stages
(ADR-EMG-095, [rule-rollout.md](rule-rollout.md)): they are at `warn` in v0.16, so they are warnings at
every tier while downstream models tag their requirements, and `lifecycle.raise` lifts the cap at once.
v0.17 promotes them to `enforce-new`, which makes them errors at product and operational unless a POA&M
`defers` entry names the finding.

The invariant branch of `behavior.requirement_unmodeled` keeps that code's row (`D D W W E`) and is not in
rollout: it fires only on `kind: invariant`, a field a model opts into.

## Outputs

- **Authoring contract** (`model.authoringContract`, `engineering-model.authoring.v11`): the requirement
  field set lists the fields, `requirementDeadline` is the field set of `deadline`, the enums
  `requirement.kind` and `requirement.evidence` give the values, a field rule describes the kinds, and the
  tier policy and rollout tables carry the seven codes.
- **MCP `requirements.get`**: the requirement with the fields it writes (`kind`, `forEach`, `deadline`,
  `until`, `after`, `evidence`) and `kind`, its effective kind (`reaction` when it writes none).
- **Architecture document**: the requirement section of the traceability appendix lists the fields as an
  AsciiDoc labeled list after the text (`Kind::`, `For each::`, `Deadline:: within 1 TERM-SAMPLE-PERIOD,
  clock SM-AUDIO.cycles`, `Until::`, `After::`, `Evidence::`).
- **Trace matrix** (`TRACE-MATRIX.json`, MCP `trace.matrix`): each row carries `kind`, `forEach`,
  `deadline {bound, unit, clock}`, `until`, `after` and `evidence`.

Each output leaves out the fields a requirement does not write, so the outputs of a model without them do
not change.

## Go API

The fields are on `model.Requirement` (root facade `engmodel.Requirement`):

```go
Kind     string               `yaml:"kind,omitempty" json:"kind,omitempty"`
ForEach  string               `yaml:"forEach,omitempty" json:"forEach,omitempty"`
Deadline *RequirementDeadline `yaml:"deadline,omitempty" json:"deadline,omitempty"`
Until    string               `yaml:"until,omitempty" json:"until,omitempty"`
After    string               `yaml:"after,omitempty" json:"after,omitempty"`
Evidence []string             `yaml:"evidence,omitempty" json:"evidence,omitempty"`

type RequirementDeadline struct {
	Bound float64 `yaml:"bound" json:"bound"`
	Unit  string  `yaml:"unit" json:"unit"`
	Clock string  `yaml:"clock" json:"clock"`
}
```

- `model.RequirementKindOf(r)` (`engmodel.RequirementKindOf`): the trimmed kind, `reaction` when empty; an
  unknown kind is returned as written.
- `model.RequirementKind*` and `model.RequirementEvidence*` (also on the root facade), `model.RequirementKinds`,
  `model.RequirementEvidenceKinds` and `model.KnownRequirementKind(kind)`.
- `model.ResolveMachineVariable(machines, ref)` resolves a clock (`MACHINE-ID.variable` or a bare name one
  machine declares) to a `MachineVariableRef{Machine, Variable}`, or returns an error that says why not.
- `RequirementDeadline.String()` renders `within <bound> <unit>, clock <clock>`.

A generator reads the kind with `RequirementKindOf`, resolves the clock with `ResolveMachineVariable` and
can rely on the validation of this page: a model whose check has no `requirement.*` kind finding has
resolvable `forEach`, `until`, `after`, `deadline.unit` and `deadline.clock` references.

## Phases

1. This release: the fields, their validation, the diagnostics at `warn`, the invariant and relational cases
   of `behavior.requirement_unmodeled` and the outputs.
2. The Quint generator: invariant and deadline first, liveness later (see Quint below).
3. Downstream models tag their invariants and relational requirements and add deadlines to their real-time
   requirements.
4. v0.17 promotes the seven codes to `enforce-new`: errors at product once the downstream models are clean.

Not part of this design: new EARS sentence patterns or changes to ears-lint-go (the structured field says the
same thing once, machine-readably, with IDs the engine resolves), hyperproperty checking in Quint (relational
requirements stay with tests, translation validation or SMT), and the trace coverage per `forEach` element
(it needs parameterised tests to report).

## Quint

The Quint generation of the kinds is written by the Quint follow-up.
