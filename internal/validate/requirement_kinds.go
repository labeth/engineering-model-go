// ENGMODEL-OWNER-UNIT: FU-VALIDATION-ENGINE
package validate

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/labeth/engineering-model-go/internal/model"
)

// The codes of the requirement kind rules (ADR-EMG-275). Each is a warning
// that the tier policy raises to an error at product and operational
// (rowRequirementKind) and that is in rollout at warn first (engineRollouts).
const (
	codeKindUnknown              = "requirement.kind_unknown"
	codeDeadlineMissing          = "requirement.deadline_missing"
	codeDeadlineInvalid          = "requirement.deadline_invalid"
	codeOrderUnresolved          = "requirement.order_unresolved"
	codeForEachUnresolved        = "requirement.foreach_unresolved"
	codeRelationalEvidenceMissed = "requirement.relational_evidence_missing"
	codeKindMismatchHint         = "requirement.kind_mismatch_hint"
)

// kindHint is one wording of a requirement text that suggests a kind other
// than reaction.
type kindHint struct {
	word *regexp.Regexp
	kind string
}

// kindHints are the wordings requirement.kind_mismatch_hint looks for, in
// the order it reports the first: always, never and shall not suggest an
// invariant, eventually liveness and within a bounded response.
var kindHints = []kindHint{
	{regexp.MustCompile(`(?i)\b(always|never)\b`), model.RequirementKindInvariant},
	{regexp.MustCompile(`(?i)\bshall\s+not\b`), model.RequirementKindInvariant},
	{regexp.MustCompile(`(?i)\beventually\b`), model.RequirementKindLiveness},
	{regexp.MustCompile(`(?i)\bwithin\b`), model.RequirementKindBoundedResponse},
}

// kindChecker holds what the kind fields of a requirement resolve against:
// the catalog entry IDs, the catalog and behavior event IDs and the local
// machines.
type kindChecker struct {
	diagSink
	catalog  map[string]bool
	events   map[string]bool
	machines []model.Machine
}

// requirementKindDiagnostics checks the kind fields of each local requirement
// (ADR-EMG-275): an unknown kind, a bounded response without a deadline, a
// deadline whose bound, unit or clock is not valid, a forEach that names no
// catalog term, an until or after that names no event, a relational
// requirement without evidence, and a requirement without a kind whose text
// reads like another kind. An imported alias::REQ-* requirement is checked in
// its own model, and an alias::ID reference by the composition.
// TRLC-LINKS: REQ-EMG-276
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func requirementKindDiagnostics(b model.Bundle) []Diagnostic {
	c := newKindChecker(b)
	for i, r := range b.Requirements.Requirements {
		if strings.Contains(r.ID, "::") {
			continue
		}
		c.check(indexedPath("requirements", i), r)
	}
	return c.diags
}

// newKindChecker indexes the catalog, the events and the machines of a bundle.
// TRLC-LINKS: REQ-EMG-276
func newKindChecker(b model.Bundle) *kindChecker {
	g := b.Catalog.Catalog
	c := &kindChecker{catalog: map[string]bool{}, events: map[string]bool{}, machines: b.Architecture.AuthoredArchitecture.Machines}
	for _, group := range [][]model.CatalogEntry{
		g.Systems, g.FunctionalGroups, g.FunctionalUnits, g.ReferencedElements, g.Actors, g.AttackVectors,
		g.Events, g.States, g.Features, g.Modes, g.Conditions, g.DataTerms,
	} {
		addEntryIDs(c.catalog, group)
	}
	addEntryIDs(c.events, g.Events)
	for _, e := range b.Architecture.AuthoredArchitecture.Events {
		c.events[strings.TrimSpace(e.ID)] = true
	}
	return c
}

// addEntryIDs adds the trimmed IDs of the catalog entries to the set.
// TRLC-LINKS: REQ-EMG-276
func addEntryIDs(set map[string]bool, entries []model.CatalogEntry) {
	for _, e := range entries {
		set[strings.TrimSpace(e.ID)] = true
	}
}

// check reports the kind rules a requirement breaks.
// TRLC-LINKS: REQ-EMG-276
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (c *kindChecker) check(path string, r model.Requirement) {
	kind := strings.TrimSpace(r.Kind)
	switch {
	case kind == "":
		c.checkHint(path, r)
	case !model.KnownRequirementKind(kind):
		c.warn(codeKindUnknown, path+".kind", fmt.Sprintf("requirement %q has kind %q; a kind is one of %s", r.ID, kind, strings.Join(model.RequirementKinds, ", ")))
	}
	c.checkDeadline(path, r, kind)
	c.checkReference(path+".forEach", r.ForEach, refRule{c.catalog, codeForEachUnresolved, "forEach", "a catalog term"}, r.ID)
	c.checkReference(path+".until", r.Until, refRule{c.events, codeOrderUnresolved, "until", "a catalog or behavior event"}, r.ID)
	c.checkReference(path+".after", r.After, refRule{c.events, codeOrderUnresolved, "after", "a catalog or behavior event"}, r.ID)
	if kind == model.RequirementKindRelational && len(r.Evidence) == 0 {
		c.warn(codeRelationalEvidenceMissed, path, fmt.Sprintf("relational requirement %q names no evidence: no single machine models it, so list where it is verified in evidence (%s)", r.ID, strings.Join(model.RequirementEvidenceKinds, ", ")))
	}
}

// checkHint reports a requirement without a kind whose text reads like an
// invariant, a liveness or a bounded-response requirement; retired and
// rejected requirements are not asked. An explicit kind, reaction included,
// answers the hint.
// TRLC-LINKS: REQ-EMG-276
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (c *kindChecker) checkHint(path string, r model.Requirement) {
	if status := strings.ToLower(strings.TrimSpace(r.Status)); status == "retired" || status == "rejected" {
		return
	}
	for _, h := range kindHints {
		if word := h.word.FindString(r.Text); word != "" {
			c.warn(codeKindMismatchHint, path+".text", fmt.Sprintf("requirement %q says %q but has no kind, so it is a reaction; set kind: %s if that is the property it states, or kind: reaction to keep it a reaction", r.ID, strings.ToLower(word), h.kind))
			return
		}
	}
}

// refRule is how one reference field of a requirement resolves: the IDs it
// may name, the code when it names none of them, the field and what it names.
type refRule struct {
	ids   map[string]bool
	code  string
	field string
	names string
}

// checkReference reports a reference that names none of the IDs of its rule;
// an empty reference and an alias::ID are not asked.
// TRLC-LINKS: REQ-EMG-276
func (c *kindChecker) checkReference(path, ref string, rule refRule, reqID string) {
	ref = strings.TrimSpace(ref)
	if ref == "" || strings.Contains(ref, "::") || rule.ids[ref] {
		return
	}
	c.warn(rule.code, path, fmt.Sprintf("requirement %q %s %q is not %s of the model", reqID, rule.field, ref, rule.names))
}

// checkDeadline reports a bounded-response requirement without a deadline and
// each problem of a deadline a requirement has.
// TRLC-LINKS: REQ-EMG-276
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func (c *kindChecker) checkDeadline(path string, r model.Requirement, kind string) {
	if r.Deadline == nil {
		if kind == model.RequirementKindBoundedResponse {
			c.warn(codeDeadlineMissing, path, fmt.Sprintf("bounded-response requirement %q has no deadline: write deadline {bound, unit, clock}", r.ID))
		}
		return
	}
	d := *r.Deadline
	if d.Bound <= 0 {
		c.warn(codeDeadlineInvalid, path+".deadline.bound", fmt.Sprintf("requirement %q deadline bound %g is not a positive number", r.ID, d.Bound))
	}
	if unit := strings.TrimSpace(d.Unit); unit == "" || !(strings.Contains(unit, "::") || c.catalog[unit]) {
		c.warn(codeDeadlineInvalid, path+".deadline.unit", fmt.Sprintf("requirement %q deadline unit %q is not a catalog term of the model", r.ID, unit))
	}
	if problem := c.clockProblem(d.Clock); problem != "" {
		c.warn(codeDeadlineInvalid, path+".deadline.clock", fmt.Sprintf("requirement %q deadline clock %q: %s", r.ID, strings.TrimSpace(d.Clock), problem))
	}
}

// clockProblem returns why a deadline clock is not an Integer variable of a
// local machine, or "" when it is one (an alias::ID clock is not asked).
// TRLC-LINKS: REQ-EMG-276
func (c *kindChecker) clockProblem(clock string) string {
	clock = strings.TrimSpace(clock)
	switch {
	case clock == "":
		return "a deadline needs a clock, the machine variable that counts the bound (MACHINE-ID.variable)"
	case strings.Contains(clock, "::"):
		return ""
	}
	ref, err := model.ResolveMachineVariable(c.machines, clock)
	if err != nil {
		return err.Error()
	}
	if t := strings.TrimSpace(ref.Variable.Type); t != string(model.MachineTypeInteger) {
		return fmt.Sprintf("variable %s of machine %s is %s; a clock counts, so it is an Integer variable", ref.Variable.Name, ref.Machine, t)
	}
	return ""
}
