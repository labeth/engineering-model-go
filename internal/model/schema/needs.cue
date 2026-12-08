// needs.cue validates the optional needs document, documents.needs in
// engmod.yml (#NeedsDocument): the stakeholders of a module, what they need
// in their own words, and the capability gaps those needs show
// (ADR-EMG-292). Any model may hold needs at its own level. References
// (heldBy, contributesTo, capability, ...) are resolved by internal/validate.
package model

#Stakeholder: {
	#RecordCore
	id:     =~"^STK-"
	title:  #NonEmpty
	actor?: #ModelRef
	status?: #DefinitionStatus
}

// #NeedStatus is the ladder of a stakeholder need: proposed (said, captured),
// validated (the stakeholder agrees it is what they need), satisfied (a
// capability provides it), merged (into another need, mergedInto).
#NeedStatus: "proposed" | "validated" | "satisfied" | "merged" | "retired" | "rejected"

// #Need is a stakeholder need: what was said, word for word, by whom and
// when; the statement, the stakeholder and the goals it contributes to are
// added as it matures, under the same ID.
#Need: {
	#RecordCore
	id:             =~"^SN-"
	said:           #NonEmpty
	source:         #NonEmpty
	when:           #PeriodDate
	heldBy?:        #ModelRef
	theme?:         #NonEmpty
	contributesTo?: [...#ModelRef]
	refines?:       [...#ModelRef]
	mergedInto?:    #ModelRef
	measuredBy?:    [...#Target]
	status?:        #NeedStatus
}

// #Gap is a capability gap: a capability the needs ask for that is missing
// or falls short.
#Gap: {
	#RecordCore
	id:          =~"^GAP-"
	title:       #NonEmpty
	capability?: #ModelRef
	needs?:      [...#ModelRef]
	status?:     #OutcomeStatus
}

#NeedsDocument: {
	schemaVersion: #SchemaVersion
	stakeholders?: [...#Stakeholder]
	needs?:        [...#Need]
	gaps?:         [...#Gap]
}
