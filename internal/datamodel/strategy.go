// ENGMODEL-OWNER-UNIT: FU-ASCIIDOC-GENERATOR
package datamodel

// The strategy family (ADR-EMG-293): the record kinds of the seven optional
// strategy documents (needs, intelligence, strategy, measures, roadmap,
// capacity, traceLinks), the details they hold and their reference fields.
// Every record kind embeds #RecordCore, whose common reference fields are
// added to each kind here: the pictures leave them out (strategyCommon) and
// the full diagram draws them.

// The node keys of the strategy record kinds.
const (
	kSTK    = "needs:stakeholders[]"
	kSN     = "needs:needs[]"
	kGAP    = "needs:gaps[]"
	kSRC    = "intelligence:sources[]"
	kEVD    = "intelligence:evidence[]"
	kSIG    = "intelligence:signals[]"
	kTRD    = "intelligence:trends[]"
	kSCN    = "intelligence:scenarios[]"
	kVIS    = "strategy:visions[]"
	kMSN    = "strategy:missions[]"
	kDIAG   = "strategy:diagnoses[]"
	kGPOL   = "strategy:policies[]"
	kCH     = "strategy:policies[].choices[]"
	kOPT    = "strategy:options[]"
	kASMT   = "strategy:assessments[]"
	kSTRAT  = "strategy:strategies[]"
	kGOAL   = "strategy:goals[]"
	kSOBJ   = "strategy:objectives[]"
	kKR     = "strategy:keyResults[]"
	kCINC   = "strategy:increments[]"
	kCPH    = "strategy:phases[]"
	kMEAS   = "measures:measures[]"
	kBUCKET = "roadmap:buckets[]"
	kINI    = "roadmap:initiatives[]"
	kBET    = "roadmap:bets[]"
	kIND    = "roadmap:bets[].indicators[]"
	kMS     = "roadmap:milestones[]"
	kWP     = "roadmap:workPackages[]"
	kDEMAND = "roadmap:workPackages[].demand"
	kHO     = "roadmap:handoffs[]"
	kTEAM   = "capacity:teams[]"
	kSKILL  = "capacity:skills[]"
	kPI     = "capacity:intervals[]"
	kCAPP   = "capacity:plans[]"
	kTLNK   = "traceLinks:traceLinks[]"
)

// strategyFamily is the family of the strategy documents and its pictures.
var strategyFamily = Family{ID: "strategy", Title: "Strategy", Pictures: []Picture{
	{ID: "needs", Title: "Stakeholders, needs and intelligence", Skip: strategyCommon,
		Also: []string{kSN + ".source", kEVD + ".source", kSIG + ".source", kDIAG + ".motivatedBy"}},
	{ID: "kernel", Title: "Vision, mission and strategy kernel", Skip: strategyCommon},
	{ID: "goals", Title: "Goals, key results and measures", Skip: strategyCommon},
	{ID: "roadmap", Title: "Roadmap and trace links", Skip: strategyCommon,
		Also: []string{kINI + ".horizon", kBET + ".horizon"}},
	{ID: "capacity", Title: "Teams, skills and capacity", Skip: strategyCommon}}}

// strategyCommon are the reference fields of #RecordCore that every
// strategy record has; the pictures of the family do not draw them.
var strategyCommon = []string{"evidencedBy", "source", "provenance.sources", "scope.subject", "horizon"}

// strategyRecord is one record kind of the strategy documents: its key, the
// picture it is drawn in and its label. Core says whether it embeds
// #RecordCore (a strategic choice and a bucket do not).
type strategyRecord struct {
	Key, Picture, Label string
	Core                bool
}

// strategyRecords lists the strategy record kinds in drawing order.
var strategyRecords = []strategyRecord{
	{kSTK, "needs", "Stakeholder", true},
	{kSN, "needs", "Stakeholder need", true},
	{kGAP, "needs", "Capability gap", true},
	{kSRC, "needs", "Source", true},
	{kEVD, "needs", "Evidence item", true},
	{kSIG, "needs", "Signal", true},
	{kTRD, "needs", "Trend", true},
	{kSCN, "needs", "Scenario", true},
	{kVIS, "kernel", "Vision", true},
	{kMSN, "kernel", "Mission", true},
	{kDIAG, "kernel", "Diagnosis", true},
	{kGPOL, "kernel", "Guiding policy", true},
	{kCH, "kernel", "Strategic choice", false},
	{kOPT, "kernel", "Option", true},
	{kASMT, "kernel", "Assessment", true},
	{kSTRAT, "kernel", "Strategy", true},
	{kGOAL, "goals", "Goal", true},
	{kSOBJ, "goals", "Objective", true},
	{kKR, "goals", "Key result", true},
	{kCINC, "goals", "Capability increment", true},
	{kCPH, "goals", "Capability phase", true},
	{kMEAS, "goals", "Measure", true},
	{kBUCKET, "roadmap", "Horizon bucket", false},
	{kINI, "roadmap", "Initiative", true},
	{kBET, "roadmap", "Bet", true},
	{kIND, "roadmap", "Leading indicator", false},
	{kMS, "roadmap", "Milestone", true},
	{kWP, "roadmap", "Work package", true},
	{kDEMAND, "roadmap", "Work package demand", false},
	{kHO, "roadmap", "Hand-off", true},
	{kTLNK, "roadmap", "Trace link", false},
	{kTEAM, "capacity", "Team", true},
	{kSKILL, "capacity", "Skill", true},
	{kPI, "capacity", "Planning interval", true},
	{kCAPP, "capacity", "Capacity plan", true},
}

// strategyDetails are the parts of a strategy record drawn as its fields,
// besides the #RecordCore blocks every record has.
var strategyDetails = []string{
	kSN + ".measuredBy[]", kSIG + ".dismissed", kSIG + ".origin", kTRD + ".radar",
	kMSN + ".pillars[]", kOPT + ".argument", kOPT + ".evaluation", kSTRAT + ".rapid",
	kGOAL + ".drives[]", kGOAL + ".measuredBy[]", kSOBJ + ".drives[]", kSOBJ + ".targets[]",
	kKR + ".baseline", kKR + ".target", kINI + ".advances[]", kINI + ".stacey", kBET + ".score",
	kIND + ".measuredBy", kWP + ".acceptance[]", kDEMAND + ".agent", kDEMAND + ".hours[]",
	kHO + ".acceptance[]", kTLNK + ".infoClass", kTLNK + ".provenance", kTLNK + ".pinned",
}

// strategyKinds classifies every shape of the strategy documents: a node
// per record kind, the #RecordCore blocks and the other parts as details.
// TRLC-LINKS: REQ-EMG-292, REQ-EMG-293
func strategyKinds() map[string]kindSpec {
	out := map[string]kindSpec{}
	for _, r := range strategyRecords {
		out[r.Key] = node(at{strategyFamily.ID, r.Picture}, r.Label, "")
	}
	out[kTLNK] = withEnum(out[kTLNK], "type")
	for _, path := range append(coreDetails(strategyRecords), strategyDetails...) {
		out[path] = detail
	}
	return out
}

// coreDetails are the #RecordCore blocks (infoClass, provenance, scope,
// extRef and the xrefs list) of every record kind that embeds it.
// TRLC-LINKS: REQ-EMG-292, REQ-EMG-293, REQ-EMG-301
func coreDetails(records []strategyRecord) []string {
	var out []string
	for _, r := range records {
		if r.Core {
			out = append(out, r.Key+".infoClass", r.Key+".provenance", r.Key+".scope", r.Key+".extRef", r.Key+".xrefs[]")
		}
	}
	return out
}

// strategyRefs lists the reference fields of the strategy documents: the
// common fields of every record, then the fields of each kind, with the
// kinds the validator lets each name (internal/model/strategy.go).
// TRLC-LINKS: REQ-EMG-292, REQ-EMG-294
func strategyRefs() []refSpec {
	var out []refSpec
	for _, r := range strategyRecords {
		out = append(out, strategyCoreRefs(r)...)
		if r.Core {
			out = append(out, ownerRef(r.Key+".owner"))
		}
	}
	return append(out, strategyKindRefs...)
}

// strategyCoreRefs are the common reference fields of one record kind: the
// source of a record (an ID or a text) and, for a #RecordCore record, its
// evidence, provenance, scope and horizon.
// TRLC-LINKS: REQ-EMG-292, REQ-EMG-294
func strategyCoreRefs(r strategyRecord) []refSpec {
	if r.Key == kCH {
		return []refSpec{ref(kCH+".source", Checked, kSRC)}
	}
	if !r.Core {
		return nil
	}
	return []refSpec{
		ref(r.Key+".source", Checked, kSRC),
		ref(r.Key+".evidencedBy", Checked, kEVD),
		noProbe(ref(r.Key+".provenance.sources", Checked, kEVD, kSRC), noProvenance),
		ref(r.Key+".scope.subject", Checked, kCAP, AnyElement),
		ref(r.Key+".horizon", Checked, kBUCKET),
	}
}

// noProvenance is why provenance.sources is not probed.
const noProvenance = "no fixture record has a provenance block, and a new one needs createdBy; the field is resolved like evidencedBy (strategy.reference_unknown, internal/validate/strategy_test.go)"

// strategyKindRefs are the reference fields of the strategy kinds.
var strategyKindRefs = []refSpec{
	// Needs and intelligence.
	ref(kSTK+".actor", Checked, kACT),
	ref(kSN+".heldBy", Checked, kSTK),
	ref(kSN+".contributesTo", Checked, kVIS, kMSN, kGOAL, kSOBJ),
	ref(kSN+".refines", Checked, kSN),
	ref(kSN+".mergedInto", Checked, kSN),
	ref(kSN+".measuredBy[].measure", Checked, kMEAS),
	ref(kGAP+".capability", Checked, kCAP),
	ref(kGAP+".needs", Checked, kSN),
	ref(kTRD+".signals", Checked, kSIG),
	ref(kSCN+".robust", Checked, kBET, kINI),

	// Vision, mission and the strategy kernel.
	ref(kMSN+".serves", Checked, kVIS),
	ref(kMSN+".pillars[].choice", Checked, kCH),
	ref(kDIAG+".motivatedBy", Checked, kSN, kGAP, kTRD, kEVD, kSIG, kSCN, kDIAG, kOBL),
	ref(kGPOL+".addresses", Checked, kDIAG),
	ref(kGPOL+".serves", Checked, kMSN, kVIS),
	ref(kASMT+".about", Checked, kOPT, kCAP, AnyElement),
	ref(kSTRAT+".serves", Checked, kSTRAT, kMSN, kVIS, kGOAL),
	ref(kOPT+".about", Checked, AnyElement),
	ref(kSTRAT+".diagnosis", Checked, kDIAG),
	ref(kSTRAT+".policy", Checked, kGPOL),
	ref(kSTRAT+".choices", Checked, kCH, kOPT),
	ref(kSTRAT+".actions", Checked, kINI),
	ref(kSTRAT+".decision", Checked, kDEC),

	// Goals, key results and the capability phasing.
	ref(kGOAL+".drives[].to", Checked, kVIS, kMSN, kGOAL, kSOBJ),
	ref(kGOAL+".refines", Checked, kGOAL),
	ref(kGOAL+".motivatedBy", Checked, kSN, kGAP, kTRD, kEVD, kSIG, kSCN, kDIAG, kOBL),
	ref(kGOAL+".dependsOn", Checked, kCAP, kBCAP),
	ref(kGOAL+".realizedBy", Checked, kPOL),
	ref(kGOAL+".measuredBy[].measure", Checked, kMEAS),
	ref(kSOBJ+".drives[].to", Checked, kVIS, kMSN, kGOAL, kSOBJ),
	ref(kSOBJ+".motivatedBy", Checked, kSN, kGAP, kTRD, kEVD, kSIG, kSCN, kDIAG, kOBL),
	ref(kSOBJ+".targets[].capability", Checked, kCAP, kBCAP),
	ref(kKR+".of", Checked, kGOAL, kSOBJ, kBET),
	ref(kKR+".target.measure", Checked, kMEAS),
	ref(kKR+".baseline.evidence", Checked, kEVD),
	ref(kCINC+".capability", Checked, kCAP),
	ref(kCINC+".phase", Checked, kCPH),
	ref(kCINC+".gap", Checked, kGAP),

	// Roadmap.
	ref(kINI+".advances[].ref", Checked, kSOBJ, kGOAL),
	ref(kINI+".enables", Checked, kCH, kOPT),
	ref(kBET+".partOf", Checked, kINI),
	ref(kBET+".goal", Checked, kGOAL, kSOBJ),
	ref(kBET+".dependsOn", Checked, kBET),
	ref(kBET+".enables", Checked, kCH, kOPT),
	ref(kIND+".measuredBy.measure", Checked, kMEAS),
	ref(kWP+".partOf", Checked, kBET),
	ref(kWP+".milestone", Checked, kMS),
	ref(kDEMAND+".hours[].skill", Checked, kSKILL),
	ref(kWP+".acceptance[].refs", Checked, AnyElement),
	ref(kHO+".workPackage", Checked, kWP),
	ref(kHO+".trace", Checked, kCAP, AnyElement),
	ref(kHO+".team", Checked, kTEAM),
	ref(kHO+".acceptance[].refs", Checked, AnyElement),

	// Capacity.
	ref(kTEAM+".parent", Checked, kTEAM, kORG),
	ref(kCAPP+".unit", Checked, kTEAM),
	ref(kCAPP+".interval", Checked, kPI),
	noProbe(ref(kCAPP+".hours", Checked, kSKILL), "the keys of the hours map are the SKILL- references, so a probe value cannot be written as one; validate reports an unknown key as strategy.reference_unknown (internal/validate/strategy_test.go)"),

	// Trace links.
	ref(kTLNK+".from", Checked, kINI, kBET, kSN, kPROC, kAPP, AnyElement),
	ref(kTLNK+".to", Checked, kCAP, kBCAP, kGR, kOBL, AnyElement),
	ref(kTLNK+".reviewedBy", Checked, kACT, kSTK),
}

// strategyNotReferences are the fields of the strategy records that may hold
// an ID but that no rule resolves.
// TRLC-LINKS: REQ-EMG-292, REQ-EMG-293
func strategyNotReferences() map[string]string {
	return map[string]string{}
}
