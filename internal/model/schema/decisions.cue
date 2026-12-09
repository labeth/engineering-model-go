// decisions.cue validates the decisions document, documents.decisions in engmod.yml
// (#DecisionsDocument), and holds the types only that document uses.
package model

#DecisionsDocument: {
	schemaVersion: #SchemaVersion
	decisions: [...#Decision]
}

#Decision: {
	id?:           string
	title?:        string
	status?:       string
	date?:         string
	context?:      string
	decision?:     string
	consequences?: #StringList
	acceptedBy?:   #AcceptanceRecord
	infoClass?:    #InfoClass
	authority?:    #DecisionAuthority
	// supersedes lists the decisions this one replaces and supersededBy the
	// decision that replaced this one (ADR-EMG-298): a superseded decision
	// names its successor, which names it back (decision.superseded_by_missing,
	// decision.supersede_unlinked).
	supersedes?:   [...#ModelRef]
	supersededBy?: #ModelRef
	extRef?:       #ExtRef
}

// #DecisionAuthority is where a decision is made (ADR-EMG-298): the
// decision-rights level (a DRL- record of the governance document, local or
// alias::DRL-) and the deciding role (an #OwnerRef). The status ladder and
// acceptedBy are unchanged: authority says who has the right to decide,
// acceptedBy records that a person did.
#DecisionAuthority: {
	level?:   #ModelRef
	decider?: #OwnerRef
}
