// ENGMODEL-OWNER-UNIT: FU-ASCIIDOC-GENERATOR
package datamodel

// The enterprise family (ADR-EMG-294): the record kinds of the optional
// enterprise and governance documents, the details they hold and their
// reference fields, with the fields of other documents that name them (a
// decision's authority, a standard's owner, a data object's domain). Every
// record kind embeds #RecordCore, like a strategy record: the pictures leave
// its common reference fields and the owner out, and the full diagram draws
// them.

// The node keys of the enterprise and governance record kinds.
const (
	kBCM   = "enterprise:capabilityMaps[]"
	kBCAP  = "enterprise:businessCapabilities[]"
	kVS    = "enterprise:valueStreams[]"
	kSTAGE = "enterprise:valueStreams[].stages[]"
	kDD    = "enterprise:dataDomains[]"
	kORG   = "enterprise:orgUnits[]"
	kAPP   = "enterprise:applications[]"
	kOBL   = "governance:obligations[]"
	kPRIN  = "governance:principles[]"
	kPOL   = "governance:policies[]"
	kCLS   = "governance:policies[].clauses[]"
	kGR    = "governance:guardrails[]"
	kDRL   = "governance:decisionLevels[]"
	kEXT   = "extensions:extensions[]"
)

// enterpriseFamily is the family of the enterprise and governance documents
// and its pictures. Also draws the links that join each picture into one
// graph: the data domain of a data object and of its owner, and the owner
// of a guardrail and the decisions made at a level.
var enterpriseFamily = Family{ID: "enterprise", Title: "Enterprise architecture", Pictures: []Picture{
	{ID: "capabilities", Title: "Capabilities, value streams and applications", Skip: enterpriseCommon,
		Also: []string{kDO + ".domain", kDD + ".owner"}},
	{ID: "rules", Title: "Obligations, policies and guardrails", Skip: enterpriseCommon,
		Also: []string{kGR + ".owner", kDEC + ".authority.level"}}}}

// enterpriseCommon are the fields the pictures of the enterprise family do
// not draw: the #RecordCore references and the owner every record has.
var enterpriseCommon = append([]string{"owner"}, strategyCommon...)

// enterpriseRecords lists the enterprise and governance record kinds in
// drawing order. A value stage and a policy clause are parts of a record
// with a local ID and do not embed #RecordCore.
var enterpriseRecords = []strategyRecord{
	{kBCM, "capabilities", "Capability map", true},
	{kBCAP, "capabilities", "Business capability", true},
	{kVS, "capabilities", "Value stream", true},
	{kSTAGE, "capabilities", "Value stage", false},
	{kDD, "capabilities", "Data domain", true},
	{kORG, "capabilities", "Org unit", true},
	{kAPP, "capabilities", "Application", true},
	{kOBL, "rules", "Obligation", true},
	{kPRIN, "rules", "Principle", true},
	{kPOL, "rules", "Directive policy", true},
	{kCLS, "rules", "Policy clause", false},
	{kGR, "rules", "Guardrail", true},
	{kDRL, "rules", "Decision level", true},
}

// enterpriseDetails are the parts of the enterprise and governance records
// drawn as their fields, besides the #RecordCore blocks, and the new blocks
// of the decisions and standards that name them.
var enterpriseDetails = []string{
	kAPP + ".supports[]", kOBL + ".bindings[]", kOBL + ".dataEffects[]",
	kOBL + ".inheritedBy[]", kOBL + ".notInheritedBy[]",
	kDEC + ".authority", kDEC + ".extRef", kSTD + ".extRef",
	kDEC + ".infoClass", kSTD + ".infoClass", kPROC + ".infoClass", kPH + ".infoClass",
	kROLE + ".infoClass", kTOOL + ".infoClass", kATY + ".infoClass",
	kSTAGE + ".extRef", kDD + ".scopes[]", kDD + ".placement", kDD + ".schemeMappings[]",
	kOBL + ".sources[]", kOBL + ".dates[]", kOBL + ".asks[]",
}

// enterpriseKinds classifies every shape of the enterprise and governance
// documents: a node per record kind, the #RecordCore blocks and the other
// parts as details; and the extensions of the extension document
// (ADR-EMG-300), drawn with the records their data is most often about.
// TRLC-LINKS: REQ-EMG-301
func enterpriseKinds() map[string]kindSpec {
	out := map[string]kindSpec{}
	for _, r := range enterpriseRecords {
		out[r.Key] = node(at{enterpriseFamily.ID, r.Picture}, r.Label, "")
	}
	for _, path := range append(coreDetails(enterpriseRecords), enterpriseDetails...) {
		out[path] = detail
	}
	out[kEXT] = node(at{enterpriseFamily.ID, "capabilities"}, "Extension", "")
	return out
}

// enterpriseRefs lists the reference fields of the enterprise and
// governance documents and the fields of other documents that name their
// records, with the kinds the validator lets each name
// (internal/model/enterprise.go, internal/validate/decision_supersede.go).
// TRLC-LINKS: REQ-EMG-302
func enterpriseRefs() []refSpec {
	var out []refSpec
	for _, r := range enterpriseRecords {
		out = append(out, enterpriseCoreRefs(r)...)
		if r.Core {
			out = append(out, ownerRef(r.Key+".owner"))
		}
	}
	out = append(out, enterpriseKindRefs...)
	return append(out, governanceKindRefs...)
}

// enterpriseCoreRefs are the common reference fields of one enterprise or
// governance record kind: those of a strategy record, with the horizon not
// probed, because no enterprise fixture model has a roadmap.
// TRLC-LINKS: REQ-EMG-302
func enterpriseCoreRefs(r strategyRecord) []refSpec {
	out := strategyCoreRefs(r)
	for i := range out {
		if out[i].Field == r.Key+".horizon" {
			out[i] = noProbe(out[i], noRoadmapHorizon)
		}
	}
	return out
}

// noRoadmapHorizon is why the horizon of an enterprise record is not probed.
const noRoadmapHorizon = "validate resolves a horizon against the roadmap buckets only when the model has some (internal/validate/strategy.go localProblem), and no fixture model with enterprise or governance records has a roadmap"

// ownerKinds are the kinds an owner (#OwnerRef) may name.
var ownerKinds = []string{kROLE, kORG, kTEAM, kACT, kSTK}

// ownerRef is a checked reference field that names an owner.
// TRLC-LINKS: REQ-EMG-302
func ownerRef(field string) refSpec {
	return ref(field, Checked, ownerKinds...)
}

// enterpriseKindRefs are the reference fields of the enterprise kinds, of a
// data object, which names its data domain, and the publication facets that
// expose the records to a model above.
var enterpriseKindRefs = []refSpec{
	ref(kBCAP+".map", Checked, kBCM),
	ref(kBCAP+".parent", Checked, kBCAP),
	ownerRef(kBCAP + ".collaborators"),
	ref(kVS+".specialises", Checked, kVS),
	ref(kSTAGE+".enabledBy", Checked, kBCAP),
	ref(kSTAGE+".refines", Checked, kSTAGE),
	ref(kDD+".createdBy", Checked, kCAP, kBCAP),
	ref(kDD+".usedBy", Checked, kCAP, kBCAP),
	ref(kORG+".parent", Checked, kORG),
	ref(kAPP+".usedBy", Checked, kORG),
	ref(kAPP+".supports[].capability", Checked, kBCAP),
	ref(kDO+".domain", Checked, kDD),
	noProbe(ref(kEXT+".records", Checked, kBCAP, kVS, kSTAGE, kDD, AnyElement), noRecordsProbe),
	ref(kPUB+".enterprise", Composed, kBCAP, kVS, kDD, kAPP, AnyElement),
	ref(kPUB+".governance", Composed, kOBL, kPOL, kGR, kDRL, AnyElement),
}

// governanceKindRefs are the reference fields of the governance kinds and of
// the decisions and standards that name them.
var governanceKindRefs = []refSpec{
	ref(kOBL+".catalog", Checked, kSTD),
	ref(kOBL+".bindings[].capability", Checked, kBCAP),
	ref(kOBL+".bindings[].stage", Checked, kSTAGE),
	ref(kOBL+".dataEffects[].dataDomain", Checked, kDD),
	ref(kOBL+".inheritedBy[].valueStream", Checked, kVS),
	ref(kOBL+".inheritedBy[].stage", Checked, kSTAGE),
	noProbe(ref(kOBL+".notInheritedBy[].valueStream", Checked, kVS), noNotInherited),
	noProbe(ref(kOBL+".notInheritedBy[].stage", Checked, kSTAGE), noNotInherited),
	ref(kPOL+".principles", Checked, kPRIN),
	ref(kGR+".implements", Checked, kPOL, kCLS),
	ref(kGR+".standards", Checked, kSTD),
	ref(kGR+".enforcedBy", Checked, kPROC, kPSTEP, kCTRL, kREQ, AnyElement),
	ownerRef(kDRL + ".roles"),
	ref(kDEC+".authority.level", Checked, kDRL),
	ownerRef(kDEC + ".authority.decider"),
	ref(kDEC+".supersededBy", Checked, kDEC),
	ref(kDEC+".supersedes", Convention, kDEC),
	ownerRef(kSTD + ".owner"),
	ref(kPROC+".realizes", Checked, kSTAGE),
	ref(kPSTEP+".uses", Checked, kCAP, kBCAP),
	ref(kPSTEP+".follows", Checked, kGR),
	ref(kPSTEP+".cites", Checked, kSTD),
}

// noRecordsProbe is why the records of an extension are not probed.
const noRecordsProbe = "the keys of records name the entities, not a value a probe can write; extension.target_unknown reports a key that names no entity of the module (internal/validate/extension_rules_test.go)"

// noNotInherited is why the scopes an obligation is not inherited by are
// not probed.
const noNotInherited = "no fixture obligation has a notInheritedBy item, and a probe cannot create a list item; the scope is resolved like inheritedBy (strategy.reference_unknown, internal/model/enterprise.go)"
