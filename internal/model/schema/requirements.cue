// requirements.cue validates the requirements document, documents.requirements in
// engmod.yml (#RequirementsDocument), and holds the types only that document uses.
package model

#LintRun: {
	id?:         string
	mode?:       string
	commaAsAnd?: bool
	catalogRef?: string
}

#Requirement: {
	id?:                   string
	title?:                string
	text?:                 string
	notes?:                string
	category?:             string
	rationale?:            string
	sourceRefs?:           #StringList
	verificationMethods?:  [...("analysis" | "demonstration" | "inspection" | "review" | "test")]
	verificationCriteria?: string
	priority?:             string
	criticality?:          string
	status?:               "draft" | "proposed" | "approved" | "implemented" | "verified" | "rejected" | "retired"
	derived?:              bool
	derivedRationale?:     string
	tags?:                 #StringList
	appliesTo?:            #StringList
	lintWaivers?: [...#LintWaiver]
	realizes?:    #StringList
	// kind is the property the requirement states (ADR-EMG-275): reaction
	// (the default), invariant (a machine invariant lists it), bounded-response
	// (needs deadline: requirement.deadline_missing), liveness (eventually,
	// checked in verify mode) or relational (two runs; needs evidence:
	// requirement.relational_evidence_missing). Any other text loads and is
	// requirement.kind_unknown; no kind on a text that says always, never,
	// shall not, eventually or within is requirement.kind_mismatch_hint.
	kind?: string
	// forEach quantifies the requirement over a catalog entry ID
	// (requirement.foreach_unresolved).
	forEach?:  string
	deadline?: #RequirementDeadline
	// until is the catalog or behavior event that ends the While scope; after
	// the one that has to happen first (requirement.order_unresolved).
	until?: string
	after?: string
	// evidence names the evidence of a relational requirement.
	evidence?: [...("test" | "translation-validation" | "analysis")]
}

// #RequirementDeadline is the bound of a bounded-response requirement:
// within bound units (a catalog term ID), counted on the machine variable
// clock (MACHINE-ID.variable, or the variable name of the one machine that
// declares it). A bound that is not positive, a unit that is no catalog term
// or a clock that is missing, unknown, ambiguous or not Integer is
// requirement.deadline_invalid. An alias::ID reference is not resolved
// locally.
#RequirementDeadline: {
	bound?: number
	unit?:  string
	clock?: string
}

#LintWaiver: {
	code:   string & =~"^lint\\."
	reason: string & !=""
}

#Expected: {
	id?:      string
	pattern?: string
}

#RequirementsDocument: {
	schemaVersion: #SchemaVersion
	lintRun: #LintRun
	requirements: [...#Requirement]
	expected?: [...#Expected]
}
