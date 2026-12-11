// ENGMODEL-OWNER-UNIT: FU-ASCIIDOC-GENERATOR
package datamodel

import "github.com/labeth/engineering-model-go/internal/model"

// derivedKind is a record the tools find or produce rather than one a model
// author writes: code found by the scan, generated Quint modules, results
// files, the trace matrix. Where says where it comes from.
type derivedKind struct {
	Key, Family, Picture, Label, Where string
}

// derivedEdge is a link the tools compute or that a trace marker states.
type derivedEdge struct {
	From, To, Label string
}

// The keys of the manifest, the workspace file and the model documents.
const (
	manifestKey  = "file:engmod.yml"
	workspaceKey = "file:engmod.work.yml"
)

// docKey is the node key of the model document a manifest documents entry
// names.
// TRLC-LINKS: REQ-EMG-292
func docKey(name string) string { return "doc:" + name }

// The keys of the derived kinds.
const (
	dSourceFile   = "derived:source-file"
	dDeclaration  = "derived:declaration"
	dTest         = "derived:test"
	dKani         = "derived:kani-harness"
	dTestResults  = "derived:test-results"
	dKaniResults  = "derived:kani-results"
	dTrace        = "derived:trace-matrix"
	dHealth       = "derived:health-report"
	dQuintModule  = "derived:quint-module"
	dQuintResults = "derived:quint-results"
	dFormal       = "derived:formal-evidence"
	dLock         = "derived:lock"
)

// derivedKinds lists the derived kinds in drawing order.
var derivedKinds = []derivedKind{
	{dSourceFile, "evidence", "evidence", "Source file", "code scan, CODE-PATH"},
	{dDeclaration, "evidence", "evidence", "Declaration", "code scan, CODE-PATH--NAME"},
	{dTest, "evidence", "evidence", "Test", "code scan, CODE-PATH--NAME"},
	{dKani, "evidence", "evidence", "Kani proof harness", "code scan, #[kani::proof]"},
	{dTestResults, "evidence", "evidence", "Test results", "test-results/"},
	{dKaniResults, "evidence", "evidence", "Kani results", "generated/kani/results.json"},
	{dTrace, "evidence", "evidence", "Trace matrix", "engtrace"},
	{dHealth, "evidence", "evidence", "Code health report", "enghealth"},
	{dQuintModule, "behavior", "formal", "Quint module", "engquint generate, generated/quint/"},
	{dQuintResults, "behavior", "formal", "Quint check results", "engquint check, generated/quint/results.json"},
	{dFormal, "behavior", "formal", "Formal evidence", "engquint check, test-results/quint-formal.json"},
	{dLock, "composition", "composition", "Lock file", "engws, engmod.lock.yml"},
}

// derivedEdges are the links of the derived kinds: trace markers in code and
// the inputs and outputs of the tools.
var derivedEdges = []derivedEdge{
	{dSourceFile, kFU, "ENGMODEL-OWNER-UNIT"},
	{dSourceFile, kREQ, "TRLC-LINKS (implements)"},
	{dSourceFile, dDeclaration, "declares"},
	{dDeclaration, kREQ, "TRLC-LINKS (implements)"},
	{dDeclaration, AnyElement, "ENGMODEL-LINKS"},
	{dTest, kREQ, "TRLC-LINKS (verifies)"},
	{dKani, kREQ, "TRLC-LINKS (proves)"},
	{dTestResults, dTest, "pass or fail of"},
	{dKaniResults, dKani, "verdict of"},
	{dTrace, kREQ, "one row per"},
	{dTrace, dTestResults, "reads"},
	{dTrace, dKaniResults, "reads"},
	{dTrace, dFormal, "reads"},
	{dHealth, dSourceFile, "scores"},
	{dQuintModule, kSM, "generated from"},
	{dQuintModule, kINV, "checks (invariant val)"},
	{dQuintResults, dQuintModule, "verdicts of (qnt sha256)"},
	{dFormal, kREQ, "pass or fail per requirement"},
	{dFormal, dQuintModule, "qntFile, qntSha256"},
	{dLock, kDEPEND, "pins"},
}

// requirementKindSpec is how one requirement kind (requirement.kind) is
// modeled and checked: the links of its node.
type requirementKindSpec struct {
	Note  string
	Edges []derivedEdge
}

// requirementKindKey is the node key of a requirement kind.
// TRLC-LINKS: REQ-EMG-292
func requirementKindKey(kind string) string { return "kind:" + kind }

// requirementKinds describes every value of model.RequirementKinds; a kind
// without an entry fails TestEveryRequirementKindIsDescribed.
var requirementKinds = map[string]requirementKindSpec{
	model.RequirementKindReaction: {Note: "the default", Edges: []derivedEdge{
		{requirementKindKey(model.RequirementKindReaction), kTR, "modeled by a transition that lists it"}}},
	model.RequirementKindInvariant: {Note: "always, never", Edges: []derivedEdge{
		{requirementKindKey(model.RequirementKindInvariant), kINV, "modeled by an invariant that lists it"}}},
	model.RequirementKindBoundedResponse: {Note: "within a bound; needs deadline", Edges: []derivedEdge{
		{requirementKindKey(model.RequirementKindBoundedResponse), kVAR, "deadline.clock counts on"},
		{requirementKindKey(model.RequirementKindBoundedResponse), dQuintModule, "deadline check"}}},
	model.RequirementKindLiveness: {Note: "eventually", Edges: []derivedEdge{
		{requirementKindKey(model.RequirementKindLiveness), dQuintModule, "temporal check, verify mode"}}},
	model.RequirementKindRelational: {Note: "two runs; needs evidence", Edges: []derivedEdge{
		{requirementKindKey(model.RequirementKindRelational), dTest, "evidence, no machine"}}},
	model.RequirementKindParametric: {Note: "a quantity with limits; needs quantity", Edges: []derivedEdge{
		{requirementKindKey(model.RequirementKindParametric), dTest, "analysis or test, no machine"}}},
}

// sameIDLinks are the catalog groups whose term and an authored record with
// the same ID are one entity: the loader merges the term into the record.
var sameIDLinks = []derivedEdge{
	{"catalog:catalog.functionalGroups[]", kFG, "same ID"},
	{"catalog:catalog.functionalUnits[]", kFU, "same ID"},
	{"catalog:catalog.referencedElements[]", kREF, "same ID"},
	{"catalog:catalog.actors[]", kACT, "same ID"},
	{"catalog:catalog.attackVectors[]", kAV, "same ID"},
	{kCATEVT, kEVT, "same ID"},
	{"catalog:catalog.states[]", kSTATE, "same ID"},
}
