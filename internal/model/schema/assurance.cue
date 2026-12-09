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

// #Risk is a risk of the system: its likelihood and impact, the response
// and the owner, the controls and threats it relates to.
//
// Acceptance (acceptedBy): a risk with status accepted or response accept,
// and a threat scenario with
// status accepted, carries the record: actor (an ACT-* actor, @login or
// name), date (YYYY-MM-DD), statement (the owner's words) and independence,
// with optional role (the RAPID or life-cycle role) and revision; or
// decisionRef naming an accepted decision whose context quotes the owner
// (without statement that is the warning risk.acceptance_by_decision_only).
// Without actor, date, or statement and decisionRef it is
// risk.acceptance_unrecorded, an error at acceptedBy; without independence it
// is acceptance.independence_missing; an ACT-* actor, date, decisionRef,
// independence or revision that does not resolve is model.invalid_acceptance.
// independence is the person's: author (they wrote what they accept) or
// other-person; same-model and other-model describe a review by an AI model
// and are model.invalid_acceptance here.
//
// The actor is a person. An AI model id, a provider/model form, a bot account
// or agent login (*[bot], @ci-bot, @deploy-agent), an engineering-flow agent
// or an ACT-* actor of kind agent or system is acceptance.actor_not_person,
// an error at every tier: an agent never accepts on the owner's behalf. No
// tool records an acceptance for a person: model.patch refuses to write
// acceptedBy and to set status accepted or response accept on a risk, threat
// scenario or decision. A decision takes the same record; an accepted
// DEC-TIER-* or DEC-INFO-CLASS decision without a complete one is the warning
// decision.acceptance_unrecorded. The record is a claim in the model: the
// review of the change that adds it is what shows the owner gave it.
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
	// dependencies names engmod.yml dependency aliases the risk is about. An
	// accepted risk that names a dependency accepts it below the system's
	// tier (composition.dependency_below_tier; naming the composing subsystem
	// in appliesTo still works); an entry that is no declared alias is
	// model.invalid_risk_dependency.
	dependencies?:    #StringList
	relatedControls?: #StringList
	attackVectors?:   #StringList
	threatScenarios?: #StringList
	evidence?: [...#Evidence]
	residualRisk?: string
	rationale?:    string
	acceptedBy?:   #AcceptanceRecord
	// acceptsFindings names the blocking findings the owner accepted as this
	// risk for the revision in acceptedBy.revision (REQ-EMG-234), which is
	// then required (ADR-EMG-230). It is the record, written after the fact,
	// of an acceptance given where the block was raised: revision is the head
	// the owner accepted and the review of the change that adds the record is
	// the evidence; no gate reads it to clear a block on the revision it
	// evaluates. The Gemara policy and the scopes and dependencies an accepted
	// risk covers count a risk as accepted only with a complete, resolving
	// record (by the risk's owner when it has one, with revision when it has
	// acceptsFindings, through a decisionRef only when that decision has its
	// own resolving acceptedBy) and status accepted, or response accept with a
	// status other than open (risk.accept_while_open).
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

// #ThreatMitigation links a threat scenario to the control that mitigates it.
// verification.status_stale warns at a status that is unset or planned while
// the tests of its verificationRefs exist in the code.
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

// #ControlVerification records how a control is verified. It names its tests
// in verificationRefs: inferred CODE-<PATH>--<NAME> IDs of test declarations
// or REQ-* IDs whose linked tests verify it. verification.status_stale warns
// at a status that is unset or not-run while those tests exist in the code;
// the status stays authored.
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
