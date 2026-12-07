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
	// The requirement kind fields (shared with feat/requirement-kinds).
	kind?:     "reaction" | "invariant" | "bounded-response" | "liveness" | "relational"
	forEach?:  string & !=""
	deadline?: #RequirementDeadline
	until?:    string & !=""
	after?:    string & !=""
	evidence?: [...("test" | "translation-validation" | "analysis")]
}

#RequirementDeadline: {
	bound: number & >0
	unit:  string & !=""
	clock: string & !=""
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
