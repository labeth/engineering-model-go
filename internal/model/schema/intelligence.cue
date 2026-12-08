// intelligence.cue validates the optional intelligence document,
// documents.intelligence in engmod.yml (#IntelligenceDocument): the curated
// sources, the evidence quoted from them, the signals, the trends they form
// and the scenarios built from the critical uncertainties (ADR-EMG-292). The
// raw inbox stays outside the model; a signal is promoted when a person
// accepts it as relevant.
package model

// #Source is a source the owner approved: a publisher, a document or a
// system, with its locator.
#Source: {
	#RecordCore
	id:        =~"^SRC-"
	title:     #NonEmpty
	kind?:     #NonEmpty
	locator?:  #NonEmpty
	approval?: #NonEmpty
	status?:   #DefinitionStatus
}

// #EvidenceItem is a verbatim quote of a source, where it is and the digest
// of the snapshot it was quoted from.
#EvidenceItem: {
	#RecordCore
	id:       =~"^EVD-"
	said:     #NonEmpty
	source:   #NonEmpty
	when:     #PeriodDate
	locator?: #NonEmpty
	sha256?:  =~"^[0-9a-f]{64}$"
	status?:  #EvidenceStatus
}

// #OriginKind is where a signal comes from: the loop that produced it.
#OriginKind: "market" | "competitor" | "technology" | "customer-dialogue" | "workshop" | "regulation" | "field-feedback" | "problem" | "incident" | "slo-breach" | "nonconformance" | "obsolescence" | "vulnerability" | "drift" | "pbl-performance"

// #Dismissal is why a signal was dismissed, by whom and when.
#Dismissal: {
	reason: #NonEmpty
	by:     #NonEmpty
	when:   #PeriodDate
}

#Signal: {
	#RecordCore
	id:         =~"^SIG-"
	said:       #NonEmpty
	source:     #NonEmpty
	when:       #PeriodDate
	origin?:    {kind: #OriginKind}
	dismissed?: #Dismissal
	status?:    #EvidenceStatus | "dismissed"
}

// #Radar places a trend on the radar: sector 0-5, ring 0-3, impact and
// uncertainty 1-5, critical uncertainties marked.
#Radar: {
	sector?:      int & >=0 & <=5
	ring?:        int & >=0 & <=3
	impact?:      number & >=1 & <=5
	uncertainty?: number & >=1 & <=5
	critical?:    bool
}

#Trend: {
	#RecordCore
	id:       =~"^TRD-"
	title:    #NonEmpty
	signals?: [...#ModelRef]
	radar?:   #Radar
	status?:  #EvidenceStatus
}

// #Scenario is a scenario built from two critical uncertainties, with the
// bets that hold in it.
#Scenario: {
	#RecordCore
	id:       =~"^SCN-"
	title:    #NonEmpty
	meaning?: #NonEmpty
	robust?:  [...#ModelRef]
	status?:  #EvidenceStatus
}

#IntelligenceDocument: {
	schemaVersion: #SchemaVersion
	sources?:   [...#Source]
	evidence?:  [...#EvidenceItem]
	signals?:   [...#Signal]
	trends?:    [...#Trend]
	scenarios?: [...#Scenario]
}
