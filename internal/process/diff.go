// ENGMODEL-OWNER-UNIT: FU-PROCESS-EXPORTER
package process

// The version rules of a flow (design 6.5, the bump rules of the imported
// intake flows): MAJOR when a step is added, removed or reordered, or a
// step's kind, performer, decision rights, criteria, successors, branches,
// target, tailoring, lock or inputs and outputs removed change, or a mapping
// is removed or changes its relation; MINOR for a compatible addition (a
// mapping, an input or output, an event type, a phase, a step group or the
// group of a step) or another change of a mapping; PATCH for wording (titles, descriptions, done-when texts,
// purpose, trigger, outcomes, a mapping note).

import (
	"fmt"
	"reflect"
	"strconv"
	"strings"

	"github.com/labeth/engineering-model-go/internal/model"
	"github.com/labeth/engineering-model-go/internal/validate"
)

// Bump is the size of a version change: none, patch, minor or major.
// ENGMODEL-NOT-A-STATE: a bump is the computed size of one diff, compared and returned, never a state a flow moves through
type Bump int

// The bumps, smallest first.
const (
	BumpNone Bump = iota
	BumpPatch
	BumpMinor
	BumpMajor
)

// String names the bump.
// TRLC-LINKS: REQ-EMG-271
func (b Bump) String() string {
	return [...]string{"none", "patch", "minor", "major"}[b]
}

// MarshalText writes the bump as its name.
// TRLC-LINKS: REQ-EMG-271
func (b Bump) MarshalText() ([]byte, error) { return []byte(b.String()), nil }

// FlowChange is the diff of one flow between two revisions: the versions,
// the bump the changes require, the bump the versions make and the reasons.
// ENGMODEL-LINKS: FU-PROCESS-EXPORTER
type FlowChange struct {
	Flow     string   `json:"flow"`
	From     string   `json:"from"`
	To       string   `json:"to"`
	Required Bump     `json:"required"`
	Actual   Bump     `json:"actual"`
	Reasons  []string `json:"reasons,omitempty"`
}

// change collects the reasons of a diff and the largest bump they need.
type change struct {
	required Bump
	reasons  []string
	// step is the ID of the step being compared.
	step string
}

// need records a reason and the bump it needs.
// TRLC-LINKS: REQ-EMG-271
func (c *change) need(b Bump, format string, args ...any) {
	if b > c.required {
		c.required = b
	}
	c.reasons = append(c.reasons, fmt.Sprintf("%s: %s", b, fmt.Sprintf(format, args...)))
}

// DiffFlow compares two revisions of a flow and returns the bump the
// changes require and the bump the two versions make.
// TRLC-LINKS: REQ-EMG-271
// ENGMODEL-LINKS: FU-PROCESS-EXPORTER
func DiffFlow(previous, current model.ProcessFlow) FlowChange {
	c := &change{}
	c.flowFields(previous, current)
	c.steps(previous.Steps, current.Steps)
	return FlowChange{Flow: current.ID, From: previous.Version, To: current.Version, Required: c.required,
		Actual: versionBump(previous.Version, current.Version), Reasons: c.reasons}
}

// flowFields compares the fields of the flow itself; a step group added,
// removed or changed is a MINOR change (ADR-EMG-305).
// TRLC-LINKS: REQ-EMG-271, REQ-EMG-314
func (c *change) flowFields(a, b model.ProcessFlow) {
	if !reflect.DeepEqual([]any{a.Owner, a.Group, a.Phases, a.StepGroups}, []any{b.Owner, b.Group, b.Phases, b.StepGroups}) {
		c.need(BumpMinor, "the owner, group, phases or step groups changed")
	}
	if !reflect.DeepEqual(flowWording(a), flowWording(b)) {
		c.need(BumpPatch, "the wording of the flow changed")
	}
}

// steps compares the step lists: order and membership first, then each
// step that both revisions have.
// TRLC-LINKS: REQ-EMG-271
func (c *change) steps(a, b []model.ProcessStep) {
	before, after := stepOrder(a), stepOrder(b)
	if !reflect.DeepEqual(before, after) {
		c.need(BumpMajor, "steps added, removed or reordered (%s to %s)", strings.Join(before, " "), strings.Join(after, " "))
	}
	byID := map[string]model.ProcessStep{}
	for _, s := range a {
		byID[strings.TrimSpace(s.ID)] = s
	}
	for _, s := range b {
		if old, ok := byID[strings.TrimSpace(s.ID)]; ok {
			c.compareStep(old, s)
		}
	}
}

// stepOrder lists the step IDs in order.
// TRLC-LINKS: REQ-EMG-271
func stepOrder(steps []model.ProcessStep) []string {
	out := make([]string, 0, len(steps))
	for _, s := range steps {
		out = append(out, strings.TrimSpace(s.ID))
	}
	return out
}

// compareStep compares one step.
// TRLC-LINKS: REQ-EMG-271, REQ-EMG-314
func (c *change) compareStep(a, b model.ProcessStep) {
	c.step = b.ID
	if !reflect.DeepEqual(structural(a), structural(b)) {
		c.need(BumpMajor, "step %s changed its kind, performer, decision rights, criteria, successors, target, tailoring or lock", b.ID)
	}
	c.artifacts("inputs", a.Inputs, b.Inputs)
	c.artifacts("outputs", a.Outputs, b.Outputs)
	if !reflect.DeepEqual(a.Events, b.Events) {
		c.need(BumpMinor, "step %s changed its event types", b.ID)
	}
	if strings.TrimSpace(a.Group) != strings.TrimSpace(b.Group) {
		c.need(BumpMinor, "step %s moved from group %q to %q", b.ID, a.Group, b.Group)
	}
	if !reflect.DeepEqual(stepWording(a), stepWording(b)) {
		c.need(BumpPatch, "the wording of step %s changed", b.ID)
	}
	c.mappings(a.Standards, b.Standards)
}

// flowWording is the wording of a flow, whose change is a PATCH change.
// TRLC-LINKS: REQ-EMG-271
func flowWording(f model.ProcessFlow) []any {
	return []any{f.Title, f.Purpose, f.Why, f.Trigger, f.Outcomes}
}

// stepWording is the wording of a step, whose change is a PATCH change.
// TRLC-LINKS: REQ-EMG-271
func stepWording(s model.ProcessStep) []any {
	return []any{s.Title, s.Description, s.DoneWhen, s.Light}
}

// structural is the part of a step whose change is a MAJOR change.
// TRLC-LINKS: REQ-EMG-271
func structural(s model.ProcessStep) []any {
	return []any{s.Kind, s.Performer, s.Accountable, s.RAPID, s.Entry, s.Exit, s.Next, s.Branches, s.Target, s.Applies, s.Lock}
}

// artifacts compares an input or output list: a removed type is MAJOR, an
// added one MINOR.
// TRLC-LINKS: REQ-EMG-271
func (c *change) artifacts(field string, a, b []string) {
	if removed := missing(a, b); len(removed) > 0 {
		c.need(BumpMajor, "step %s no longer lists %s in %s", c.step, strings.Join(removed, ", "), field)
	}
	if added := missing(b, a); len(added) > 0 {
		c.need(BumpMinor, "step %s adds %s to %s", c.step, strings.Join(added, ", "), field)
	}
}

// missing returns the values of a that b lacks.
// TRLC-LINKS: REQ-EMG-271
func missing(a, b []string) []string {
	var out []string
	for _, v := range a {
		if !contains(b, v) {
			out = append(out, v)
		}
	}
	return out
}

// mappings compares the mappings of a step by clause.
// TRLC-LINKS: REQ-EMG-271
func (c *change) mappings(a, b []model.StandardMapping) {
	before, after := mappingsByClause(a), mappingsByClause(b)
	for clause, old := range before {
		c.mapping(clause, old, after)
	}
	for clause := range after {
		if _, ok := before[clause]; !ok {
			c.need(BumpMinor, "step %s maps %s", c.step, clause)
		}
	}
}

// mapping compares one mapping of the earlier revision with the current
// mappings.
// TRLC-LINKS: REQ-EMG-271
func (c *change) mapping(clause string, old model.StandardMapping, after map[string]model.StandardMapping) {
	now, ok := after[clause]
	switch {
	case !ok:
		c.need(BumpMajor, "step %s no longer maps %s", c.step, clause)
	case old.Relation != now.Relation:
		c.need(BumpMajor, "step %s maps %s as %s instead of %s", c.step, clause, now.Relation, old.Relation)
	case !reflect.DeepEqual(noteless(old), noteless(now)):
		c.need(BumpMinor, "step %s changed the mapping of %s", c.step, clause)
	case old.Note != now.Note:
		c.need(BumpPatch, "step %s changed the note of the mapping of %s", c.step, clause)
	}
}

// noteless is the mapping without its note.
// TRLC-LINKS: REQ-EMG-271
func noteless(m model.StandardMapping) model.StandardMapping {
	m.Note = ""
	return m
}

// mappingsByClause indexes mappings by their clause reference.
// TRLC-LINKS: REQ-EMG-271
func mappingsByClause(in []model.StandardMapping) map[string]model.StandardMapping {
	out := map[string]model.StandardMapping{}
	for _, m := range in {
		out[strings.TrimSpace(m.Clause)] = m
	}
	return out
}

// versionBump is the bump from one MAJOR.MINOR.PATCH version to another;
// an equal, lower or unreadable version is none.
// TRLC-LINKS: REQ-EMG-271
func versionBump(from, to string) Bump {
	a, okA := parseVersion(from)
	b, okB := parseVersion(to)
	switch {
	case !okA || !okB:
		return BumpNone
	case b[0] != a[0]:
		return bumpIf(b[0] > a[0], BumpMajor)
	case b[1] != a[1]:
		return bumpIf(b[1] > a[1], BumpMinor)
	}
	return bumpIf(b[2] > a[2], BumpPatch)
}

// bumpIf is the bump when up holds, else none.
// TRLC-LINKS: REQ-EMG-271
func bumpIf(up bool, b Bump) Bump {
	if up {
		return b
	}
	return BumpNone
}

// parseVersion reads MAJOR.MINOR.PATCH.
// TRLC-LINKS: REQ-EMG-271
func parseVersion(v string) ([3]int, bool) {
	var out [3]int
	parts := strings.Split(strings.TrimSpace(v), ".")
	if len(parts) != 3 {
		return out, false
	}
	for i, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil || n < 0 {
			return out, false
		}
		out[i] = n
	}
	return out, true
}

// DiffFlows compares every flow both bundles have, in the order of the
// current bundle; a flow only one of them has is not compared.
// TRLC-LINKS: REQ-EMG-271
// ENGMODEL-LINKS: FU-PROCESS-EXPORTER
func DiffFlows(previous, current model.Bundle) []FlowChange {
	before := model.NewProcessIndex(previous).Flows
	var out []FlowChange
	for _, f := range current.Process.Process.Flows {
		if old, ok := before[strings.TrimSpace(f.ID)]; ok {
			out = append(out, DiffFlow(old, f))
		}
	}
	return out
}

// CheckFlowVersions reports process.flow_version_unbumped for every flow
// whose version bump between the previous revision (a published release of
// the module) and the current one is smaller than its changes require.
// TRLC-LINKS: REQ-EMG-271
// ENGMODEL-LINKS: FU-PROCESS-EXPORTER, FU-VALIDATION-ENGINE
func CheckFlowVersions(previous, current model.Bundle) []validate.Diagnostic {
	var diags []validate.Diagnostic
	paths := flowPaths(current)
	for _, ch := range DiffFlows(previous, current) {
		if ch.Actual < ch.Required && strings.TrimSpace(ch.To) != "" {
			diags = append(diags, validate.Diagnostic{Code: "process.flow_version_unbumped", Severity: validate.SeverityError, Path: paths[ch.Flow] + ".version",
				Message: fmt.Sprintf("flow %s goes from %s to %s, a %s bump, but its changes need a %s bump: %s", ch.Flow, ch.From, ch.To, ch.Actual, ch.Required, strings.Join(ch.Reasons, "; ")),
				Remedy:  "raise the flow version by the bump its changes need (MAJOR for a changed step, decision, checkpoint, criterion, RAPID or order; MINOR for a compatible addition; PATCH for wording)"})
		}
	}
	return diags
}

// flowPaths maps each flow ID to its path in the process document.
// TRLC-LINKS: REQ-EMG-271
func flowPaths(b model.Bundle) map[string]string {
	out := map[string]string{}
	for i, f := range b.Process.Process.Flows {
		out[strings.TrimSpace(f.ID)] = fmt.Sprintf("process.flows[%d]", i)
	}
	return out
}

// LargestBump is the largest required bump of the changes.
// TRLC-LINKS: REQ-EMG-271
func LargestBump(changes []FlowChange) Bump {
	largest := BumpNone
	for _, ch := range changes {
		if ch.Required > largest {
			largest = ch.Required
		}
	}
	return largest
}
