// ENGMODEL-OWNER-UNIT: FU-QUINT-EXPORTER
package quint

import (
	"fmt"
	"math"
	"strings"

	"github.com/labeth/engineering-model-go/internal/model"
)

// The requirement kinds of the model (ADR-EMG-275). A requirement without a
// kind is a reaction, which generates what it always did.
const (
	kindReaction        = model.RequirementKindReaction
	kindInvariant       = model.RequirementKindInvariant
	kindBoundedResponse = model.RequirementKindBoundedResponse
	kindLiveness        = model.RequirementKindLiveness
	kindRelational      = model.RequirementKindRelational
)

// machineKinds are the kinds a machine can check; a relational requirement
// compares two runs and is never planned into one.
var machineKinds = map[string]bool{kindReaction: true, kindInvariant: true, kindBoundedResponse: true, kindLiveness: true}

// RequirementCheck says how the generator handled one requirement that uses a
// requirement kind field (kind, forEach, deadline, until or after): the Quint
// values and temporal properties that check it in one machine, or why nothing
// in Quint does.
type RequirementCheck struct {
	Requirement string `json:"requirement"`
	Kind        string `json:"kind"`
	// Machine is the machine the checks are in; empty when no machine is.
	Machine string `json:"machine,omitempty"`
	// Checks are the generated val and temporal names that check it.
	Checks []string `json:"checks,omitempty"`
	Note   string   `json:"note"`
}

// indexedRequirement is a requirement and the model path of its entry.
type indexedRequirement struct {
	model.Requirement
	path string
}

// requirementSet is the requirements of the bundle in authored order and by
// ID, with the IDs of the catalog entries a forEach may name and the machines
// a deadline clock is resolved among.
type requirementSet struct {
	ordered  []indexedRequirement
	byID     map[string]indexedRequirement
	catalog  map[string]bool
	machines []model.Machine
}

// newRequirementSet indexes the requirements and catalog entries of a bundle.
//
// TRLC-LINKS: REQ-EMG-285
func newRequirementSet(bundle model.Bundle) *requirementSet {
	set := &requirementSet{byID: map[string]indexedRequirement{}, catalog: catalogIDs(bundle.Catalog.Catalog),
		machines: bundle.Architecture.AuthoredArchitecture.Machines}
	for i, r := range bundle.Requirements.Requirements {
		entry := indexedRequirement{Requirement: r, path: fmt.Sprintf("requirements[%d]", i)}
		set.ordered = append(set.ordered, entry)
		set.byID[r.ID] = entry
	}
	return set
}

// catalogIDs collects the IDs of every catalog entry.
//
// TRLC-LINKS: REQ-EMG-288
func catalogIDs(c model.CatalogGroups) map[string]bool {
	ids := map[string]bool{}
	for _, group := range [][]model.CatalogEntry{c.Systems, c.FunctionalGroups, c.FunctionalUnits, c.ReferencedElements, c.Actors,
		c.AttackVectors, c.Events, c.States, c.Features, c.Modes, c.Conditions, c.DataTerms} {
		for _, e := range group {
			ids[e.ID] = true
		}
	}
	return ids
}

// usesKindFields reports whether a requirement uses a field that changes the
// generated Quint. A requirement without one generates exactly what it did
// before the kinds existed.
//
// TRLC-LINKS: REQ-EMG-291
func usesKindFields(r model.Requirement) bool {
	return model.RequirementKindOf(r) != kindReaction || usesCheckFields(r)
}

// usesCheckFields reports whether a requirement sets forEach, deadline, until
// or after.
//
// TRLC-LINKS: REQ-EMG-291
func usesCheckFields(r model.Requirement) bool {
	return r.ForEach != "" || r.Deadline != nil || hasScope(r)
}

// hasScope reports whether a requirement sets until or after.
//
// TRLC-LINKS: REQ-EMG-289
func hasScope(r model.Requirement) bool {
	return r.Until != "" || r.After != ""
}

// checkKinds reports an unknown kind and the requirements that no machine
// checks: a relational one never is (it compares two runs), and one that is
// linked to no machine has nothing to be generated into.
//
// TRLC-LINKS: REQ-EMG-290
func (g *generation) checkKinds(reqs *requirementSet) {
	for _, r := range reqs.ordered {
		kind := model.RequirementKindOf(r.Requirement)
		switch {
		case !model.KnownRequirementKind(kind):
			g.errorCount++
			g.result.Diagnostics = append(g.result.Diagnostics, errorDiagnostic(at("quint.invalid_requirement", r.path+".kind"),
				"requirement %q has the unknown kind %q (reaction, invariant, bounded-response, liveness, relational or parametric)", r.ID, r.Kind))
		case kind == kindRelational:
			g.report(RequirementCheck{Requirement: r.ID, Kind: kind, Note: relationalNote(r.Requirement)})
		case usesKindFields(r.Requirement) && !g.checked[r.ID]:
			g.report(RequirementCheck{Requirement: r.ID, Kind: kind, Note: "linked to no machine, so no Quint is generated for it"})
		}
	}
}

// relationalNote says why a relational requirement has no Quint output and
// where its verification is.
//
// TRLC-LINKS: REQ-EMG-290
func relationalNote(r model.Requirement) string {
	note := "relational: no Quint output, a relation between two runs is not a property of one machine"
	if len(r.Evidence) == 0 {
		return note + "; it names no evidence"
	}
	return note + "; verified by " + strings.Join(r.Evidence, ", ")
}

// report records one requirement check.
//
// TRLC-LINKS: REQ-EMG-285
func (g *generation) report(c RequirementCheck) {
	g.result.Requirements = append(g.result.Requirements, c)
}

// reqPlan is what one machine generates for one requirement that uses a kind
// field.
type reqPlan struct {
	req   indexedRequirement
	kind  string
	snake string
	// scope is the history variable that is true while the requirement's
	// scope is open; empty without after and until.
	scope string
	// opens and closes are the transitions on the after and until events.
	opens, closes map[string]bool
	// states and responses are the response states and transitions, triggers
	// the transitions that open an obligation; atInit is set when the
	// obligation opens in the initial state instead (no trigger event and no
	// after).
	states, responses, triggers map[string]bool
	atInit                      bool
	deadline                    *deadlinePlan
	checks                      []string
}

// deadlinePlan is the monitor of a bounded-response requirement.
type deadlinePlan struct {
	monitor string
	bound   int
	clock   *clockPlan
}

// clockPlan is the clock a deadline is measured on: an authored Integer
// variable, or a step counter the generator adds to the machine.
type clockPlan struct {
	name, ident string
	generated   bool
	// limit is where a generated clock stops counting: one more than the
	// largest bound measured on it, which keeps the state space finite.
	limit int
}

// planRequirements plans the requirements of the bundle that use a kind field
// and are linked to this machine, in authored order.
//
// TRLC-LINKS: REQ-EMG-285, REQ-EMG-286, REQ-EMG-287, REQ-EMG-289
func (b *machineBuild) planRequirements() {
	if b.reqs == nil {
		return
	}
	names := newNameSpace("requirements")
	for _, r := range b.reqs.ordered {
		if !b.plannable(r.Requirement) {
			continue
		}
		p := &reqPlan{req: r, kind: model.RequirementKindOf(r.Requirement), snake: snakeCase(r.ID)}
		b.claim(names, p.snake, element{id: r.ID, path: r.path + ".id"})
		b.planScope(p)
		b.planLinks(p)
		b.planKind(p)
		b.plans = append(b.plans, p)
		b.planByID[r.ID] = p
	}
}

// plannable reports whether this machine generates something for a
// requirement: it uses a kind field, its kind is one a machine checks and it
// is linked to the machine.
//
// TRLC-LINKS: REQ-EMG-285, REQ-EMG-290
func (b *machineBuild) plannable(r model.Requirement) bool {
	return usesKindFields(r) && machineKinds[model.RequirementKindOf(r)] && b.linked(r)
}

// linked reports whether a requirement is linked to this machine: its
// appliesTo names the machine, one of its states or transitions, or a state,
// transition or invariant of the machine lists it.
//
// TRLC-LINKS: REQ-EMG-285
func (b *machineBuild) linked(r model.Requirement) bool {
	return contains(r.AppliesTo, b.m.ID) || len(b.linkedStates(r))+len(b.linkedTransitions(r)) > 0 || b.listedByInvariant(r)
}

// listedByInvariant reports whether an invariant of the machine lists r.
//
// TRLC-LINKS: REQ-EMG-285
func (b *machineBuild) listedByInvariant(r model.Requirement) bool {
	for _, inv := range b.m.Invariants {
		if contains(inv.Requirements, r.ID) {
			return true
		}
	}
	return false
}

// linkedStates is the set of states of the machine linked to r.
//
// TRLC-LINKS: REQ-EMG-286, REQ-EMG-287
func (b *machineBuild) linkedStates(r model.Requirement) map[string]bool {
	set := map[string]bool{}
	for _, s := range b.m.States {
		if links(r, s.ID, s.Requirements) {
			set[s.ID] = true
		}
	}
	return set
}

// linkedTransitions is the set of transitions of the machine linked to r.
//
// TRLC-LINKS: REQ-EMG-286, REQ-EMG-287
func (b *machineBuild) linkedTransitions(r model.Requirement) map[string]bool {
	set := map[string]bool{}
	for _, t := range b.m.Transitions {
		if links(r, t.ID, t.Requirements) {
			set[t.ID] = true
		}
	}
	return set
}

// links reports whether the element id is linked to r, from either side.
//
// TRLC-LINKS: REQ-EMG-286, REQ-EMG-287
func links(r model.Requirement, id string, requirements []string) bool {
	return contains(requirements, r.ID) || contains(r.AppliesTo, id)
}

// contains reports whether list holds value.
//
// TRLC-LINKS: REQ-EMG-285
func contains(list []string, value string) bool {
	for _, v := range list {
		if v == value {
			return true
		}
	}
	return false
}

// planScope records the after and until transitions and the history variable
// of the scope. An after event that no transition of the machine is on would
// leave the scope closed forever, so every scoped check would pass without
// checking anything: that is an error.
//
// TRLC-LINKS: REQ-EMG-289
func (b *machineBuild) planScope(p *reqPlan) {
	p.opens, p.closes = b.transitionsOn(p.req.After), b.transitionsOn(p.req.Until)
	if p.req.After == "" && p.req.Until == "" {
		return
	}
	p.scope = "sc_" + p.snake
	if p.req.After != "" && len(p.opens) == 0 {
		b.fail(at("quint.scope_event_missing", p.req.path+".after"),
			"machine %q has no transition on %q, the after event of requirement %q, so its scope would never open", b.machine, p.req.After, p.req.ID)
	}
}

// transitionsOn is the set of transitions whose on is event; empty for "".
//
// TRLC-LINKS: REQ-EMG-289
func (b *machineBuild) transitionsOn(event string) map[string]bool {
	set := map[string]bool{}
	for _, t := range b.m.Transitions {
		if event != "" && t.On == event {
			set[t.ID] = true
		}
	}
	return set
}

// planLinks finds the triggers and responses of a requirement in the
// machine. A transition on an event the requirement's appliesTo names is a
// trigger; the other linked transitions and the linked states are its
// responses. Without a trigger event the obligation opens with the scope: in
// the initial state, or on the after event.
//
// TRLC-LINKS: REQ-EMG-286, REQ-EMG-287
func (b *machineBuild) planLinks(p *reqPlan) {
	p.states, p.responses = b.linkedStates(p.req.Requirement), map[string]bool{}
	p.triggers = b.triggerTransitions(p.req.Requirement)
	if len(p.triggers) == 0 {
		p.triggers = p.opens
		p.atInit = p.req.After == ""
	}
	for id := range b.linkedTransitions(p.req.Requirement) {
		if !p.triggers[id] {
			p.responses[id] = true
		}
	}
}

// triggerTransitions is the set of transitions on an event the appliesTo of
// r names.
//
// TRLC-LINKS: REQ-EMG-286, REQ-EMG-287
func (b *machineBuild) triggerTransitions(r model.Requirement) map[string]bool {
	set := map[string]bool{}
	for _, t := range b.m.Transitions {
		if t.On != "" && contains(r.AppliesTo, t.On) {
			set[t.ID] = true
		}
	}
	return set
}

// planKind checks the fields the kind needs and plans its check.
//
// TRLC-LINKS: REQ-EMG-286, REQ-EMG-287, REQ-EMG-288
func (b *machineBuild) planKind(p *reqPlan) {
	if p.req.ForEach != "" && !b.reqs.catalog[p.req.ForEach] {
		b.fail(at(codeUnresolved, p.req.path+".forEach"), "requirement %q forEach %q is not a catalog entry", p.req.ID, p.req.ForEach)
	}
	switch p.kind {
	case kindBoundedResponse:
		b.requireResponse(p)
		b.planDeadline(p)
	case kindLiveness:
		b.requireResponse(p)
	}
}

// requireResponse reports a bounded-response or liveness requirement that
// links no state or transition of the machine it could be the response of.
//
// TRLC-LINKS: REQ-EMG-286, REQ-EMG-287
func (b *machineBuild) requireResponse(p *reqPlan) {
	if len(p.states)+len(p.responses) == 0 {
		b.fail(at("quint.response_missing", p.req.path),
			"%s requirement %q has no response in machine %q: no state or non-trigger transition of the machine is linked to it", p.kind, p.req.ID, b.machine)
	}
}

// planDeadline checks the deadline of a bounded-response requirement and
// resolves its clock.
//
// TRLC-LINKS: REQ-EMG-286
func (b *machineBuild) planDeadline(p *reqPlan) {
	d := p.req.Deadline
	if d == nil {
		b.fail(at("quint.deadline_missing", p.req.path+".deadline"), "bounded-response requirement %q has no deadline", p.req.ID)
		return
	}
	if d.Bound < 1 || d.Bound != math.Trunc(d.Bound) || d.Bound > math.MaxInt32 {
		b.fail(at("quint.invalid_deadline", p.req.path+".deadline.bound"),
			"requirement %q deadline bound %v is not a whole number of clock ticks from 1", p.req.ID, d.Bound)
		return
	}
	clock := b.resolveClock(p.req.path+".deadline.clock", d.Clock)
	if clock == nil {
		return
	}
	p.deadline = &deadlinePlan{monitor: "dl_" + p.snake, bound: int(d.Bound), clock: clock}
	clock.limit = max(clock.limit, p.deadline.bound+1)
}

// resolveClock finds the clock a deadline names, written like the model
// resolves it (model.ResolveMachineVariable): an Integer variable of this
// machine, by name or as MACHINE-ID.variable. A variable of another machine
// cannot be counted here, which is an error. A clock no machine declares is a
// step counter added to the machine, shared by every deadline that names it
// (the model's requirement.deadline_invalid warns about such a clock).
//
// TRLC-LINKS: REQ-EMG-286
func (b *machineBuild) resolveClock(path, name string) *clockPlan {
	local := strings.TrimPrefix(name, b.m.ID+".")
	if typ, authored := b.variables[local]; authored {
		return b.authoredClock(path, local, typ)
	}
	if owner := b.reqs.clockOwner(name); owner != "" && owner != b.m.ID {
		b.fail(at("quint.clock_elsewhere", path), "machine %q cannot count clock %q: it is a variable of machine %q", b.machine, name, owner)
		return nil
	}
	return b.sharedClock(path, local)
}

// clockOwner is the machine that declares the clock a deadline names, when
// another machine than the one asking does: the one it resolves to, the
// machine a qualified name names, or one of several that declare a bare name.
// It is empty when no machine declares it.
//
// TRLC-LINKS: REQ-EMG-286
func (s *requirementSet) clockOwner(name string) string {
	if ref, err := model.ResolveMachineVariable(s.machines, name); err == nil {
		return ref.Machine
	}
	if machine, _, qualified := strings.Cut(name, "."); qualified {
		return machine
	}
	for _, m := range s.machines {
		if declaresVariable(m, name) {
			return m.ID
		}
	}
	return ""
}

// declaresVariable reports whether machine m has a variable of that name.
//
// TRLC-LINKS: REQ-EMG-286
func declaresVariable(m model.Machine, name string) bool {
	for _, v := range m.Variables {
		if v.Name == name {
			return true
		}
	}
	return false
}

// sharedClock is the generated step counter of a clock name, added on first
// use.
//
// TRLC-LINKS: REQ-EMG-286
func (b *machineBuild) sharedClock(path, name string) *clockPlan {
	for _, c := range b.clocks {
		if c.name == name {
			return c
		}
	}
	return b.addClock(path, name)
}

// authoredClock uses an authored variable as a clock; it must be an Integer.
//
// TRLC-LINKS: REQ-EMG-286
func (b *machineBuild) authoredClock(path, name string, typ model.MachineType) *clockPlan {
	if typ != model.MachineTypeInteger {
		b.fail(at(codeType, path), "machine %q clock %q is a %s variable, not an Integer one", b.machine, name, typ)
		return nil
	}
	return &clockPlan{name: name, ident: varIdent(name)}
}

// addClock adds a generated step counter for a clock that is not a variable
// of the machine; its identifier must not be one an authored variable has.
//
// TRLC-LINKS: REQ-EMG-286
func (b *machineBuild) addClock(path, name string) *clockPlan {
	snake := snakeCase(name)
	if snake == "" {
		b.fail(at("quint.invalid_machine", path), "clock %q has no letter or digit for a Quint variable name", name)
		return nil
	}
	c := &clockPlan{name: name, ident: varIdent(snake), generated: true}
	for authored := range b.variables {
		if varIdent(authored) == c.ident {
			b.fail(at("quint.name_collision", path), "machine %q clock %q and variable %q both map to the Quint identifier %q", b.machine, name, authored, c.ident)
			return nil
		}
	}
	b.clocks = append(b.clocks, c)
	return c
}
