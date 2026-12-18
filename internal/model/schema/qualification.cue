// qualification.cue validates the optional qualification document,
// documents.qualification in engmod.yml (#QualificationDocument,
// ADR-EMG-338), and holds the types only that document uses. The document
// says what a product (a line replaceable unit, a hardware item of kind
// lru) must be qualified to and what was shown on which configuration: the
// certification basis of the product (CB-*), its environment, EMC and power
// profiles (ENV-*) with their conditions per standard clause, and the
// qualification items (QI-*), one row of the qualification matrix each.
//
// The model holds the skeleton that the design checks and change decisions
// read and links the rest: a standard is a #Standard catalog of clause IDs
// and short titles of ours, never its text; a tailored level is a number
// only for a quantity a check reads (temperature, altitude, supply
// transients), everything else is a levelRef to the document; evidence
// above the information class of the model is an #XRef, existence only.
// The model is not the record of qualified status: the record is the
// product life-cycle system, the signed reports and the authority's
// acceptance. An item is a stable identity (its requirements, condition,
// method and scope) with the runs on the configurations it was run on; only
// a person records a passed, passed_with_deviation or failed run
// (acceptedBy), an agent writes claimed. suspect and carried over are never
// written: the engine derives them by comparing a run's configuration with
// the current one. A delta records how a person disposed of the items a
// change made suspect; the sensitivity table proposes a disposition per
// change kind and family, which a person confirms in the delta.
package model

// #QualificationDocument is the qualification document. ladders gives the
// order, low to high, of the information classes and of the export classes
// the checks compare: the ladders are the organisation's vocabulary, not
// the engine's.
#QualificationDocument: {
	schemaVersion: #SchemaVersion
	qualification: {
		ladders?: #QualificationLadders
		bases?: [...#CertificationBasis]
		profiles?: [...#EnvironmentProfile]
		items?: [...#QualificationItem]
		deltas?: [...#QualificationDelta]
		sensitivity?: [...#Sensitivity]
	}
}

// #QualificationLadders are the information classes (for example CU, CR,
// CC, XC) and the export classes the organisation orders, low to high.
#QualificationLadders: {
	infoClass?: [...#NonEmpty]
	exportClass?: [...#NonEmpty]
}

// #CertificationBasis is what a product must be qualified to, and for whom:
// the product (a hardware item, normally of kind lru), the contract
// obligation (OBL-* of class contract), the domain (ground_vehicle, naval,
// airborne, ground_fixed, man_portable, munition, space or the
// organisation's own word), the authority that accepts, the standards with
// their editions (each a STD-* catalog, local or alias::, and the profile
// that tailors it), the safety standard and level, the workmanship class,
// the derating policy (a DEC-* decision), the parts policy, the product's
// export determination and the current baseline of the product: its
// revision and the firmware version of each unit, which the configurations
// of the items are compared with (the boards' current revisions and release
// manifests come from the electronics document).
#CertificationBasis: {
	#RecordCore
	id:          =~"^CB-"
	product:     #NonEmpty
	obligation?: #ModelRef
	domain:      #NonEmpty
	authority?:  #NonEmpty
	standards: [...#BasisStandard]
	safety?:      #BasisSafety
	workmanship?: #Workmanship
	derating?:    #ModelRef
	partsPolicy?: #PartsPolicy
	export?:      #ExportDetermination
	baseline?:    #ProductBaseline
	sources?: [...#ExtRef]
}

// #BasisStandard is a standard of a certification basis: the catalog
// (STD-*), the edition the contract names and the profile (ENV-*) that
// tailors it.
#BasisStandard: {
	standard: #ModelRef
	edition?: #NonEmpty
	profile?: #NonEmpty
}

// #BasisSafety is the safety standard and the level of a product (a DO-254
// DAL, a MIL-STD-882E software control category).
#BasisSafety: {
	standard?: #ModelRef
	level?:    #NonEmpty
}

// #Workmanship is the workmanship class of a product or board and the
// standards of assembly, acceptability and the bare board.
#Workmanship: {
	class:          #NonEmpty
	assembly?:      #NonEmpty
	acceptability?: #NonEmpty
	pcb?:           #NonEmpty
}

// #PartsPolicy is the parts policy of a basis: the decision that sets it,
// the approved parts list in the system that holds it and whether parts
// from a broker may be used (with a decision on the part).
#PartsPolicy: {
	decision?:      #ModelRef
	list?:          #ExtRef
	brokerAllowed?: bool
}

// #ExportDetermination is an export classification: the jurisdiction, the
// class (pending or not-set while there is none) and its basis: vendor (the
// vendor's statement, evidence only) or trade_compliance (the
// determination of the trade compliance function, by its reference). No
// agent determines an export class.
#ExportDetermination: {
	jurisdiction?: #NonEmpty
	class:         #NonEmpty
	basis:         "vendor" | "trade_compliance"
	ref?:          #ExtRef
}

// #ProductBaseline is the current configuration of a product as far as the
// electronics document does not hold it: the product revision, the
// firmware version of each unit and the enclosure (its drawing and
// revision in the system that holds it).
#ProductBaseline: {
	revision?: #NonEmpty
	firmware?: [...#FirmwareVersion]
	enclosure?: #ExtRef
}

// #FirmwareVersion is the version (and optionally the image digest) of the
// firmware of a functional unit.
#FirmwareVersion: {
	unit:    #NonEmpty
	version: #NonEmpty
	digest?: #NonEmpty
}

// #EnvironmentProfile is an environment, EMC or power profile of a basis:
// the hardware items, boards or hardware interfaces it applies to, the
// life-cycle phases and the conditions per standard clause.
#EnvironmentProfile: {
	#RecordCore
	id:    =~"^ENV-"
	kind:  "environment" | "emc" | "power"
	basis: #NonEmpty
	appliesTo?: [...#NonEmpty]
	phases?: [...#LifecyclePhase]
	sources?: [...#ExtRef]
	conditions: [...#Condition]
}

// #LifecyclePhase is a phase of the life-cycle environmental profile.
#LifecyclePhase: "storage" | "transport" | "handling" | "operation" | "maintenance"

// #Condition is one condition of a profile, with an ID local to the profile
// (ENV-X/TEMP-OP-LOW): the clauses of the standards (STD-X/CLAUSE, local or
// alias::; one condition may span two), the procedure, the category (a
// DO-160 category, a MIL-STD-461 platform row, a MIL-STD-1275 mode), the
// phase, the quantity a check reads, the reference to where the tailored
// level is (often restricted: an xref), the requirements derived from it
// and the external hardware interfaces it applies to (EMC and power). A
// condition tailored out has applicable: false with the reason and the
// decision where it was agreed; without a reason it is
// qualification.condition_uncovered.
#Condition: {
	id:     #PartID
	title?: #NonEmpty
	clauses?: [...#ClauseRef]
	procedure?: #NonEmpty
	category?:  #NonEmpty
	phase?:     #LifecyclePhase
	quantity?:  #ConditionQuantity
	levelRef?:  #QualEvidence
	requirements?: [...#NonEmpty]
	ports?: [...#NonEmpty]
	applicable?: bool
	reason?:     #NonEmpty
	decision?:   #ModelRef
}

// #ConditionQuantity is a number a check reads: an air temperature in
// degrees Celsius, an altitude in metres or feet, a supply transient level
// in volts, with min, max or both.
#ConditionQuantity: {
	kind: "temperature" | "altitude" | "supply_transient"
	unit: #NonEmpty
	min?: number
	max?: number
	if kind == "temperature" {
		unit: "degC" | "°C"
	}
	if kind == "altitude" {
		unit: "m" | "ft"
	}
	if kind == "supply_transient" {
		unit: "V"
	}
}

// #QualificationItem is one row of the qualification matrix, a stable
// identity: the condition (ENV-X/ID) and requirements it closes, the clause
// (the condition's first when absent), the method, its scope (a board, BRD-*,
// whose changes alone make it suspect, else the whole product; a port, an
// external HWIF-*, for a per-port EMC or power item), its sensitivity
// family (emc-conducted, thermal, mechanical, ...; else the family of its
// clause in the standard catalog) and the runs on the configurations it was
// run on, in order. An item without runs is planned.
#QualificationItem: {
	#RecordCore
	id:         =~"^QI-"
	condition?: #NonEmpty
	requirements: [...#NonEmpty]
	clause?:    #ClauseRef
	method:     "test" | "analysis" | "similarity" | "inspection" | "demonstration"
	board?:     #NonEmpty
	port?:      #NonEmpty
	family?:    #NonEmpty
	similarTo?: #NonEmpty
	runs?: [...#QualificationRun]
}

// #QualificationRun is one run of an item on a configuration: its status,
// who ran or recorded it (a person, an agent or a tool, with their role),
// the date, the evidence pinned by revision, the deviation of a
// passed_with_deviation run (with its request for deviation or waiver), the
// levels actually reached (envelope, for a later similarity argument), the
// statement of what was shown, the result a tool gave for engine-run
// evidence (toolResult, a tool's run only) and, for passed,
// passed_with_deviation and failed, the acceptance of the person who set it
// (qualification.result_unaccepted without it).
#QualificationRun: {
	configuration?: #QualifiedConfiguration
	status:         #RunStatus
	by!:            #RunBy
	date?:          #ISODate
	evidence?: [...#QualEvidence]
	deviation?: #RunDeviation
	envelope?: [...#ConditionQuantity]
	statement?:  #NonEmpty
	toolResult?: "pass" | "fail"
	acceptedBy?: #AcceptanceRecord
	if status == "passed_with_deviation" {
		deviation: #RunDeviation
	}
	if by.kind != _|_ if by.kind != "tool" {
		toolResult?: error("only a tool's run (by.kind: tool) has a toolResult")
	}
}

// #RunStatus is the status a run is written with; suspect and carried over
// are derived.
#RunStatus: "planned" | "claimed" | "passed" | "passed_with_deviation" | "failed"

// #RunBy is who ran or recorded a run: a person, an agent or a tool, who
// (a login, a name, an agent or tool and its version) and their role.
#RunBy: {
	kind:  "person" | "agent" | "tool"
	who:   #NonEmpty
	role?: #NonEmpty
}

// #RunDeviation is how the tested unit or the test departed from what was
// asked, and the request for deviation or waiver that accepts it.
#RunDeviation: {
	text: #NonEmpty
	ref?: #ExtRef
}

// #QualifiedConfiguration is the configuration a run ran on: the product
// (HW-*) and its revision, each board with its revision and the sha256 of
// its release manifest, the firmware version of each unit, the enclosure
// (drawing and revision), the deviations of the tested unit from the
// baseline and its serials (an xref when restricted).
#QualifiedConfiguration: {
	item:      #NonEmpty
	revision?: #NonEmpty
	boards?: [...#QualifiedBoard]
	firmware?: [...#FirmwareVersion]
	enclosure?: #ExtRef
	deviations?: [...#NonEmpty]
	units?: #XRef
}

// #QualifiedBoard is a board of a configuration: its revision and the
// sha256 of the manifest.json of its release (sha256:<64 hex>).
#QualifiedBoard: {
	board:     #NonEmpty
	revision:  #NonEmpty
	manifest?: #NonEmpty & =~"^sha256:[0-9a-f]{64}$"
}

// #QualEvidence is a piece of evidence or the place of a tailored level,
// with a label of what it is: a record in another system (extRef, pinned by
// version), a file of the repository (path, with its sha256), or an xref
// when it is above the information class of the model (existence only,
// nothing resolves it), and the information class of the evidence itself.
#QualEvidence: {
	what?:      #NonEmpty
	extRef?:    #ExtRef
	path?:      #NonEmpty
	sha256?:    #NonEmpty & =~"^[0-9a-f]{64}$"
	xref?:      #XRef
	infoClass?: #InfoClass
}

// #QualificationDelta is how a person disposed of the items a change made
// suspect: the change proposal (its reference and class in the system that
// holds it), the configuration the change led to, and per item the
// disposition (unaffected, analysis or similarity carry its last result
// over to that configuration; retest leaves it suspect) with its rationale
// and evidence. The changes and the proposed dispositions are computed by
// the engine and never stored here. Only a delta that a person accepted
// (acceptedBy) carries results over.
#QualificationDelta: {
	#RecordCore
	id:             =~"^DELTA-"
	change?:        #ExtRef
	configuration?: #QualifiedConfiguration
	dispositions: [...#DeltaDisposition]
	acceptedBy?: #AcceptanceRecord
}

// #DeltaDisposition is the disposition of one item in a delta.
#DeltaDisposition: {
	item:        #NonEmpty
	disposition: #QualDisposition
	rationale:   #NonEmpty
	evidence?: [...#QualEvidence]
}

// #QualDisposition is how a change affects an item.
#QualDisposition: "unaffected" | "analysis" | "similarity" | "retest"

// #Sensitivity is a row of the change-sensitivity table that an owner
// accepts: for a change kind (with an optional qualifier, such as a power
// or clock block) and a sensitivity family, the disposition the engine
// proposes for a suspect item; a person confirms or changes it in a delta.
// Only an accepted row (acceptedBy) proposes.
#Sensitivity: {
	#RecordCore
	id:          =~"^SENS-"
	change:      #ChangeKind
	qualifier?:  #NonEmpty
	family:      #NonEmpty
	disposition: #QualDisposition
	rationale?:  #NonEmpty
	acceptedBy?: #AcceptanceRecord
}

// #ChangeKind is a kind of change of a configuration: the engine derives
// product_revision, board_revision, firmware and enclosure from the
// configurations; the finer kinds come from the release manifest diff.
#ChangeKind: "product_revision" | "board_revision" | "firmware" | "enclosure" |
	"part_substitution" | "part_pcn" | "layout" | "stackup" | "schematic" | "mechanical" |
	"connector_cable" | "material_finish" | "coating" | "solder_alloy" | "manufacturing_site" | "environment"
