// strategy.cue validates the optional strategy document, documents.strategy
// in engmod.yml (#StrategyDocument): vision, mission, the strategy kernel
// (diagnosis, guiding policy with its strategic choices, options and
// assessments), goals, objectives, key results and the capability phasing
// (ADR-EMG-293). A module of kind strategy requires it. Everything that is
// something we do (vision, mission, goal, objective) is a verb phrase whose
// parent is its end; statement.verb_first and coherence.means_end are
// reported by internal/validate.
package model

#Vision: {
	#RecordCore
	id:        =~"^VIS-"
	statement: #NonEmpty
	status?:   #DefinitionStatus
}

// #MissionPillar is a verb of the mission's statement and the strategic
// choice (CH-) of the guiding policy it is.
#MissionPillar: {
	verb:   #NonEmpty
	choice: #ModelRef
}

// #Mission is what the organisation does, continuously, to reach the vision
// it serves.
#Mission: {
	#RecordCore
	id:        =~"^MSN-"
	statement: #NonEmpty
	serves?:   #ModelRef
	pillars?:  [...#MissionPillar]
	status?:   #DefinitionStatus
}

// #Uncertainty is a Courtney level of residual uncertainty, 1 (a clear
// enough future) to 4 (true ambiguity).
#Uncertainty: int & >=1 & <=4

#Diagnosis: {
	#RecordCore
	id:                 =~"^DIAG-"
	statement:          #NonEmpty
	crux?:              #NonEmpty
	uncertainty?:       #Uncertainty
	uncertaintyReason?: #NonEmpty
	motivatedBy?:       [...#ModelRef]
	unknowns?:          [...#NonEmpty]
	status?:            #DefinitionStatus
}

// #StrategicChoice is a high-level choice of a guiding policy: what we do
// (statement) and what we deliberately do not do (notDoing).
#StrategicChoice: {
	id:         #StableID & =~"^CH-"
	title:      #NonEmpty
	statement?: #NonEmpty
	notDoing?:  #NonEmpty
	source?:    #NonEmpty
}

#GuidingPolicy: {
	#RecordCore
	id:         =~"^GPOL-"
	statement:  #NonEmpty
	will?:      [...#NonEmpty]
	willNot?:   [...#NonEmpty]
	addresses?: [...#ModelRef]
	serves?:    #ModelRef
	rules?:     [...#NonEmpty]
	choices?:   [...#StrategicChoice]
	status?:    #DefinitionStatus
}

// #OptionStatus is the ladder of an option of the choice.
#OptionStatus: "proposed" | "chosen" | "deferred" | "rejected" | "retired"

#Option: {
	#RecordCore
	id:        =~"^OPT-"
	statement: #NonEmpty
	kind?:     "research" | "capability-gap" | "blind-spot" | "measure" | "alignment"
	severity?: "low" | "medium" | "high"
	// about names the records the option is about (a strategy, a goal, a
	// business capability, any record).
	about?: [...#ModelRef]
	argument?: {
		dealWith?: #NonEmpty
		does?:     #NonEmpty
		why?:      #NonEmpty
	}
	evaluation?: {
		diagnosis?:     #NonEmpty
		cost?:          #NonEmpty
		risk?:          #NonEmpty
		reversibility?: #NonEmpty
	}
	outcome?: #NonEmpty
	status?:  #OptionStatus
}

// #Assessment is a risk or a load-bearing assumption of the choice, about
// the records it concerns.
#Assessment: {
	#RecordCore
	id:        =~"^ASMT-"
	statement: #NonEmpty
	kind:      "risk" | "assumption"
	about?:    [...#ModelRef]
	status?:   #EvidenceStatus
}

// #RAPID names who Recommends, Agrees, Performs, is Input and Decides.
#RAPID: {
	R?: #NonEmpty
	A?: #NonEmpty
	P?: #NonEmpty
	I?: #NonEmpty
	D?: #NonEmpty
}

// #StrategyKernel is a strategy: in its Rumelt form one diagnosis, one
// guiding policy, the chosen options and the coherent actions; in its
// published form a strategy at a level that serves a higher one. Both are
// optional, so one kind holds either form.
#StrategyKernel: {
	#RecordCore
	id:         =~"^STRAT-"
	statement:  #NonEmpty
	level?:     "enterprise" | "business-unit" | "functional"
	// serves names the record or records the strategy serves: one ID or a
	// list (a functional strategy may serve several business-unit ones).
	serves?: #ModelRef | [...#ModelRef]
	channels?:  [...#NonEmpty]
	diagnosis?: #ModelRef
	policy?:    #ModelRef
	choices?:   [...#ModelRef]
	actions?:   [...#ModelRef]
	decision?:  #ModelRef
	tier?:      int & >=0 & <=3
	rapid?:     #RAPID
	status?:    #DefinitionStatus
}

// #Drive is a cause-to-effect link from a goal or objective to its parent,
// with its strength 1 (weak) to 3 (strong).
#Drive: {
	to:        #ModelRef
	strength?: int & >=1 & <=3
}

#Goal: {
	#RecordCore
	id:           =~"^GOAL-"
	statement:    #NonEmpty
	kind?:        "outcome" | "enabler"
	drives?:      [...#Drive]
	refines?:     [...#ModelRef]
	motivatedBy?: [...#ModelRef]
	measuredBy?:  [...#Target]
	// dependsOn names the capabilities (CAP-, BCAP-) the goal depends on;
	// realizedBy the policies (POL-) that realise it.
	dependsOn?:  [...#ModelRef]
	realizedBy?: [...#ModelRef]
	status?:     #OutcomeStatus
}

// #CapabilityTarget is a capability an objective targets, a system
// capability (CAP-) or a business capability (BCAP-, ADR-EMG-296), and how
// well the capability fits it.
#CapabilityTarget: {
	capability: #ModelRef
	fit:        "direct" | "partial"
	status?:    #OutcomeStatus
}

#Objective: {
	#RecordCore
	id:           =~"^OBJ-"
	statement:    #NonEmpty
	drives?:      [...#Drive]
	motivatedBy?: [...#ModelRef]
	targets?:     [...#CapabilityTarget]
	// measure says in words how the objective is measured, when no measure
	// record (MEAS-) exists yet.
	measure?: #NonEmpty
	due?:     #PeriodDate
	status?:      #OutcomeStatus
}

// #ObservedValue is a value of a measure found at a date, with the evidence
// it rests on.
#ObservedValue: {
	value:     number
	when?:     #PeriodDate
	evidence?: #ModelRef
}

// #KeyResult is a named #Target on a measure, of a goal, objective or bet.
#KeyResult: {
	#RecordCore
	id:        =~"^KR-"
	title:     #NonEmpty
	of:        #ModelRef
	baseline?: #ObservedValue
	target:    #Target
	status?:   #OutcomeStatus
}

// #CapabilityIncrement is what of a capability is delivered in a phase, and
// the gap it closes.
#CapabilityIncrement: {
	#RecordCore
	id:         =~"^CINC-"
	title:      #NonEmpty
	capability: #ModelRef
	phase?:     #ModelRef
	gap?:       #ModelRef
	status?:    #OutcomeStatus
}

// #CapabilityPhase is a period of the capability phasing.
#CapabilityPhase: {
	#RecordCore
	id:      =~"^CPH-"
	title:   #NonEmpty
	from?:   #PeriodDate
	to?:     #PeriodDate
	status?: #DefinitionStatus
}

#StrategyDocument: {
	schemaVersion: #SchemaVersion
	visions?:      [...#Vision]
	missions?:     [...#Mission]
	diagnoses?:    [...#Diagnosis]
	policies?:     [...#GuidingPolicy]
	options?:      [...#Option]
	assessments?:  [...#Assessment]
	strategies?:   [...#StrategyKernel]
	goals?:        [...#Goal]
	objectives?:   [...#Objective]
	keyResults?:   [...#KeyResult]
	increments?:   [...#CapabilityIncrement]
	phases?:       [...#CapabilityPhase]
}
