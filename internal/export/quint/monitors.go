// ENGMODEL-OWNER-UNIT: FU-QUINT-EXPORTER
package quint

import (
	"fmt"
	"strings"

	"github.com/labeth/engineering-model-go/internal/model"
)

// The kinds of a generated check in File.Invariants and File.Temporal; an
// authored machine invariant has none.
const (
	CheckKindDeadline = "deadline"
	CheckKindLiveness = "liveness"
)

// Roles of a generated monitor variable.
const (
	roleClock = iota
	roleScope
	roleDeadline
)

// monitor is a variable the generator adds to a machine for its requirement
// kinds: a step counter clock, the history of a scope or the elapsed ticks of
// a deadline.
type monitor struct {
	ident, typ, initial, comment string
	role                         int
	plan                         *reqPlan
	clock                        *clockPlan
}

// buildMonitors lists the generated variables: the clocks first, then the
// scope and deadline variables of each requirement in authored order. Their
// identifiers carry prefixes no authored element has (v_ only for a clock,
// whose collision with a variable is checked when it is added).
//
// TRLC-LINKS: REQ-EMG-286, REQ-EMG-289
func (b *machineBuild) buildMonitors() {
	for _, c := range b.clocks {
		b.monitors = append(b.monitors, monitor{ident: c.ident, typ: "int", initial: "0", role: roleClock, clock: c,
			comment: fmt.Sprintf("%s: step counter of the deadlines measured on it (generated; it stops at %d, one more than the largest bound, so the state space stays finite)", oneLine(c.name), c.limit)})
	}
	for _, p := range b.plans {
		if p.scope != "" {
			b.monitors = append(b.monitors, monitor{ident: p.scope, typ: "bool", initial: fmt.Sprint(p.req.After == ""), role: roleScope, plan: p,
				comment: scopeComment(p)})
		}
		if p.deadline != nil {
			b.monitors = append(b.monitors, monitor{ident: p.deadline.monitor, typ: "int", initial: deadlineInitial(p), role: roleDeadline, plan: p,
				comment: fmt.Sprintf("%s: ticks of %s since its obligation opened, -1 when none is open (stops at %d)", oneLine(p.req.ID), oneLine(p.deadline.clock.name), p.deadline.bound+1)})
		}
	}
}

// scopeComment describes the history variable of a scope.
//
// TRLC-LINKS: REQ-EMG-289
func scopeComment(p *reqPlan) string {
	text := oneLine(p.req.ID) + ": scope history, true while the scope is open"
	if p.req.After != "" {
		text += "; opens on " + oneLine(p.req.After)
	} else {
		text += "; open from the start"
	}
	if p.req.Until != "" {
		text += "; exits on " + oneLine(p.req.Until)
	}
	return text
}

// deadlineInitial is the initial value of a deadline monitor: an obligation
// that opens with the machine starts at 0 ticks.
//
// TRLC-LINKS: REQ-EMG-286
func deadlineInitial(p *reqPlan) string {
	if p.atInit {
		return "0"
	}
	return "-1"
}

// monitorNext renders the value of a monitor after transition t, whose
// effect assigns the authored variables as given.
//
// TRLC-LINKS: REQ-EMG-286, REQ-EMG-289
func (mon monitor) next(t model.MachineTransition, assigned map[string]string) string {
	switch mon.role {
	case roleClock:
		return fmt.Sprintf("if (%s < %d) %s + 1 else %s", mon.ident, mon.clock.limit, mon.ident, mon.ident)
	case roleScope:
		return scopeNext(mon.plan, t)
	}
	return deadlineNext(mon.plan, t, assigned)
}

// scopeNext is the scope history after transition t: the until event exits
// the scope, the after event opens it, any other step keeps it.
//
// TRLC-LINKS: REQ-EMG-289
func scopeNext(p *reqPlan, t model.MachineTransition) string {
	switch {
	case p.scope == "":
		return "true"
	case p.closes[t.ID]:
		return "false"
	case p.opens[t.ID]:
		return "true"
	}
	return p.scope
}

// deadlineNext is the deadline monitor after transition t. A response or the
// exit of the scope closes the obligation (-1); an open one advances by the
// ticks of the clock in this step and stops one past the bound; a trigger
// opens a new one at 0 when the scope is open after the step. A trigger is
// never its own response.
//
// TRLC-LINKS: REQ-EMG-286
func deadlineNext(p *reqPlan, t model.MachineTransition, assigned map[string]string) string {
	dl := p.deadline.monitor
	if closesObligation(p, t) {
		return "-1"
	}
	open := "-1"
	if p.triggers[t.ID] {
		open = openObligation(scopeNext(p, t))
	}
	tick := clockTick(p.deadline.clock, assigned)
	if tick == "0" {
		if open == "-1" {
			return dl
		}
		return fmt.Sprintf("if (%s >= 0) %s else %s", dl, dl, open)
	}
	limit := p.deadline.bound + 1
	return fmt.Sprintf("if (%s >= 0) (if (%s + %s < %d) %s + %s else %d) else %s", dl, dl, tick, limit, dl, tick, limit, open)
}

// closesObligation reports whether transition t ends an open obligation: it
// exits the scope, or it is a response and not a trigger.
//
// TRLC-LINKS: REQ-EMG-286, REQ-EMG-289
func closesObligation(p *reqPlan, t model.MachineTransition) bool {
	if p.triggers[t.ID] {
		return p.closes[t.ID]
	}
	return p.closes[t.ID] || p.responses[t.ID] || p.states[t.To]
}

// openObligation is the value a trigger gives a closed deadline monitor: 0
// when the scope is open after the step, else -1.
//
// TRLC-LINKS: REQ-EMG-286, REQ-EMG-289
func openObligation(scope string) string {
	if scope == "true" {
		return "0"
	}
	if scope == "false" {
		return "-1"
	}
	return fmt.Sprintf("if (%s) 0 else -1", scope)
}

// clockTick renders the ticks a clock advances in one step: 1 for a
// generated step counter, the increase of an authored clock (a decrease, such
// as a reset, is no tick) and 0 when the step leaves it unchanged.
//
// TRLC-LINKS: REQ-EMG-286
func clockTick(c *clockPlan, assigned map[string]string) string {
	if c.generated {
		return "1"
	}
	value, changed := assigned[c.name]
	if !changed || value == c.ident {
		return "0"
	}
	return fmt.Sprintf("(if ((%s) > %s) (%s) - %s else 0)", value, c.ident, value, c.ident)
}

// buildKindChecks builds the deadline val of every bounded-response
// requirement and the temporal property of every liveness requirement.
//
// TRLC-LINKS: REQ-EMG-286, REQ-EMG-287
func (b *machineBuild) buildKindChecks() {
	for _, p := range b.plans {
		switch {
		case p.deadline != nil:
			b.addDeadlineCheck(p)
		case p.kind == kindLiveness:
			b.addLivenessCheck(p)
		}
	}
}

// addDeadlineCheck adds the val that holds while no obligation of the
// requirement has been open for more than its bound.
//
// TRLC-LINKS: REQ-EMG-286, REQ-EMG-288
func (b *machineBuild) addDeadlineCheck(p *reqPlan) {
	name := "deadline_" + p.snake
	expr := b.forEach(p, fmt.Sprintf("%s <= %d", p.deadline.monitor, p.deadline.bound))
	comment := fmt.Sprintf("%s: the response comes within %d %s of the trigger", oneLine(p.req.ID), p.deadline.bound, b.tickUnit(p))
	b.invariants = append(b.invariants, invariant{Invariant: Invariant{Name: name, ID: name, Kind: CheckKindDeadline, Requirements: []string{p.req.ID}}, comment: comment, expr: expr})
	p.checks = append(p.checks, name)
}

// tickUnit names what a deadline counts, for its comment.
//
// TRLC-LINKS: REQ-EMG-286
func (b *machineBuild) tickUnit(p *reqPlan) string {
	text := "ticks of " + oneLine(p.deadline.clock.name)
	if unit := oneLine(p.req.Deadline.Unit); unit != "" {
		text += " (" + unit + ")"
	}
	return text
}

// addLivenessCheck adds the temporal property that every opened obligation
// is eventually followed by a response (or the exit of the scope), under weak
// fairness of step.
//
// TRLC-LINKS: REQ-EMG-287, REQ-EMG-288
func (b *machineBuild) addLivenessCheck(p *reqPlan) {
	name := "live_" + p.snake
	response := anyOf(append(b.stateResponses(p), b.lastTransitionIn(union(p.responses, p.closes))...))
	formula := fmt.Sprintf("eventually(%s)", response)
	if !p.atInit {
		formula = fmt.Sprintf("always(%s implies eventually(%s))", b.triggered(p), response)
	}
	expr := b.forEach(p, fmt.Sprintf("weakFair(step, %s) implies %s", b.fairnessVars(), formula))
	comment := oneLine(p.req.ID) + ": every trigger is eventually followed by a response, under weak fairness of step (verify mode only)"
	b.temporals = append(b.temporals, invariant{Invariant: Invariant{Name: name, ID: name, Kind: CheckKindLiveness, Requirements: []string{p.req.ID}}, comment: comment, expr: expr})
	p.checks = append(p.checks, name)
}

// triggered is the state predicate that a trigger of the requirement was the
// last step and left its scope open.
//
// TRLC-LINKS: REQ-EMG-287, REQ-EMG-289
func (b *machineBuild) triggered(p *reqPlan) string {
	trigger := anyOf(b.lastTransitionIn(p.triggers))
	if p.scope == "" {
		return trigger
	}
	return fmt.Sprintf("(%s and %s)", trigger, p.scope)
}

// stateResponses are the predicates of being in a response state, other than
// right after a trigger (a trigger is never its own response).
//
// TRLC-LINKS: REQ-EMG-287
func (b *machineBuild) stateResponses(p *reqPlan) []string {
	var terms []string
	for _, s := range b.m.States {
		if !p.states[s.ID] {
			continue
		}
		in := "state == " + b.stateCtor[s.ID]
		if len(p.triggers) > 0 {
			in = fmt.Sprintf("(%s and not(%s))", in, anyOf(b.lastTransitionIn(p.triggers)))
		}
		terms = append(terms, in)
	}
	return terms
}

// fairnessVars is the tuple of every variable of the module, which weak
// fairness of step ranges over.
//
// TRLC-LINKS: REQ-EMG-287
func (b *machineBuild) fairnessVars() string {
	names := []string{"state"}
	for _, v := range b.vars {
		names = append(names, varIdent(v.name))
	}
	for _, mon := range b.monitors {
		names = append(names, mon.ident)
	}
	return "(" + strings.Join(append(names, "lastTransition"), ", ") + ")"
}

// forEach quantifies a check over the catalog set of the requirement. The
// catalog lists no members of a set, so the generated set holds one
// representative element; no machine variable depends on it, so the check of
// that element is the check of every element.
//
// TRLC-LINKS: REQ-EMG-288
func (b *machineBuild) forEach(p *reqPlan, expr string) string {
	if p == nil || p.req.ForEach == "" {
		return expr
	}
	return fmt.Sprintf("%s.forall(elem => %s)", b.useSet(p), expr)
}

// useSet records the catalog set a check quantifies over and returns its val;
// two set IDs that map to one val name are an error.
//
// TRLC-LINKS: REQ-EMG-288
func (b *machineBuild) useSet(p *reqPlan) string {
	id := p.req.ForEach
	name := prefixed("each_", snakeCase(id))
	switch previous, taken := b.setNames[name]; {
	case !taken:
		b.setNames[name] = id
		b.sets = append(b.sets, id)
	case previous != id:
		b.fail(at("quint.name_collision", p.req.path+".forEach"), "machine %q catalog sets %q and %q both map to the Quint identifier %q", b.machine, previous, id, name)
	}
	return name
}

// lastTransitionIn renders "the last step was one of these transitions", one
// term per transition in authored order.
//
// TRLC-LINKS: REQ-EMG-287
func (b *machineBuild) lastTransitionIn(ids map[string]bool) []string {
	var terms []string
	for _, t := range b.m.Transitions {
		if text, ok := quintString(t.ID); ok && ids[t.ID] {
			terms = append(terms, "lastTransition == "+text)
		}
	}
	return terms
}

// union merges two sets of IDs.
//
// TRLC-LINKS: REQ-EMG-287
func union(a, b map[string]bool) map[string]bool {
	out := map[string]bool{}
	for _, set := range []map[string]bool{a, b} {
		for id := range set {
			out[id] = true
		}
	}
	return out
}

// anyOf joins predicates with or: false for none, the predicate itself for
// one, a parenthesised disjunction for more.
//
// TRLC-LINKS: REQ-EMG-287
func anyOf(terms []string) string {
	switch len(terms) {
	case 0:
		return "false"
	case 1:
		return terms[0]
	}
	return "(" + strings.Join(terms, " or ") + ")"
}

// writeSets writes the catalog sets the checks quantify over.
//
// TRLC-LINKS: REQ-EMG-288
func (b *machineBuild) writeSets(w *moduleWriter) {
	for _, id := range b.sets {
		text, _ := quintString(id)
		w.line(1, "// %s: catalog set; the catalog lists no members, so one representative element stands for each", oneLine(id))
		w.line(1, "pure val %s = Set(%s)", prefixed("each_", snakeCase(id)), text)
	}
}
