// ENGMODEL-OWNER-UNIT: FU-PROCESS-EXPORTER
package process

import (
	"fmt"
	"sort"
	"strings"

	"github.com/labeth/engineering-model-go/internal/composition"
	"github.com/labeth/engineering-model-go/internal/model"
	"github.com/labeth/engineering-model-go/internal/validate"
)

// node is one module of the composition: its bundle, index, the modules its
// aliases resolve to and the top-level IDs its consumers see (nil: all, the
// root).
type node struct {
	path    string
	version string
	bundle  model.Bundle
	index   model.ProcessIndex
	deps    map[string]*node
	visible map[string]bool
	root    bool
	local   bool
}

// builder gathers the modules of a composition once per module path.
type builder struct {
	nodes map[string]*node
	order []*node
	diags []validate.Diagnostic
}

// Build composes the projection of a resolved composition: the root module
// and every module its subsystems and process imports resolve, each module
// once. The coverage is computed without a filter; the diagnostics are those
// of the composition and a module reached at two versions.
// TRLC-LINKS: REQ-EMG-268, REQ-EMG-270
// ENGMODEL-LINKS: FU-PROCESS-EXPORTER, DO-PROCESS-PROJECTION
func Build(result composition.CompositionResult) Projection {
	if result.Root == nil {
		return Projection{Schema: ProjectionSchema}
	}
	b := &builder{nodes: map[string]*node{}}
	root := b.gather(result.Root, true)
	p := b.project(root)
	p.Diagnostics = append(append([]validate.Diagnostic(nil), result.Diagnostics...), b.diags...)
	return p
}

// BuildBundle composes the projection of a bundle without dependencies; a
// reference to a dependency keeps its authored text.
// TRLC-LINKS: REQ-EMG-270
// ENGMODEL-LINKS: FU-PROCESS-EXPORTER, DO-PROCESS-PROJECTION
func BuildBundle(bundle model.Bundle) Projection {
	m := bundle.Manifest.Module
	return Build(composition.CompositionResult{Root: &composition.ComposedSystem{ModulePath: m.Path, Version: m.Version, Bundle: bundle}})
}

// moduleKey is the identity of a module in the projection: its path, else
// its model ID for a bundle built in memory.
// TRLC-LINKS: REQ-EMG-270
func moduleKey(sys *composition.ComposedSystem) string {
	if p := strings.TrimSpace(sys.ModulePath); p != "" {
		return p
	}
	return strings.TrimSpace(sys.Bundle.Manifest.Module.ModelID)
}

// gather returns the node of a system, creating it and the nodes of its
// dependencies on the first visit; a second visit at another version is a
// diagnostic and a second publication widens what consumers see.
// TRLC-LINKS: REQ-EMG-268, REQ-EMG-270
func (b *builder) gather(sys *composition.ComposedSystem, root bool) *node {
	key := moduleKey(sys)
	if n, seen := b.nodes[key]; seen {
		b.revisit(n, sys)
		return n
	}
	n := &node{path: key, version: sys.Version, bundle: sys.Bundle, index: model.NewProcessIndex(sys.Bundle),
		deps: map[string]*node{}, root: root, local: sys.Local}
	if !root {
		n.visible = copySet(sys.PublishedIDs)
	}
	b.nodes[key] = n
	b.order = append(b.order, n)
	for _, child := range append(append([]*composition.ComposedSystem(nil), sys.Children...), sys.Imports...) {
		n.deps[child.Dependency] = b.gather(child, false)
	}
	return n
}

// revisit handles a module reached again: another version is reported, the
// published IDs of the new path are added.
// TRLC-LINKS: REQ-EMG-268
func (b *builder) revisit(n *node, sys *composition.ComposedSystem) {
	if n.version != sys.Version {
		b.diags = append(b.diags, validate.Diagnostic{Code: "process.module_version_conflict", Severity: validate.SeverityError, Path: n.path,
			Message: fmt.Sprintf("module %s is composed at %s and %s; pin one version of each module", n.path, n.version, sys.Version),
			Remedy:  "pin the same version of the module in every dependency (engws bump) so the composition holds one version of it"})
	}
	if n.visible != nil {
		for id := range sys.PublishedIDs {
			n.visible[id] = true
		}
	}
}

// copySet copies a set.
// TRLC-LINKS: REQ-EMG-270
func copySet(in map[string]bool) map[string]bool {
	out := make(map[string]bool, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}

// sees reports whether the consumers of the node see a top-level ID.
// TRLC-LINKS: REQ-EMG-268
func (n *node) sees(id string) bool {
	return n.visible == nil || n.visible[id]
}

// canonical is the canonical reference of an ID of the node.
// TRLC-LINKS: REQ-EMG-270
func (n *node) canonical(id string) string {
	return n.path + "::" + id
}

// target returns the node a reference points into and the reference.
// TRLC-LINKS: REQ-EMG-268
func (n *node) target(ref string) (*node, model.ProcessRef) {
	r := model.ParseProcessRef(ref)
	if !r.Qualified() {
		return n, r
	}
	return n.deps[r.Alias], r
}

// entityRef resolves a reference to an entity with a stable ID; a reference
// that does not resolve keeps its text.
// TRLC-LINKS: REQ-EMG-268, REQ-EMG-270
func (n *node) entityRef(ref string) string {
	if strings.TrimSpace(ref) == "" {
		return ""
	}
	to, r := n.target(ref)
	if to == nil {
		return strings.TrimSpace(ref)
	}
	return to.canonical(r.ID)
}

// entityRefs resolves a list of references.
// TRLC-LINKS: REQ-EMG-270
func (n *node) entityRefs(refs []string) []string {
	if len(refs) == 0 {
		return nil
	}
	out := make([]string, 0, len(refs))
	for _, ref := range refs {
		out = append(out, n.entityRef(ref))
	}
	return out
}

// stepRef resolves a step reference in the context of a flow.
// TRLC-LINKS: REQ-EMG-268, REQ-EMG-270
func (n *node) stepRef(ref, flow string) string {
	addr, err := model.ParseStepAddress(ref, flow)
	if err != nil {
		return strings.TrimSpace(ref)
	}
	to, _ := n.target(ref)
	if to == nil {
		return strings.TrimSpace(ref)
	}
	return to.canonical(addr.Flow + "/" + addr.Step)
}

// targetRef resolves the target of a subflow or hand-off: a flow, or a step
// of a flow.
// TRLC-LINKS: REQ-EMG-270
func (n *node) targetRef(ref string) string {
	if flow, _ := model.ParseProcessRef(ref).SplitPath(); flow != "" {
		return n.stepRef(ref, "")
	}
	return n.entityRef(ref)
}

// clauseRef resolves a clause reference to the canonical clause and its
// standard; a clause that does not resolve keeps its text.
// TRLC-LINKS: REQ-EMG-266, REQ-EMG-270
func (n *node) clauseRef(ref string) (clause, standard string) {
	to, r := n.target(ref)
	if to == nil {
		return strings.TrimSpace(ref), ""
	}
	std, err := to.index.ResolveClause(r.ID)
	if err != nil {
		return strings.TrimSpace(ref), ""
	}
	_, id := r.SplitPath()
	return to.canonical(std + "/" + id), to.canonical(std)
}

// standardClauseRefs resolves the clause IDs of an applicability entry of
// the standard reference.
// TRLC-LINKS: REQ-EMG-266, REQ-EMG-270
func (n *node) standardClauseRefs(standard string, clauses []string) []string {
	to, r := n.target(standard)
	out := make([]string, 0, len(clauses))
	for _, c := range clauses {
		if to == nil {
			out = append(out, strings.TrimSpace(c))
			continue
		}
		out = append(out, to.canonical(r.ID+"/"+strings.TrimSpace(c)))
	}
	return out
}

// project builds the projection of the gathered modules.
// TRLC-LINKS: REQ-EMG-270
func (b *builder) project(root *node) Projection {
	p := Projection{Schema: ProjectionSchema, Root: root.path}
	for _, n := range b.order {
		p.Modules = append(p.Modules, n.module())
		n.export(&p)
	}
	linkBindings(&p)
	p.sort()
	p.Coverage = Coverage(p, CoverageOptions{})
	p.UnboundSteps = unboundSteps(p)
	return p
}

// module describes the node.
// TRLC-LINKS: REQ-EMG-270
func (n *node) module() Module {
	m := n.bundle.Manifest.Module
	out := Module{Path: n.path, Version: n.version, ModelID: m.ModelID, Kind: m.Kind, Title: m.Title, Root: n.root, Local: n.local}
	if len(n.deps) > 0 {
		out.Dependencies = map[string]string{}
		for alias, dep := range n.deps {
			out.Dependencies[alias] = dep.path
		}
	}
	return out
}

// sort orders every list of the projection by reference, so two
// projections of one model are equal.
// TRLC-LINKS: REQ-EMG-270
func (p *Projection) sort() {
	sort.Slice(p.Modules, func(i, j int) bool { return p.Modules[i].Path < p.Modules[j].Path })
	sort.Slice(p.Phases, func(i, j int) bool { return p.Phases[i].Ref < p.Phases[j].Ref })
	sort.Slice(p.Roles, func(i, j int) bool { return p.Roles[i].Ref < p.Roles[j].Ref })
	sort.Slice(p.Tools, func(i, j int) bool { return p.Tools[i].Ref < p.Tools[j].Ref })
	sort.Slice(p.ArtifactTypes, func(i, j int) bool { return p.ArtifactTypes[i].Ref < p.ArtifactTypes[j].Ref })
	sort.Slice(p.Flows, func(i, j int) bool { return p.Flows[i].Ref < p.Flows[j].Ref })
	sort.Slice(p.Bindings, func(i, j int) bool { return p.Bindings[i].Ref < p.Bindings[j].Ref })
	sort.Slice(p.Standards, func(i, j int) bool { return p.Standards[i].Ref < p.Standards[j].Ref })
	sort.SliceStable(p.Applicability, func(i, j int) bool { return p.Applicability[i].Standard < p.Applicability[j].Standard })
	sort.SliceStable(p.Mappings, func(i, j int) bool { return mappingKey(p.Mappings[i]) < mappingKey(p.Mappings[j]) })
}

// mappingKey orders mappings by source, clause and relation.
// TRLC-LINKS: REQ-EMG-270
func mappingKey(m Mapping) string {
	return m.Source + "\x00" + m.Clause + "\x00" + m.Relation
}

// linkBindings lists on each step the bindings that name it.
// TRLC-LINKS: REQ-EMG-270
func linkBindings(p *Projection) {
	byStep := map[string][]string{}
	for _, mb := range p.Bindings {
		byStep[mb.Step] = append(byStep[mb.Step], mb.Ref)
	}
	for i := range p.Flows {
		bindSteps(p.Flows[i].Steps, byStep)
	}
}

// bindSteps sets the bindings of each step.
// TRLC-LINKS: REQ-EMG-270
func bindSteps(steps []Step, byStep map[string][]string) {
	for j := range steps {
		steps[j].Bindings = byStep[steps[j].Ref]
		sort.Strings(steps[j].Bindings)
	}
}

// unboundSteps are the steps no method binding names, except subflow and
// hand-off steps, whose work is the other flow: a gap, not an error.
// TRLC-LINKS: REQ-EMG-269, REQ-EMG-270
func unboundSteps(p Projection) []string {
	out := []string{}
	for _, f := range p.Flows {
		out = append(out, unboundOf(f)...)
	}
	return out
}

// unboundOf are the unbound steps of one flow.
// TRLC-LINKS: REQ-EMG-269, REQ-EMG-270
func unboundOf(f Flow) []string {
	var out []string
	for _, s := range f.Steps {
		if len(s.Bindings) == 0 && !callsOtherFlow(s.Kind) {
			out = append(out, s.Ref)
		}
	}
	return out
}

// callsOtherFlow reports whether a step kind hands its work to another flow.
// TRLC-LINKS: REQ-EMG-269
func callsOtherFlow(kind string) bool {
	return kind == model.StepKindSubflow || kind == model.StepKindHandoff
}
