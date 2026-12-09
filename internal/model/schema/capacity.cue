// capacity.cue validates the optional capacity document, documents.capacity
// in engmod.yml (#CapacityDocument): teams, the skill taxonomy, planning
// intervals and the capacity plan of each unit per interval (ADR-EMG-293).
// There are no person records: a team declares its hours, a parent unit
// rolls them up.
package model

// #Team is a team; its parent is a team or an organisational unit (ORG-,
// the enterprise document, ADR-EMG-294).
#Team: {
	#RecordCore
	id:      =~"^TEAM-"
	title:   #NonEmpty
	parent?: #ModelRef
	status?: #DefinitionStatus
}

#Skill: {
	#RecordCore
	id:      =~"^SKILL-"
	title:   #NonEmpty
	status?: #DefinitionStatus
}

#PlanningInterval: {
	#RecordCore
	id:      =~"^PI-"
	title:   #NonEmpty
	from:    #PeriodDate
	to:      #PeriodDate
	column?: #Column
	status?: #DefinitionStatus
}

// #CapacityPlan is the hours of one unit in one interval per skill, and how
// they split over the buckets of work.
#CapacityPlan: {
	#RecordCore
	id:        =~"^CAPP-"
	title:     #NonEmpty
	unit:      #ModelRef
	interval:  #ModelRef
	hours:     {[=~"^SKILL-"]: number & >=0}
	split?:    {[#NonEmpty]: number & >=0}
	pooled?:   bool
	declared?: bool
	basis?:    #NonEmpty
	status?:   #DefinitionStatus
}

#CapacityDocument: {
	schemaVersion: #SchemaVersion
	teams?:     [...#Team]
	skills?:    [...#Skill]
	intervals?: [...#PlanningInterval]
	plans?:     [...#CapacityPlan]
}
