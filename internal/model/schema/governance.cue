// governance.cue validates the optional governance document,
// documents.governance in engmod.yml (#GovernanceDocument): the governance
// chain of an organisation as records (ADR-EMG-294): obligations, principles,
// directive policies with numbered clauses, guardrails that carry them out
// and the decision-rights levels decisions are made at. Every record embeds
// #RecordCore; the prefixes are OBL- PRIN- POL- GR- DRL- (prefix registry).
//
// The chain reads obligation -> principle -> policy clause (POL-X/1) ->
// guardrail -> standard (STD-, the process document, ADR-EMG-297) ->
// enforcedBy: the process step, criterion, control or check that enforces a
// guardrail, so the chain reaches the evidence those produce. An obligation
// says that and where the organisation is bound; how each clause of the
// standard behind it is handled stays in a standards catalog, which catalog
// names.
//
// A guiding policy of a strategy kernel is GPOL- (the strategy document); a
// policy here is a directive (POL-). Obligations, principles, policies and
// guardrails need an owner (ownership.owner_missing,
// ownership.owner_unresolved, ADR-EMG-295). A decision names the level it is
// made at in authority.level (the decisions document, ADR-EMG-298).
package model

// #ObligationBinding is a place the organisation is bound by an obligation:
// a business capability, a value stream stage (VS-X/STAGE), or both, with
// what the obligation asks there; claimed until a person accepts it.
#ObligationBinding: {
	capability?:  #ModelRef
	stage?:       #PartRef
	requirement?: #NonEmpty
	status:       "claimed" | "accepted"
}

// #DataEffect is what an obligation does to the data of a data domain.
#DataEffect: {
	dataDomain:   #ModelRef
	effect:       "restricts" | "records" | "reports"
	requirement?: #NonEmpty
}

// #ObligationScope is a value stream or a stage an obligation is, or is
// not, inherited by, with why.
#ObligationScope: {
	valueStream?: #ModelRef
	stage?:       #PartRef
	why?:         #NonEmpty
}

// #ObligationAsk is what an obligation asks of a part of the
// organisation's platform or tooling (of), in text (asks), and what that
// part gives to meet it (gives).
#ObligationAsk: {
	of:     #NonEmpty
	asks:   #NonEmpty
	gives?: #NonEmpty
}

// #Obligation is that, and where, the organisation is bound: by law or
// regulation, by a certification it holds or by a contract (class). catalog
// names the standards catalog (STD-, alias::STD-) whose clauses say how it
// is met. statement says what it requires.
//
// The organisation's own account of it (ADR-EMG-303): area is its own
// subject area of obligations and why says why and where it is bound;
// sources are the documents it rests on and dates the dates that matter;
// basis and confirmation are its own words for how the obligation was
// established and the state of its confirmation; asks are what it asks of
// the parts of the platform or tooling and what they give.
#Obligation: {
	#RecordCore
	id:              =~"^OBL-"
	title:           #NonEmpty
	statement:       #NonEmpty
	class:           "law" | "certification" | "contract"
	regions?:        [...#NonEmpty]
	catalog?:        #ModelRef
	bindings?:       [...#ObligationBinding]
	dataEffects?:    [...#DataEffect]
	inheritedBy?:    [...#ObligationScope]
	notInheritedBy?: [...#ObligationScope]
	area?:           #NonEmpty
	why?:            #NonEmpty
	sources?:        [...#SourceLink]
	dates?:          [...#KeyDate]
	basis?:          #NonEmpty
	confirmation?:   #NonEmpty
	asks?:           [...#ObligationAsk]
	status?:         #DefinitionStatus
}

// #Principle is an enduring rule that guides decisions (TOGAF, ArchiMate);
// the policies that carry it out name it, never the reverse.
#Principle: {
	#RecordCore
	id:        =~"^PRIN-"
	title:     #NonEmpty
	statement: #NonEmpty
	status?:   #DefinitionStatus
}

// #PolicyClause is a numbered requirement of a policy, with an ID local to
// the policy (POL-X/1 names it).
#PolicyClause: {
	id:   #PartID
	text: #NonEmpty
}

// #Policy is a directive policy: numbered clauses that the guardrails carry
// out, and the principles it applies.
#Policy: {
	#RecordCore
	id:          =~"^POL-"
	title:       #NonEmpty
	statement?:  #NonEmpty
	clauses?:    [...#PolicyClause]
	principles?: [...#ModelRef]
	status?:     #DefinitionStatus
}

// #Guardrail is a checkable rule that carries out policy clauses
// (implements: POL-X/1, or a whole policy POL-X), with the evidence that
// shows it is met, the standards it points to and the checks that enforce it
// (enforcedBy: a process flow or step, a control, a requirement or any
// entity, local or alias::ID).
#Guardrail: {
	#RecordCore
	id:          =~"^GR-"
	title:       #NonEmpty
	statement:   #NonEmpty
	implements?: [...#PartRef]
	standards?:  [...#ModelRef]
	evidence?:   #NonEmpty
	enforcedBy?: [...#PartRef]
	status?:     #DefinitionStatus
}

// #DecisionLevel is a level of decision rights, ordered from the most local
// (order 1): who decides at it (roles) and when a decision belongs to it
// (appliesWhen).
#DecisionLevel: {
	#RecordCore
	id:      =~"^DRL-"
	title:   #NonEmpty
	order:   int & >=1
	roles?:  [...#OwnerRef]
	appliesWhen?: #NonEmpty
	status?:      #DefinitionStatus
}

#GovernanceDocument: {
	schemaVersion:   #SchemaVersion
	obligations?:    [...#Obligation]
	principles?:     [...#Principle]
	policies?:       [...#Policy]
	guardrails?:     [...#Guardrail]
	decisionLevels?: [...#DecisionLevel]
}
