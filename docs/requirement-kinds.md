# Requirement kinds

The EARS text of a requirement describes the shape of one reaction. Some
requirements are not single reactions: an invariant, a bounded response, a
liveness property, a relation between two runs. Optional structured fields
next to the EARS text say which kind a requirement is, and the engine turns
them into checks (issue #36):

| Field | Value |
|---|---|
| `kind` | `reaction` (the default), `invariant`, `bounded-response`, `liveness` or `relational` |
| `forEach` | a catalog term or set ID |
| `deadline` | `{bound: <number > 0>, unit: <term ID>, clock: <machine variable>}` |
| `until`, `after` | catalog event IDs: the exit and the start of the requirement's scope |
| `evidence` | a list of `test`, `translation-validation`, `analysis` |

## Quint generation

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

`deadline.clock` names the clock:

- an authored `Integer` variable is used as it is: a step advances the
  deadline by the increase of the clock (a decrease, such as a reset, is no
  tick);
- any other name adds the step counter `v_<clock>` to the machine. It counts
  up to one more than the largest bound measured on it, so the state space
  stays finite (TLC needs that for the liveness properties of the same
  module).

The monitor `dl_<req>` holds the clock ticks since the obligation opened, -1
when none is open, and stops one past the bound. The check

```quint
val deadline_<req> = dl_<req> <= <bound>
```

is run (`quint run`) and verified (`quint verify`, Apalache) like an
invariant. The bound counts clock ticks and must be a whole number from 1;
`deadline.unit` only names the unit in the comment. A missing deadline, a
fractional bound or a clock that is not an `Integer` variable is an error.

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
only inside the scope, and the `until` event ends them.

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
