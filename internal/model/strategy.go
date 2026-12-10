// ENGMODEL-OWNER-UNIT: FU-MODEL-LOADER
package model

// The strategy documents (ADR-EMG-293) as one index: every record with its
// kind, document and YAML path, and every reference a record makes, with the
// kinds the reference may name. internal/validate resolves the references,
// the entity index and the MCP tools read the records.

import (
	"sort"
	"strings"
)

// ModuleKindStrategy is module.kind of a module that holds the strategy of an
// organisation, a business area or a programme: it requires the catalog,
// decisions and strategy documents only and composes over the system models
// it links to (ADR-EMG-293).
const ModuleKindStrategy = "strategy"

// PrefixRule is one entry of the prefix registry: the ID prefix, the record
// kind and the documents a record with that prefix may be defined in. A
// reserved prefix belongs to a record kind no document holds yet; an ID with
// it is rejected in every document.
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-MODEL-AUTHORING-CONTRACT
type PrefixRule struct {
	Prefix    string   `json:"prefix"`
	Kind      string   `json:"kind"`
	Documents []string `json:"documents,omitempty"`
	Reserved  bool     `json:"reserved,omitempty"`
}

// prefixRule is a registry entry of a record kind of one document.
// TRLC-LINKS: REQ-EMG-296
func prefixRule(prefix, kind, document string) PrefixRule {
	return PrefixRule{Prefix: prefix, Kind: kind, Documents: []string{document}}
}

// reservedPrefix is a registry entry of a planned record kind.
// TRLC-LINKS: REQ-EMG-296
func reservedPrefix(prefix, kind string) PrefixRule {
	return PrefixRule{Prefix: prefix, Kind: kind, Reserved: true}
}

// strategyPrefixes is the prefix registry of the record documents: the
// strategy documents and, appended, the enterprise and governance documents
// (enterprisePrefixes, ADR-EMG-294). The prefixes the engine already uses
// elsewhere are not taken: PH- (process phase), ROLE- (process role), ASM-
// (threat assumptions by convention), and LNK- is shared with the
// requirement links that trace links generalise.
var strategyPrefixes = append([]PrefixRule{
	prefixRule("STK-", "stakeholder", "needs"), prefixRule("SN-", "need", "needs"), prefixRule("GAP-", "gap", "needs"),
	prefixRule("SRC-", "source", "intelligence"), prefixRule("EVD-", "evidence", "intelligence"),
	prefixRule("SIG-", "signal", "intelligence"), prefixRule("TRD-", "trend", "intelligence"),
	prefixRule("SCN-", "scenario", "intelligence"),
	prefixRule("VIS-", "vision", "strategy"), prefixRule("MSN-", "mission", "strategy"),
	prefixRule("DIAG-", "diagnosis", "strategy"), prefixRule("GPOL-", "guiding_policy", "strategy"),
	prefixRule("CH-", "strategic_choice", "strategy"), prefixRule("OPT-", "option", "strategy"),
	prefixRule("ASMT-", "assessment", "strategy"), prefixRule("STRAT-", "strategy", "strategy"),
	prefixRule("GOAL-", "goal", "strategy"), prefixRule("OBJ-", "objective", "strategy"),
	prefixRule("KR-", "key_result", "strategy"), prefixRule("CINC-", "capability_increment", "strategy"),
	prefixRule("CPH-", "capability_phase", "strategy"),
	prefixRule("MEAS-", "measure", "measures"),
	prefixRule("INI-", "initiative", "roadmap"), prefixRule("BET-", "bet", "roadmap"),
	prefixRule("MS-", "milestone", "roadmap"), prefixRule("WP-", "work_package", "roadmap"),
	prefixRule("HO-", "handoff", "roadmap"),
	prefixRule("TEAM-", "team", "capacity"), prefixRule("SKILL-", "skill", "capacity"),
	prefixRule("PI-", "planning_interval", "capacity"), prefixRule("CAPP-", "capacity_plan", "capacity"),
	{Prefix: "LNK-", Kind: "trace_link", Documents: []string{"traceLinks", "reqLinks"}},
	reservedPrefix("NSET-", "needs set"), reservedPrefix("MIS-", "mission scenario"),
	reservedPrefix("CRD-", "customer requirement document"), reservedPrefix("CMP-", "competitor"),
	reservedPrefix("CMO-", "competitor offering"), reservedPrefix("TEC-", "technology"),
	reservedPrefix("OPP-", "opportunity"), reservedPrefix("THEME-", "theme"),
	reservedPrefix("INT-", "intake batch"), reservedPrefix("WS-", "workshop session"),
}, enterprisePrefixes...)

// StrategyPrefixes returns the prefix registry, sorted by prefix.
// TRLC-LINKS: REQ-EMG-296
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-MODEL-AUTHORING-CONTRACT
func StrategyPrefixes() []PrefixRule {
	out := append([]PrefixRule(nil), strategyPrefixes...)
	sort.Slice(out, func(i, j int) bool { return out[i].Prefix < out[j].Prefix })
	return out
}

// PrefixRuleOf returns the registry entry whose prefix the ID starts with.
// No two prefixes of the registry are prefixes of each other's IDs: the
// registry prefixes all end in "-".
// TRLC-LINKS: REQ-EMG-296
// ENGMODEL-LINKS: FU-MODEL-LOADER
func PrefixRuleOf(id string) (PrefixRule, bool) {
	for _, rule := range strategyPrefixes {
		if strings.HasPrefix(id, rule.Prefix) {
			return rule, true
		}
	}
	return PrefixRule{}, false
}

// AllowedIn reports whether the rule lets a record of document define an ID
// with its prefix.
// TRLC-LINKS: REQ-EMG-296
func (r PrefixRule) AllowedIn(document string) bool {
	return !r.Reserved && containsString(r.Documents, document)
}

// Reference targets that are no prefix: a horizon bucket of the roadmap and a
// decision of the decisions document.
const (
	WantBucket   = "@bucket"
	WantDecision = "@decision"
)

// StrategyRecord is one record of the record documents. ExtRef is the
// record's identity in its source system as system:kind:ref (ADR-EMG-294),
// which graph.search matches.
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type StrategyRecord struct {
	ID        string `json:"id"`
	Kind      string `json:"kind"`
	Document  string `json:"document"`
	Path      string `json:"path"`
	Title     string `json:"title"`
	Statement string `json:"statement,omitempty"`
	Parent    string `json:"parent,omitempty"`
	ExtRef    string `json:"extRef,omitempty"`
	Value     any    `json:"-"`
}

// StrategyRef is one reference a strategy record makes: the record, the YAML
// path and field of the reference, the ID it names and the prefixes (or
// WantBucket, WantDecision) it may name; no Want accepts any entity.
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type StrategyRef struct {
	From   string   `json:"from"`
	Path   string   `json:"path"`
	Field  string   `json:"field"`
	Target string   `json:"target"`
	Want   []string `json:"want,omitempty"`
}

// StrategyIndex is every record and reference of the strategy documents of a
// bundle, in document order; Duplicates are the paths of records whose ID an
// earlier record already defined.
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type StrategyIndex struct {
	Records    []StrategyRecord
	Refs       []StrategyRef
	Duplicates []StrategyRecord
	byID       map[string]int
}

// Record returns the record with the ID.
// TRLC-LINKS: REQ-EMG-294
func (x StrategyIndex) Record(id string) (StrategyRecord, bool) {
	i, ok := x.byID[strings.TrimSpace(id)]
	if !ok {
		return StrategyRecord{}, false
	}
	return x.Records[i], true
}

// HasStrategyDocuments reports whether the bundle names a strategy document;
// HasRecordDocuments also counts the enterprise and governance documents.
// TRLC-LINKS: REQ-EMG-293
// ENGMODEL-LINKS: FU-MODEL-LOADER
func HasStrategyDocuments(b Bundle) bool {
	for _, kind := range StrategyDocumentKinds {
		if b.Sources.Has(kind) {
			return true
		}
	}
	return false
}

// strategyCollector builds a StrategyIndex.
type strategyCollector struct {
	x        *StrategyIndex
	document string
}

// NewStrategyIndex indexes the record documents of the bundle: the strategy
// documents, the enterprise and governance documents and the fields of other
// documents that name their records (ADR-EMG-294).
// TRLC-LINKS: REQ-EMG-293, REQ-EMG-294, REQ-EMG-301
// ENGMODEL-LINKS: FU-MODEL-LOADER
func NewStrategyIndex(b Bundle) StrategyIndex {
	x := &StrategyIndex{byID: map[string]int{}}
	for _, collect := range []func(*strategyCollector, Bundle){
		collectNeeds, collectIntelligence, collectStrategyVision, collectStrategyKernel, collectStrategyGoals,
		collectStrategyResults, collectMeasures, collectRoadmapActions, collectRoadmapPlan, collectCapacity, collectTraceLinks,
		collectEnterprise, collectGovernance, collectRecordFields,
	} {
		collect(&strategyCollector{x: x}, b)
	}
	return *x
}

// add records one record; a second record with the same ID is a duplicate.
// TRLC-LINKS: REQ-EMG-293
func (c *strategyCollector) add(r StrategyRecord) site {
	r.ID = strings.TrimSpace(r.ID)
	r.Document = c.document
	if r.Title == "" {
		r.Title = r.ID
	}
	if _, seen := c.x.byID[r.ID]; seen {
		c.x.Duplicates = append(c.x.Duplicates, r)
	} else {
		c.x.byID[r.ID] = len(c.x.Records)
		c.x.Records = append(c.x.Records, r)
	}
	return site{c: c, from: r.ID, path: r.Path}
}

// site is where a record writes its references: the collector, the record
// ID and the YAML path of the record or of a block inside it.
type site struct {
	c    *strategyCollector
	from string
	path string
}

// at is the site of a block of the record.
// TRLC-LINKS: REQ-EMG-294
func (s site) at(path string) site {
	return site{c: s.c, from: s.from, path: s.path + path}
}

// item is the site of item i of a list of the record.
// TRLC-LINKS: REQ-EMG-294
func (s site) item(list string, i int) site {
	return s.at(indexPath("."+list, i))
}

// ref records one reference; an empty target is none.
// TRLC-LINKS: REQ-EMG-294
func (s site) ref(field, target string, want ...string) {
	if target = strings.TrimSpace(target); target != "" {
		s.c.x.Refs = append(s.c.x.Refs, StrategyRef{From: s.from, Path: s.path + "." + field, Field: field, Target: target, Want: want})
	}
}

// refs records a list of references.
// TRLC-LINKS: REQ-EMG-294
func (s site) refs(field string, targets []string, want ...string) {
	for i, target := range targets {
		if target = strings.TrimSpace(target); target != "" {
			s.c.x.Refs = append(s.c.x.Refs, StrategyRef{From: s.from, Path: indexPath(s.path+"."+field, i), Field: field, Target: target, Want: want})
		}
	}
}

// targets records the measures of a list of #Target.
// TRLC-LINKS: REQ-EMG-294
func (s site) targets(field string, targets []Target) {
	for i, t := range targets {
		s.item(field, i).ref("measure", t.Measure, "MEAS-")
	}
}

// source records a source that is an ID (a SRC- record); a source written
// as text is no reference.
// TRLC-LINKS: REQ-EMG-294
func (s site) source(source string) {
	if source = strings.TrimSpace(source); idLike(source) {
		s.ref("source", source, "SRC-")
	}
}

// recordList is a list of records of one kind in the current document.
type recordList struct {
	c    *strategyCollector
	list string
	kind string
}

// list is the list of records of a kind under the key list.
// TRLC-LINKS: REQ-EMG-293
func (c *strategyCollector) list(list, kind string) recordList {
	return recordList{c: c, list: list, kind: kind}
}

// record records item i of the list with its common references (an owner
// written as an ID is a reference, #OwnerRef) and returns its site.
// TRLC-LINKS: REQ-EMG-293, REQ-EMG-294, REQ-EMG-307, REQ-EMG-310
func (l recordList) record(i int, core RecordCore, value any) site {
	s := l.c.add(StrategyRecord{ID: core.ID, Kind: l.kind, Path: indexPath(l.list, i), Title: core.Title, Statement: core.Statement, ExtRef: core.ExtRef.Key(), Value: value})
	s.refs("evidencedBy", core.EvidencedBy, "EVD-")
	s.owner(core.Owner)
	s.source(core.Source)
	if core.Provenance != nil {
		s.at(".provenance").refs("sources", core.Provenance.Sources, "EVD-", "SRC-")
	}
	if core.Scope != nil {
		s.at(".scope").ref("subject", core.Scope.Subject)
	}
	s.ref("horizon", core.Horizon, WantBucket)
	return s
}

// idLike reports whether s is one stable ID, local or qualified.
// TRLC-LINKS: REQ-EMG-294
func idLike(s string) bool {
	_, id, err := ParseQualifiedReference(s)
	if !strings.Contains(s, "::") {
		id, err = s, nil
	}
	return err == nil && strings.Contains(id, "-") && idToken.FindString(id) == id
}

// Want sets of the references.
var (
	wantCapability = []string{"CAP-"}
	wantLadder     = []string{"VIS-", "MSN-", "GOAL-", "OBJ-"}
	wantMotivation = []string{"SN-", "GAP-", "TRD-", "EVD-", "SIG-", "SCN-", "DIAG-", "OBL-"}
	wantChoice     = []string{"CH-", "OPT-"}
)

// TRLC-LINKS: REQ-EMG-293, REQ-EMG-294
func collectNeeds(c *strategyCollector, b Bundle) {
	c.document = "needs"
	for i, s := range b.Needs.Stakeholders {
		c.list("stakeholders", "stakeholder").record(i, s.RecordCore, s).ref("actor", s.Actor, "ACT-")
	}
	for i, n := range b.Needs.Needs {
		s := c.list("needs", "need").record(i, n.RecordCore, n)
		s.ref("heldBy", n.HeldBy, "STK-")
		s.refs("contributesTo", n.ContributesTo, wantLadder...)
		s.refs("refines", n.Refines, "SN-")
		s.ref("mergedInto", n.MergedInto, "SN-")
		s.targets("measuredBy", n.MeasuredBy)
	}
	for i, g := range b.Needs.Gaps {
		s := c.list("gaps", "gap").record(i, g.RecordCore, g)
		s.ref("capability", g.Capability, wantCapability...)
		s.refs("needs", g.Needs, "SN-")
	}
}

// TRLC-LINKS: REQ-EMG-293, REQ-EMG-294
func collectIntelligence(c *strategyCollector, b Bundle) {
	c.document = "intelligence"
	d := b.Intelligence
	for i, s := range d.Sources {
		c.list("sources", "source").record(i, s.RecordCore, s)
	}
	for i, e := range d.Evidence {
		c.list("evidence", "evidence").record(i, e.RecordCore, e)
	}
	for i, s := range d.Signals {
		c.list("signals", "signal").record(i, s.RecordCore, s)
	}
	for i, t := range d.Trends {
		c.list("trends", "trend").record(i, t.RecordCore, t).refs("signals", t.Signals, "SIG-")
	}
	for i, s := range d.Scenarios {
		c.list("scenarios", "scenario").record(i, s.RecordCore, s).refs("robust", s.Robust, "BET-", "INI-")
	}
}

// collectStrategyVision indexes the visions and the missions.
// TRLC-LINKS: REQ-EMG-293, REQ-EMG-294
func collectStrategyVision(c *strategyCollector, b Bundle) {
	c.document = "strategy"
	for i, v := range b.Strategy.Visions {
		c.list("visions", "vision").record(i, v.RecordCore, v)
	}
	for i, m := range b.Strategy.Missions {
		s := c.list("missions", "mission").record(i, m.RecordCore, m)
		s.ref("serves", m.Serves, "VIS-")
		for j, p := range m.Pillars {
			s.item("pillars", j).ref("choice", p.Choice, "CH-")
		}
	}
}

// collectStrategyKernel indexes the kernel: diagnoses, guiding policies with
// their choices, options, assessments and strategies.
// TRLC-LINKS: REQ-EMG-293, REQ-EMG-294, REQ-EMG-310
func collectStrategyKernel(c *strategyCollector, b Bundle) {
	c.document = "strategy"
	d := b.Strategy
	for i, g := range d.Diagnoses {
		c.list("diagnoses", "diagnosis").record(i, g.RecordCore, g).refs("motivatedBy", g.MotivatedBy, wantMotivation...)
	}
	for i, p := range d.Policies {
		c.policy(i, p)
	}
	for i, o := range d.Options {
		c.list("options", "option").record(i, o.RecordCore, o).refs("about", o.About)
	}
	for i, a := range d.Assessments {
		c.list("assessments", "assessment").record(i, a.RecordCore, a).refs("about", a.About)
	}
	for i, s := range d.Strategies {
		c.kernel(i, s)
	}
}

// policy indexes a guiding policy and its strategic choices.
// TRLC-LINKS: REQ-EMG-293, REQ-EMG-294
func (c *strategyCollector) policy(i int, p GuidingPolicy) {
	s := c.list("policies", "guiding_policy").record(i, p.RecordCore, p)
	s.refs("addresses", p.Addresses, "DIAG-")
	s.ref("serves", p.Serves, "MSN-", "VIS-")
	for j, ch := range p.Choices {
		c.add(StrategyRecord{ID: ch.ID, Kind: "strategic_choice", Path: indexPath(s.path+".choices", j), Title: ch.Title, Statement: ch.Statement, Parent: p.ID, Value: ch}).source(ch.Source)
	}
}

// kernel indexes a strategy and its kernel references.
// TRLC-LINKS: REQ-EMG-293, REQ-EMG-294, REQ-EMG-310
func (c *strategyCollector) kernel(i int, k StrategyKernel) {
	s := c.list("strategies", "strategy").record(i, k.RecordCore, k)
	s.refs("serves", k.Serves, "STRAT-", "MSN-", "VIS-", "GOAL-")
	s.ref("diagnosis", k.Diagnosis, "DIAG-")
	s.ref("policy", k.Policy, "GPOL-")
	s.refs("choices", k.Choices, wantChoice...)
	s.refs("actions", k.Actions, "INI-")
	s.ref("decision", k.Decision, WantDecision)
}

// collectStrategyGoals indexes the goals and objectives.
// TRLC-LINKS: REQ-EMG-293, REQ-EMG-294, REQ-EMG-310
func collectStrategyGoals(c *strategyCollector, b Bundle) {
	c.document = "strategy"
	for i, g := range b.Strategy.Goals {
		s := c.list("goals", "goal").record(i, g.RecordCore, g)
		s.drives(g.Drives)
		s.refs("refines", g.Refines, "GOAL-")
		s.refs("motivatedBy", g.MotivatedBy, wantMotivation...)
		s.targets("measuredBy", g.MeasuredBy)
		s.refs("dependsOn", g.DependsOn, "CAP-", "BCAP-")
		s.refs("realizedBy", g.RealizedBy, "POL-")
	}
	for i, o := range b.Strategy.Objectives {
		s := c.list("objectives", "objective").record(i, o.RecordCore, o)
		s.drives(o.Drives)
		s.refs("motivatedBy", o.MotivatedBy, wantMotivation...)
		for j, t := range o.Targets {
			s.item("targets", j).ref("capability", t.Capability, "CAP-", "BCAP-")
		}
	}
}

// collectStrategyResults indexes the key results and the capability
// phasing.
// TRLC-LINKS: REQ-EMG-293, REQ-EMG-294
func collectStrategyResults(c *strategyCollector, b Bundle) {
	c.document = "strategy"
	d := b.Strategy
	for i, k := range d.KeyResults {
		c.keyResult(i, k)
	}
	for i, n := range d.Increments {
		s := c.list("increments", "capability_increment").record(i, n.RecordCore, n)
		s.ref("capability", n.Capability, wantCapability...)
		s.ref("phase", n.Phase, "CPH-")
		s.ref("gap", n.Gap, "GAP-")
	}
	for i, p := range d.Phases {
		c.list("phases", "capability_phase").record(i, p.RecordCore, p)
	}
}

// drives records the parents of a goal or objective.
// TRLC-LINKS: REQ-EMG-294
func (s site) drives(drives []Drive) {
	for j, d := range drives {
		s.item("drives", j).ref("to", d.To, wantLadder...)
	}
}

// keyResult indexes a key result and its target.
// TRLC-LINKS: REQ-EMG-293, REQ-EMG-294
func (c *strategyCollector) keyResult(i int, k KeyResult) {
	s := c.list("keyResults", "key_result").record(i, k.RecordCore, k)
	s.ref("of", k.Of, "GOAL-", "OBJ-", "BET-")
	s.at(".target").ref("measure", k.Target.Measure, "MEAS-")
	if k.Baseline != nil {
		s.at(".baseline").ref("evidence", k.Baseline.Evidence, "EVD-")
	}
}

// TRLC-LINKS: REQ-EMG-293, REQ-EMG-294
func collectMeasures(c *strategyCollector, b Bundle) {
	c.document = "measures"
	for i, m := range b.Measures.Measures {
		c.list("measures", "measure").record(i, m.RecordCore, m)
	}
}

// collectRoadmapActions indexes the buckets, initiatives and bets.
// TRLC-LINKS: REQ-EMG-293, REQ-EMG-294
func collectRoadmapActions(c *strategyCollector, b Bundle) {
	c.document = "roadmap"
	d := b.Roadmap
	for i, k := range d.Buckets {
		c.add(StrategyRecord{ID: k.ID, Kind: "bucket", Path: indexPath("buckets", i), Title: k.Title, Value: k})
	}
	for i, n := range d.Initiatives {
		s := c.list("initiatives", "initiative").record(i, n.RecordCore, n)
		for j, a := range n.Advances {
			s.item("advances", j).ref("ref", a.Ref, "OBJ-", "GOAL-")
		}
		s.refs("enables", n.Enables, wantChoice...)
	}
	for i, t := range d.Bets {
		c.bet(i, t)
	}
}

// bet indexes a bet, its parents, dependencies and indicators.
// TRLC-LINKS: REQ-EMG-293, REQ-EMG-294
func (c *strategyCollector) bet(i int, t Bet) {
	s := c.list("bets", "bet").record(i, t.RecordCore, t)
	s.ref("partOf", t.PartOf, "INI-")
	s.ref("goal", t.Goal, "GOAL-", "OBJ-")
	s.refs("dependsOn", t.DependsOn, "BET-")
	s.refs("enables", t.Enables, wantChoice...)
	for j, ind := range t.Indicators {
		s.item("indicators", j).at(".measuredBy").ref("measure", ind.MeasuredBy.Measure, "MEAS-")
	}
}

// collectRoadmapPlan indexes the milestones, work packages and hand-offs.
// TRLC-LINKS: REQ-EMG-293, REQ-EMG-294
func collectRoadmapPlan(c *strategyCollector, b Bundle) {
	c.document = "roadmap"
	d := b.Roadmap
	for i, m := range d.Milestones {
		c.list("milestones", "milestone").record(i, m.RecordCore, m)
	}
	for i, w := range d.WorkPackages {
		c.workPackage(i, w)
	}
	for i, h := range d.Handoffs {
		s := c.list("handoffs", "handoff").record(i, h.RecordCore, h)
		s.ref("workPackage", h.WorkPackage, "WP-")
		s.refs("trace", h.Trace)
		s.ref("team", h.Team, "TEAM-")
		s.acceptance(h.Acceptance)
	}
}

// workPackage indexes a work package, its demand and acceptance.
// TRLC-LINKS: REQ-EMG-293, REQ-EMG-294
func (c *strategyCollector) workPackage(i int, w WorkPackage) {
	s := c.list("workPackages", "work_package").record(i, w.RecordCore, w)
	s.ref("partOf", w.PartOf, "BET-")
	s.ref("milestone", w.Milestone, "MS-")
	if w.Demand != nil {
		for j, h := range w.Demand.Hours {
			s.at(".demand").item("hours", j).ref("skill", h.Skill, "SKILL-")
		}
	}
	s.acceptance(w.Acceptance)
}

// acceptance records the references of acceptance criteria.
// TRLC-LINKS: REQ-EMG-294
func (s site) acceptance(criteria []AcceptanceCriterion) {
	for j, a := range criteria {
		s.item("acceptance", j).refs("refs", a.Refs)
	}
}

// TRLC-LINKS: REQ-EMG-293, REQ-EMG-294
func collectCapacity(c *strategyCollector, b Bundle) {
	c.document = "capacity"
	d := b.Capacity
	for i, t := range d.Teams {
		c.list("teams", "team").record(i, t.RecordCore, t).ref("parent", t.Parent, "TEAM-", "ORG-")
	}
	for i, s := range d.Skills {
		c.list("skills", "skill").record(i, s.RecordCore, s)
	}
	for i, p := range d.Intervals {
		c.list("intervals", "planning_interval").record(i, p.RecordCore, p)
	}
	for i, p := range d.Plans {
		s := c.list("plans", "capacity_plan").record(i, p.RecordCore, p)
		s.ref("unit", p.Unit, "TEAM-")
		s.ref("interval", p.Interval, "PI-")
		for _, skill := range sortedKeys(p.Hours) {
			s.at(".hours").ref(skill, skill, "SKILL-")
		}
	}
}

// TRLC-LINKS: REQ-EMG-293, REQ-EMG-294
func collectTraceLinks(c *strategyCollector, b Bundle) {
	c.document = "traceLinks"
	for i, l := range b.TraceLinks.TraceLinks {
		s := c.add(StrategyRecord{ID: l.ID, Kind: "trace_link", Path: indexPath("traceLinks", i), Title: l.Title, Value: l})
		s.ref("from", l.From)
		s.ref("to", l.To)
	}
}

// StrategyDependencyAliases returns the dependency aliases the references of
// the strategy documents name (alias::ID), sorted.
// TRLC-LINKS: REQ-EMG-295
// ENGMODEL-LINKS: FU-MODEL-LOADER, FU-SYSTEM-COMPOSITION
func StrategyDependencyAliases(b Bundle) []string {
	seen := map[string]bool{}
	for _, r := range NewStrategyIndex(b).Refs {
		if alias, _, err := ParseQualifiedReference(r.Target); err == nil && strings.Contains(r.Target, "::") {
			seen[alias] = true
		}
	}
	return sortedKeys(seen)
}

// StrategyOwnedIDs returns the IDs of the records of the strategy documents,
// which the strategy publication facet may expose.
// TRLC-LINKS: REQ-EMG-295
// ENGMODEL-LINKS: FU-MODEL-LOADER, FU-SYSTEM-COMPOSITION
func StrategyOwnedIDs(b Bundle) map[string]bool {
	return RecordOwnedIDs(b, StrategyDocumentKinds...)
}
