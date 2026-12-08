// measures.cue validates the optional measures document, documents.measures
// in engmod.yml (#MeasuresDocument): the definitions of the measures that
// key results, leading indicators and need targets bind a #Target to
// (ADR-EMG-293). Observed values (a KPI series) stay outside the model.
package model

#Measure: {
	#RecordCore
	id:          =~"^MEAS-"
	title:       #NonEmpty
	unit:        #NonEmpty
	direction:   "up" | "down"
	kind?:       "leading" | "lagging"
	definition?: #NonEmpty
	formula?:    #NonEmpty
	window?:     #NonEmpty
	population?: #NonEmpty
	status?:     #DefinitionStatus
}

#MeasuresDocument: {
	schemaVersion: #SchemaVersion
	measures?: [...#Measure]
}
