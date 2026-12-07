// ENGMODEL-OWNER-UNIT: FU-QUINT-EXPORTER
package quint

import (
	"fmt"
	"strings"

	"github.com/labeth/engineering-model-go/internal/model"
)

// scopeKey is what a requirement asks of the invariants that protect it: the
// scope it holds in and the catalog set it holds for. The zero key asks for
// neither.
type scopeKey struct {
	after, until, forEach string
}

// keyOf is the scope key of a requirement.
//
// TRLC-LINKS: REQ-EMG-288, REQ-EMG-289
func keyOf(r model.Requirement) scopeKey {
	return scopeKey{after: r.After, until: r.Until, forEach: r.ForEach}
}

// scopeInvariant applies the scope and the catalog set of the requirements an
// invariant protects to its expression and returns the requirements its
// result is evidence for. Every requirement of one invariant must ask for the
// same scope and set: one val cannot hold in two scopes. A relational
// requirement is not a property of one machine, so the invariant is no
// evidence for it, and a warning says so.
//
// TRLC-LINKS: REQ-EMG-285, REQ-EMG-288, REQ-EMG-289, REQ-EMG-290
func (b *machineBuild) scopeInvariant(ref invariantRef, text string) (string, []string) {
	reqs, keyed := b.invariantRequirements(ref.path, ref.inv)
	if keyed == nil {
		return text, reqs
	}
	b.recordChecks(reqs, ref.name)
	if keyed.scope != "" {
		text = fmt.Sprintf("%s implies (%s)", keyed.scope, text)
	}
	return b.forEach(keyed, text), reqs
}

// invariantRef is a machine invariant, the model path of its entry and its
// val name.
type invariantRef struct {
	path, name string
	inv        model.MachineInvariant
}

// recordChecks records the val name as a check of each planned requirement.
//
// TRLC-LINKS: REQ-EMG-285
func (b *machineBuild) recordChecks(reqs []string, name string) {
	for _, id := range reqs {
		if p := b.planByID[id]; p != nil {
			p.checks = append(p.checks, name)
		}
	}
}

// invariantRequirements filters the relational requirements out of an
// invariant's list and returns the plan whose scope key every other
// requirement shares; nil when none of them has a plan or the keys differ.
//
// TRLC-LINKS: REQ-EMG-285, REQ-EMG-289, REQ-EMG-290
func (b *machineBuild) invariantRequirements(ipath string, inv model.MachineInvariant) ([]string, *reqPlan) {
	var reqs []string
	var keyed *reqPlan
	keys := map[scopeKey]bool{}
	for _, id := range inv.Requirements {
		if b.isRelational(id) {
			b.diagnostics = append(b.diagnostics, model.SemanticDiagnostic{Code: "quint.relational_not_modeled", Severity: model.SemanticSeverityWarning, Path: ipath + ".requirements",
				Message: fmt.Sprintf("machine %q invariant %q lists the relational requirement %q, which one machine cannot check; the invariant is no evidence for it", b.machine, inv.ID, id)})
			continue
		}
		reqs = append(reqs, id)
		if r, ok := b.lookup(id); ok {
			keys[keyOf(r)] = true
		}
		if p := b.planByID[id]; p != nil && keyed == nil {
			keyed = p
		}
	}
	if len(keys) > 1 {
		b.fail(at("quint.scope_conflict", ipath+".requirements"),
			"machine %q invariant %q protects requirements with different scopes or forEach sets (%s); one val holds in one scope, so split the invariant", b.machine, inv.ID, strings.Join(inv.Requirements, ", "))
		return reqs, nil
	}
	return reqs, keyed
}

// lookup finds a requirement of the bundle by ID.
//
// TRLC-LINKS: REQ-EMG-289
func (b *machineBuild) lookup(id string) (model.Requirement, bool) {
	if b.reqs == nil {
		return model.Requirement{}, false
	}
	r, ok := b.reqs.byID[id]
	return r.Requirement, ok
}

// isRelational reports whether id names a relational requirement.
//
// TRLC-LINKS: REQ-EMG-290
func (b *machineBuild) isRelational(id string) bool {
	r, ok := b.lookup(id)
	return ok && model.RequirementKindOf(r) == kindRelational
}

// requirementChecks reports what the machine generated for each planned
// requirement.
//
// TRLC-LINKS: REQ-EMG-285, REQ-EMG-286, REQ-EMG-287, REQ-EMG-289
func (b *machineBuild) requirementChecks() []RequirementCheck {
	checks := make([]RequirementCheck, 0, len(b.plans))
	for _, p := range b.plans {
		checks = append(checks, RequirementCheck{Requirement: p.req.ID, Kind: p.kind, Machine: b.machine, Checks: p.checks, Note: planNote(p)})
	}
	return checks
}

// planNote describes what a plan generated.
//
// TRLC-LINKS: REQ-EMG-285, REQ-EMG-286, REQ-EMG-287, REQ-EMG-289
func planNote(p *reqPlan) string {
	parts := []string{kindNote(p)}
	if p.scope != "" {
		parts = append(parts, "scope history in "+p.scope)
	}
	if p.req.ForEach != "" {
		parts = append(parts, "quantified over "+p.req.ForEach)
	}
	return strings.Join(parts, "; ")
}

// kindNote describes the check of a plan's kind.
//
// TRLC-LINKS: REQ-EMG-285, REQ-EMG-286, REQ-EMG-287
func kindNote(p *reqPlan) string {
	switch p.kind {
	case kindInvariant:
		if len(p.checks) == 0 {
			return "invariant: no invariant of the machine lists it, so nothing checks it"
		}
		return "invariant: checked in every state"
	case kindBoundedResponse:
		return boundedNote(p)
	case kindLiveness:
		return "liveness: checked by quint verify with TLC under weak fairness of step; run mode reports it as not checked"
	}
	return "reaction: no check of its own"
}

// boundedNote describes the deadline check of a bounded-response plan.
//
// TRLC-LINKS: REQ-EMG-286
func boundedNote(p *reqPlan) string {
	if p.deadline == nil {
		return "bounded-response: no deadline check"
	}
	source := "an authored variable"
	if p.deadline.clock.generated {
		source = "a generated step counter"
	}
	return fmt.Sprintf("bounded-response: the response comes within %d ticks of %s (%s)", p.deadline.bound, p.deadline.clock.name, source)
}
