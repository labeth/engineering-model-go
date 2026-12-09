// assurance.cue validates the assurance document, documents.assurance in engmod.yml
// (#AssuranceDocument), and holds the types only that document uses.
package model

#AttackVector: #Actor

#Control: {
	id?:          string
	name?:        string
	category?:    string
	description?: string
}

#Risk: {
	// alias::ID is reserved for entities imported by composition.
	id?:              #LocalID
	title?:           string
	statement?:       string
	status?:          string
	likelihood?:      string
	impact?:          string
	response?:        string
	owner?:           string
	appliesTo?:       #StringList
	// dependencies names engmod.yml dependency aliases the risk is about.
	dependencies?:    #StringList
	relatedControls?: #StringList
	attackVectors?:   #StringList
	threatScenarios?: #StringList
	evidence?: [...#Evidence]
	residualRisk?: string
	rationale?:    string
	acceptedBy?:   #AcceptanceRecord
	// acceptsFindings names the blocking findings the owner accepted as this
	// risk for the revision in acceptedBy.revision (REQ-EMG-234).
	acceptsFindings?: #StringList
}

// #LocalID is an authored entity ID: alias::ID is reserved for imported
// entities, so validation can tell them apart.
#LocalID: string & !~"::"

#POAMArtifact: #Evidence

#POAMItem: {
	id?:              string
	riskRef?:         string
	milestone?:       string
	dueDate?:         string
	status?:          string
	responsibleRole?: string
	artifacts?: [...#POAMArtifact]
	// defers binds the item to the findings it accepts: an open item with
	// milestone "tier:<project tier>" and a dueDate not passed defers each
	// named finding to a warning with poamRef (ADR-EMG-033, ADR-EMG-095).
	// This is how a project accepts the findings that existed before a rule
	// was promoted. The set only shrinks: an entry that matches no finding is
	// lifecycle.poam_defers_unused, an item past its dueDate is
	// lifecycle.poam_overdue, an item with defers and no dueDate is
	// lifecycle.poam_defers_undated, all errors; adding an item is
	// health.policy_weakened until an accepted health.policyDecision records
	// it.
	defers?: [...#POAMDefer]
	// reason says why the deferred findings are accepted until dueDate; an
	// item with defers needs one (lifecycle.poam_defers_unreasoned).
	reason?: string
}

#POAMDefer: {
	// code is one exact diagnostic code; a pattern defers nothing and is
	// lifecycle.poam_defers_pattern. An untiered error, a core or a gate code
	// is never deferred.
	code:  #NonEmpty
	// path is the diagnostic path or its stable location (list positions
	// replaced by item IDs, no line number); ref is the ID of an item on the
	// stable location. An entry needs one of them (ADR-EMG-095).
	path?: string
	ref?: #NonEmpty
}

#TrustBoundary: {
	id?:           string
	name?:         string
	description?:  string
	boundaryType?: string
	parentRef?:    string
	members?:      #StringList
}

#ThreatScenario: {
	id?:               #LocalID
	title?:            string
	summary?:          string
	category?:         string
	stride?:           string
	cwe?:              #StringList
	attackVectorRef?:  string
	appliesTo?:        #StringList
	flowRefs?:         #StringList
	entryPoint?:       string
	preconditions?:    #StringList
	exploitPath?:      #StringList
	likelihood?:       string
	impact?:           string
	severity?:         string
	status?:           string
	owner?:            string
	riskRef?:          string
	relatedControls?:  #StringList
	assumptionRefs?:   #StringList
	outOfScopeRefs?:   #StringList
	mitigationRefs?:   #StringList
	verificationRefs?: #StringList
	detection?:        #StringList
	evidence?: [...#Evidence]
	acceptedBy?: #AcceptanceRecord
}

#ThreatAssumption: {
	id?:        string
	title?:     string
	statement?: string
	status?:    string
	owner?:     string
	appliesTo?: #StringList
	rationale?: string
	evidence?: [...#Evidence]
}

#ThreatOutOfScope: {
	id?:        string
	title?:     string
	reason?:    string
	status?:    string
	owner?:     string
	appliesTo?: #StringList
	expiresOn?: string
	evidence?: [...#Evidence]
}

#ThreatMitigation: {
	id?:                string
	threatScenarioRef?: string
	controlRef?:        string
	status?:            string
	effectiveness?:     string
	owner?:             string
	notes?:             string
	verificationRefs?:  #StringList
	evidence?: [...#Evidence]
}

#ControlVerification: {
	id?:                 string
	controlRef?:         string
	threatScenarioRefs?: #StringList
	riskRefs?:           #StringList
	method?:             string
	status?:             string
	owner?:              string
	lastTested?:         string
	findings?:           #StringList
	evidence?: [...#Evidence]
	verificationRefs?: #StringList
}

#AssuranceModel: {
	attackVectors?:        [...#AttackVector]
	controls?:             [...#Control]
	risks?:                [...#Risk]
	poamItems?:            [...#POAMItem]
	trustBoundaries?:      [...#TrustBoundary]
	threatScenarios?:      [...#ThreatScenario]
	threatAssumptions?:    [...#ThreatAssumption]
	threatOutOfScope?:     [...#ThreatOutOfScope]
	threatMitigations?:    [...#ThreatMitigation]
	controlVerifications?: [...#ControlVerification]
}

#AssuranceDocument: {
	schemaVersion: #SchemaVersion
	assurance:     #AssuranceModel
}
