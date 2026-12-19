// ENGMODEL-OWNER-UNIT: FU-ASCIIDOC-GENERATOR
package datamodel

// Check says who resolves a reference field.
type Check string

// The checks of a reference: the validator reports a value that names no
// record of the target kinds (TestReferenceChecksMatchTheValidator proves it
// for each field); a convention is a field nothing resolves; a composed
// reference names alias::ID of a dependency and is resolved by composition
// against the dependency's publications.
const (
	Checked    Check = "checked"
	Convention Check = "convention"
	Composed   Check = "composition"
)

// The pseudo targets of a reference that may name more than one kind.
const (
	AnyElement = "*"
	AnyTerm    = "catalog:*"
)

// refSpec is one reference field: the full field path (shape path, a dot and
// the field, through detail shapes), the kinds it may name, who resolves it,
// and the probe value the validator test
// writes into it when the default does not fit the field's syntax.
type refSpec struct {
	Field string
	To    []string
	Check Check
	Probe string
	// NoProbe says why the validator test cannot probe a checked field.
	NoProbe string
}

// The node keys the reference table names most.
const (
	kREQ    = "requirements:requirements[]"
	kCAP    = "architecture:architecture.contract.provides[]"
	kNEED   = "architecture:architecture.contract.requires[]"
	kAOU    = "architecture:architecture.contract.assumptions[]"
	kFG     = "architecture:architecture.functionalGroups[]"
	kFU     = "architecture:architecture.functionalUnits[]"
	kACT    = "architecture:architecture.actors[]"
	kREF    = "architecture:architecture.referencedElements[]"
	kIF     = "architecture:architecture.interfaces[]"
	kDO     = "architecture:architecture.dataObjects[]"
	kDEP    = "architecture:architecture.deploymentTargets[]"
	kHW     = "architecture:architecture.hardwareItems[]"
	kSEMEL  = "architecture:architecture.semantics.elements[]"
	kSUB    = "architecture:architecture.composition.subsystems[]"
	kSAT    = "architecture:architecture.composition.satisfactions[]"
	kREL    = "behavior:behavior.relationships[]"
	kEVT    = "behavior:behavior.events[]"
	kFLOW   = "behavior:behavior.flows[]"
	kSTEP   = "behavior:behavior.flows[].steps[]"
	kSM     = "behavior:behavior.machines[]"
	kVAR    = "behavior:behavior.machines[].variables[]"
	kSTATE  = "behavior:behavior.machines[].states[]"
	kTR     = "behavior:behavior.machines[].transitions[]"
	kINV    = "behavior:behavior.machines[].invariants[]"
	kAV     = "assurance:assurance.attackVectors[]"
	kTS     = "assurance:assurance.threatScenarios[]"
	kASM    = "assurance:assurance.threatAssumptions[]"
	kOOS    = "assurance:assurance.threatOutOfScope[]"
	kMIT    = "assurance:assurance.threatMitigations[]"
	kCTRL   = "assurance:assurance.controls[]"
	kCV     = "assurance:assurance.controlVerifications[]"
	kRISK   = "assurance:assurance.risks[]"
	kPOAM   = "assurance:assurance.poamItems[]"
	kTB     = "assurance:assurance.trustBoundaries[]"
	kPROF   = "compliance:compliance.profiles[]"
	kMAP    = "compliance:compliance.mappings[]"
	kDEC    = "decisions:decisions[]"
	kPH     = "process:process.phases[]"
	kROLE   = "process:process.roles[]"
	kTOOL   = "process:process.tools[]"
	kATY    = "process:process.artifactTypes[]"
	kPROC   = "process:process.flows[]"
	kPSTEP  = "process:process.flows[].steps[]"
	kCRIT   = "process:process.flows[].steps[].entry[]"
	kSTDMAP = "process:process.flows[].steps[].standards[]"
	kSTD    = "process:process.standards[]"
	kCLAUSE = "process:process.standards[].clauses[]"
	kSOA    = "process:process.applicability[]"
	kMB     = "method:method.bindings[]"
	kDEPEND = "engmod.yml:dependencies[]"
	kPUB    = "engmod.yml:publications[]"
	kLNK    = "reqLinks:reqLinks[]"
	kVIEW   = "views:views[]"
	kNAFST  = "views:naf.stakeholders[]"
	kNAFCO  = "views:naf.concerns[]"
	kDOC    = "views:documents[]"
	kRA     = "aviation:aviation.requirementAssurance[]"
	kVC     = "aviation:aviation.verificationCases[]"
	kPROCED = "aviation:aviation.procedures[]"
	kEXEC   = "aviation:aviation.executions[]"
	kBUILD  = "aviation:aviation.builds[]"
	kBASE   = "aviation:aviation.baselines[]"
	kAVTOOL = "aviation:aviation.tools[]"
	kAPPR   = "aviation:aviation.approvals[]"
	kOBJ    = "aviation:aviation.objectives[]"
	kLCD    = "aviation:aviation.lifecycleData[]"
	kHWIF   = "architecture:architecture.hardwareInterfaces[]"
	kBRD    = "electronics:electronics.boards[]"
	kBLK    = "electronics:electronics.blocks[]"
	kRAIL   = "electronics:electronics.rails[]"
	kNC     = "electronics:electronics.netClasses[]"
	kPART   = "electronics:electronics.parts[]"
	kDS     = "electronics:electronics.datasheets[]"
	kCATDAT = "catalog:catalog.dataTerms[]"
	kCATEVT = "catalog:catalog.events[]"
)

// ref is a reference field, its check and the kinds it may name.
// TRLC-LINKS: REQ-EMG-292
func ref(field string, check Check, to ...string) refSpec {
	return refSpec{Field: field, To: to, Check: check}
}

// probe sets the value the validator test writes into the field.
// TRLC-LINKS: REQ-EMG-292
func probe(r refSpec, value string) refSpec {
	r.Probe = value
	return r
}

// noProbe says why the validator test does not probe a checked field.
// TRLC-LINKS: REQ-EMG-292
func noProbe(r refSpec, reason string) refSpec {
	r.NoProbe = reason
	return r
}

// checkedByElectronics is why the electronics references are not probed
// here: no example model has an electronics document, and
// TestElectronicsReferencesResolve (internal/validate) probes each field on
// the electronics fixture.
const checkedByElectronics = "checked by validate.Bundle (electronics.reference_unknown); probed on the electronics fixture by TestElectronicsReferencesResolve in internal/validate"

// eref is a checked electronics reference, probed by the validate test.
// TRLC-LINKS: REQ-EMG-310
func eref(field string, to ...string) refSpec {
	return noProbe(ref(field, Checked, to...), checkedByElectronics)
}

// checkedByPlacements is why the placements of the deployment are not
// probed here: no example model has a deployment, and the deployment rules
// test probes each field (ADR-EMG-335).
const checkedByPlacements = "checked by validate.Bundle (architecture.placement_unknown, architecture.placement_host_unknown); probed outside a variant and in a variant by TestDeploymentPlacementFindings in internal/validate"

// checkedByTrace is why the code coverage exemptions are not probed.
const checkedByTrace = "checked by the trace (internal/trace, code.exemption_invalid and code.exemption_unjustified), not by validate.Bundle"

// localStandardOnly is why the applicability clause lists are not probed.
const localStandardOnly = "checked against the standard when the model defines it; the only fixture names a dependency's standard, which composition checks"

// refTable lists every reference field between record kinds: the system
// references, those of the strategy documents (strategyRefs) and those of
// the enterprise and governance documents (enterpriseRefs). A field
// that may name any element lists AnyElement; the kinds before it are the
// ones it names most.
var refTable = append(append(append(systemRefs, strategyRefs()...), enterpriseRefs()...), qualificationRefs()...)

// systemRefs are the reference fields of the system, process, composition,
// views and aviation documents.
var systemRefs = []refSpec{
	// Needs and requirements.
	ref(kREQ+".appliesTo", Checked, kFU, AnyElement),
	ref(kREQ+".sourceRefs", Checked, kREF, AnyElement),
	ref(kREQ+".realizes", Checked, kCAP, kAOU),
	ref(kREQ+".forEach", Checked, AnyTerm),
	ref(kREQ+".deadline.unit", Checked, AnyTerm),
	ref(kREQ+".deadline.clock", Checked, kVAR),
	ref(kREQ+".until", Checked, kEVT, kCATEVT),
	ref(kREQ+".after", Checked, kEVT, kCATEVT),

	// Architecture.
	ref(kFU+".group", Checked, kFG),
	ref(kIF+".owner", Checked, kFU, kREF),
	ref(kDO+".termRef", Convention, kCATDAT),
	ref(kHW+".hosts", Checked, kFU, kDEP, AnyElement),
	ref("architecture:architecture.hardwareInterfaces[].from", Checked, kHW),
	ref("architecture:architecture.hardwareInterfaces[].to", Checked, kHW),
	ref("architecture:architecture.hardwareInterfaces[].softwareInterfaceRef", Checked, kIF),
	ref("architecture:architecture.hardwareInterfaces[].dataObjects", Checked, kDO),
	ref(kIF+".carriedBy", Checked, kHWIF),
	noProbe(ref("architecture:architecture.deployment.placements[].place", Checked, kFU, kFG), checkedByPlacements),
	noProbe(ref("architecture:architecture.deployment.placements[].on", Checked, kDEP, kHW), checkedByPlacements),
	noProbe(ref("architecture:architecture.deployment.variants[].placements[].place", Checked, kFU, kFG), checkedByPlacements),
	noProbe(ref("architecture:architecture.deployment.variants[].placements[].on", Checked, kDEP, kHW), checkedByPlacements),
	ref(kSEMEL+".owner", Checked, kSEMEL, AnyElement),
	ref(kSEMEL+".typeRef", Convention, kSEMEL, AnyElement),
	ref("architecture:architecture.semantics.relationships[].source", Checked, kSEMEL, AnyElement),
	ref("architecture:architecture.semantics.relationships[].target", Checked, kSEMEL, AnyElement),
	ref("architecture:architecture.semantics.relationships[].triggers", Checked, kEVT),
	ref("architecture:architecture.semantics.relationships[].owner", Checked, kSEMEL, AnyElement),
	ref("architecture:architecture.semantics.relationships[].itemRef", Checked, kSEMEL, AnyElement),
	ref(kSEMEL+".specializes", Convention, kSEMEL, AnyElement),
	ref(kSEMEL+".subsets", Convention, kSEMEL, AnyElement),
	ref(kSEMEL+".redefines", Convention, kSEMEL, AnyElement),
	ref(kSEMEL+".references", Checked, kSEMEL, AnyElement),

	// Behavior.
	ref(kEVT+".requirements", Checked, kREQ),
	ref(kFLOW+".sourceRef", Checked, kACT, kFU, AnyElement),
	ref(kFLOW+".destinationRef", Checked, kFU, AnyElement),
	ref(kFLOW+".dataRefs", Checked, kDO),
	ref(kFLOW+".threats", Checked, kTS),
	ref(kFLOW+".entry", Checked, kSTEP),
	ref(kFLOW+".exits", Checked, kSTEP),
	ref(kSTEP+".ref", Checked, kFU, kEVT, AnyElement),
	ref(kSTEP+".sourceRef", Checked, AnyElement),
	ref(kSTEP+".destinationRef", Checked, AnyElement),
	ref(kSTEP+".interfaceRef", Checked, kIF),
	ref(kSTEP+".dataRefs", Checked, kDO),
	ref(kSTEP+".dataIn", Convention, kDO),
	ref(kSTEP+".dataOut", Convention, kDO),
	ref(kSTEP+".trustBoundaryRef", Checked, kTB),
	ref(kSTEP+".next", Checked, kSTEP),
	ref(kSTEP+".onError", Checked, kSTEP),
	ref(kSTEP+".raises", Checked, kEVT, kCATEVT),
	ref("behavior:behavior.relationships[].from", Checked, kFU, kACT, kAV, kSTATE, AnyElement),
	ref("behavior:behavior.relationships[].to", Checked, kIF, kDO, kCTRL, kTB, AnyElement),
	ref(kSM+".owner", Checked, kFU),
	ref(kSM+".initial", Checked, kSTATE),
	ref(kTR+".from", Checked, kSTATE),
	ref(kTR+".to", Checked, kSTATE),
	ref(kTR+".on", Checked, kEVT),
	probe(ref(kTR+".guard", Checked, kVAR), "PROBE_DANGLING > 0"),
	probe(ref(kTR+".effect", Checked, kVAR), "PROBE_DANGLING := 1"),
	probe(ref(kINV+".expr", Checked, kVAR), "PROBE_DANGLING > 0"),
	ref(kSTATE+".requirements", Checked, kREQ),
	ref(kTR+".requirements", Checked, kREQ),
	ref(kINV+".requirements", Checked, kREQ),

	// Assurance and security.
	ref(kTS+".attackVectorRef", Checked, kAV),
	ref(kTS+".entryPoint", Convention, kIF, AnyElement),
	ref(kTS+".appliesTo", Checked, kFU, AnyElement),
	ref(kTS+".flowRefs", Checked, kFLOW),
	ref(kTS+".riskRef", Checked, kRISK),
	ref(kTS+".relatedControls", Checked, kCTRL),
	ref(kTS+".assumptionRefs", Checked, kASM),
	ref(kTS+".outOfScopeRefs", Checked, kOOS),
	ref(kTS+".mitigationRefs", Checked, kMIT),
	ref(kTS+".verificationRefs", Checked, kCV),
	ref(kTS+".owner", Checked, kACT),
	ref(kTS+".acceptedBy.decisionRef", Checked, kDEC),
	probe(ref(kTS+".acceptedBy.actor", Checked, kACT), "ACT-PROBE-DANGLING"),
	ref(kASM+".appliesTo", Checked, AnyElement),
	ref(kASM+".owner", Checked, kACT),
	ref(kOOS+".appliesTo", Checked, AnyElement),
	ref(kOOS+".owner", Checked, kACT),
	ref(kMIT+".threatScenarioRef", Checked, kTS),
	ref(kMIT+".controlRef", Checked, kCTRL),
	ref(kMIT+".verificationRefs", Checked, kCV),
	ref(kMIT+".owner", Checked, kACT),
	ref(kCV+".controlRef", Checked, kCTRL),
	ref(kCV+".threatScenarioRefs", Checked, kTS),
	ref(kCV+".riskRefs", Checked, kRISK),
	ref(kCV+".verificationRefs", Checked, kREQ, dTest),
	ref(kCV+".owner", Checked, kACT),
	ref(kRISK+".appliesTo", Checked, AnyElement),
	ref(kRISK+".relatedControls", Checked, kCTRL),
	ref(kRISK+".attackVectors", Checked, kAV),
	ref(kRISK+".threatScenarios", Checked, kTS),
	ref(kRISK+".dependencies", Checked, kDEPEND),
	ref(kRISK+".owner", Checked, kACT),
	ref(kRISK+".acceptedBy.decisionRef", Checked, kDEC),
	probe(ref(kRISK+".acceptedBy.actor", Checked, kACT), "ACT-PROBE-DANGLING"),
	ref(kPOAM+".riskRef", Checked, kRISK),
	ref(kPOAM+".defers[].ref", Checked, AnyElement),
	ref(kPOAM+".responsibleRole", Checked, kACT),
	ref(kTB+".parentRef", Checked, kTB),
	ref(kTB+".members", Checked, kFU, AnyElement),

	// Compliance.
	ref(kMAP+".profileRef", Checked, kPROF),
	ref(kMAP+".modelControlRef", Checked, kCTRL),
	ref(kMAP+".appliesTo", Checked, AnyElement),
	ref(kMAP+".responsibleRoles", Checked, kACT),

	// Decisions and governance.
	ref(kDEC+".acceptedBy.decisionRef", Checked, kDEC),
	probe(ref(kDEC+".acceptedBy.actor", Checked, kACT), "ACT-PROBE-DANGLING"),
	ref("engmod.yml:lifecycle.tierDecision", Checked, kDEC),
	ref("engmod.yml:health.policyDecision", Checked, kDEC),
	ref("engmod.yml:health.baseline.decision", Checked, kDEC),
	noProbe(ref("engmod.yml:health.waivers[].decision", Checked, kDEC), "no fixture has a waiver, and a new one needs code, path and function; validate reports it as model.health_waiver_unjustified (health_config_test.go)"),
	noProbe(ref("engmod.yml:codeCoverage.exempt[].decision", Checked, kDEC), checkedByTrace),
	noProbe(ref("engmod.yml:codeCoverage.exempt[].id", Checked, AnyElement), checkedByTrace),

	// Process and method.
	ref(kPROC+".owner", Checked, kROLE),
	ref(kPROC+".phases", Checked, kPH),
	ref(kPSTEP+".performer.role", Checked, kROLE),
	ref(kPSTEP+".performer.acceptedBy", Checked, kROLE),
	ref(kPSTEP+".accountable", Checked, kROLE),
	ref(kPSTEP+".rapid.R", Checked, kROLE),
	ref(kPSTEP+".rapid.A", Checked, kROLE),
	ref(kPSTEP+".rapid.P", Checked, kROLE),
	ref(kPSTEP+".rapid.I", Checked, kROLE),
	ref(kPSTEP+".rapid.D", Checked, kROLE),
	ref(kPSTEP+".inputs", Checked, kATY),
	ref(kPSTEP+".outputs", Checked, kATY),
	ref(kPSTEP+".next", Checked, kPSTEP),
	ref(kPSTEP+".branches[].next", Checked, kPSTEP),
	ref(kPSTEP+".target", Checked, kPROC, kPSTEP),
	ref(kCRIT+".check.role", Checked, kROLE),
	ref(kCRIT+".evidence", Checked, kATY),
	ref("process:process.flows[].steps[].exit[].evidence", Checked, kATY),
	ref("process:process.standards[].clauses[].previous", Convention, kCLAUSE),
	ref(kSTDMAP+".clause", Checked, kCLAUSE),
	ref(kSTDMAP+".evidence", Checked, kATY),
	ref(kSTDMAP+".confirmed.by", Checked, kROLE),
	ref(kSOA+".standard", Checked, kSTD),
	ref(kSOA+".notApplicable[].owner", Checked, kROLE),
	ref(kSOA+".external[].flow", Checked, kPROC),
	noProbe(ref(kSOA+".notApplicable[].clauses", Checked, kCLAUSE), localStandardOnly),
	ref(kSOA+".external[].owner", Checked, kROLE),
	noProbe(ref(kSOA+".external[].clauses", Checked, kCLAUSE), localStandardOnly),
	ref(kATY+".owner", Checked, kTOOL),
	ref(kATY+".openIn[].tool", Checked, kTOOL),
	probe(ref(kMB+".step", Checked, kPSTEP), "PROC-PROBE/PROBE-DANGLING"),
	ref(kMB+".guidance.tool", Checked, kTOOL),
	ref(kMB+".guidance.type", Checked, kATY),

	// Composition across repositories.
	ref(kSUB+".dependency", Composed, kDEPEND),
	ref(kSUB+".publication", Composed, kPUB),
	ref("architecture:architecture.composition.satisfactions[].need", Composed, kNEED),
	ref("architecture:architecture.composition.satisfactions[].by", Composed, kCAP, kHW),
	ref(kDEPEND+".publications", Composed, kPUB),
	ref("engmod.work.yml:replacements[].module", Composed, kDEPEND),
	ref("requirements:lintRun.catalogRef", Convention, docKey("catalog")),
	ref(kPUB+".architecture", Composed, AnyElement),
	ref(kPUB+".behavior", Composed, AnyElement),
	ref(kPUB+".assurance", Composed, AnyElement),
	ref(kPUB+".compliance", Composed, AnyElement),
	ref(kPUB+".requirements", Composed, kREQ, AnyElement),
	ref(kPUB+".views", Composed, kVIEW, AnyElement),
	ref(kPUB+".process", Composed, kPROC, AnyElement),
	ref(kPUB+".method", Composed, kMB),
	ref(kPUB+".strategy", Composed, kGOAL, kSOBJ, kINI, AnyElement),
	ref(kLNK+".parent", Checked, kREQ),
	probe(ref(kLNK+".child", Checked, kCAP, kAOU), "probe::PROBE-DANGLING"),
	ref(kLNK+".evidence", Checked, kREQ, kCTRL, kCV, dTest),
	ref(kLNK+".reviewedBy", Checked, kACT),

	// Views and documents.
	ref(kVIEW+".roots", Checked, kFU, AnyElement),
	ref(kNAFST+".actorRef", Checked, kACT),
	ref(kNAFCO+".stakeholderRefs", Checked, kNAFST),
	ref("views:naf.products[].viewRef", Checked, kVIEW),
	ref("views:naf.products[].concernRefs", Checked, kNAFCO),
	ref("views:design.functionalGroups[].id", Checked, kFG),
	ref("views:design.functionalUnits[].id", Checked, kFU),
	ref("views:design.functionalUnits[].group", Convention, kFG),
	ref(kDOC+".stakeholderRefs", Checked, kACT),
	ref(kDOC+".referenceRefs", Checked, kREF),
	ref(kDOC+".contentRefs", Checked, AnyElement),
	ref("views:documents[].sections[].includeRefs", Checked, AnyElement),

	// Airborne evidence.
	ref(kRA+".requirementId", Checked, kREQ),
	ref(kRA+".parentRefs", Checked, kREQ),
	ref(kRA+".architectureRefs", Checked, kFU, AnyElement),
	ref(kRA+".codeRefs", Convention, dSourceFile),
	ref(kRA+".baseline", Checked, kBASE),
	ref(kVC+".requirementRefs", Checked, kREQ),
	ref(kVC+".procedureRef", Checked, kPROCED),
	ref(kPROCED+".caseRefs", Checked, kVC),
	ref(kPROCED+".baseline", Checked, kBASE),
	ref(kEXEC+".procedureRef", Checked, kPROCED),
	ref(kEXEC+".caseRefs", Checked, kVC),
	ref(kEXEC+".baseline", Checked, kBASE),
	ref(kEXEC+".build", Checked, kBUILD),
	ref(kEXEC+".approvalRefs", Checked, kAPPR),
	ref(kBUILD+".baseline", Checked, kBASE),
	ref(kBUILD+".target", Convention, kHW),
	ref(kEXEC+".target", Convention, kHW),
	ref(kPROCED+".target", Convention, kHW),
	ref(kEXEC+".evidence", Checked, kLCD, AnyElement),
	ref("aviation:aviation.coverage[].evidence", Checked, kLCD, AnyElement),
	ref("aviation:aviation.reviews[].evidence", Checked, kLCD, AnyElement),
	ref(kAPPR+".evidence", Checked, kLCD, AnyElement),
	ref("aviation:aviation.independence[].evidence", Checked, kLCD, AnyElement),
	ref("aviation:aviation.problemReports[].evidence", Checked, kLCD, AnyElement),
	ref("aviation:aviation.sqaAudits[].evidence", Checked, kLCD, AnyElement),
	ref(kAVTOOL+".assessment.evidence", Checked, kLCD, AnyElement),
	ref(kRA+".safetyFeedbackEvidence", Checked, kLCD, AnyElement),
	ref("aviation:aviation.coverage[].baseline", Checked, kBASE),
	ref("aviation:aviation.coverage[].build", Checked, kBUILD),
	ref("aviation:aviation.coverage[].toolRefs", Checked, kAVTOOL),
	ref(kAVTOOL+".baseline", Checked, kBASE),
	ref(kLCD+".baseline", Checked, kBASE),
	ref(kLCD+".approvals", Checked, kAPPR),
	ref(kLCD+".objectiveRefs", Checked, kOBJ),
	ref(kOBJ+".evidenceRefs", Checked, kLCD, AnyElement),
	ref("aviation:aviation.reviews[].subjectRefs", Checked, AnyElement),
	ref(kAPPR+".subjectRefs", Checked, AnyElement),
	ref("aviation:aviation.independence[].subjectRef", Checked, AnyElement),
	ref("aviation:aviation.independence[].approvalRef", Checked, kAPPR),
	ref("aviation:aviation.problemReports[].affectedRefs", Checked, AnyElement),
	ref("aviation:aviation.liaison[].submissionRefs", Checked, AnyElement),

	// Electronics.
	eref(kBRD+".hardwareItem", kHW),
	eref(kBLK+".board", kBRD),
	eref(kBLK+".realizes", kFU, kHW),
	eref(kBLK+".requirements", kREQ),
	eref("electronics:electronics.ports[].interface", kHWIF),
	eref(kRAIL+".source", kBLK),
	eref(kRAIL+".loads[].block", kBLK),
	eref("electronics:electronics.constraints[].netClass", kNC),
	eref("electronics:electronics.constraints[].reasons", kREQ, kDEC),
	eref(kPART+".i2c.interface", kHWIF),
	eref("electronics:electronics.verifications[].requirements", kREQ),
	eref("electronics:electronics.verifications[].board", kBRD),
	eref("electronics:electronics.ports[].board", kBRD),
	eref(kRAIL+".board", kBRD),
	eref(kRAIL+".supply.from", kRAIL),
	eref(kRAIL+".supply.part", kPART),
	eref(kPART+".lifecycleDecision", kDEC),
	eref("electronics:electronics.mates[].interface", kHWIF),
	eref("electronics:electronics.mates[].a.board", kBRD),
	eref("electronics:electronics.mates[].b.board", kBRD),
	eref("electronics:electronics.simulators[].board", kBRD),
	eref("electronics:electronics.simulators[].unit", kFU),
	eref(kPART+".datasheet", kDS),
	eref(kPART+".docs", kDS),
}

// notReferences lists the schema fields that hold a string equal to some
// record ID in a fixture model but are not references, with the reason.
var notReferences = strategyNotReferences()

// allReferences is refTable.
// TRLC-LINKS: REQ-EMG-292
func allReferences() []refSpec { return refTable }
