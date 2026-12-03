// ENGMODEL-OWNER-UNIT: FU-MODEL-LOADER
package model

import (
	"fmt"
	"sort"
	"strings"
)

// Kinds of the targets of a process or method reference.
const (
	ProcessRefRole         = "role"
	ProcessRefPhase        = "phase"
	ProcessRefTool         = "tool"
	ProcessRefArtifactType = "artifactType"
	ProcessRefStandard     = "standard"
	ProcessRefClause       = "clause"
	ProcessRefFlow         = "flow"
	ProcessRefStep         = "step"
)

// ProcessIndex holds the entities of the process and method documents of
// one bundle by ID.
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type ProcessIndex struct {
	Roles         map[string]ProcessRole
	Phases        map[string]ProcessPhase
	Tools         map[string]ProcessTool
	ArtifactTypes map[string]ArtifactType
	Standards     map[string]Standard
	Flows         map[string]ProcessFlow
	Bindings      map[string]MethodBinding
}

// NewProcessIndex indexes the process and method documents of b; the first
// of two entities with one ID wins (validation reports the second).
// TRLC-LINKS: REQ-EMG-265, REQ-EMG-268
// ENGMODEL-LINKS: FU-MODEL-LOADER
func NewProcessIndex(b Bundle) ProcessIndex {
	p := b.Process.Process
	x := ProcessIndex{
		Roles: map[string]ProcessRole{}, Phases: map[string]ProcessPhase{}, Tools: map[string]ProcessTool{},
		ArtifactTypes: map[string]ArtifactType{}, Standards: map[string]Standard{}, Flows: map[string]ProcessFlow{},
		Bindings: map[string]MethodBinding{},
	}
	addFirst(x.Roles, p.Roles, func(v ProcessRole) string { return v.ID })
	addFirst(x.Phases, p.Phases, func(v ProcessPhase) string { return v.ID })
	addFirst(x.Tools, p.Tools, func(v ProcessTool) string { return v.ID })
	addFirst(x.ArtifactTypes, p.ArtifactTypes, func(v ArtifactType) string { return v.ID })
	addFirst(x.Standards, p.Standards, func(v Standard) string { return v.ID })
	addFirst(x.Flows, p.Flows, func(v ProcessFlow) string { return v.ID })
	addFirst(x.Bindings, b.Method.Method.Bindings, func(v MethodBinding) string { return v.ID })
	return x
}

// addFirst adds each item under its trimmed ID unless the ID is set already.
// TRLC-LINKS: REQ-EMG-265
func addFirst[T any](into map[string]T, items []T, id func(T) string) {
	for _, item := range items {
		key := strings.TrimSpace(id(item))
		if _, seen := into[key]; !seen && key != "" {
			into[key] = item
		}
	}
}

// Has reports whether the index defines an entity of the reference kind
// with the ID: role, phase, tool, artifactType, standard or flow.
// TRLC-LINKS: REQ-EMG-265, REQ-EMG-268
func (x ProcessIndex) Has(kind, id string) bool {
	var ok bool
	switch kind {
	case ProcessRefRole:
		_, ok = x.Roles[id]
	case ProcessRefPhase:
		_, ok = x.Phases[id]
	case ProcessRefTool:
		_, ok = x.Tools[id]
	case ProcessRefArtifactType:
		_, ok = x.ArtifactTypes[id]
	case ProcessRefStandard:
		_, ok = x.Standards[id]
	case ProcessRefFlow:
		_, ok = x.Flows[id]
	}
	return ok
}

// Step returns the step of the flow.
// TRLC-LINKS: REQ-EMG-265, REQ-EMG-268
func (x ProcessIndex) Step(flow, step string) (ProcessStep, bool) {
	f, ok := x.Flows[flow]
	if !ok {
		return ProcessStep{}, false
	}
	for _, s := range f.Steps {
		if strings.TrimSpace(s.ID) == step {
			return s, true
		}
	}
	return ProcessStep{}, false
}

// ClauseStandards returns the IDs of the standards of the index that define
// the clause, sorted.
// TRLC-LINKS: REQ-EMG-266
func (x ProcessIndex) ClauseStandards(clause string) []string {
	var out []string
	for id, std := range x.Standards {
		if standardHasClause(std, clause) {
			out = append(out, id)
		}
	}
	sort.Strings(out)
	return out
}

// standardHasClause reports whether the standard defines the clause.
// TRLC-LINKS: REQ-EMG-266
func standardHasClause(std Standard, clause string) bool {
	for _, c := range std.Clauses {
		if strings.TrimSpace(c.ID) == clause {
			return true
		}
	}
	return false
}

// ResolveClause resolves the clause part of a clause reference (CLAUSE or
// STD-X/CLAUSE) in the index: the standard that defines it, or an error that
// says whether the standard or the clause is unknown or the clause is
// ambiguous.
// TRLC-LINKS: REQ-EMG-266, REQ-EMG-268
// ENGMODEL-LINKS: FU-MODEL-LOADER
func (x ProcessIndex) ResolveClause(id string) (standard string, err error) {
	ref := ProcessRef{ID: id}
	std, clause := ref.SplitPath()
	if std != "" {
		s, ok := x.Standards[std]
		switch {
		case !ok:
			return "", &ClauseError{Code: "process.standard_unknown", Message: fmt.Sprintf("standard %s is not defined", std)}
		case !standardHasClause(s, clause):
			return "", &ClauseError{Code: "process.clause_unknown", Message: fmt.Sprintf("standard %s has no clause %s", std, clause)}
		}
		return std, nil
	}
	switch owners := x.ClauseStandards(clause); len(owners) {
	case 0:
		return "", &ClauseError{Code: "process.clause_unknown", Message: fmt.Sprintf("no standard defines clause %s", clause)}
	case 1:
		return owners[0], nil
	default:
		return "", &ClauseError{Code: "process.clause_ambiguous", Message: fmt.Sprintf("clause %s is defined by %s; write STD-ID/%s", clause, strings.Join(owners, " and "), clause)}
	}
}

// ClauseError is why a clause reference does not resolve: its diagnostic
// code and message.
// TRLC-LINKS: REQ-EMG-266
type ClauseError struct {
	Code    string
	Message string
}

// Error returns the message.
// TRLC-LINKS: REQ-EMG-266
func (e *ClauseError) Error() string { return e.Message }

// ProcessOwnedIDs returns the top-level IDs of the process document that a
// publication may expose (flows, roles, tools, artifact types, standards and
// phases); a published flow exposes its steps, a published standard its
// clauses.
// TRLC-LINKS: REQ-EMG-268
// ENGMODEL-LINKS: FU-MODEL-LOADER, FU-SYSTEM-COMPOSITION
func ProcessOwnedIDs(b Bundle) map[string]bool {
	x := NewProcessIndex(b)
	out := map[string]bool{}
	for _, ids := range []map[string]bool{
		keysOf(x.Flows), keysOf(x.Roles), keysOf(x.Tools), keysOf(x.ArtifactTypes), keysOf(x.Standards), keysOf(x.Phases),
	} {
		for id := range ids {
			out[id] = true
		}
	}
	return out
}

// MethodOwnedIDs returns the binding IDs of the method document.
// TRLC-LINKS: REQ-EMG-268
// ENGMODEL-LINKS: FU-MODEL-LOADER, FU-SYSTEM-COMPOSITION
func MethodOwnedIDs(b Bundle) map[string]bool {
	return keysOf(NewProcessIndex(b).Bindings)
}

// keysOf returns the keys of a map as a set.
// TRLC-LINKS: REQ-EMG-268
func keysOf[T any](m map[string]T) map[string]bool {
	out := make(map[string]bool, len(m))
	for k := range m {
		out[k] = true
	}
	return out
}

// ProcessRefSite is one reference of a process or method document: the
// authored text, the kind of entity it names, the YAML path it is written at
// and, for a step reference, the flow a bare step ID belongs to.
// ENGMODEL-LINKS: FU-MODEL-LOADER
type ProcessRefSite struct {
	Ref  string
	Kind string
	Path string
	Flow string
}

// ProcessReferences returns the text of every reference of the process and
// method documents of b.
// TRLC-LINKS: REQ-EMG-268
// ENGMODEL-LINKS: FU-MODEL-LOADER
func ProcessReferences(b Bundle) []string {
	var out []string
	for _, site := range ProcessReferenceSites(b) {
		out = append(out, site.Ref)
	}
	return out
}

// ProcessReferenceSites returns every reference of the process and method
// documents of b, in document order, with its kind and path.
// TRLC-LINKS: REQ-EMG-265, REQ-EMG-268
// ENGMODEL-LINKS: FU-MODEL-LOADER
func ProcessReferenceSites(b Bundle) []ProcessRefSite {
	c := &refCollector{}
	p := b.Process.Process
	for i, a := range p.ArtifactTypes {
		c.artifactType(fmt.Sprintf("process.artifactTypes[%d]", i), a)
	}
	for i, a := range p.Applicability {
		c.applicability(fmt.Sprintf("process.applicability[%d]", i), a)
	}
	for i, f := range p.Flows {
		c.flow(fmt.Sprintf("process.flows[%d]", i), f)
	}
	for i, mb := range b.Method.Method.Bindings {
		c.binding(fmt.Sprintf("method.bindings[%d]", i), mb)
	}
	return c.sites
}

// refCollector gathers the reference sites of the documents; context is the
// flow whose steps are being read, the context of a bare step ID.
type refCollector struct {
	sites   []ProcessRefSite
	context string
}

// add records one non-empty reference.
// TRLC-LINKS: REQ-EMG-268
func (c *refCollector) add(kind, path, ref string) {
	if strings.TrimSpace(ref) == "" {
		return
	}
	site := ProcessRefSite{Ref: strings.TrimSpace(ref), Kind: kind, Path: path}
	if kind == ProcessRefStep {
		site.Flow = c.context
	}
	c.sites = append(c.sites, site)
}

// list records each reference of a list.
// TRLC-LINKS: REQ-EMG-268
func (c *refCollector) list(kind, path string, refs []string) {
	for i, ref := range refs {
		c.add(kind, fmt.Sprintf("%s[%d]", path, i), ref)
	}
}

// artifactType records the owner and the link template tools.
// TRLC-LINKS: REQ-EMG-267, REQ-EMG-268
func (c *refCollector) artifactType(path string, a ArtifactType) {
	c.add(ProcessRefTool, path+".owner", a.Owner)
	for i, link := range a.OpenIn {
		c.add(ProcessRefTool, fmt.Sprintf("%s.openIn[%d].tool", path, i), link.Tool)
	}
}

// applicability records the standard, owners and external flows.
// TRLC-LINKS: REQ-EMG-266, REQ-EMG-268
func (c *refCollector) applicability(path string, a StandardApplicability) {
	c.add(ProcessRefStandard, path+".standard", a.Standard)
	for i, na := range a.NotApplicable {
		c.add(ProcessRefRole, fmt.Sprintf("%s.notApplicable[%d].owner", path, i), na.Owner)
	}
	for i, ext := range a.External {
		at := fmt.Sprintf("%s.external[%d]", path, i)
		c.add(ProcessRefFlow, at+".flow", ext.Flow)
		c.add(ProcessRefRole, at+".owner", ext.Owner)
	}
}

// flow records the owner, phases and the references of every step.
// TRLC-LINKS: REQ-EMG-265, REQ-EMG-268
func (c *refCollector) flow(path string, f ProcessFlow) {
	c.add(ProcessRefRole, path+".owner", f.Owner)
	c.list(ProcessRefPhase, path+".phases", f.Phases)
	c.context = strings.TrimSpace(f.ID)
	for i, s := range f.Steps {
		c.step(fmt.Sprintf("%s.steps[%d]", path, i), s)
	}
	c.context = ""
}

// step records the roles, artifact types, successors, target, criteria and
// mappings of a step.
// TRLC-LINKS: REQ-EMG-265, REQ-EMG-268
func (c *refCollector) step(path string, s ProcessStep) {
	if s.Performer != nil {
		c.add(ProcessRefRole, path+".performer.role", s.Performer.Role)
		c.add(ProcessRefRole, path+".performer.acceptedBy", s.Performer.AcceptedBy)
	}
	c.add(ProcessRefRole, path+".accountable", s.Accountable)
	c.rapid(path+".rapid", s.RAPID)
	c.list(ProcessRefArtifactType, path+".inputs", s.Inputs)
	c.list(ProcessRefArtifactType, path+".outputs", s.Outputs)
	c.list(ProcessRefStep, path+".next", s.Next)
	for i, br := range s.Branches {
		c.add(ProcessRefStep, fmt.Sprintf("%s.branches[%d].next", path, i), br.Next)
	}
	c.add(targetKind(s.Target), path+".target", s.Target)
	c.criteria(path+".entry", s.Entry)
	c.criteria(path+".exit", s.Exit)
	c.mappings(path+".standards", s.Standards)
}

// targetKind is the kind of a subflow or hand-off target: a step when it
// names FLOW/STEP, else a flow.
// TRLC-LINKS: REQ-EMG-265
func targetKind(target string) string {
	if flow, _ := ParseProcessRef(target).SplitPath(); flow != "" {
		return ProcessRefStep
	}
	return ProcessRefFlow
}

// rapid records the roles of the decision rights.
// TRLC-LINKS: REQ-EMG-265, REQ-EMG-268
func (c *refCollector) rapid(path string, r *StepRAPID) {
	if r == nil {
		return
	}
	for _, part := range []struct {
		key  string
		refs []string
	}{{"R", r.R}, {"A", r.A}, {"P", r.P}, {"I", r.I}, {"D", r.D}} {
		c.list(ProcessRefRole, path+"."+part.key, part.refs)
	}
}

// criteria records the checker roles and evidence of the criteria.
// TRLC-LINKS: REQ-EMG-265, REQ-EMG-268
func (c *refCollector) criteria(path string, criteria []StepCriterion) {
	for i, cr := range criteria {
		at := fmt.Sprintf("%s[%d]", path, i)
		c.add(ProcessRefRole, at+".check.role", cr.Check.Role)
		c.list(ProcessRefArtifactType, at+".evidence", cr.Evidence)
	}
}

// mappings records the clauses, evidence and confirming roles of mappings.
// TRLC-LINKS: REQ-EMG-266, REQ-EMG-268
func (c *refCollector) mappings(path string, mappings []StandardMapping) {
	for i, m := range mappings {
		at := fmt.Sprintf("%s[%d]", path, i)
		c.add(ProcessRefClause, at+".clause", m.Clause)
		c.list(ProcessRefArtifactType, at+".evidence", m.Evidence)
		if m.Confirmed != nil {
			c.add(ProcessRefRole, at+".confirmed.by", m.Confirmed.By)
		}
	}
}

// binding records the step, guidance and mappings of a method binding.
// TRLC-LINKS: REQ-EMG-264, REQ-EMG-268
func (c *refCollector) binding(path string, mb MethodBinding) {
	c.add(ProcessRefStep, path+".step", mb.Step)
	if mb.Guidance != nil {
		c.add(ProcessRefTool, path+".guidance.tool", mb.Guidance.Tool)
		c.add(ProcessRefArtifactType, path+".guidance.type", mb.Guidance.Type)
	}
	c.mappings(path+".standards", mb.Standards)
}

// StepAddress is a resolved step reference: the alias (empty for the
// module's own flows), the flow and the step.
type StepAddress struct {
	Alias string
	Flow  string
	Step  string
}

// ParseStepAddress reads a step reference: STEP (a step of the flow
// context), FLOW/STEP or alias::FLOW/STEP. A reference of another module
// must name its flow.
// TRLC-LINKS: REQ-EMG-265, REQ-EMG-268
// ENGMODEL-LINKS: FU-MODEL-LOADER
func ParseStepAddress(ref, context string) (StepAddress, error) {
	r := ParseProcessRef(ref)
	flow, step := r.SplitPath()
	if flow == "" {
		if r.Qualified() || context == "" {
			return StepAddress{}, fmt.Errorf("step reference %q must name its flow as FLOW/STEP", ref)
		}
		flow = context
	}
	return StepAddress{Alias: r.Alias, Flow: flow, Step: step}, nil
}

// String renders the address as FLOW/STEP, with the alias when it has one.
// TRLC-LINKS: REQ-EMG-268
func (a StepAddress) String() string {
	s := a.Flow + "/" + a.Step
	if a.Alias != "" {
		return a.Alias + "::" + s
	}
	return s
}
