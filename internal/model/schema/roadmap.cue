// roadmap.cue validates the optional roadmap document, documents.roadmap in
// engmod.yml (#RoadmapDocument): the horizon buckets, initiatives, bets,
// milestones, work packages and hand-offs (ADR-EMG-293). Task state and
// percent done stay outside the model.
package model

// #Bucket is a horizon guardrail bucket for capacity (run and sustain,
// strategy, options, enablers, mandatory) with the share it targets. A
// record's horizon names a bucket.
#Bucket: {
	id:           #StableID
	title:        #NonEmpty
	targetPct?:   number & >=0 & <=100
	description?: #NonEmpty
}

// #Column is the roadmap column of a work package or a planning interval.
#Column: "Now" | "Next" | "Later"

// #Advance is an X-matrix correlation of an initiative to an objective.
#Advance: {
	ref:          #ModelRef
	correlation?: "strong" | "medium" | "weak"
}

#Initiative: {
	#RecordCore
	id:           =~"^INI-"
	title:        #NonEmpty
	outcome:      #NonEmpty
	// owner is optional in the schema; an initiative without one is
	// ownership.owner_missing, keyed by the tier.
	owner?:       #NonEmpty
	changeType?:  "technical" | "adaptive"
	uncertainty?: #Uncertainty
	advances?:    [...#Advance]
	orgArea?:     #NonEmpty
	enables?:     [...#ModelRef]
	stacey?: {
		agreement?: number
		certainty?: number
	}
	impact?:     number
	governance?: #NonEmpty
	status?:     #OutcomeStatus
}

// #Indicator is a leading indicator of a bet on a measure.
#Indicator: {
	statement:  #NonEmpty
	measuredBy: #Target
}

// #BetScore holds the Cost-of-Delay inputs of a bet's rank.
#BetScore: {
	value?:           int
	timeCriticality?: int
	riskReduction?:   int
	confidence?:      number & >=0 & <=1
	confidenceLabel?: #NonEmpty
}

#Bet: {
	#RecordCore
	id:              =~"^BET-"
	title:           #NonEmpty
	partOf:          #ModelRef
	hypothesis:      #NonEmpty
	indicators:      [...#Indicator]
	killCriteria:    #NonEmpty
	goal?:           #ModelRef
	mandatory?:      bool
	onHold?:         bool
	dependsOn?:      [...#ModelRef]
	tier?:           int & >=0 & <=3
	orgArea?:        #NonEmpty
	enables?:        [...#ModelRef]
	score?:          #BetScore
	monthsToImpact?: number
	uncertainty?:    number
	impact?:         number
	status?:         #OutcomeStatus
}

#Milestone: {
	#RecordCore
	id:      =~"^MS-"
	title:   #NonEmpty
	kind:    "gate" | "review" | "bid" | "delivery"
	due:     #PeriodDate
	status?: #OutcomeStatus
}

// #DemandHours are the human hours a work package needs of one skill, p50
// and p85, review included.
#DemandHours: {
	skill: #ModelRef
	kind?: #NonEmpty
	p50?:  number & >=0
	p85?:  number & >=0
}

// #AgentSpend is the agent spend envelope of a work package.
#AgentSpend: {
	estimate?: number & >=0
	cap?:      number & >=0
	currency?: #NonEmpty
}

#Demand: {
	hours?: [...#DemandHours]
	agent?: #AgentSpend
}

// #AcceptanceCriterion is how a work package or hand-off is accepted: the
// verification method and the kind of evidence it needs.
#AcceptanceCriterion: {
	id:                  #NonEmpty
	verificationMethod?: "analysis" | "demonstration" | "inspection" | "review" | "test"
	evidenceKind?:       #NonEmpty
	refs?:               [...#ModelRef]
}

#WorkPackage: {
	#RecordCore
	id:          =~"^WP-"
	title:       #NonEmpty
	outcome:     #NonEmpty
	scope:       #Scope
	partOf?:     #ModelRef
	discipline?: #NonEmpty
	demand?:     #Demand
	acceptance?: [...#AcceptanceCriterion]
	column?:     #Column
	milestone?:  #ModelRef
	onHold?:     bool
	status?:     #OutcomeStatus
}

// #Handoff is a hand-off cut from an approved work package to the
// repository that receives the work, with its pinned trace.
#Handoff: {
	#RecordCore
	id:            =~"^HO-"
	title:         #NonEmpty
	workPackage:   #ModelRef
	receivingRepo: #NonEmpty
	trace?:        [...#ModelRef]
	acceptance?:   [...#AcceptanceCriterion]
	team?:         #ModelRef
	status?:       #OutcomeStatus
}

#RoadmapDocument: {
	schemaVersion: #SchemaVersion
	buckets?:      [...#Bucket]
	initiatives?:  [...#Initiative]
	bets?:         [...#Bet]
	milestones?:   [...#Milestone]
	workPackages?: [...#WorkPackage]
	handoffs?:     [...#Handoff]
}
