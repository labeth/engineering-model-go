// ENGMODEL-OWNER-UNIT: FU-QUINT-EXPORTER

// Package quint generates one Quint module per behavior machine and turns the
// requirement kinds (ADR-EMG-275) into checks in the module of each machine a
// requirement belongs to. A requirement belongs to a machine when its
// appliesTo names the machine, one of its states or transitions, or when a
// state, transition or invariant of the machine lists it in requirements.
// engquint generate prints, for every requirement that uses a kind field, the
// vals and temporal properties that check it or why none does. A model whose
// requirements use none of the fields (or only kind reaction and evidence)
// generates byte-identical modules.
//
// # What models each kind
//
//	reaction          a machine transition, or an appliesTo machine, state, transition, event or flow;
//	                  behavior.requirement_unmodeled for an event-driven, state-driven or stateful text
//	invariant         a machine invariant whose requirements list it (appliesTo does not count);
//	                  behavior.requirement_unmodeled when none does, also in a model without a machine
//	bounded-response  a machine and its deadline; requirement.deadline_missing without one
//	liveness          a temporal property (eventually, under weak fairness), checked in verify mode only
//	relational        the evidence it names, never a single machine; exempt from
//	                  behavior.requirement_unmodeled
//
// # Triggers and responses
//
// A bounded-response or liveness requirement is an obligation a trigger opens
// and a response closes. A trigger is a transition on an event the
// requirement's appliesTo names; without one the obligation opens with the
// scope (in the initial state, or on the after event). A response is entering
// a state linked to the requirement or taking a linked transition that is no
// trigger; a trigger is never its own response. Without a response in the
// machine it is the error quint.response_missing.
//
// # invariant
//
// The machine invariant that lists the requirement is checked in every state
// under its inv_<invariant> name; engquint check runs and verifies it, and its
// result is formal evidence for the requirement.
//
// # bounded-response
//
// deadline.clock is resolved like the model resolves it. An Integer variable
// of the machine is used as it is: a step advances the deadline by the
// increase of the clock (a decrease, such as a reset, is no tick). A variable
// of another machine is quint.clock_elsewhere. A clock no machine declares
// adds the step counter v_<clock>, which counts up to one more than the
// largest bound on it so the state space stays finite. The monitor dl_<req>
// holds the ticks since the obligation opened (-1 when none is open) and stops
// one past the bound; val deadline_<req> = dl_<req> <= <bound> is run and
// verified like an invariant. The bound is a whole number from 1; the unit
// only names the unit in a comment. The idle step leaves the monitors as they
// are, so a machine that stops after a trigger never misses its deadline:
// pair the deadline with a liveness requirement, or a machine without dead
// ends, when the response must also come.
//
// # liveness
//
//	temporal live_<req> = weakFair(step, <all variables>) implies always(<trigger> implies eventually(<response>))
//
// or eventually(<response>) when the obligation opens in the initial state.
// Apalache cannot check fairness, so engquint check --mode verify (and both)
// verifies each temporal property with quint verify --backend=tlc, run
// offline from the jar of the pinned Apalache distribution under QUINT_HOME.
// TLC explores the whole state space: an unbounded authored counter runs until
// the call times out, which is an error, never a pass. In run mode the result
// is not-checked: no evidence, and no failure.
//
// # forEach
//
// The invariants, the deadline val and the temporal property are quantified
// over pure val each_<set> = Set("<forEach ID>"). The catalog lists no
// members, so the set holds one representative element; no machine variable
// depends on it, so its check is the check of every element.
//
// # until and after
//
// The scope history variable sc_<req> is true while the scope is open: false
// at the start when after is set, true after a transition on the after event,
// false after one on the until event. The invariants that list the requirement
// become sc_<req> implies (<expression>), and the deadline and liveness
// obligations open only inside the scope. With until and no after, the scope
// opens once, at the start. All requirements one invariant lists need the same
// after, until and forEach (quint.scope_conflict). An after event no
// transition is on would keep every scoped check vacuous:
// quint.scope_event_missing.
//
// # relational
//
// A relational requirement compares two runs, which no single machine can
// express: it generates no Quint, and the report names its evidence. A machine
// invariant that lists one is no evidence for it (quint.relational_not_modeled).
package quint
