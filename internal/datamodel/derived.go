// ENGMODEL-OWNER-UNIT: FU-ASCIIDOC-GENERATOR
package datamodel

import "github.com/labeth/engineering-model-go/internal/model"

// derivedKind is a record the tools find or produce rather than one a model
// author writes: code found by the scan, generated Quint modules, results
// files, the trace matrix. Where says where it comes from.
type derivedKind struct {
	Key, Family, Picture, Label, Where string
	Headline                           bool
}

// derivedEdge is a link the tools compute or that a trace marker states.
type derivedEdge struct {
	From, To, Label string
	Key             bool
}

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
	{dSourceFile, "evidence", "evidence", "Source file", "code scan, CODE-PATH", true},
	{dDeclaration, "evidence", "evidence", "Declaration", "code scan, CODE-PATH--NAME", false},
	{dTest, "evidence", "evidence", "Test", "code scan, CODE-PATH--NAME", false},
	{dKani, "evidence", "evidence", "Kani proof harness", "code scan, #[kani::proof]", false},
	{dTestResults, "evidence", "evidence", "Test results", "test-results/", false},
	{dKaniResults, "evidence", "evidence", "Kani results", "generated/kani/results.json", false},
	{dTrace, "evidence", "evidence", "Trace matrix", "engtrace", false},
	{dHealth, "evidence", "evidence", "Code health report", "enghealth", false},
	{dQuintModule, "behavior", "formal", "Quint module", "engquint generate, generated/quint/", false},
	{dQuintResults, "behavior", "formal", "Quint check results", "engquint check, generated/quint/results.json", false},
	{dFormal, "behavior", "formal", "Formal evidence", "engquint check, test-results/quint-formal.json", false},
	{dLock, "composition", "composition", "Lock file", "engws, engmod.lock.yml", false},
}

// derivedEdges are the links of the derived kinds: trace markers in code and
// the inputs and outputs of the tools.
var derivedEdges = []derivedEdge{
	{dSourceFile, kFU, "ENGMODEL-OWNER-UNIT", true},
	{dSourceFile, kREQ, "TRLC-LINKS (implements)", true},
	{dSourceFile, dDeclaration, "declares", false},
	{dDeclaration, kREQ, "TRLC-LINKS (implements)", false},
	{dDeclaration, AnyElement, "ENGMODEL-LINKS", false},
	{dTest, kREQ, "TRLC-LINKS (verifies)", true},
	{dKani, kREQ, "TRLC-LINKS (proves)", false},
	{dTestResults, dTest, "pass or fail of", false},
	{dKaniResults, dKani, "verdict of", false},
	{dTrace, kREQ, "one row per", false},
	{dTrace, dTestResults, "reads", false},
	{dTrace, dKaniResults, "reads", false},
	{dTrace, dFormal, "reads", false},
	{dHealth, dSourceFile, "scores", false},
	{dQuintModule, kSM, "generated from", true},
	{dQuintModule, kINV, "checks (invariant val)", false},
	{dQuintResults, dQuintModule, "verdicts of (qnt sha256)", false},
	{dFormal, kREQ, "pass or fail per requirement", true},
	{dFormal, dQuintModule, "qntFile, qntSha256", false},
	{dLock, kDEPEND, "pins", false},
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
		{requirementKindKey(model.RequirementKindReaction), kTR, "modeled by a transition that lists it", false}}},
	model.RequirementKindInvariant: {Note: "always, never", Edges: []derivedEdge{
		{requirementKindKey(model.RequirementKindInvariant), kINV, "modeled by an invariant that lists it", false}}},
	model.RequirementKindBoundedResponse: {Note: "within a bound; needs deadline", Edges: []derivedEdge{
		{requirementKindKey(model.RequirementKindBoundedResponse), kVAR, "deadline.clock counts on", false},
		{requirementKindKey(model.RequirementKindBoundedResponse), dQuintModule, "deadline check", false}}},
	model.RequirementKindLiveness: {Note: "eventually", Edges: []derivedEdge{
		{requirementKindKey(model.RequirementKindLiveness), dQuintModule, "temporal check, verify mode", false}}},
	model.RequirementKindRelational: {Note: "two runs; needs evidence", Edges: []derivedEdge{
		{requirementKindKey(model.RequirementKindRelational), dTest, "evidence, no machine", false}}},
}

// sameIDLinks are the catalog groups whose term and an authored record with
// the same ID are one entity: the loader merges the term into the record.
var sameIDLinks = []derivedEdge{
	{"catalog:catalog.functionalGroups[]", kFG, "same ID", false},
	{"catalog:catalog.functionalUnits[]", kFU, "same ID", false},
	{"catalog:catalog.referencedElements[]", kREF, "same ID", false},
	{"catalog:catalog.actors[]", kACT, "same ID", false},
	{"catalog:catalog.attackVectors[]", kAV, "same ID", false},
	{kCATEVT, kEVT, "same ID", true},
	{"catalog:catalog.states[]", kSTATE, "same ID", true},
}
