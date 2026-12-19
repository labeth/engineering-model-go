// ENGMODEL-OWNER-UNIT: FU-ASCIIDOC-GENERATOR
package datamodel

import "maps"

// Family is one family of record kinds: a section of the data model with
// one or more pictures. Documents names the documents whose shapes join the
// family without an entry in kindTable (a new document of that family).
type Family struct {
	ID        string
	Title     string
	Pictures  []Picture
	Documents []string
}

// Picture is one diagram of a family; a large family is split in several.
// A picture draws the links of its kinds; Incoming adds the links into its
// kinds from elsewhere, Also adds links by reference field path or by
// from->to key, Skip leaves out the references of the fields it names (the
// common fields of every strategy record, which the full diagram draws)
// unless Also names them, and Holders names the documents drawn with the
// kinds of the picture they contain (the catalog that lists the terms).
type Picture struct {
	ID       string
	Title    string
	Incoming bool
	Also     []string
	Skip     []string
	Holders  []string
}

// Role says how a schema shape appears in the data model.
type Role int

// The roles of a shape: a node is a record kind; a detail is a part of the
// kind that encloses it (an evidence list, an acceptance record) and is
// drawn as the fields of that kind; a container only groups kinds (the
// behavior: key of the behavior document).
const (
	RoleNode Role = iota
	RoleDetail
	RoleContainer
)

// kindSpec classifies one schema shape. Same names the shape of the node
// this shape is the same kind as (the same definition used in two places),
// so both paths are one node.
type kindSpec struct {
	Role    Role
	Family  string
	Picture string
	Label   string
	Prefix  string
	Same    string
	// Enum names a field whose allowed values, read from the schema, the
	// node lists (the type of a typed relationship).
	Enum string
}

// families lists the families in README order.
var families = []Family{
	{ID: "documents", Title: "Model documents"},
	{ID: "vocabulary", Title: "Vocabulary", Pictures: []Picture{
		{ID: "terms", Title: "Catalog terms", Incoming: true, Holders: []string{docKey("catalog")},
			Also: []string{kREQ + ".forEach", kREQ + ".deadline.unit", kREQ + "->" + AnyTerm}}}},
	strategyFamily,
	enterpriseFamily,
	{ID: "requirements", Title: "Needs and requirements", Pictures: []Picture{
		{ID: "requirements", Title: "Requirements and contract", Holders: []string{docKey("requirements")},
			Also: []string{kSAT + "->" + kNEED, kSAT + "->" + kCAP}}}},
	{ID: "architecture", Title: "Architecture", Pictures: []Picture{
		{ID: "structure", Title: "Structure, interfaces and data",
			Also: []string{kREL + "->" + kACT, kREL + "->" + kFU, kREL + "->" + kIF, kREL + "->" + kDO}},
		{ID: "deployment", Title: "Deployment and hardware"},
		{ID: "semantics", Title: "SysML v2 semantic content", Holders: []string{docKey("architecture")}}}},
	{ID: "behavior", Title: "Behavior and formal verification", Pictures: []Picture{
		{ID: "flows", Title: "Events, flows and steps"},
		{ID: "relationships", Title: "Typed relationships"},
		{ID: "machines", Title: "State machines", Incoming: true},
		{ID: "formal", Title: "Requirement kinds and formal checks", Incoming: true,
			Also: []string{kREQ + ".deadline.clock", kREQ + ".until", kREQ + ".after", kREQ + ".forEach"}}}},
	{ID: "evidence", Title: "Code and verification evidence", Pictures: []Picture{{ID: "evidence", Title: "Code, tests and results"}}},
	{ID: "assurance", Title: "Assurance and security", Pictures: []Picture{
		{ID: "threats", Title: "Threats and mitigations"},
		{ID: "risks", Title: "Risks, plans and trust boundaries"}}},
	{ID: "compliance", Title: "Compliance", Pictures: []Picture{{ID: "compliance", Title: "Compliance mappings"}}},
	{ID: "governance", Title: "Decisions and governance", Pictures: []Picture{
		{ID: "governance", Title: "Decisions and the records that cite them", Incoming: true}}},
	{ID: "process", Title: "Process and method", Pictures: []Picture{
		{ID: "flows", Title: "Process flows and steps"},
		{ID: "standards", Title: "Standards and their mappings"}}},
	{ID: "composition", Title: "Composition across repositories", Pictures: []Picture{
		{ID: "composition", Title: "Dependencies, publications and links"}}},
	{ID: "views", Title: "Views and documents", Pictures: []Picture{{ID: "views", Title: "Views, NAF and documents"}}},
	{ID: "aviation", Title: "Airborne evidence", Pictures: []Picture{
		{ID: "verification", Title: "Requirements to verification"},
		{ID: "oversight", Title: "Life-cycle data and oversight", Holders: []string{docKey("aviation")}}}},
	{ID: "electronics", Title: "Electronics", Pictures: []Picture{
		{ID: "boards", Title: "Boards, blocks, ports and rails", Incoming: true,
			Also: []string{kHWIF + "->" + kHW}},
		{ID: "layout", Title: "Parts, layout rules and verification", Holders: []string{docKey("electronics")}},
		{ID: "simulators", Title: "Board simulators"}}},
	{ID: "qualification", Title: "Hardware qualification", Pictures: []Picture{
		{ID: "basis", Title: "Certification basis and profiles", Holders: []string{docKey("qualification")}},
		{ID: "matrix", Title: "Qualification matrix"}}},
}

// at is where a kind is drawn: its family and the picture of that family.
type at struct{ family, picture string }

// node classifies a shape as a kind drawn at a family picture, with its
// label and conventional ID prefix.
// TRLC-LINKS: REQ-EMG-292
func node(where at, label, prefix string) kindSpec {
	return kindSpec{Role: RoleNode, Family: where.family, Picture: where.picture, Label: label, Prefix: prefix}
}

// withEnum makes a kind list the allowed values of one of its fields.
// TRLC-LINKS: REQ-EMG-292
func withEnum(k kindSpec, field string) kindSpec {
	k.Enum = field
	return k
}

// same classifies a shape as the same kind as the shape at path.
// TRLC-LINKS: REQ-EMG-292
func same(path string) kindSpec { return kindSpec{Role: RoleNode, Same: path} }

var (
	detail    = kindSpec{Role: RoleDetail}
	container = kindSpec{Role: RoleContainer}
)

// kindTable classifies every shape of the schema: the system kinds, the
// strategy kinds (strategyKinds) and the enterprise kinds (enterpriseKinds).
// A shape without an entry fails TestEveryShapeIsClassified with its path,
// unless its document is one a family lists in Documents.
var kindTable = mergeKinds(systemKinds, strategyKinds(), enterpriseKinds())

// mergeKinds joins kind tables into one.
// TRLC-LINKS: REQ-EMG-292
func mergeKinds(tables ...map[string]kindSpec) map[string]kindSpec {
	out := map[string]kindSpec{}
	for _, t := range tables {
		maps.Copy(out, t)
	}
	return out
}

// systemKinds classifies the shapes of the system, process, composition,
// views and aviation documents.
var systemKinds = map[string]kindSpec{
	// Vocabulary: the catalog document, one node per group.
	"catalog:catalog":                      container,
	"catalog:catalog.systems[]":            node(at{"vocabulary", "terms"}, "System term", "SYS"),
	"catalog:catalog.functionalGroups[]":   node(at{"vocabulary", "terms"}, "Functional group term", "FG"),
	"catalog:catalog.functionalUnits[]":    node(at{"vocabulary", "terms"}, "Functional unit term", "FU"),
	"catalog:catalog.referencedElements[]": node(at{"vocabulary", "terms"}, "Referenced element term", "REF"),
	"catalog:catalog.actors[]":             node(at{"vocabulary", "terms"}, "Actor term", "ACT"),
	"catalog:catalog.attackVectors[]":      node(at{"vocabulary", "terms"}, "Attack vector term", "AV"),
	"catalog:catalog.events[]":             node(at{"vocabulary", "terms"}, "Event term", "EVT"),
	"catalog:catalog.states[]":             node(at{"vocabulary", "terms"}, "State term", "STATE"),
	"catalog:catalog.features[]":           node(at{"vocabulary", "terms"}, "Feature term", "FEAT"),
	"catalog:catalog.modes[]":              node(at{"vocabulary", "terms"}, "Mode term", "MODE"),
	"catalog:catalog.conditions[]":         node(at{"vocabulary", "terms"}, "Condition term", "COND"),
	"catalog:catalog.dataTerms[]":          node(at{"vocabulary", "terms"}, "Data term", "DATA"),

	// Needs and requirements.
	"requirements:requirements[]":                      node(at{"requirements", "requirements"}, "Requirement", "REQ"),
	"requirements:requirements[].deadline":             detail,
	"requirements:requirements[].quantity":             detail,
	"requirements:requirements[].lintWaivers[]":        detail,
	"requirements:lintRun":                             node(at{"requirements", "requirements"}, "Lint run", ""),
	"requirements:expected[]":                          node(at{"requirements", "requirements"}, "Expected requirement", ""),
	"architecture:architecture.contract":               container,
	"architecture:architecture.contract.provides[]":    node(at{"requirements", "requirements"}, "Provided item (capability)", "CAP"),
	"architecture:architecture.contract.requires[]":    node(at{"requirements", "requirements"}, "Required item", "NEED"),
	"architecture:architecture.contract.assumptions[]": node(at{"requirements", "requirements"}, "Assumption of use", "AOU"),

	// Architecture.
	"architecture:architecture":                                        container,
	"architecture:architecture.functionalGroups[]":                     node(at{"architecture", "structure"}, "Functional group", "FG"),
	"architecture:architecture.functionalUnits[]":                      node(at{"architecture", "structure"}, "Functional unit", "FU"),
	"architecture:architecture.actors[]":                               node(at{"architecture", "structure"}, "Actor", "ACT"),
	"architecture:architecture.referencedElements[]":                   node(at{"architecture", "structure"}, "Referenced element", "REF"),
	"architecture:architecture.interfaces[]":                           node(at{"architecture", "structure"}, "Interface", "IF"),
	"architecture:architecture.dataObjects[]":                          node(at{"architecture", "structure"}, "Data object", "DO"),
	"architecture:architecture.deploymentTargets[]":                    node(at{"architecture", "deployment"}, "Deployment target", "DEP"),
	"architecture:architecture.hardwareItems[]":                        node(at{"architecture", "deployment"}, "Hardware item", "HW"),
	"architecture:architecture.hardwareInterfaces[]":                   node(at{"architecture", "deployment"}, "Hardware interface", "HWIF"),
	"architecture:architecture.hardwareInterfaces[].signals[]":         detail,
	"architecture:architecture.deployment":                             container,
	"architecture:architecture.deployment.placements[]":                node(at{"architecture", "deployment"}, "Placement", ""),
	"architecture:architecture.deployment.variants[]":                  node(at{"architecture", "deployment"}, "Deployment variant", ""),
	"architecture:architecture.deployment.variants[].placements[]":     same("architecture:architecture.deployment.placements[]"),
	"architecture:architecture.semantics":                              container,
	"architecture:architecture.semantics.elements[]":                   node(at{"architecture", "semantics"}, "Semantic element", ""),
	"architecture:architecture.semantics.relationships[]":              node(at{"architecture", "semantics"}, "Semantic relationship", ""),
	"architecture:architecture.semantics.imports[]":                    node(at{"architecture", "semantics"}, "Semantic import", ""),
	"architecture:architecture.semantics.elements[].features[]":        detail,
	"architecture:architecture.semantics.elements[].metadata[]":        detail,
	"architecture:architecture.semantics.elements[].properties{}":      detail,
	"architecture:architecture.semantics.relationships[].guard":        detail,
	"architecture:architecture.semantics.relationships[].effect":       detail,
	"architecture:architecture.semantics.relationships[].metadata[]":   detail,
	"architecture:architecture.semantics.relationships[].properties{}": detail,

	// Behavior and formal verification.
	"behavior:behavior":                          container,
	"behavior:behavior.events[]":                 node(at{"behavior", "flows"}, "Event", "EVT"),
	"behavior:behavior.flows[]":                  node(at{"behavior", "flows"}, "Flow", "FLOW"),
	"behavior:behavior.flows[].steps[]":          node(at{"behavior", "flows"}, "Flow step", ""),
	"behavior:behavior.relationships[]":          withEnum(node(at{"behavior", "relationships"}, "Typed relationship", ""), "type"),
	"behavior:behavior.machines[]":               node(at{"behavior", "machines"}, "State machine", "SM"),
	"behavior:behavior.machines[].variables[]":   withEnum(node(at{"behavior", "machines"}, "Machine variable", ""), "type"),
	"behavior:behavior.machines[].states[]":      node(at{"behavior", "machines"}, "State", "STATE"),
	"behavior:behavior.machines[].transitions[]": node(at{"behavior", "machines"}, "Transition", "TR"),
	"behavior:behavior.machines[].invariants[]":  node(at{"behavior", "machines"}, "Invariant", "INV"),

	// Assurance and security.
	"assurance:assurance":                                   container,
	"assurance:assurance.attackVectors[]":                   node(at{"assurance", "threats"}, "Attack vector", "AV"),
	"assurance:assurance.threatScenarios[]":                 node(at{"assurance", "threats"}, "Threat scenario", "TS"),
	"assurance:assurance.threatScenarios[].acceptedBy":      detail,
	"assurance:assurance.threatScenarios[].evidence[]":      detail,
	"assurance:assurance.threatAssumptions[]":               node(at{"assurance", "threats"}, "Threat assumption", "ASM"),
	"assurance:assurance.threatAssumptions[].evidence[]":    detail,
	"assurance:assurance.threatOutOfScope[]":                node(at{"assurance", "threats"}, "Threat out of scope", "OOS"),
	"assurance:assurance.threatOutOfScope[].evidence[]":     detail,
	"assurance:assurance.threatMitigations[]":               node(at{"assurance", "threats"}, "Threat mitigation", "MIT"),
	"assurance:assurance.threatMitigations[].evidence[]":    detail,
	"assurance:assurance.controls[]":                        node(at{"assurance", "threats"}, "Control", "CTRL"),
	"assurance:assurance.controlVerifications[]":            node(at{"assurance", "threats"}, "Control verification", "CV"),
	"assurance:assurance.controlVerifications[].evidence[]": detail,
	"assurance:assurance.risks[]":                           node(at{"assurance", "risks"}, "Risk", "RISK"),
	"assurance:assurance.risks[].acceptedBy":                detail,
	"assurance:assurance.risks[].evidence[]":                detail,
	"assurance:assurance.poamItems[]":                       node(at{"assurance", "risks"}, "POA&M item", "POAM"),
	"assurance:assurance.poamItems[].artifacts[]":           detail,
	"assurance:assurance.poamItems[].defers[]":              detail,
	"assurance:assurance.trustBoundaries[]":                 node(at{"assurance", "risks"}, "Trust boundary", "TB"),

	// Compliance.
	"compliance:compliance":                       container,
	"compliance:compliance.profiles[]":            node(at{"compliance", "compliance"}, "Compliance profile", "PROF"),
	"compliance:compliance.mappings[]":            node(at{"compliance", "compliance"}, "Compliance mapping", "MAP"),
	"compliance:compliance.mappings[].evidence[]": detail,

	// Decisions and governance.
	"decisions:decisions[]":            node(at{"governance", "governance"}, "Decision", "ADR, DEC"),
	"decisions:decisions[].acceptedBy": detail,
	"engmod.yml:lifecycle":             withEnum(node(at{"governance", "governance"}, "Life-cycle tier", ""), "tier"),
	"engmod.yml:health":                node(at{"governance", "governance"}, "Code health policy", ""),
	"engmod.yml:health.baseline":       detail,
	"engmod.yml:health.thresholds{}":   detail,
	"engmod.yml:health.overrides[]":    detail,
	"engmod.yml:health.waivers[]":      node(at{"governance", "governance"}, "Health waiver", ""),
	"engmod.yml:codeCoverage":          container,
	"engmod.yml:codeCoverage.exempt[]": node(at{"governance", "governance"}, "Code coverage exemption", ""),
	"engmod.yml:inferenceHints":        detail,

	// Process and method.
	"process:process":                                       container,
	"process:process.phases[]":                              node(at{"process", "flows"}, "Phase", "PH"),
	"process:process.roles[]":                               withEnum(node(at{"process", "flows"}, "Role", "ROLE"), "kind"),
	"process:process.tools[]":                               node(at{"process", "flows"}, "Tool", "TOOL"),
	"process:process.artifactTypes[]":                       node(at{"process", "flows"}, "Artifact type", "ATY"),
	"process:process.artifactTypes[].openIn[]":              detail,
	"process:process.flows[]":                               node(at{"process", "flows"}, "Process flow", "PROC"),
	"process:process.flows[].outcomes":                      detail,
	"process:process.flows[].stepGroups[]":                  detail,
	"process:process.flows[].steps[]":                       node(at{"process", "flows"}, "Process step", ""),
	"process:process.flows[].steps[].applies":               detail,
	"process:process.flows[].steps[].branches[]":            detail,
	"process:process.flows[].steps[].events":                detail,
	"process:process.flows[].steps[].performer":             detail,
	"process:process.flows[].steps[].rapid":                 detail,
	"process:process.flows[].steps[].entry[]":               node(at{"process", "flows"}, "Step criterion", ""),
	"process:process.flows[].steps[].entry[].applies":       detail,
	"process:process.flows[].steps[].entry[].check":         detail,
	"process:process.flows[].steps[].exit[]":                same("process:process.flows[].steps[].entry[]"),
	"process:process.flows[].steps[].exit[].applies":        detail,
	"process:process.flows[].steps[].exit[].check":          detail,
	"process:process.flows[].steps[].standards[]":           withEnum(node(at{"process", "standards"}, "Standard mapping", ""), "relation"),
	"process:process.flows[].steps[].standards[].applies":   detail,
	"process:process.flows[].steps[].standards[].confirmed": detail,
	"process:process.standards[]":                           node(at{"process", "standards"}, "Standard", "STD"),
	"process:process.standards[].clauses[]":                 node(at{"process", "standards"}, "Standard clause", ""),
	"process:process.applicability[]":                       node(at{"process", "standards"}, "Statement of applicability", ""),
	"process:process.applicability[].notApplicable[]":       detail,
	"process:process.applicability[].external[]":            detail,
	"method:method":                                         container,
	"method:method.bindings[]":                              node(at{"process", "standards"}, "Method binding", "MB"),
	"method:method.bindings[].guidance":                     detail,
	"method:method.bindings[].standards[]":                  same("process:process.flows[].steps[].standards[]"),
	"method:method.bindings[].standards[].applies":          detail,
	"method:method.bindings[].standards[].confirmed":        detail,

	// Composition across repositories.
	"engmod.yml:module":                                     node(at{"composition", "composition"}, "Module", ""),
	"engmod.yml:documents":                                  detail,
	"engmod.yml:dependencies[]":                             node(at{"composition", "composition"}, "Dependency", ""),
	"engmod.yml:publications[]":                             node(at{"composition", "composition"}, "Publication", ""),
	"architecture:architecture.composition":                 container,
	"architecture:architecture.composition.subsystems[]":    node(at{"composition", "composition"}, "Subsystem", "SUB"),
	"architecture:architecture.composition.satisfactions[]": node(at{"composition", "composition"}, "Satisfaction", ""),
	"reqLinks:reqLinks[]":                                   node(at{"composition", "composition"}, "Requirement link", "LNK"),
	"reqLinks:reqLinks[].pinned":                            detail,
	"engmod.work.yml:replacements[]":                        node(at{"composition", "composition"}, "Workspace replacement", ""),

	// Views and documents.
	"views:views[]":                           node(at{"views", "views"}, "View", "VIEW"),
	"views:naf":                               node(at{"views", "views"}, "NAF profile", ""),
	"views:naf.stakeholders[]":                node(at{"views", "views"}, "NAF stakeholder", ""),
	"views:naf.concerns[]":                    node(at{"views", "views"}, "NAF concern", "NAF"),
	"views:naf.products[]":                    node(at{"views", "views"}, "NAF product", "NAF"),
	"views:design":                            container,
	"views:design.functionalGroups[]":         node(at{"views", "views"}, "Group design", ""),
	"views:design.functionalGroups[].views{}": detail,
	"views:design.functionalUnits[]":          node(at{"views", "views"}, "Unit design", ""),
	"views:design.functionalUnits[].views{}":  detail,
	"views:documents[]":                       node(at{"views", "views"}, "Document", "DOC"),
	"views:documents[].control":               detail,
	"views:documents[].sections[]":            node(at{"views", "views"}, "Document section", ""),

	// Airborne evidence (the optional aviation document).
	"aviation:aviation":                           container,
	"aviation:aviation.requirementAssurance[]":    node(at{"aviation", "verification"}, "Requirement assurance", ""),
	"aviation:aviation.verificationCases[]":       node(at{"aviation", "verification"}, "Verification case", ""),
	"aviation:aviation.procedures[]":              node(at{"aviation", "verification"}, "Procedure", ""),
	"aviation:aviation.executions[]":              node(at{"aviation", "verification"}, "Execution", ""),
	"aviation:aviation.builds[]":                  node(at{"aviation", "verification"}, "Build", ""),
	"aviation:aviation.builds[].artifacts[]":      detail,
	"aviation:aviation.baselines[]":               node(at{"aviation", "verification"}, "Configuration baseline", ""),
	"aviation:aviation.baselines[].artifacts[]":   detail,
	"aviation:aviation.coverage[]":                node(at{"aviation", "verification"}, "Structural coverage", ""),
	"aviation:aviation.coverage[].dispositions[]": node(at{"aviation", "verification"}, "Coverage disposition", ""),
	"aviation:aviation.tools[]":                   node(at{"aviation", "verification"}, "Tool assessment", ""),
	"aviation:aviation.tools[].assessment":        detail,
	"aviation:aviation.profile":                   node(at{"aviation", "oversight"}, "Aviation profile", ""),
	"aviation:aviation.lifecycleData[]":           node(at{"aviation", "oversight"}, "Life-cycle data item", ""),
	"aviation:aviation.lifecycleData[].source":    detail,
	"aviation:aviation.objectives[]":              node(at{"aviation", "oversight"}, "Objective", ""),
	"aviation:aviation.reviews[]":                 node(at{"aviation", "oversight"}, "Review", ""),
	"aviation:aviation.approvals[]":               node(at{"aviation", "oversight"}, "Approval", ""),
	"aviation:aviation.independence[]":            node(at{"aviation", "oversight"}, "Independence record", ""),
	"aviation:aviation.problemReports[]":          node(at{"aviation", "oversight"}, "Problem report", ""),
	"aviation:aviation.sqaAudits[]":               node(at{"aviation", "oversight"}, "SQA audit", ""),
	"aviation:aviation.liaison[]":                 node(at{"aviation", "oversight"}, "Authority liaison", ""),
	"aviation:aviation.liaison[].authorityRecord": detail,

	// Electronics (the optional electronics document).
	"electronics:electronics":                           container,
	"electronics:electronics.boards[]":                  node(at{"electronics", "boards"}, "Board", "BRD"),
	"electronics:electronics.blocks[]":                  node(at{"electronics", "boards"}, "Block", "BLK"),
	"electronics:electronics.ports[]":                   node(at{"electronics", "boards"}, "Port", "PORT"),
	"electronics:electronics.rails[]":                   node(at{"electronics", "boards"}, "Rail", "RAIL"),
	"electronics:electronics.rails[].loads[]":           detail,
	"electronics:electronics.netClasses[]":              node(at{"electronics", "layout"}, "Net class", "NC"),
	"electronics:electronics.constraints[]":             node(at{"electronics", "layout"}, "Layout constraint", "CON"),
	"electronics:electronics.parts[]":                   node(at{"electronics", "layout"}, "Part", "PART"),
	"electronics:electronics.parts[].supplyPins[]":      detail,
	"electronics:electronics.parts[].i2c":               detail,
	"electronics:electronics.verifications[]":           node(at{"electronics", "layout"}, "Electronics verification", "VER"),
	"electronics:electronics.generate":                  detail,
	"electronics:electronics.boards[].variants[]":       detail,
	"electronics:electronics.boards[].release":          detail,
	"electronics:electronics.rails[].supply":            detail,
	"electronics:electronics.parts[].alternates[]":      detail,
	"electronics:electronics.parts[].thermal":           detail,
	"electronics:electronics.parts[].regulator":         detail,
	"electronics:electronics.verifications[].measure":   detail,
	"electronics:electronics.verifications[].waivers[]": detail,
	"electronics:electronics.mates[]":                   node(at{"electronics", "boards"}, "Board mate", "MATE"),
	"electronics:electronics.mates[].a":                 detail,
	"electronics:electronics.mates[].b":                 detail,
	"electronics:electronics.mates[].pinMap[]":          detail,
	"electronics:electronics.simulators[]":              node(at{"electronics", "simulators"}, "Board simulator", "SIM"),
	"electronics:electronics.simulators[].tool":         detail,
	"electronics:electronics.datasheets[]":              node(at{"electronics", "layout"}, "Datasheet", "DS"),
	"electronics:electronics.parts[].tempRangeC":        detail,
	"electronics:electronics.parts[].qualification":     detail,
	"electronics:electronics.parts[].export":            detail,

	// Hardware qualification (the optional qualification document, ADR-EMG-338).
	"qualification:qualification":                              container,
	"qualification:qualification.ladders":                      detail,
	"qualification:qualification.bases[]":                      node(at{"qualification", "basis"}, "Certification basis", "CB"),
	"qualification:qualification.profiles[]":                   node(at{"qualification", "basis"}, "Environment profile", "ENV"),
	"qualification:qualification.items[]":                      node(at{"qualification", "matrix"}, "Qualification item", "QI"),
	"qualification:qualification.deltas[]":                     node(at{"qualification", "matrix"}, "Qualification delta", "DELTA"),
	"qualification:qualification.deltas[].acceptedBy":          detail,
	"qualification:qualification.deltas[].change":              detail,
	"qualification:qualification.deltas[].configuration":       detail,
	"qualification:qualification.deltas[].dispositions[]":      detail,
	"qualification:qualification.deltas[].extRef":              detail,
	"qualification:qualification.deltas[].infoClass":           detail,
	"qualification:qualification.deltas[].provenance":          detail,
	"qualification:qualification.deltas[].scope":               detail,
	"qualification:qualification.deltas[].xrefs[]":             detail,
	"qualification:qualification.items[].runs[]":               node(at{"qualification", "matrix"}, "Qualification run", ""),
	"qualification:qualification.items[].runs[].acceptedBy":    detail,
	"qualification:qualification.items[].runs[].by":            detail,
	"qualification:qualification.items[].runs[].configuration": detail,
	"qualification:qualification.items[].runs[].deviation":     detail,
	"qualification:qualification.items[].runs[].envelope[]":    detail,
	"qualification:qualification.items[].runs[].evidence[]":    detail,
	"qualification:qualification.sensitivity[]":                detail,
	"qualification:qualification.bases[].baseline":             detail,
	"qualification:qualification.bases[].export":               detail,
	"qualification:qualification.bases[].extRef":               detail,
	"qualification:qualification.bases[].infoClass":            detail,
	"qualification:qualification.bases[].partsPolicy":          detail,
	"qualification:qualification.bases[].provenance":           detail,
	"qualification:qualification.bases[].safety":               detail,
	"qualification:qualification.bases[].scope":                detail,
	"qualification:qualification.bases[].sources[]":            detail,
	"qualification:qualification.bases[].standards[]":          detail,
	"qualification:qualification.bases[].workmanship":          detail,
	"qualification:qualification.bases[].xrefs[]":              detail,
	"qualification:qualification.items[].extRef":               detail,
	"qualification:qualification.items[].infoClass":            detail,
	"qualification:qualification.items[].provenance":           detail,
	"qualification:qualification.items[].scope":                detail,
	"qualification:qualification.items[].xrefs[]":              detail,
	"qualification:qualification.profiles[].conditions[]":      detail,
	"qualification:qualification.profiles[].extRef":            detail,
	"qualification:qualification.profiles[].infoClass":         detail,
	"qualification:qualification.profiles[].provenance":        detail,
	"qualification:qualification.profiles[].scope":             detail,
	"qualification:qualification.profiles[].sources[]":         detail,
	"qualification:qualification.profiles[].xrefs[]":           detail,
}
