// ENGMODEL-OWNER-UNIT: FU-PROCESS-EXPORTER
package process

import (
	"strings"

	"github.com/labeth/engineering-model-go/internal/model"
)

// export adds the entities of the node that its consumers see to the
// projection; the statements of applicability are the root's only, since a
// publication cannot expose one.
// TRLC-LINKS: REQ-EMG-270
func (n *node) export(p *Projection) {
	doc := n.bundle.Process.Process
	n.exportCatalogs(p, doc)
	n.exportFlows(p, doc.Flows)
	n.exportBindings(p, n.bundle.Method.Method.Bindings)
	if n.root {
		n.exportApplicability(p, doc.Applicability)
	}
}

// exportFlows adds the visible flows and the mappings of their steps.
// TRLC-LINKS: REQ-EMG-270
func (n *node) exportFlows(p *Projection, flows []model.ProcessFlow) {
	for _, f := range flows {
		if n.sees(f.ID) {
			p.Flows = append(p.Flows, n.flow(f))
			p.Mappings = append(p.Mappings, n.stepMappings(f)...)
		}
	}
}

// exportBindings adds the visible method bindings and their mappings.
// TRLC-LINKS: REQ-EMG-270
func (n *node) exportBindings(p *Projection, bindings []model.MethodBinding) {
	for _, mb := range bindings {
		if n.sees(mb.ID) {
			p.Bindings = append(p.Bindings, n.binding(mb))
			p.Mappings = append(p.Mappings, n.mappings(n.canonical(mb.ID), LayerMethod, mb.Standards)...)
		}
	}
}

// exportApplicability adds the statements of applicability.
// TRLC-LINKS: REQ-EMG-270
func (n *node) exportApplicability(p *Projection, entries []model.StandardApplicability) {
	for _, a := range entries {
		p.Applicability = append(p.Applicability, n.applicability(a))
	}
}

// exportCatalogs adds the phases, roles, tools, artifact types and
// standards the consumers of the node see.
// TRLC-LINKS: REQ-EMG-270
func (n *node) exportCatalogs(p *Projection, doc model.ProcessModel) {
	p.Phases = append(p.Phases, visible(n, doc.Phases, func(v model.ProcessPhase) (string, Phase) {
		return v.ID, Phase{Entity: n.entity(v.ID), Title: v.Title, Description: v.Description}
	})...)
	p.Roles = append(p.Roles, visible(n, doc.Roles, func(v model.ProcessRole) (string, Role) {
		return v.ID, Role{Entity: n.entity(v.ID), Title: v.Title, Kind: v.Kind, Description: v.Description}
	})...)
	p.Tools = append(p.Tools, visible(n, doc.Tools, func(v model.ProcessTool) (string, Tool) {
		return v.ID, Tool{Entity: n.entity(v.ID), Title: v.Title, Description: v.Description, URL: v.URL}
	})...)
	p.ArtifactTypes = append(p.ArtifactTypes, visible(n, doc.ArtifactTypes, func(v model.ArtifactType) (string, ArtifactType) {
		return v.ID, n.artifactType(v)
	})...)
	p.Standards = append(p.Standards, visible(n, doc.Standards, func(v model.Standard) (string, Standard) {
		return v.ID, n.standard(v)
	})...)
}

// visible converts the items whose ID the consumers of the node see.
// TRLC-LINKS: REQ-EMG-270
func visible[T, U any](n *node, items []T, convert func(T) (string, U)) []U {
	var out []U
	for _, item := range items {
		if id, v := convert(item); n.sees(id) {
			out = append(out, v)
		}
	}
	return out
}

// entity is the reference, module and ID of an entity of the node.
// TRLC-LINKS: REQ-EMG-270
func (n *node) entity(id string) Entity {
	id = strings.TrimSpace(id)
	return Entity{Ref: n.canonical(id), Module: n.path, ID: id}
}

// artifactType exports an artifact type with resolved tools.
// TRLC-LINKS: REQ-EMG-267, REQ-EMG-270
func (n *node) artifactType(a model.ArtifactType) ArtifactType {
	out := ArtifactType{Entity: n.entity(a.ID), Title: a.Title, Description: a.Description, Owner: n.entityRef(a.Owner), NotLinkable: a.NotLinkable}
	for _, l := range a.OpenIn {
		out.OpenIn = append(out.OpenIn, Link{Tool: n.entityRef(l.Tool), URL: l.URL})
	}
	return out
}

// standard exports a standard with canonical clause references.
// TRLC-LINKS: REQ-EMG-270
func (n *node) standard(s model.Standard) Standard {
	out := Standard{Entity: n.entity(s.ID), Title: s.Title, Edition: s.Edition, Href: s.Href, Description: s.Description, Clauses: []Clause{}}
	for _, c := range s.Clauses {
		out.Clauses = append(out.Clauses, Clause{Ref: n.canonical(strings.TrimSpace(s.ID) + "/" + strings.TrimSpace(c.ID)), ID: c.ID, Title: c.Title, Group: c.Group, Previous: c.Previous})
	}
	return out
}

// flow exports a flow and its steps.
// TRLC-LINKS: REQ-EMG-270
func (n *node) flow(f model.ProcessFlow) Flow {
	out := Flow{Entity: n.entity(f.ID), Title: f.Title, Version: f.Version, Owner: n.entityRef(f.Owner), Group: f.Group,
		Purpose: f.Purpose, Why: f.Why, Trigger: f.Trigger, Outcomes: f.Outcomes, Phases: n.entityRefs(f.Phases), Steps: []Step{}}
	for _, s := range f.Steps {
		out.Steps = append(out.Steps, n.step(strings.TrimSpace(f.ID), s))
	}
	return out
}

// step exports a step with every reference resolved.
// TRLC-LINKS: REQ-EMG-270
func (n *node) step(flow string, s model.ProcessStep) Step {
	out := Step{Ref: n.canonical(flow + "/" + strings.TrimSpace(s.ID)), ID: s.ID, Flow: n.canonical(flow), Title: s.Title,
		Description: s.Description, Kind: s.Kind, Accountable: n.entityRef(s.Accountable),
		Inputs: n.entityRefs(s.Inputs), Outputs: n.entityRefs(s.Outputs), DoneWhen: s.DoneWhen, Light: s.Light,
		Applies: s.Applies, Events: s.Events, Target: n.targetRef(s.Target), Lock: s.Lock,
		Performer: n.performer(s.Performer), RAPID: n.rapid(s.RAPID)}
	out.Entry, out.Exit = n.criteria(s.Entry), n.criteria(s.Exit)
	for _, next := range s.Next {
		out.Next = append(out.Next, n.stepRef(next, flow))
	}
	for _, br := range s.Branches {
		out.Branches = append(out.Branches, Branch{Label: br.Label, Next: n.stepRef(br.Next, flow)})
	}
	return out
}

// performer exports the performer of a step.
// TRLC-LINKS: REQ-EMG-270
func (n *node) performer(p *model.StepPerformer) *Performer {
	if p == nil {
		return nil
	}
	return &Performer{Role: n.entityRef(p.Role), Kind: p.Kind, Level: p.Level, AcceptedBy: n.entityRef(p.AcceptedBy), Reverse: p.Reverse}
}

// rapid exports the decision rights of a step.
// TRLC-LINKS: REQ-EMG-270
func (n *node) rapid(r *model.StepRAPID) *RAPID {
	if r == nil {
		return nil
	}
	return &RAPID{R: n.entityRefs(r.R), A: n.entityRefs(r.A), P: n.entityRefs(r.P), I: n.entityRefs(r.I), D: n.entityRefs(r.D)}
}

// criteria exports entry or exit criteria.
// TRLC-LINKS: REQ-EMG-270
func (n *node) criteria(in []model.StepCriterion) []Criterion {
	var out []Criterion
	for _, c := range in {
		out = append(out, Criterion{ID: c.ID, Text: c.Text, Evidence: n.entityRefs(c.Evidence), Applies: c.Applies,
			Check: Check{Kind: c.Check.Kind, Rules: c.Check.Rules, Role: n.entityRef(c.Check.Role)}})
	}
	return out
}

// binding exports a method binding.
// TRLC-LINKS: REQ-EMG-270
func (n *node) binding(mb model.MethodBinding) Binding {
	out := Binding{Entity: n.entity(mb.ID), Title: mb.Title, Step: n.stepRef(mb.Step, ""), Skills: mb.Skills, Agents: mb.Agents,
		Checks: mb.Checks, CIJobs: mb.CIJobs, Coverage: mb.Coverage, Gap: mb.Gap}
	if g := mb.Guidance; g != nil {
		out.Guidance = &Guidance{Tool: n.entityRef(g.Tool), Type: n.entityRef(g.Type), Ref: g.Ref}
	}
	return out
}

// stepMappings exports the mappings of every step of a flow.
// TRLC-LINKS: REQ-EMG-270
func (n *node) stepMappings(f model.ProcessFlow) []Mapping {
	var out []Mapping
	for _, s := range f.Steps {
		out = append(out, n.mappings(n.canonical(strings.TrimSpace(f.ID)+"/"+strings.TrimSpace(s.ID)), LayerProcess, s.Standards)...)
	}
	return out
}

// mappings exports the mappings of one source.
// TRLC-LINKS: REQ-EMG-266, REQ-EMG-270
func (n *node) mappings(source, layer string, in []model.StandardMapping) []Mapping {
	var out []Mapping
	for _, m := range in {
		clause, standard := n.clauseRef(m.Clause)
		out = append(out, Mapping{Source: source, Layer: layer, Module: n.path, Clause: clause, Standard: standard,
			Relation: m.Relation, Evidence: n.entityRefs(m.Evidence), Status: m.EffectiveStatus(),
			Confirmed: n.confirmation(m.Confirmed), Note: m.Note, Applies: m.Applies})
	}
	return out
}

// confirmation exports a confirmation record.
// TRLC-LINKS: REQ-EMG-266, REQ-EMG-270
func (n *node) confirmation(c *model.MappingConfirmation) *Confirmation {
	if c == nil {
		return nil
	}
	return &Confirmation{By: n.entityRef(c.By), On: c.On, FlowVersion: c.FlowVersion, Edition: c.Edition}
}

// applicability exports a statement of applicability.
// TRLC-LINKS: REQ-EMG-266, REQ-EMG-270
func (n *node) applicability(a model.StandardApplicability) Applicability {
	out := Applicability{Module: n.path, Standard: n.entityRef(a.Standard)}
	for _, na := range a.NotApplicable {
		out.NotApplicable = append(out.NotApplicable, NotApplicable{Clauses: n.standardClauseRefs(a.Standard, na.Clauses), Reason: na.Reason, Owner: n.entityRef(na.Owner), Agreed: na.Agreed})
	}
	for _, ext := range a.External {
		out.External = append(out.External, External{Clauses: n.standardClauseRefs(a.Standard, ext.Clauses), Flow: n.entityRef(ext.Flow), Owner: n.entityRef(ext.Owner), Note: ext.Note})
	}
	return out
}
