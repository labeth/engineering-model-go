// ENGMODEL-OWNER-UNIT: FU-MODEL-LOADER
package model

// The enterprise and governance documents (ADR-EMG-294) in the record index:
// their records join the strategy records (StrategyIndex), with their
// references, the parts with a local ID (a value stream stage VS-X/STAGE, a
// policy clause POL-X/1) as records of their own, and the fields of other
// documents that name a record: a decision's authority, a standard's owner,
// a data object's domain. internal/validate resolves the references with the
// strategy reference rules and judges the owners and fits.

import "strings"

// ModuleKindLibrary is module.kind of a module that holds reference data
// other modules depend on and link to (capability maps, value streams,
// obligations, policies, roles, standards catalogs): it requires the catalog
// and decisions documents only and composes over every dependency it
// declares (ADR-EMG-294).
const ModuleKindLibrary = "library"

// enterprisePrefixes is the part of the prefix registry that the enterprise
// and governance documents own.
var enterprisePrefixes = []PrefixRule{
	prefixRule("BCM-", "capability_map", "enterprise"), prefixRule("BCAP-", "business_capability", "enterprise"),
	prefixRule("VS-", "value_stream", "enterprise"), prefixRule("DD-", "data_domain", "enterprise"),
	prefixRule("ORG-", "org_unit", "enterprise"), prefixRule("APP-", "application", "enterprise"),
	prefixRule("OBL-", "obligation", "governance"), prefixRule("PRIN-", "principle", "governance"),
	prefixRule("POL-", "policy", "governance"), prefixRule("GR-", "guardrail", "governance"),
	prefixRule("DRL-", "decision_level", "governance"),
}

// Want sets of the enterprise references: an owner (#OwnerRef), a
// business capability and a capability of either kind (a system CAP- or a
// business BCAP-).
var (
	wantOwner              = []string{"ROLE-", "ORG-", "TEAM-", "ACT-", "STK-"}
	wantBusinessCapability = []string{"BCAP-"}
	wantAnyCapability      = []string{"CAP-", "BCAP-"}
)

// OwnerPrefixes returns the prefixes an owner reference may name.
// TRLC-LINKS: REQ-EMG-302
// ENGMODEL-LINKS: FU-MODEL-LOADER
func OwnerPrefixes() []string {
	return append([]string(nil), wantOwner...)
}

// HasRecordDocuments reports whether the bundle names a record document: a
// strategy, enterprise or governance document.
// TRLC-LINKS: REQ-EMG-301
// ENGMODEL-LINKS: FU-MODEL-LOADER
func HasRecordDocuments(b Bundle) bool {
	for _, kind := range RecordDocumentKinds {
		if b.Sources.Has(kind) {
			return true
		}
	}
	return false
}

// SplitPart splits a part reference X/PART into the record X and the part;
// a reference without a part returns it and "".
// TRLC-LINKS: REQ-EMG-302
// ENGMODEL-LINKS: FU-MODEL-LOADER
func SplitPart(id string) (string, string) {
	record, part, _ := strings.Cut(strings.TrimSpace(id), "/")
	return record, part
}

// owner records the owner of an enterprise or governance record as a
// reference when it is an ID; an owner written as text is judged by
// ownership.owner_unresolved.
// TRLC-LINKS: REQ-EMG-302
func (s site) owner(owner string) {
	if owner = strings.TrimSpace(owner); idLike(owner) {
		s.ref("owner", owner, wantOwner...)
	}
}

// enterpriseRecord records item i of a list of the enterprise or governance
// documents with its common references and its owner.
// TRLC-LINKS: REQ-EMG-301, REQ-EMG-302
func (l recordList) enterpriseRecord(i int, core RecordCore, value any) site {
	return l.record(i, core, value)
}

// part records a part of a record with a local ID (a stage, a clause) as a
// record of its own, PARENT/ID.
// TRLC-LINKS: REQ-EMG-301
func (s site) part(list string, j int, p StrategyRecord) site {
	p.ID, p.Path, p.Parent = s.from+"/"+strings.TrimSpace(p.ID), indexPath(s.path+"."+list, j), s.from
	return s.c.add(p)
}

// collectEnterprise indexes the capability maps, business capabilities,
// value streams with their stages, data domains, org units and applications.
// TRLC-LINKS: REQ-EMG-301, REQ-EMG-302
func collectEnterprise(c *strategyCollector, b Bundle) {
	c.document = "enterprise"
	d := b.Enterprise
	for i, m := range d.CapabilityMaps {
		c.list("capabilityMaps", "capability_map").enterpriseRecord(i, m.RecordCore, m)
	}
	for i, k := range d.BusinessCapabilities {
		s := c.list("businessCapabilities", "business_capability").enterpriseRecord(i, k.RecordCore, k)
		s.ref("map", k.Map, "BCM-")
		s.ref("parent", k.Parent, wantBusinessCapability...)
		s.refs("collaborators", k.Collaborators, wantOwner...)
	}
	collectOrganisation(c, d)
	for i, a := range d.Applications {
		c.application(i, a)
	}
}

// collectOrganisation indexes the value streams, data domains, with the
// capabilities that create and use their data, and org units.
// TRLC-LINKS: REQ-EMG-301, REQ-EMG-302, REQ-EMG-313
func collectOrganisation(c *strategyCollector, d EnterpriseDocument) {
	for i, v := range d.ValueStreams {
		c.valueStream(i, v)
	}
	for i, dd := range d.DataDomains {
		s := c.list("dataDomains", "data_domain").enterpriseRecord(i, dd.RecordCore, dd)
		s.refs("createdBy", dd.CreatedBy, wantAnyCapability...)
		s.refs("usedBy", dd.UsedBy, wantAnyCapability...)
	}
	for i, o := range d.OrgUnits {
		c.list("orgUnits", "org_unit").enterpriseRecord(i, o.RecordCore, o).ref("parent", o.Parent, "ORG-")
	}
}

// application indexes an application, the org units that use it and the
// business capabilities it supports.
// TRLC-LINKS: REQ-EMG-301, REQ-EMG-302
func (c *strategyCollector) application(i int, a Application) {
	s := c.list("applications", "application").enterpriseRecord(i, a.RecordCore, a)
	s.refs("usedBy", a.UsedBy, "ORG-")
	for j, sup := range a.Supports {
		s.item("supports", j).ref("capability", sup.Capability, wantBusinessCapability...)
	}
}

// valueStream indexes a value stream and its stages, each a record
// VS-X/STAGE with the capabilities that enable it and the stages it refines.
// TRLC-LINKS: REQ-EMG-301, REQ-EMG-302, REQ-EMG-313
func (c *strategyCollector) valueStream(i int, v ValueStream) {
	s := c.list("valueStreams", "value_stream").enterpriseRecord(i, v.RecordCore, v)
	s.refs("specialises", v.Specialises, "VS-")
	for j, st := range v.Stages {
		stage := s.part("stages", j, StrategyRecord{ID: st.ID, Kind: "value_stage", Title: st.Title, Value: st, ExtRef: st.ExtRef.Key()})
		stage.refs("enabledBy", st.EnabledBy, wantBusinessCapability...)
		stage.refs("refines", st.Refines, "VS-")
	}
}

// collectGovernance indexes the obligations, principles, policies with
// their clauses, guardrails and decision levels.
// TRLC-LINKS: REQ-EMG-301, REQ-EMG-302
func collectGovernance(c *strategyCollector, b Bundle) {
	c.document = "governance"
	d := b.Governance
	for i, o := range d.Obligations {
		c.obligation(i, o)
	}
	for i, p := range d.Principles {
		c.list("principles", "principle").enterpriseRecord(i, p.RecordCore, p)
	}
	for i, p := range d.Policies {
		s := c.list("policies", "policy").enterpriseRecord(i, p.RecordCore, p)
		s.refs("principles", p.Principles, "PRIN-")
		for j, cl := range p.Clauses {
			s.part("clauses", j, StrategyRecord{ID: cl.ID, Kind: "policy_clause", Title: cl.Text, Value: cl})
		}
	}
	for i, g := range d.Guardrails {
		s := c.list("guardrails", "guardrail").enterpriseRecord(i, g.RecordCore, g)
		s.refs("implements", g.Implements, "POL-")
		s.refs("standards", g.Standards, "STD-")
		s.refs("enforcedBy", g.EnforcedBy)
	}
	for i, l := range d.DecisionLevels {
		c.list("decisionLevels", "decision_level").enterpriseRecord(i, l.RecordCore, l).refs("roles", l.Roles, wantOwner...)
	}
}

// obligation indexes an obligation and the places it binds.
// TRLC-LINKS: REQ-EMG-301, REQ-EMG-302
func (c *strategyCollector) obligation(i int, o Obligation) {
	s := c.list("obligations", "obligation").enterpriseRecord(i, o.RecordCore, o)
	s.ref("catalog", o.Catalog, "STD-")
	for j, bd := range o.Bindings {
		s.item("bindings", j).ref("capability", bd.Capability, wantBusinessCapability...)
		s.item("bindings", j).ref("stage", bd.Stage, "VS-")
	}
	for j, e := range o.DataEffects {
		s.item("dataEffects", j).ref("dataDomain", e.DataDomain, "DD-")
	}
	for _, list := range []struct {
		key    string
		scopes []ObligationScope
	}{{"inheritedBy", o.InheritedBy}, {"notInheritedBy", o.NotInheritedBy}} {
		for j, sc := range list.scopes {
			s.item(list.key, j).ref("valueStream", sc.ValueStream, "VS-")
			s.item(list.key, j).ref("stage", sc.Stage, "VS-")
		}
	}
}

// collectRecordFields indexes the references of the fields of other
// documents that name a record of the enterprise or governance documents: a
// decision's authority (decisions), a standard's owner, the value stages a
// flow realizes and the capabilities, guardrails and standards a step uses,
// follows and cites (process) and a data object's domain (architecture).
// Their From is the decision, standard, flow or data object, which is no
// record of the index.
// TRLC-LINKS: REQ-EMG-302, REQ-EMG-310
func collectRecordFields(c *strategyCollector, b Bundle) {
	for i, d := range b.Decisions.Decisions {
		if d.Authority != nil {
			s := site{c: c, from: strings.TrimSpace(d.ID), path: indexPath("decisions", i) + ".authority"}
			s.ref("level", d.Authority.Level, "DRL-")
			s.ref("decider", d.Authority.Decider, wantOwner...)
		}
	}
	for i, std := range b.Process.Process.Standards {
		s := site{c: c, from: strings.TrimSpace(std.ID), path: indexPath("process.standards", i)}
		s.ref("owner", std.Owner, wantOwner...)
	}
	for i, f := range b.Process.Process.Flows {
		c.flowLinks(i, f)
	}
	for i, o := range b.Architecture.AuthoredArchitecture.DataObjects {
		s := site{c: c, from: strings.TrimSpace(o.ID), path: indexPath("authoredArchitecture.dataObjects", i)}
		s.ref("domain", o.Domain, "DD-")
	}
}

// flowLinks indexes the value stages a flow realizes and the capabilities,
// guardrails and standards its steps use, follow and cite.
// TRLC-LINKS: REQ-EMG-310
func (c *strategyCollector) flowLinks(i int, f ProcessFlow) {
	s := site{c: c, from: strings.TrimSpace(f.ID), path: indexPath("process.flows", i)}
	s.refs("realizes", f.Realizes, "VS-")
	for j, st := range f.Steps {
		step := s.item("steps", j)
		step.refs("uses", st.Uses, "CAP-", "BCAP-")
		step.refs("follows", st.Follows, "GR-")
		step.refs("cites", st.Cites, "STD-")
	}
}

// RecordOwnedIDs returns the IDs of the records of the given record
// documents, or of every record document when none is given, parts
// included: what a publication facet of those documents may expose.
// TRLC-LINKS: REQ-EMG-306
// ENGMODEL-LINKS: FU-MODEL-LOADER, FU-SYSTEM-COMPOSITION
func RecordOwnedIDs(b Bundle, documents ...string) map[string]bool {
	out := map[string]bool{}
	for _, r := range NewStrategyIndex(b).Records {
		if len(documents) == 0 || containsString(documents, r.Document) {
			out[r.ID] = true
		}
	}
	return out
}

// ProcessRecordIDs returns the IDs of the process document a record may
// name: its flows, roles, tools, artifact types, standards and phases, and
// every step of a flow as FLOW/STEP.
// TRLC-LINKS: REQ-EMG-302
// ENGMODEL-LINKS: FU-MODEL-LOADER, FU-SYSTEM-COMPOSITION
func ProcessRecordIDs(b Bundle) map[string]bool {
	out := ProcessOwnedIDs(b)
	for _, f := range b.Process.Process.Flows {
		for _, st := range f.Steps {
			out[strings.TrimSpace(f.ID)+"/"+strings.TrimSpace(st.ID)] = true
		}
	}
	return out
}

// Key is the source reference as system:kind:ref, the form a person or an
// agent pastes from the source system; "" for no ExtRef.
// TRLC-LINKS: REQ-EMG-307
// ENGMODEL-LINKS: FU-MODEL-LOADER
func (e *ExtRef) Key() string {
	if e == nil {
		return ""
	}
	return strings.TrimSpace(e.System) + ":" + strings.TrimSpace(e.Kind) + ":" + strings.TrimSpace(e.Ref)
}

// RecordDocuments returns the record documents of the bundle by kind, held
// or not.
// TRLC-LINKS: REQ-EMG-301, REQ-EMG-307
// ENGMODEL-LINKS: FU-MODEL-LOADER
func RecordDocuments(b Bundle) map[string]any {
	return map[string]any{
		"needs": b.Needs, "intelligence": b.Intelligence, "strategy": b.Strategy, "measures": b.Measures,
		"roadmap": b.Roadmap, "capacity": b.Capacity, "traceLinks": b.TraceLinks,
		"enterprise": b.Enterprise, "governance": b.Governance,
	}
}
