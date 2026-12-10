// ENGMODEL-OWNER-UNIT: FU-VALIDATION-ENGINE
package validate

// The rules of the process and method documents (ADR-EMG-264, design 6.6).
// They run in two passes over the same rules: the local pass (ProcessDiagnostics,
// part of Bundle) judges the references to the module's own entities and
// that every alias:: names a declared dependency; the composed pass
// (ProcessImportDiagnostics, run by the composition with the resolved
// dependencies) judges the references to dependencies only. A finding is
// thus reported once, by the pass that can decide it.

import (
	"fmt"
	"strings"

	"github.com/labeth/engineering-model-go/internal/model"
)

// ProcessImport is a resolved dependency as the process references of a
// module see it: its process index and whether its selected publications
// make a top-level ID visible.
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE, FU-SYSTEM-COMPOSITION
type ProcessImport struct {
	Index   model.ProcessIndex
	Visible func(id string) bool
}

// processChecker runs the process rules of one bundle in one pass.
type processChecker struct {
	b        model.Bundle
	local    model.ProcessIndex
	aliases  map[string]bool
	imports  map[string]ProcessImport
	composed bool
	diags    []Diagnostic
}

// ProcessDiagnostics reports the findings of the process and method
// documents of b that the module itself decides: references to its own
// entities, undeclared aliases, RAPID, automation levels, artifact types,
// statements of applicability, mapping confirmations, duplicate IDs and the
// step groups the steps name.
// TRLC-LINKS: REQ-EMG-265, REQ-EMG-266, REQ-EMG-267, REQ-EMG-314
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
func ProcessDiagnostics(b model.Bundle) []Diagnostic {
	if !hasProcessDocuments(b) {
		return nil
	}
	c := newProcessChecker(b, nil)
	c.checkDuplicates()
	c.checkStepGroups()
	c.run()
	return c.diags
}

// ProcessImportDiagnostics reports the findings of the references of b to
// its resolved dependencies: an unknown or unpublished role, flow, step,
// artifact type, tool, phase, standard or clause, and the rules that need
// the kind of an imported role or the version of an imported flow.
// TRLC-LINKS: REQ-EMG-268
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE, FU-SYSTEM-COMPOSITION
func ProcessImportDiagnostics(b model.Bundle, imports map[string]ProcessImport) []Diagnostic {
	if !hasProcessDocuments(b) {
		return nil
	}
	c := newProcessChecker(b, imports)
	c.run()
	return c.diags
}

// hasProcessDocuments reports whether b has a process or method document.
// TRLC-LINKS: REQ-EMG-263
func hasProcessDocuments(b model.Bundle) bool {
	named := b.Sources.Has("process") || b.Sources.Has("method")
	return named || len(b.Process.Process.Flows)+len(b.Method.Method.Bindings) > 0
}

// newProcessChecker prepares a pass; imports nil is the local pass.
// TRLC-LINKS: REQ-EMG-265, REQ-EMG-268
func newProcessChecker(b model.Bundle, imports map[string]ProcessImport) *processChecker {
	aliases := map[string]bool{}
	for _, d := range b.Manifest.Dependencies {
		aliases[strings.TrimSpace(d.Alias)] = true
	}
	return &processChecker{b: b, local: model.NewProcessIndex(b), aliases: aliases, imports: imports, composed: imports != nil}
}

// run checks every reference and then the rules of the documents.
// TRLC-LINKS: REQ-EMG-265, REQ-EMG-266, REQ-EMG-267, REQ-EMG-268
func (c *processChecker) run() {
	for _, site := range model.ProcessReferenceSites(c.b) {
		c.checkReference(site)
	}
	p := c.b.Process.Process
	for i, f := range p.Flows {
		c.checkFlow(indexedPath("process.flows", i), f)
	}
	for i, a := range p.ArtifactTypes {
		c.checkArtifactType(indexedPath("process.artifactTypes", i), a)
	}
	for i, a := range p.Applicability {
		c.checkApplicability(indexedPath("process.applicability", i), a)
	}
	for i, mb := range c.b.Method.Method.Bindings {
		c.checkBinding(indexedPath("method.bindings", i), mb)
	}
}

// report adds a finding with its remedy.
// TRLC-LINKS: REQ-EMG-265
func (c *processChecker) report(code, path, message string) {
	c.diags = append(c.diags, Diagnostic{Code: code, Severity: processSeverity(code), Path: path, Message: message, Remedy: processRemedies[code]})
}

// processSeverity is the severity of a process code: a satisfies mapping
// without evidence is a warning, every other code an error.
// TRLC-LINKS: REQ-EMG-266
func processSeverity(code string) Severity {
	if code == "process.mapping_without_evidence" {
		return SeverityWarning
	}
	return SeverityError
}

// target is a resolved reference: whether this pass decides it, whether it
// was found, the index it was found in and the top-level ID it names.
type target struct {
	inScope bool
	found   bool
	index   model.ProcessIndex
	id      string
}

// resolve finds the index a reference points into for this pass.
// TRLC-LINKS: REQ-EMG-265, REQ-EMG-268
func (c *processChecker) resolve(ref model.ProcessRef) (model.ProcessIndex, ProcessImport, bool) {
	if !ref.Qualified() {
		return c.local, ProcessImport{}, !c.composed
	}
	imp, ok := c.imports[ref.Alias]
	return imp.Index, imp, c.composed && ok
}

// checkReference reports a reference this pass decides that names an
// undeclared alias, an unknown entity or an entity no selected publication
// exposes.
// TRLC-LINKS: REQ-EMG-265, REQ-EMG-266, REQ-EMG-268
func (c *processChecker) checkReference(site model.ProcessRefSite) {
	ref := model.ParseProcessRef(site.Ref)
	if c.undeclared(site, ref) {
		return
	}
	index, imp, inScope := c.resolve(ref)
	if !inScope {
		return
	}
	top, problem := lookup(index, site)
	switch {
	case problem != nil:
		c.report(c.unknownCode(site, problem), site.Path, fmt.Sprintf("%s: %s", site.Ref, problem.Message))
	case ref.Qualified() && imp.Visible != nil && !imp.Visible(top):
		c.report("process.reference_unpublished", site.Path, fmt.Sprintf("%s exists in dependency %q but no publication the dependency selects exposes %s", site.Ref, ref.Alias, top))
	}
}

// undeclared reports whether a reference names an undeclared alias, which
// the local pass reports.
// TRLC-LINKS: REQ-EMG-265, REQ-EMG-268
func (c *processChecker) undeclared(site model.ProcessRefSite, ref model.ProcessRef) bool {
	if !ref.Qualified() || c.aliases[ref.Alias] {
		return false
	}
	if !c.composed {
		c.report("process.dependency_undeclared", site.Path, fmt.Sprintf("%s names alias %q, which engmod.yml does not declare as a dependency", site.Ref, ref.Alias))
	}
	return true
}

// unknownCode is the code of an unresolved reference: the method document
// has its own code for an unknown step.
// TRLC-LINKS: REQ-EMG-265
func (c *processChecker) unknownCode(site model.ProcessRefSite, problem *model.ClauseError) string {
	if problem.Code == "process.step_unknown" && strings.HasPrefix(site.Path, "method.") {
		return "method.step_unknown"
	}
	return problem.Code
}

// unknownCodes maps a reference kind to the code of an unknown target.
var unknownCodes = map[string]string{
	model.ProcessRefRole: "process.role_unknown", model.ProcessRefPhase: "process.phase_unknown",
	model.ProcessRefTool: "process.tool_unknown", model.ProcessRefArtifactType: "process.artifact_type_unknown",
	model.ProcessRefStandard: "process.standard_unknown", model.ProcessRefFlow: "process.flow_unknown",
	model.ProcessRefStep: "process.step_unknown",
}

// lookup finds the target of a reference in an index and returns the
// top-level ID a publication must expose, or why it is not there.
// TRLC-LINKS: REQ-EMG-265, REQ-EMG-266, REQ-EMG-268
func lookup(index model.ProcessIndex, site model.ProcessRefSite) (string, *model.ClauseError) {
	ref := model.ParseProcessRef(site.Ref)
	switch site.Kind {
	case model.ProcessRefClause:
		std, err := index.ResolveClause(ref.ID)
		if err != nil {
			return "", err.(*model.ClauseError)
		}
		return std, nil
	case model.ProcessRefStep:
		return lookupStep(index, site)
	}
	if !index.Has(site.Kind, ref.ID) {
		return "", &model.ClauseError{Code: unknownCodes[site.Kind], Message: fmt.Sprintf("no %s %s is defined", site.Kind, ref.ID)}
	}
	return ref.ID, nil
}

// lookupStep finds a step reference; its flow is the ID a publication
// exposes.
// TRLC-LINKS: REQ-EMG-265, REQ-EMG-268
func lookupStep(index model.ProcessIndex, site model.ProcessRefSite) (string, *model.ClauseError) {
	addr, err := model.ParseStepAddress(site.Ref, site.Flow)
	if err != nil {
		return "", &model.ClauseError{Code: "process.step_unknown", Message: err.Error()}
	}
	if _, ok := index.Step(addr.Flow, addr.Step); !ok {
		return "", &model.ClauseError{Code: "process.step_unknown", Message: fmt.Sprintf("flow %s has no step %s", addr.Flow, addr.Step)}
	}
	return addr.Flow, nil
}

// roleKind returns the kind of a role reference when this pass decides it
// and the role is found.
// TRLC-LINKS: REQ-EMG-265, REQ-EMG-266
func (c *processChecker) roleKind(ref string) (string, bool) {
	r := model.ParseProcessRef(ref)
	if r.Qualified() && !c.aliases[r.Alias] {
		return "", false
	}
	index, _, inScope := c.resolve(r)
	role, ok := index.Roles[r.ID]
	return strings.TrimSpace(role.Kind), inScope && ok
}
