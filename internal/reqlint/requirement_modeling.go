// ENGMODEL-OWNER-UNIT: FU-VALIDATION-ENGINE
package reqlint

import (
	"fmt"
	"strings"

	earslint "github.com/labeth/ears-lint-go"
	"github.com/labeth/engineering-model-go/internal/model"
	"github.com/labeth/engineering-model-go/internal/validate"
)

// earsForm is what the EARS lint parsed from a requirement text: its pattern
// (ubiquitous, state-driven, event-driven, optional-feature,
// unwanted-behaviour or complex) and whether it has a While clause (a
// precondition) or a When or If clause (a trigger).
type earsForm struct {
	pattern  string
	stateful bool
}

// requirementPatterns returns the EARS form the lint parses each requirement
// text as, by requirement ID; a text the lint cannot parse has no entry. It
// runs the same lint as the EARS preflight and leaves its diagnostics to it.
// TRLC-LINKS: REQ-EMG-009, REQ-EMG-172
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func requirementPatterns(requirements model.RequirementsDocument, catalogDoc model.CatalogDocument) map[string]earsForm {
	items := make([][2]string, 0, len(requirements.Requirements))
	for _, req := range requirements.Requirements {
		items = append(items, [2]string{req.ID, req.Text})
	}
	mode := earslint.ModeStrict
	if strings.EqualFold(strings.TrimSpace(requirements.LintRun.Mode), string(earslint.ModeGuided)) {
		mode = earslint.ModeGuided
	}
	results := earslint.LintEarsBatch(items, toEarsCatalog(catalogDoc), &earslint.Options{Mode: mode, CommaAsAnd: requirements.LintRun.CommaAsAnd})
	patterns := map[string]earsForm{}
	for _, r := range results {
		if r.Pattern != "" {
			patterns[r.ID] = earsForm{pattern: string(r.Pattern), stateful: r.AST != nil && (r.AST.Preconditions != nil || r.AST.Trigger != nil)}
		}
	}
	return patterns
}

// modeledElements is what a requirement can be modeled by: the requirements
// that machine invariants list and the IDs of the behavior elements.
type modeledElements struct {
	invariantRequirements map[string]bool
	elements              map[string]bool
}

// modelingOf collects the requirements the machine invariants list and the
// IDs of machines, states, transitions, events and flows.
// TRLC-LINKS: REQ-EMG-172
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func modelingOf(a model.AuthoredArchitecture) modeledElements {
	m := modeledElements{invariantRequirements: map[string]bool{}, elements: map[string]bool{}}
	for _, machine := range a.Machines {
		m.addMachine(machine)
	}
	for _, e := range a.Events {
		m.elements[strings.TrimSpace(e.ID)] = true
	}
	for _, f := range a.Flows {
		m.elements[strings.TrimSpace(f.ID)] = true
	}
	return m
}

// addMachine records the machine, its states and transitions as elements and
// the requirements its invariants list.
// TRLC-LINKS: REQ-EMG-172
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (m modeledElements) addMachine(machine model.Machine) {
	m.elements[strings.TrimSpace(machine.ID)] = true
	for _, s := range machine.States {
		m.elements[strings.TrimSpace(s.ID)] = true
	}
	for _, t := range machine.Transitions {
		m.elements[strings.TrimSpace(t.ID)] = true
	}
	for _, inv := range machine.Invariants {
		for _, r := range inv.Requirements {
			m.invariantRequirements[strings.TrimSpace(r)] = true
		}
	}
}

// modeled reports whether a requirement has behavior behind it: a machine
// invariant lists it, or its appliesTo names a machine, state, transition,
// event or flow.
// TRLC-LINKS: REQ-EMG-172
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (m modeledElements) modeled(r model.Requirement) bool {
	if m.invariantRequirements[strings.TrimSpace(r.ID)] {
		return true
	}
	for _, target := range r.AppliesTo {
		if m.elements[strings.TrimSpace(target)] {
			return true
		}
	}
	return false
}

// behaviorPattern reports whether an EARS form describes behavior a machine
// models: event-driven, state-driven, or complex with a While, When or If
// clause ("While ..., when ...", "Where ..., if ..."), which is at least as
// stateful. A complex form of Where clauses only is a feature, not behavior.
// TRLC-LINKS: REQ-EMG-172
func behaviorPattern(form earsForm) bool {
	switch form.pattern {
	case string(earslint.PatternEventDriven), string(earslint.PatternStateDriven):
		return true
	case string(earslint.PatternComplex):
		return form.stateful
	}
	return false
}

// behaviorExempt reports whether a requirement is not expected to have
// behavior behind it: retired, rejected or derived (lifecycleExempt), or of a
// kind the reaction check does not ask (kindExempt).
// TRLC-LINKS: REQ-EMG-172, REQ-EMG-277
func behaviorExempt(r model.Requirement) bool {
	return lifecycleExempt(r) || kindExempt(r)
}

// lifecycleExempt reports whether a requirement is retired, rejected or
// derived.
// TRLC-LINKS: REQ-EMG-172
func lifecycleExempt(r model.Requirement) bool {
	status := strings.ToLower(strings.TrimSpace(r.Status))
	return r.Derived || status == "retired" || status == "rejected"
}

// kindExempt reports whether the kind of a requirement takes it out of the
// reaction check (ADR-EMG-275): a relational requirement relates two runs,
// so no single machine models it and its evidence verifies it, a parametric
// one bounds a quantity that analysis or test verifies (ADR-EMG-310), and an
// invariant has a check of its own (lintInvariantsModeled).
// TRLC-LINKS: REQ-EMG-277, REQ-EMG-316
func kindExempt(r model.Requirement) bool {
	switch model.RequirementKindOf(r) {
	case model.RequirementKindRelational, model.RequirementKindParametric, model.RequirementKindInvariant:
		return true
	}
	return false
}

// lintInvariantsModeled reports behavior.requirement_unmodeled (warning; the
// tier policy sets the severity) at each requirement of kind invariant that
// no machine invariant lists in its requirements (ADR-EMG-275): an invariant
// holds in every state, so a machine invariant models it and an appliesTo
// element does not. The author opted in with the kind, so a model without a
// machine is asked too; retired, rejected and derived requirements are
// exempt.
// TRLC-LINKS: REQ-EMG-277
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func lintInvariantsModeled(bundle model.Bundle, requirements model.RequirementsDocument) []validate.Diagnostic {
	modeling := modelingOf(bundle.Architecture.AuthoredArchitecture)
	var diags []validate.Diagnostic
	for _, r := range requirements.Requirements {
		if model.RequirementKindOf(r) != model.RequirementKindInvariant || lifecycleExempt(r) || modeling.invariantRequirements[strings.TrimSpace(r.ID)] {
			continue
		}
		diags = append(diags, validate.Diagnostic{
			Code: "behavior.requirement_unmodeled", Severity: validate.SeverityWarning, Path: requirementPath(r.ID),
			Message: fmt.Sprintf("invariant requirement %s is modeled by no machine: no machine invariant lists it in its requirements (for a requirement of kind invariant, appliesTo does not count)", r.ID),
			Remedy:  validate.ConsistencyRemedy("behavior.requirement_unmodeled"),
		})
	}
	return diags
}

// lintRequirementsModeled reports behavior.requirement_unmodeled (warning;
// the tier policy sets the severity) at each event-driven, state-driven or
// complex While/When/If requirement (behaviorPattern) that no machine invariant lists and whose appliesTo names no
// machine, state, transition, event or flow. A model that declares no machine
// is not asked to model behavior, and retired, rejected and derived
// requirements are exempt.
// TRLC-LINKS: REQ-EMG-172
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func lintRequirementsModeled(bundle model.Bundle, requirements model.RequirementsDocument) []validate.Diagnostic {
	a := bundle.Architecture.AuthoredArchitecture
	if len(a.Machines) == 0 {
		return nil
	}
	patterns := requirementPatterns(requirements, bundle.Catalog)
	modeling := modelingOf(a)
	var diags []validate.Diagnostic
	for _, r := range requirements.Requirements {
		form := patterns[r.ID]
		if !behaviorPattern(form) || behaviorExempt(r) || modeling.modeled(r) {
			continue
		}
		diags = append(diags, validate.Diagnostic{
			Code: "behavior.requirement_unmodeled", Severity: validate.SeverityWarning, Path: requirementPath(r.ID),
			Message: fmt.Sprintf("%s requirement %s is modeled by no machine: no invariant lists it and its appliesTo names no machine, state, transition, event or flow", form.pattern, r.ID),
			Remedy:  validate.ConsistencyRemedy("behavior.requirement_unmodeled"),
		})
	}
	return diags
}
