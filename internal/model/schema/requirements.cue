// requirements.cue validates the requirements document, documents.requirements in
// engmod.yml (#RequirementsDocument), and holds the types only that document uses.
package model

// #LintRun configures the EARS lint of the requirements.
#LintRun: {
	id?: string
	// mode is required (lint.mode_missing, lint.mode_invalid): strict is the
	// project mode from tier mvp; guided is allowed only below mvp, for
	// drafting (lint.mode_guided_at_tier from mvp). Strict lint also reports
	// catalog.term_unreferenced (a warning below product, an error from
	// product) for a catalog term referenced nowhere: a term counts as
	// referenced when its id is used by a model document or its name or an
	// alias appears in requirement text, notes, verification criteria or
	// rationale, another catalog entry's name or definition, or any
	// architecture, behavior, assurance, compliance, views or decisions text.
	// lint.multiple_responses is not reported for one response verb whose
	// conjunctions all sit in a trailing with, including or of field list; a
	// conjunction before the list, a second shall, a then in the list, or a
	// list item that reads as a verb with its object is still reported.
	mode?:       string
	commaAsAnd?: bool
	catalogRef?: string
}

// #Requirement is one requirement. Besides id and text it may declare title,
// category, rationale, sourceRefs, verificationMethods, verificationCriteria,
// priority, criticality, status, derived, derivedRationale and tags: generic
// model input, of which each exporter uses only the fields that have a native
// representation in its target format. A requirement is traced to a
// requirement of another model with requirement links (reqLinks), not with
// allocations. Verification is inferred: test sources link requirements with
// TRLC-LINKS markers, result artifacts under test-results/ give outcomes by
// matching REQ-* tokens, and the published chain is verification check, test
// code element, requirement.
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
	// requirement.relational_evidence_missing) or parametric (a quantity with
	// limits, ADR-EMG-310: needs quantity, requirement.quantity_missing; no
	// machine models it). Any other text loads and is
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
	// quantity is the value a parametric requirement bounds: a name, a unit
	// and min, max or both (ADR-EMG-310). A parametric requirement in volts
	// that applies to a RAIL-* of the electronics document is
	// electronics.rail_out_of_requirement when the rail band leaves the limits.
	quantity?: #RequirementQuantity
}

// #RequirementQuantity is the quantity of a parametric requirement.
#RequirementQuantity: {
	name: string & !=""
	unit: string & !=""
	min?: number
	max?: number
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
