// ENGMODEL-OWNER-UNIT: FU-VALIDATION-ENGINE
package validate

import (
	"fmt"
	"strings"

	"github.com/labeth/engineering-model-go/internal/model"
)

// processRemedies are the remedies of the process and method codes.
var processRemedies = map[string]string{
	"process.dependency_undeclared":           "declare the module the alias names in engmod.yml dependencies (alias, path, version, publications), or reference an entity of this module without alias::",
	"process.reference_unpublished":           "ask the owner of the dependency to list the entity in a publication (process: or method:) and select that publication in dependencies[].publications, or reference an entity it publishes",
	"process.role_unknown":                    "define the role in process.roles (id ROLE-*, title, kind person, agent or ci) or reference one the role registry publishes",
	"process.phase_unknown":                   "define the phase in process.phases or reference one the life-cycle frame publishes",
	"process.tool_unknown":                    "define the tool in process.tools or reference one a dependency publishes",
	"process.artifact_type_unknown":           "define the artifact type in process.artifactTypes or reference one the owning tool publishes",
	"process.standard_unknown":                "reference a standard that the catalog module defines (STD-*), or add the standards catalog as a dependency",
	"process.flow_unknown":                    "reference a flow of this module or a published flow of a dependency (alias::PROC-*)",
	"process.step_unknown":                    "reference a step of the flow (STEP), of another flow (PROC-ID/STEP) or of a dependency (alias::PROC-ID/STEP)",
	"method.step_unknown":                     "bind the method to an existing step: PROC-ID/STEP of this module or alias::PROC-ID/STEP of a dependency that publishes the flow",
	"process.clause_unknown":                  "reference a clause the standards catalog defines, in the standard's own form (alias::8.3.3, alias::A.8.32)",
	"process.clause_ambiguous":                "name the standard: alias::STD-ID/CLAUSE",
	"process.duplicate_id":                    "give each flow, role, tool, artifact type, standard, phase and method binding a unique ID, each step a unique ID in its flow, each criterion in its step and each clause in its standard",
	"process.decider_missing":                 "name exactly one Decide role in rapid.D of the decision or checkpoint",
	"process.decider_multiple":                "keep exactly one role in rapid.D; move the others to A (Agree) or I (Input)",
	"process.rapid_not_person":                "name a role of kind person in rapid.D and rapid.A; an agent or CI role recommends (R), performs (P) or gives input (I)",
	"process.accepted_by_missing":             "name in performer.acceptedBy the role that accepts the result of an A2 step",
	"process.reverse_missing":                 "say in performer.reverse how the result of an A3 step is reversed",
	"process.target_missing":                  "name in target the flow a subflow step calls or a hand-off step continues in",
	"process.artifact_type_unowned":           "name in owner the tool (TOOL-*) that owns the artifact type",
	"process.artifact_type_unlinkable":        "add an openIn link template {tool, url} or say in notLinkable why the artifact cannot be linked",
	"process.not_applicable_unreasoned":       "give every notApplicable entry a reason and an owner role",
	"process.mapping_confirmed_by_agent":      "have a person in the standard's compliance role confirm the mapping; an agent or CI role never confirms one",
	"process.mapping_confirmation_incomplete": "record confirmed {by, on, flowVersion, edition} for a confirmed mapping, or set status proposed",
	"process.mapping_confirmation_stale":      "set the mapping back to status proposed and have the compliance role confirm it for the current flow version and edition",
	"process.mapping_without_evidence":        "name in evidence the artifact types that show the clause is satisfied",
	"process.step_group_unknown":              "name in group a step group of the flow (stepGroups[].id), or add the group to the flow's stepGroups",
}

// checkStepGroups reports, in the local pass, every step whose group names
// no step group of its flow (ADR-EMG-305).
// TRLC-LINKS: REQ-EMG-314
func (c *processChecker) checkStepGroups() {
	for i, f := range c.b.Process.Process.Flows {
		c.checkFlowStepGroups(indexedPath("process.flows", i), f)
	}
}

// checkFlowStepGroups reports the steps of one flow whose group the flow
// does not define.
// TRLC-LINKS: REQ-EMG-314
func (c *processChecker) checkFlowStepGroups(path string, f model.ProcessFlow) {
	groups := map[string]bool{}
	for _, g := range f.StepGroups {
		groups[strings.TrimSpace(g.ID)] = true
	}
	for i, s := range f.Steps {
		if group := strings.TrimSpace(s.Group); group != "" && !groups[group] {
			c.report("process.step_group_unknown", indexedPath(path+".steps", i)+".group", fmt.Sprintf("step %s of %s names group %s, which the flow's stepGroups do not define", s.ID, f.ID, group))
		}
	}
}

// checkFlow checks the confirmations against the flow version and every
// step of the flow.
// TRLC-LINKS: REQ-EMG-265, REQ-EMG-266
func (c *processChecker) checkFlow(path string, f model.ProcessFlow) {
	for i, s := range f.Steps {
		at := indexedPath(path+".steps", i)
		if !c.composed {
			c.checkStepShape(at, s)
		}
		c.checkRAPIDPeople(at+".rapid", s.RAPID)
		c.checkMappings(at+".standards", s.Standards, flowVersion{version: f.Version, known: !c.composed})
	}
}

// checkStepShape checks the rules of a step that need no other module:
// RAPID of a decision or checkpoint, the A2 and A3 performer fields and the
// target of a subflow or hand-off.
// TRLC-LINKS: REQ-EMG-265
func (c *processChecker) checkStepShape(path string, s model.ProcessStep) {
	kind := strings.TrimSpace(s.Kind)
	if kind == model.StepKindDecision || kind == model.StepKindCheckpoint {
		c.checkDecider(path+".rapid", s)
	}
	if (kind == model.StepKindSubflow || kind == model.StepKindHandoff) && strings.TrimSpace(s.Target) == "" {
		c.report("process.target_missing", path, fmt.Sprintf("%s step %s names no target flow", kind, s.ID))
	}
	c.checkPerformer(path+".performer", s)
}

// checkDecider requires exactly one Decide role.
// TRLC-LINKS: REQ-EMG-265
func (c *processChecker) checkDecider(path string, s model.ProcessStep) {
	var deciders []string
	if s.RAPID != nil {
		deciders = s.RAPID.D
	}
	switch {
	case len(deciders) == 0:
		c.report("process.decider_missing", path, fmt.Sprintf("%s %s names no Decide role (rapid.D)", s.Kind, s.ID))
	case len(deciders) > 1:
		c.report("process.decider_multiple", path+".D", fmt.Sprintf("%s %s names %d Decide roles (%s); one person decides", s.Kind, s.ID, len(deciders), strings.Join(deciders, ", ")))
	}
}

// checkRAPIDPeople requires that every D and A role is a person.
// TRLC-LINKS: REQ-EMG-265
func (c *processChecker) checkRAPIDPeople(path string, r *model.StepRAPID) {
	if r == nil {
		return
	}
	c.checkPeople(path+".D", r.D)
	c.checkPeople(path+".A", r.A)
}

// checkPeople reports each role of a Decide or Agree list that is no person.
// TRLC-LINKS: REQ-EMG-265
func (c *processChecker) checkPeople(path string, roles []string) {
	for i, role := range roles {
		if kind, ok := c.roleKind(role); ok && kind != model.RoleKindPerson {
			c.report("process.rapid_not_person", fmt.Sprintf("%s[%d]", path, i), fmt.Sprintf("%s names %s, a role of kind %s; Decide and Agree are people", path, role, kind))
		}
	}
}

// checkPerformer requires acceptedBy of an A2 step and reverse of an A3 step.
// TRLC-LINKS: REQ-EMG-265
func (c *processChecker) checkPerformer(path string, s model.ProcessStep) {
	p := s.Performer
	if p == nil {
		return
	}
	switch strings.TrimSpace(p.Level) {
	case model.AutomationA2:
		if strings.TrimSpace(p.AcceptedBy) == "" {
			c.report("process.accepted_by_missing", path, fmt.Sprintf("step %s is at A2 and names no acceptedBy role", s.ID))
		}
	case model.AutomationA3:
		if strings.TrimSpace(p.Reverse) == "" {
			c.report("process.reverse_missing", path, fmt.Sprintf("step %s is at A3 and says nothing in reverse", s.ID))
		}
	}
}

// checkArtifactType requires an owner tool and a link template or the
// reason there is none.
// TRLC-LINKS: REQ-EMG-267
func (c *processChecker) checkArtifactType(path string, a model.ArtifactType) {
	if c.composed {
		return
	}
	if strings.TrimSpace(a.Owner) == "" {
		c.report("process.artifact_type_unowned", path, fmt.Sprintf("artifact type %s names no owner tool", a.ID))
	}
	if len(a.OpenIn) == 0 && strings.TrimSpace(a.NotLinkable) == "" {
		c.report("process.artifact_type_unlinkable", path, fmt.Sprintf("artifact type %s has no openIn link template and no notLinkable reason", a.ID))
	}
}

// checkApplicability requires reason and owner of every not-applicable
// entry and that the clauses of both lists exist in the standard.
// TRLC-LINKS: REQ-EMG-266
func (c *processChecker) checkApplicability(path string, a model.StandardApplicability) {
	for i, na := range a.NotApplicable {
		at := indexedPath(path+".notApplicable", i)
		if !c.composed && (strings.TrimSpace(na.Reason) == "" || strings.TrimSpace(na.Owner) == "") {
			c.report("process.not_applicable_unreasoned", at, fmt.Sprintf("not-applicable clauses %s of %s need a reason and an owner", strings.Join(na.Clauses, ", "), a.Standard))
		}
		c.checkListedClauses(at+".clauses", a.Standard, na.Clauses)
	}
	for i, ext := range a.External {
		c.checkListedClauses(indexedPath(path+".external", i)+".clauses", a.Standard, ext.Clauses)
	}
}

// checkListedClauses reports a clause of an applicability entry that the
// standard does not define.
// TRLC-LINKS: REQ-EMG-266
func (c *processChecker) checkListedClauses(path, standard string, clauses []string) {
	std, ok := c.standard(standard)
	if !ok {
		return
	}
	for i, clause := range clauses {
		if !clauseIn(std, clause) {
			c.report("process.clause_unknown", fmt.Sprintf("%s[%d]", path, i), fmt.Sprintf("standard %s has no clause %s", standard, clause))
		}
	}
}

// standard returns the standard a reference names when this pass decides it.
// TRLC-LINKS: REQ-EMG-266
func (c *processChecker) standard(ref string) (model.Standard, bool) {
	r := model.ParseProcessRef(ref)
	if r.Qualified() && !c.aliases[r.Alias] {
		return model.Standard{}, false
	}
	index, _, inScope := c.resolve(r)
	std, ok := index.Standards[r.ID]
	return std, inScope && ok
}

// clauseIn reports whether the standard defines the clause.
// TRLC-LINKS: REQ-EMG-266
func clauseIn(std model.Standard, clause string) bool {
	for _, cl := range std.Clauses {
		if strings.TrimSpace(cl.ID) == strings.TrimSpace(clause) {
			return true
		}
	}
	return false
}

// checkBinding checks the mappings of a method binding against the version
// of the flow of its step.
// TRLC-LINKS: REQ-EMG-264, REQ-EMG-266
func (c *processChecker) checkBinding(path string, mb model.MethodBinding) {
	version, ok := c.stepFlowVersion(mb.Step)
	c.checkMappings(path+".standards", mb.Standards, flowVersion{version: version, known: ok})
}

// stepFlowVersion returns the version of the flow of a step reference when
// this pass decides the reference.
// TRLC-LINKS: REQ-EMG-266
func (c *processChecker) stepFlowVersion(ref string) (string, bool) {
	addr, err := model.ParseStepAddress(ref, "")
	if err != nil {
		return "", false
	}
	r := model.ProcessRef{Alias: addr.Alias, ID: addr.Flow}
	if r.Qualified() && !c.aliases[r.Alias] {
		return "", false
	}
	index, _, inScope := c.resolve(r)
	f, ok := index.Flows[addr.Flow]
	return strings.TrimSpace(f.Version), inScope && ok
}

// flowVersion is the version of the flow a mapping belongs to and whether
// this pass decides it.
type flowVersion struct {
	version string
	known   bool
}

// checkMappings checks the mappings of a step or a binding: evidence of a
// satisfies mapping, the confirmation record, the role that confirmed and
// whether the confirmation still matches the flow version and the edition.
// TRLC-LINKS: REQ-EMG-266
func (c *processChecker) checkMappings(path string, mappings []model.StandardMapping, flow flowVersion) {
	for i, m := range mappings {
		at := indexedPath(path, i)
		if !c.composed {
			c.checkMappingContent(at, m)
		}
		if m.Confirmed != nil && m.EffectiveStatus() == model.MappingConfirmed {
			c.checkConfirmation(at+".confirmed", m, flow)
		}
	}
}

// checkMappingContent checks what a mapping says on its own.
// TRLC-LINKS: REQ-EMG-266
func (c *processChecker) checkMappingContent(path string, m model.StandardMapping) {
	if strings.TrimSpace(m.Relation) == model.RelationSatisfies && len(m.Evidence) == 0 && m.EffectiveStatus() != model.MappingRetired {
		c.report("process.mapping_without_evidence", path, fmt.Sprintf("mapping to %s satisfies the clause but names no evidence", m.Clause))
	}
	if m.EffectiveStatus() == model.MappingConfirmed && confirmationIncomplete(m.Confirmed) {
		c.report("process.mapping_confirmation_incomplete", path, fmt.Sprintf("mapping to %s is confirmed without by, on, flowVersion and edition", m.Clause))
	}
}

// confirmationIncomplete reports whether a confirmation record lacks a field.
// TRLC-LINKS: REQ-EMG-266
func confirmationIncomplete(r *model.MappingConfirmation) bool {
	if r == nil {
		return true
	}
	for _, v := range []string{r.By, r.On, r.FlowVersion, r.Edition} {
		if strings.TrimSpace(v) == "" {
			return true
		}
	}
	return false
}

// checkConfirmation reports a mapping confirmed by an agent or CI role and a
// confirmation for another major flow version or another edition.
// TRLC-LINKS: REQ-EMG-266
func (c *processChecker) checkConfirmation(path string, m model.StandardMapping, flow flowVersion) {
	r := m.Confirmed
	if kind, ok := c.roleKind(r.By); ok && kind != model.RoleKindPerson {
		c.report("process.mapping_confirmed_by_agent", path+".by", fmt.Sprintf("mapping to %s is confirmed by %s, a role of kind %s", m.Clause, r.By, kind))
	}
	if flow.known && strings.TrimSpace(flow.version) != "" && staleVersion(r.FlowVersion, flow.version) {
		c.report("process.mapping_confirmation_stale", path+".flowVersion", fmt.Sprintf("mapping to %s was confirmed for flow version %s; the flow is %s", m.Clause, r.FlowVersion, flow.version))
	}
	c.checkEdition(path+".edition", m)
}

// staleVersion reports whether a confirmation for version is for another
// major version than the flow's.
// TRLC-LINKS: REQ-EMG-266
func staleVersion(confirmed, current string) bool {
	return confirmed != "" && majorOf(confirmed) != majorOf(current)
}

// checkEdition reports a confirmation for another edition of the standard.
// TRLC-LINKS: REQ-EMG-266
func (c *processChecker) checkEdition(path string, m model.StandardMapping) {
	confirmed := strings.TrimSpace(m.Confirmed.Edition)
	if edition, ok := c.clauseEdition(m.Clause); ok && confirmed != "" && confirmed != edition {
		c.report("process.mapping_confirmation_stale", path, fmt.Sprintf("mapping to %s was confirmed for edition %s; the catalog is edition %s", m.Clause, confirmed, edition))
	}
}

// majorOf is the major part of a MAJOR.MINOR.PATCH version.
// TRLC-LINKS: REQ-EMG-266
func majorOf(version string) string {
	major, _, _ := strings.Cut(strings.TrimSpace(version), ".")
	return major
}

// clauseEdition returns the edition of the standard of a clause reference
// when this pass decides it and the clause resolves.
// TRLC-LINKS: REQ-EMG-266
func (c *processChecker) clauseEdition(ref string) (string, bool) {
	r := model.ParseProcessRef(ref)
	if r.Qualified() && !c.aliases[r.Alias] {
		return "", false
	}
	index, _, inScope := c.resolve(r)
	std, err := index.ResolveClause(r.ID)
	if err != nil || !inScope {
		return "", false
	}
	return strings.TrimSpace(index.Standards[std].Edition), true
}
