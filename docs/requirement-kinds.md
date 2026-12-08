# Requirement kinds

EARS describes the shape of one reaction: `While` is a state guard, `When` an event, `If ... then` an
error transition, `Where` a feature and the response an effect. Many important properties are not one
reaction: an invariant (always, never), a bounded response (within one sample period), a scope that ends
(until the image is verified) or an order (after a patch load), liveness (eventually completes), a relation
between two runs (the same inputs give a byte-identical map file) and a quantification (for every memory
block). The requirement kinds (ADR-EMG-275) say which property a requirement states, so the engine can ask
for the right model and generate the right check.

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
(ADR-EMG-095, [rule-rollout.md](rule-rollout.md)): they were at `warn` in v0.16, warnings at every tier
while downstream models tagged their requirements, and are at `enforce-new` since v0.17, which makes them
errors at product and operational unless a located POA&M `defers` entry names the finding. The hint keeps
its row and stays a warning at every tier.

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
   of `behavior.requirement_unmodeled`, the outputs and the Quint checks (see Quint below).
2. The trace's timing evidence and the coverage per `forEach` element, which needs a members list in the catalog.
3. Downstream models tag their invariants and relational requirements and add deadlines to their real-time
   requirements.
4. v0.17 promotes the seven codes to `enforce-new`: the six resolution codes are errors at product and
   operational (no downstream model had a finding of them when v0.17 promoted them).
   `requirement.kind_mismatch_hint` is a text heuristic and stays a warning at every tier by its row.

Not part of this design: new EARS sentence patterns or changes to ears-lint-go (the structured field says the
same thing once, machine-readably, with IDs the engine resolves), hyperproperty checking in Quint (relational
requirements stay with tests, translation validation or SMT), and the trace coverage per `forEach` element
(it needs parameterised tests to report).

## Quint

`engquint generate` turns the kinds into Quint checks in the module of each
machine the requirement belongs to, and prints, for every requirement that
uses one of the fields, the vals and temporal properties that check it or why
none does. A requirement belongs to a machine when its `appliesTo` names the
machine, one of its states or transitions, or when a state, transition or
invariant of the machine lists it in `requirements`.

A model whose requirements use none of the fields (or only `kind: reaction`
and `evidence`) generates byte-identical modules.

### Triggers and responses

A bounded-response or liveness requirement is an obligation that a trigger
opens and a response closes:

- a **trigger** is a transition on an event the requirement's `appliesTo`
  names (the `When` event of the EARS text). When the machine has no such
  transition, the obligation opens with the scope: in the initial state, or on
  the `after` event;
- a **response** is entering a state linked to the requirement or taking a
  linked transition that is not a trigger. A trigger is never its own
  response.

A bounded-response or liveness requirement without a response in its machine
is the error `quint.response_missing`.

### invariant

The machine invariant that lists the requirement is checked in every state as
before, under its `inv_<invariant>` name; `engquint check` runs and verifies
it, and its result is formal evidence for the requirement. An invariant
requirement that no invariant lists is reported as checked by nothing.

### bounded-response

`deadline.clock` names the clock, resolved like the model resolves it
(`MACHINE-ID.variable`, or the bare name of a variable):

- an `Integer` variable of the machine is used as it is: a step advances the
  deadline by the increase of the clock (a decrease, such as a reset, is no
  tick);
- a variable of another machine cannot be counted in this one:
  `quint.clock_elsewhere`;
- a clock no machine declares adds the step counter `v_<clock>` to the
  machine. It counts up to one more than the largest bound measured on it, so
  the state space stays finite (TLC needs that for the liveness properties of
  the same module). The model's `requirement.deadline_invalid` warns about
  such a clock.

The monitor `dl_<req>` holds the clock ticks since the obligation opened, -1
when none is open, and stops one past the bound. The check

```quint
val deadline_<req> = dl_<req> <= <bound>
```

is run (`quint run`) and verified (`quint verify`, Apalache) like an
invariant. The bound counts clock ticks and must be a whole number from 1;
`deadline.unit` only names the unit in the comment. A missing deadline, a
fractional bound or a clock that is not an `Integer` variable is an error.

A step in which the machine does nothing (the idle step) leaves the monitors as
they are, so a machine that stops after a trigger never misses its deadline in
this check: only the clock's ticks count. Pair the deadline with a `liveness`
requirement, or a machine without dead ends, when the response must also come.

### liveness

```quint
temporal live_<req> = weakFair(step, <all variables>) implies always(<trigger> implies eventually(<response>))
```

or `eventually(<response>)` when the obligation opens in the initial state.
The declared fairness is weak fairness of `step`: in a state where some
transition stays enabled, one is eventually taken. Under fairness a self-loop
that changes no variable is a stuttering step, not progress.

Apalache cannot check fairness, so `engquint check --mode verify` (and
`both`) verifies each temporal property with `quint verify --backend=tlc`. TLC
runs from the jar of the pinned Apalache distribution under `QUINT_HOME`,
offline, and explores the whole state space: an unbounded authored counter
makes it run until the call times out, which is an error, never a pass. TLC
writes no ITF file, so the counterexample is read from its output. In run mode
the property's result is `not-checked` with the message `not checked in run
mode`; it is no evidence and does not fail the check.

### forEach

The invariants, the deadline val and the temporal property of the requirement
are quantified over the catalog set:

```quint
pure val each_<set> = Set("<forEach ID>")
val inv_<invariant> = each_<set>.forall(elem => <expression>)
```

The catalog lists no members of a set, so the set holds one representative
element. No machine variable depends on the element, so the check of that
element is the check of every element; per-element checks need a member list
in the catalog. A `forEach` that is no catalog entry is an error.

### until and after

The scope history variable `sc_<req>` is true while the requirement's scope is
open: false at the start when `after` is set (true otherwise), true after a
transition on the `after` event, false after a transition on the `until`
event (the scope exit). The invariants that list the requirement become
`sc_<req> implies (<expression>)`; the deadline and liveness obligations open
only inside the scope, and the `until` event ends them. With `until` and no
`after`, the scope opens once, at the start, and does not open again after the
`until` event; set `after` to the event that starts the next scope when it
should.

All requirements one machine invariant lists must have the same `after`,
`until` and `forEach` (`quint.scope_conflict` otherwise). An `after` event that
no transition of the machine is on would keep the scope closed and every
scoped check vacuous: that is the error `quint.scope_event_missing`. A
reaction requirement with a scope gets the history variable and no check of
its own.

### relational

A relational requirement compares two runs, which no single machine can
express. It generates no Quint; the report says `relational: no Quint output`
and names its `evidence`. A machine invariant that lists a relational
requirement is no evidence for it (warning `quint.relational_not_modeled`).
