// ENGMODEL-OWNER-UNIT: FU-VALIDATION-ENGINE
package validate

import (
	"fmt"
	"strings"

	"github.com/labeth/engineering-model-go/internal/model"
)

// idSeen records the IDs of one scope and reports the second definition of one.
type idSeen struct {
	c    *processChecker
	what string
	seen map[string]string
}

// newIDSeen starts a scope of unique IDs.
// TRLC-LINKS: REQ-EMG-265
func (c *processChecker) newIDSeen(what string) *idSeen {
	return &idSeen{c: c, what: what, seen: map[string]string{}}
}

// add records an ID at path and reports it when the scope has it already.
// TRLC-LINKS: REQ-EMG-265
func (s *idSeen) add(id, path string) {
	id = strings.TrimSpace(id)
	if first, dup := s.seen[id]; dup {
		s.c.report("process.duplicate_id", path, fmt.Sprintf("%s %s is defined twice (first at %s)", s.what, id, first))
		return
	}
	s.seen[id] = path
}

// checkDuplicates reports a top-level ID defined twice across the process
// and method documents, a step or step group ID twice in a flow, a
// criterion ID twice in a step and a clause ID twice in a standard.
// TRLC-LINKS: REQ-EMG-265
func (c *processChecker) checkDuplicates() {
	top := c.newIDSeen("process ID")
	p := c.b.Process.Process
	addAll(top, "process.phases", ids(p.Phases, func(v model.ProcessPhase) string { return v.ID }))
	addAll(top, "process.roles", ids(p.Roles, func(v model.ProcessRole) string { return v.ID }))
	addAll(top, "process.tools", ids(p.Tools, func(v model.ProcessTool) string { return v.ID }))
	addAll(top, "process.artifactTypes", ids(p.ArtifactTypes, func(v model.ArtifactType) string { return v.ID }))
	addAll(top, "process.standards", ids(p.Standards, func(v model.Standard) string { return v.ID }))
	addAll(top, "process.flows", ids(p.Flows, func(v model.ProcessFlow) string { return v.ID }))
	addAll(top, "method.bindings", ids(c.b.Method.Method.Bindings, func(v model.MethodBinding) string { return v.ID }))
	for i, std := range p.Standards {
		addAll(c.newIDSeen("clause of "+std.ID), indexedPath("process.standards", i)+".clauses", ids(std.Clauses, func(v model.StandardClause) string { return v.ID }))
	}
	for i, f := range p.Flows {
		c.checkFlowDuplicates(indexedPath("process.flows", i), f)
	}
}

// ids returns the ID of every item.
// TRLC-LINKS: REQ-EMG-265
func ids[T any](items []T, id func(T) string) []string {
	out := make([]string, 0, len(items))
	for _, item := range items {
		out = append(out, id(item))
	}
	return out
}

// addAll adds the IDs of the list at path.
// TRLC-LINKS: REQ-EMG-265
func addAll(s *idSeen, path string, all []string) {
	for i, id := range all {
		s.add(id, indexedPath(path, i))
	}
}

// checkFlowDuplicates reports a step ID or a step group ID twice in the
// flow and a criterion ID twice in one step.
// TRLC-LINKS: REQ-EMG-265, REQ-EMG-314
func (c *processChecker) checkFlowDuplicates(path string, f model.ProcessFlow) {
	addAll(c.newIDSeen("step group of "+f.ID), path+".stepGroups", ids(f.StepGroups, func(v model.StepGroup) string { return v.ID }))
	steps := c.newIDSeen("step of " + f.ID)
	for j := range f.Steps {
		at := indexedPath(path+".steps", j)
		all := stepIDs(f, j)
		steps.add(all[0], at)
		criteria := c.newIDSeen("criterion of " + f.ID + "/" + all[0])
		for _, id := range all[1:] {
			criteria.add(id, at)
		}
	}
}

// stepIDs returns the ID of step j of the flow followed by the IDs of its
// entry and exit criteria.
// TRLC-LINKS: REQ-EMG-265
func stepIDs(f model.ProcessFlow, j int) []string {
	s := f.Steps[j]
	out := []string{s.ID}
	for _, cr := range append(append([]model.StepCriterion(nil), s.Entry...), s.Exit...) {
		out = append(out, cr.ID)
	}
	return out
}
