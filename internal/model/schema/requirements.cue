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
	// The kind fields (ADR-EMG-275). kind is any text here: an unknown kind
	// is requirement.kind_unknown, reported by the validator at the severity
	// of its rollout, so a model written for a later kind still loads. The
	// references of forEach, deadline, until and after are resolved by the
	// validator too (requirement.foreach_unresolved,
	// requirement.deadline_invalid, requirement.order_unresolved).
	kind?:     string
	forEach?:  string
	deadline?: #RequirementDeadline
	until?:    string
	after?:    string
	evidence?: [...("test" | "translation-validation" | "analysis")]
}

// #RequirementDeadline is the bound of a bounded-response requirement:
// within bound units (a catalog term ID), counted on the machine variable
// clock (MACHINE-ID.variable, or the variable name of the one machine that
// declares it).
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
