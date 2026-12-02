// ENGMODEL-OWNER-UNIT: FU-MCP-SERVER
package mcp

// MCP tools over the process projection of the loaded model (ADR-EMG-264):
// process.flow, process.step, process.criteria, process.clauses and
// process.coverage. They compose the dependencies the process documents
// name like composition.resolve (lock check, module cache reuse, offline)
// and accept a flow, step, standard or clause as a canonical reference
// (<module path>::ID), as alias::ID of the model's own dependencies or as a
// bare ID that one module of the composition defines.

import (
	"fmt"
	"sort"
	"strings"

	engmodel "github.com/labeth/engineering-model-go"
)

// processProjection computes the projection of the loaded model.
// TRLC-LINKS: REQ-EMG-273
// ENGMODEL-LINKS: FU-MCP-SERVER, FU-PROCESS-EXPORTER
func (s *Server) processProjection() (engmodel.ProcessProjection, error) {
	return engmodel.ProjectProcessBundle(*s.bundle, resolution())
}

// noProcess is the payload of a process tool for a model without a process
// or method document, and whether the model has none.
// TRLC-LINKS: REQ-EMG-273
func (s *Server) noProcess() (map[string]any, bool) {
	if s.bundle.Sources.Has("process") || s.bundle.Sources.Has("method") {
		return nil, false
	}
	return map[string]any{"hasProcess": false, "note": "this model has no process or method document (documents.process, documents.method)"}, true
}

// withProcess runs a process tool, or answers with the note of a model
// without process documents.
// TRLC-LINKS: REQ-EMG-273
func (s *Server) withProcess(c toolCall, tool func(*Server, toolCall) (map[string]any, error)) (map[string]any, error) {
	if note, none := s.noProcess(); none {
		return note, nil
	}
	return tool(s, c)
}

// refResolver finds canonical references of a projection from what an
// agent writes.
type refResolver struct {
	p engmodel.ProcessProjection
}

// canonical turns a reference into candidates of canonical form: a
// canonical reference as is, alias::ID through the root's dependencies and
// a bare ID in every module.
// TRLC-LINKS: REQ-EMG-273
func (r refResolver) canonical(ref string) []string {
	ref = strings.TrimSpace(ref)
	alias, id, qualified := strings.Cut(ref, "::")
	switch {
	case qualified && strings.Contains(alias, "/"):
		return []string{ref}
	case qualified:
		return r.throughAlias(alias, id)
	}
	var out []string
	for _, m := range r.p.Modules {
		out = append(out, m.Path+"::"+ref)
	}
	return out
}

// throughAlias is the canonical form of alias::id through the dependencies
// of the root module.
// TRLC-LINKS: REQ-EMG-273
func (r refResolver) throughAlias(alias, id string) []string {
	for _, m := range r.p.Modules {
		if path := m.Dependencies[alias]; m.Root && path != "" {
			return []string{path + "::" + id}
		}
	}
	return nil
}

// pick returns the one candidate that exists, or an error naming none or
// all of them.
// TRLC-LINKS: REQ-EMG-273
func (r refResolver) pick(what, ref string, exists func(string) bool) (string, error) {
	var found []string
	for _, c := range r.canonical(ref) {
		if exists(c) {
			found = append(found, c)
		}
	}
	sort.Strings(found)
	switch len(found) {
	case 0:
		return "", fmt.Errorf("no %s %q in the process projection", what, ref)
	case 1:
		return found[0], nil
	}
	return "", fmt.Errorf("%s %q is ambiguous: %s; pass the canonical reference", what, ref, strings.Join(found, ", "))
}

// flow returns the flow a reference names.
// TRLC-LINKS: REQ-EMG-273
func (r refResolver) flow(ref string) (engmodel.ProcessProjectionFlow, error) {
	flows := map[string]engmodel.ProcessProjectionFlow{}
	for _, f := range r.p.Flows {
		flows[f.Ref] = f
	}
	got, err := r.pick("flow", ref, func(c string) bool { _, ok := flows[c]; return ok })
	return flows[got], err
}

// step returns the step a reference (FLOW/STEP) names.
// TRLC-LINKS: REQ-EMG-273
func (r refResolver) step(ref string) (engmodel.ProcessProjectionStep, error) {
	steps := map[string]engmodel.ProcessProjectionStep{}
	for _, f := range r.p.Flows {
		for _, s := range f.Steps {
			steps[s.Ref] = s
		}
	}
	got, err := r.pick("step", ref, func(c string) bool { _, ok := steps[c]; return ok })
	return steps[got], err
}

// clause returns the canonical clause a reference (STD-ID/CLAUSE, or a
// clause ID one standard defines) names.
// TRLC-LINKS: REQ-EMG-273
func (r refResolver) clause(ref string) (string, error) {
	clauses := map[string]bool{}
	byID := map[string][]string{}
	for _, std := range r.p.Standards {
		for _, c := range std.Clauses {
			clauses[c.Ref] = true
			byID[c.ID] = append(byID[c.ID], c.Ref)
		}
	}
	if ids := byID[strings.TrimSpace(ref)]; len(ids) == 1 {
		return ids[0], nil
	}
	return r.pick("clause", ref, func(c string) bool { return clauses[c] })
}

// standard returns the canonical standard a reference names.
// TRLC-LINKS: REQ-EMG-273
func (r refResolver) standard(ref string) (string, error) {
	standards := map[string]bool{}
	for _, std := range r.p.Standards {
		standards[std.Ref] = true
	}
	return r.pick("standard", ref, func(c string) bool { return standards[c] })
}

// sourceMappings returns the mappings of the step and of its bindings.
// TRLC-LINKS: REQ-EMG-273
func sourceMappings(p engmodel.ProcessProjection, step engmodel.ProcessProjectionStep) []engmodel.ProcessProjectionMapping {
	sources := map[string]bool{step.Ref: true}
	for _, b := range step.Bindings {
		sources[b] = true
	}
	var out []engmodel.ProcessProjectionMapping
	for _, m := range p.Mappings {
		if sources[m.Source] {
			out = append(out, m)
		}
	}
	return out
}

// stepBindings returns the method bindings of the step.
// TRLC-LINKS: REQ-EMG-273
func stepBindings(p engmodel.ProcessProjection, step engmodel.ProcessProjectionStep) []engmodel.ProcessProjectionBinding {
	var out []engmodel.ProcessProjectionBinding
	for _, b := range p.Bindings {
		if b.Step == step.Ref {
			out = append(out, b)
		}
	}
	return out
}

// toolProcessFlow is process.flow: a flow with its steps and the mappings of
// its steps and their bindings.
// TRLC-LINKS: REQ-EMG-273
// ENGMODEL-LINKS: FU-MCP-SERVER, FU-PROCESS-EXPORTER, EVT-MCP-TOOL-CALL-RECEIVED
func (s *Server) toolProcessFlow(c toolCall) (map[string]any, error) {
	return s.withProcess(c, (*Server).runProcessFlow)
}

// runProcessFlow is the body of toolProcessFlow.
// TRLC-LINKS: REQ-EMG-273
func (s *Server) runProcessFlow(c toolCall) (map[string]any, error) {
	if err := c.needArg(toolArg{"flowId", c.arg("flowId")}); err != nil {
		return nil, err
	}
	p, err := s.processProjection()
	if err != nil {
		return nil, err
	}
	flow, err := refResolver{p}.flow(c.arg("flowId"))
	if err != nil {
		return nil, err
	}
	var mappings []engmodel.ProcessProjectionMapping
	for _, st := range flow.Steps {
		mappings = append(mappings, sourceMappings(p, st)...)
	}
	return map[string]any{"flow": flow, "mappings": mappings, "diagnostics": diagRows(p.Diagnostics)}, nil
}

// toolProcessStep is process.step: a step with its flow, bindings and
// mappings.
// TRLC-LINKS: REQ-EMG-273
// ENGMODEL-LINKS: FU-MCP-SERVER, FU-PROCESS-EXPORTER, EVT-MCP-TOOL-CALL-RECEIVED
func (s *Server) toolProcessStep(c toolCall) (map[string]any, error) {
	return s.withProcess(c, (*Server).runProcessStep)
}

// runProcessStep is the body of toolProcessStep.
// TRLC-LINKS: REQ-EMG-273
func (s *Server) runProcessStep(c toolCall) (map[string]any, error) {
	p, step, err := s.processStep(c)
	if err != nil {
		return nil, err
	}
	return map[string]any{"step": step, "bindings": stepBindings(p, step), "mappings": sourceMappings(p, step)}, nil
}

// toolProcessCriteria is process.criteria: the entry and exit criteria of a
// step with their checkers and evidence.
// TRLC-LINKS: REQ-EMG-273
// ENGMODEL-LINKS: FU-MCP-SERVER, FU-PROCESS-EXPORTER, EVT-MCP-TOOL-CALL-RECEIVED
func (s *Server) toolProcessCriteria(c toolCall) (map[string]any, error) {
	return s.withProcess(c, (*Server).runProcessCriteria)
}

// runProcessCriteria is the body of toolProcessCriteria.
// TRLC-LINKS: REQ-EMG-273
func (s *Server) runProcessCriteria(c toolCall) (map[string]any, error) {
	_, step, err := s.processStep(c)
	if err != nil {
		return nil, err
	}
	return map[string]any{"step": step.Ref, "kind": step.Kind, "entry": step.Entry, "exit": step.Exit, "rapid": step.RAPID, "lock": step.Lock}, nil
}

// processStep resolves the stepId argument.
// TRLC-LINKS: REQ-EMG-273
func (s *Server) processStep(c toolCall) (engmodel.ProcessProjection, engmodel.ProcessProjectionStep, error) {
	if err := c.needArg(toolArg{"stepId", c.arg("stepId")}); err != nil {
		return engmodel.ProcessProjection{}, engmodel.ProcessProjectionStep{}, err
	}
	p, err := s.processProjection()
	if err != nil {
		return p, engmodel.ProcessProjectionStep{}, err
	}
	step, err := refResolver{p}.step(c.arg("stepId"))
	return p, step, err
}

// toolProcessClauses is process.clauses: the clauses a step and its bindings
// map (stepId), or the steps and bindings that map a clause (clauseId).
// TRLC-LINKS: REQ-EMG-273
// ENGMODEL-LINKS: FU-MCP-SERVER, FU-PROCESS-EXPORTER, EVT-MCP-TOOL-CALL-RECEIVED
func (s *Server) toolProcessClauses(c toolCall) (map[string]any, error) {
	return s.withProcess(c, (*Server).runProcessClauses)
}

// runProcessClauses is the body of toolProcessClauses.
// TRLC-LINKS: REQ-EMG-273
func (s *Server) runProcessClauses(c toolCall) (map[string]any, error) {
	if c.arg("stepId") != "" {
		return s.clausesOfStep(c)
	}
	if err := c.needArg(toolArg{"stepId or clauseId", c.arg("clauseId")}); err != nil {
		return nil, err
	}
	return s.sourcesOfClause(c.arg("clauseId"))
}

// clausesOfStep lists the mappings of a step and its bindings.
// TRLC-LINKS: REQ-EMG-273
func (s *Server) clausesOfStep(c toolCall) (map[string]any, error) {
	p, step, err := s.processStep(c)
	if err != nil {
		return nil, err
	}
	return map[string]any{"step": step.Ref, "mappings": sourceMappings(p, step)}, nil
}

// sourcesOfClause lists the mappings of a clause.
// TRLC-LINKS: REQ-EMG-273
func (s *Server) sourcesOfClause(ref string) (map[string]any, error) {
	p, err := s.processProjection()
	if err != nil {
		return nil, err
	}
	clause, err := refResolver{p}.clause(ref)
	if err != nil {
		return nil, err
	}
	var mappings []engmodel.ProcessProjectionMapping
	for _, m := range p.Mappings {
		if m.Clause == clause {
			mappings = append(mappings, m)
		}
	}
	return map[string]any{"clause": clause, "mappings": mappings}, nil
}

// toolProcessCoverage is process.coverage: the coverage of every standard, or
// of standardId, rolled up from flowId, at tier and bundle.
// TRLC-LINKS: REQ-EMG-273
// ENGMODEL-LINKS: FU-MCP-SERVER, FU-PROCESS-EXPORTER, EVT-MCP-TOOL-CALL-RECEIVED
func (s *Server) toolProcessCoverage(c toolCall) (map[string]any, error) {
	return s.withProcess(c, (*Server).runProcessCoverage)
}

// runProcessCoverage is the body of toolProcessCoverage.
// TRLC-LINKS: REQ-EMG-273
func (s *Server) runProcessCoverage(c toolCall) (map[string]any, error) {
	p, err := s.processProjection()
	if err != nil {
		return nil, err
	}
	opts, err := coverageOptions(refResolver{p}, c)
	if err != nil {
		return nil, err
	}
	return map[string]any{"options": opts, "coverage": engmodel.ProcessCoverage(p, opts), "unboundSteps": p.UnboundSteps}, nil
}

// coverageOptions reads the coverage arguments.
// TRLC-LINKS: REQ-EMG-273
func coverageOptions(r refResolver, c toolCall) (engmodel.ProcessCoverageOptions, error) {
	opts := engmodel.ProcessCoverageOptions{Tier: c.arg("tier"), ConfirmedOnly: boolArg(c.args, "confirmedOnly")}
	if b := c.arg("bundle"); b != "" {
		opts.Bundles = []string{b}
	}
	var err error
	if opts.Flows, err = optional(c.arg("flowId"), r.flowRef); err != nil {
		return opts, err
	}
	opts.Standards, err = optional(c.arg("standardId"), r.standard)
	return opts, err
}

// flowRef is the canonical reference of a flow.
// TRLC-LINKS: REQ-EMG-273
func (r refResolver) flowRef(ref string) (string, error) {
	flow, err := r.flow(ref)
	return flow.Ref, err
}

// optional resolves an optional argument to a list of one canonical
// reference; an empty argument is no list.
// TRLC-LINKS: REQ-EMG-273
func optional(ref string, resolve func(string) (string, error)) ([]string, error) {
	if ref == "" {
		return nil, nil
	}
	got, err := resolve(ref)
	if err != nil {
		return nil, err
	}
	return []string{got}, nil
}
