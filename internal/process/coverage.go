// ENGMODEL-OWNER-UNIT: FU-PROCESS-EXPORTER
package process

import (
	"strings"

	"github.com/labeth/engineering-model-go/internal/model"
)

// Clause coverage statuses.
const (
	CoverageCovered       = "covered"
	CoveragePartly        = "partly"
	CoverageGap           = "gap"
	CoverageNotApplicable = "n/a"
	CoverageExternal      = "external"
)

// CoverageOptions select what the coverage counts: Flows (canonical flow
// references; empty: every flow) are rolled up through their subflow steps,
// Tier and Bundles drop the steps, criteria and mappings that do not apply
// (empty: no filter; foundation always applies), Standards restricts the
// standards (canonical references) and ConfirmedOnly counts confirmed
// mappings only.
// ENGMODEL-LINKS: FU-PROCESS-EXPORTER
type CoverageOptions struct {
	Flows         []string `json:"flows,omitempty"`
	Tier          string   `json:"tier,omitempty"`
	Bundles       []string `json:"bundles,omitempty"`
	Standards     []string `json:"standards,omitempty"`
	ConfirmedOnly bool     `json:"confirmedOnly,omitempty"`
}

// StandardCoverage is the coverage of one standard: the counts and the
// status of every clause.
// ENGMODEL-LINKS: FU-PROCESS-EXPORTER, DO-PROCESS-PROJECTION
type StandardCoverage struct {
	Standard string           `json:"standard"`
	Title    string           `json:"title"`
	Edition  string           `json:"edition"`
	Counts   CoverageCounts   `json:"counts"`
	Clauses  []ClauseCoverage `json:"clauses"`
}

// CoverageCounts counts the clauses of a standard by status.
type CoverageCounts struct {
	Clauses       int `json:"clauses"`
	Covered       int `json:"covered"`
	Partly        int `json:"partly"`
	Gap           int `json:"gap"`
	NotApplicable int `json:"notApplicable"`
	External      int `json:"external"`
}

// ClauseCoverage is the status of one clause with the mappings that give it
// and the applicability entry that marks it.
type ClauseCoverage struct {
	Clause        string         `json:"clause"`
	ID            string         `json:"id"`
	Title         string         `json:"title"`
	Group         string         `json:"group,omitempty"`
	Status        string         `json:"status"`
	Mappings      []ClauseSource `json:"mappings,omitempty"`
	NotApplicable *NotApplicable `json:"notApplicable,omitempty"`
	External      *External      `json:"external,omitempty"`
}

// ClauseSource is a mapping that counts for a clause.
type ClauseSource struct {
	Source   string `json:"source"`
	Layer    string `json:"layer"`
	Relation string `json:"relation"`
	Status   string `json:"status"`
}

// Coverage computes the coverage of every standard of the projection (or
// of the selected ones): a clause with a satisfies mapping in scope is
// covered, one with only contributes or evidences mappings partly, one
// marked not applicable n/a, one an external flow handles external, and any
// other a gap.
// TRLC-LINKS: REQ-EMG-269
// ENGMODEL-LINKS: FU-PROCESS-EXPORTER
func Coverage(p Projection, opts CoverageOptions) []StandardCoverage {
	scope := newCoverageScope(p, opts)
	out := []StandardCoverage{}
	for _, std := range p.Standards {
		if len(opts.Standards) == 0 || contains(opts.Standards, std.Ref) {
			out = append(out, scope.standard(std))
		}
	}
	return out
}

// coverageScope is what counts for one coverage computation.
type coverageScope struct {
	byClause map[string][]ClauseSource
	na       map[string]NotApplicable
	external map[string]External
}

// newCoverageScope collects the mappings in scope by clause and the
// applicability entries by clause.
// TRLC-LINKS: REQ-EMG-269
func newCoverageScope(p Projection, opts CoverageOptions) coverageScope {
	f := mappingFilter{steps: stepsInScope(p, opts), bindings: map[string]string{}, opts: opts}
	for _, mb := range p.Bindings {
		f.bindings[mb.Ref] = mb.Step
	}
	s := coverageScope{byClause: map[string][]ClauseSource{}, na: map[string]NotApplicable{}, external: map[string]External{}}
	for _, m := range p.Mappings {
		if f.counts(m) {
			s.byClause[m.Clause] = append(s.byClause[m.Clause], ClauseSource{Source: m.Source, Layer: m.Layer, Relation: m.Relation, Status: m.Status})
		}
	}
	for _, a := range p.Applicability {
		s.addApplicability(a)
	}
	return s
}

// mappingFilter decides which mappings count: the steps in scope, the step
// of each binding and the options.
type mappingFilter struct {
	steps    map[string]bool
	bindings map[string]string
	opts     CoverageOptions
}

// counts reports whether a mapping counts: its step (or the step of its
// binding) is in scope, it applies at the tier and bundles, it is not
// retired and, with ConfirmedOnly, it is confirmed.
// TRLC-LINKS: REQ-EMG-269
func (f mappingFilter) counts(m Mapping) bool {
	step := m.Source
	if m.Layer == LayerMethod {
		step = f.bindings[m.Source]
	}
	switch {
	case !f.steps[step], !applies(m.Applies, f.opts), m.Status == model.MappingRetired:
		return false
	case f.opts.ConfirmedOnly:
		return m.Status == model.MappingConfirmed
	}
	return true
}

// addApplicability records the not-applicable and external clauses of one
// statement.
// TRLC-LINKS: REQ-EMG-269
func (s coverageScope) addApplicability(a Applicability) {
	for _, na := range a.NotApplicable {
		addEach(s.na, na.Clauses, na)
	}
	for _, ext := range a.External {
		addEach(s.external, ext.Clauses, ext)
	}
}

// addEach maps every key to the value.
// TRLC-LINKS: REQ-EMG-269
func addEach[T any](into map[string]T, keys []string, value T) {
	for _, k := range keys {
		into[k] = value
	}
}

// standard computes the coverage of one standard.
// TRLC-LINKS: REQ-EMG-269
func (s coverageScope) standard(std Standard) StandardCoverage {
	out := StandardCoverage{Standard: std.Ref, Title: std.Title, Edition: std.Edition, Clauses: []ClauseCoverage{}}
	for _, c := range std.Clauses {
		cc := s.clause(c)
		out.Clauses = append(out.Clauses, cc)
		out.Counts.add(cc.Status)
	}
	return out
}

// clause computes the status of one clause.
// TRLC-LINKS: REQ-EMG-269
func (s coverageScope) clause(c Clause) ClauseCoverage {
	out := ClauseCoverage{Clause: c.Ref, ID: c.ID, Title: c.Title, Group: c.Group, Mappings: s.byClause[c.Ref], Status: CoverageGap}
	switch {
	case len(out.Mappings) > 0:
		out.Status = mappedStatus(out.Mappings)
	case s.hasNA(c.Ref):
		na := s.na[c.Ref]
		out.Status, out.NotApplicable = CoverageNotApplicable, &na
	case s.hasExternal(c.Ref):
		ext := s.external[c.Ref]
		out.Status, out.External = CoverageExternal, &ext
	}
	return out
}

// hasNA reports whether the clause is marked not applicable.
// TRLC-LINKS: REQ-EMG-269
func (s coverageScope) hasNA(clause string) bool {
	_, ok := s.na[clause]
	return ok
}

// hasExternal reports whether an external flow handles the clause.
// TRLC-LINKS: REQ-EMG-269
func (s coverageScope) hasExternal(clause string) bool {
	_, ok := s.external[clause]
	return ok
}

// mappedStatus is covered with a satisfies mapping, else partly.
// TRLC-LINKS: REQ-EMG-269
func mappedStatus(sources []ClauseSource) string {
	for _, src := range sources {
		if src.Relation == model.RelationSatisfies {
			return CoverageCovered
		}
	}
	return CoveragePartly
}

// add counts one clause of a status.
// TRLC-LINKS: REQ-EMG-269
func (c *CoverageCounts) add(status string) {
	c.Clauses++
	switch status {
	case CoverageCovered:
		c.Covered++
	case CoveragePartly:
		c.Partly++
	case CoverageNotApplicable:
		c.NotApplicable++
	case CoverageExternal:
		c.External++
	default:
		c.Gap++
	}
}

// stepsInScope returns the steps that count: the steps of the selected
// flows and of every flow they call through a subflow step, transitively,
// that apply at the tier and bundles.
// TRLC-LINKS: REQ-EMG-269
func stepsInScope(p Projection, opts CoverageOptions) map[string]bool {
	flows := map[string]Flow{}
	for _, f := range p.Flows {
		flows[f.Ref] = f
	}
	selected := opts.Flows
	if len(selected) == 0 {
		for _, f := range p.Flows {
			selected = append(selected, f.Ref)
		}
	}
	r := roller{flows: flows, opts: opts, seen: map[string]bool{}, out: map[string]bool{}}
	for _, ref := range selected {
		r.rollUp(ref)
	}
	return r.out
}

// roller collects the steps in scope of a roll-up.
type roller struct {
	flows map[string]Flow
	opts  CoverageOptions
	seen  map[string]bool
	out   map[string]bool
}

// rollUp adds the applying steps of a flow and of the flows its subflow
// steps call.
// TRLC-LINKS: REQ-EMG-269
func (r roller) rollUp(ref string) {
	if r.seen[ref] {
		return
	}
	r.seen[ref] = true
	for _, s := range r.flows[ref].Steps {
		if !applies(s.Applies, r.opts) {
			continue
		}
		r.out[s.Ref] = true
		if s.Kind == model.StepKindSubflow && s.Target != "" {
			r.rollUp(flowOf(s.Target))
		}
	}
}

// flowOf is the flow part of a canonical flow or step reference.
// TRLC-LINKS: REQ-EMG-269
func flowOf(ref string) string {
	head, tail, ok := strings.Cut(ref, "::")
	if !ok {
		return ref
	}
	flow, _, _ := strings.Cut(tail, "/")
	return head + "::" + flow
}

// applies reports whether tailoring applies at the tier and bundles of the
// options.
// TRLC-LINKS: REQ-EMG-269
func applies(a *model.Applies, opts CoverageOptions) bool {
	if a == nil {
		return true
	}
	if opts.Tier != "" && a.From != "" && model.TierRank(opts.Tier) < model.TierRank(a.From) {
		return false
	}
	return len(opts.Bundles) == 0 || len(a.Bundles) == 0 || sharesBundle(a.Bundles, opts.Bundles)
}

// sharesBundle reports whether the applying bundles meet the selected ones;
// foundation always applies.
// TRLC-LINKS: REQ-EMG-269
func sharesBundle(want, have []string) bool {
	for _, b := range want {
		if b == model.BundleFoundation || contains(have, b) {
			return true
		}
	}
	return false
}

// contains reports whether list holds value.
// TRLC-LINKS: REQ-EMG-269
func contains(list []string, value string) bool {
	for _, v := range list {
		if v == value {
			return true
		}
	}
	return false
}
