// common.cue validates no model file on its own: it holds the types that two
// or more model files use (schema version, string lists, IDs, evidence, actors,
// acceptance records).
package model

#SchemaVersion: 3

#StringList: [...string]

#Evidence: {
	path?:        string
	description?: string
}

#Actor: {
	id?:          string
	name?:        string
	description?: string
}

#NonEmpty: string & !=""

#StableID: #NonEmpty & =~"^[A-Z][A-Z0-9-]*$"

#ExactVersion: #NonEmpty & =~"^v(0|[1-9][0-9]*)\\.(0|[1-9][0-9]*)\\.(0|[1-9][0-9]*)(-[0-9A-Za-z.-]+)?(\\+[0-9A-Za-z.-]+)?$"

// #AcceptanceRecord is the evidence that a person accepted a decision, a risk
// or a threat scenario (REQ-EMG-230). independence is author or other-person
// (REQ-EMG-239); revision is the full git tree or commit SHA
// the acceptance applies to. The validator checks the values.
// The rules of the record are in the comment of #Risk.
#AcceptanceRecord: {
	actor?:        string
	date?:         string
	statement?:    string
	decisionRef?:  string
	role?:         string
	revision?:     string
	independence?: string
}

// The building blocks of the strategy documents (ADR-EMG-293): needs,
// intelligence, strategy, measures, roadmap, capacity and traceLinks. They
// hold durable, reviewable intent; volatile state (a signal inbox, task
// state, KPI series) stays outside the model and is referenced by ID.
//
// Every record ID starts with the prefix of its kind, and the prefix
// registry of the authoring contract (stableIdentifiers.registry) lists
// them: needs STK- SN- GAP-; intelligence SRC- EVD- SIG- TRD- SCN-; strategy
// VIS- MSN- DIAG- GPOL- CH- OPT- ASMT- STRAT- GOAL- OBJ- KR- CINC- CPH-;
// measures MEAS-; roadmap INI- BET- MS- WP- HO- (buckets by their own id);
// capacity TEAM- SKILL- PI- CAPP-; traceLinks LNK- (shared with reqLinks).
// NSET- MIS- CRD- CMP- CMO- TEC- OPP- THEME- PRIN- POL- INT- WS- are reserved
// for planned kinds. The registry keeps clear of prefixes in use elsewhere:
// a process phase is PH-, so a capability phase is CPH-; a threat
// assumption is ASM-, so a strategy assumption is an ASMT- assessment. An ID
// of any document with a registry prefix that belongs to another document,
// or is reserved, is model.prefix_reserved (warn in v0.17, enforce-new in
// v0.18, enforced since v0.19).
//
// The references between records are checked by internal/validate:
// strategy.duplicate_id, strategy.reference_unknown (a field takes the
// prefixes of its kind; an ID nothing defines; a bucket not in the roadmap;
// a decision not in the decisions), strategy.dependency_undeclared and, in
// the composed pass, strategy.reference_unpublished. statement.verb_first
// and coherence.means_end are warnings on the wording and the drives ladder.

// #ModelRef is a reference to an entity with a stable ID, of this module
// (GOAL-X) or of a dependency (alias::CAP-X). A record of this module is
// referenced without an alias; alias:: names a dependency declared in
// engmod.yml, whose selected publications expose the ID.
#ModelRef: #NonEmpty & =~"^([a-z][a-z0-9-]*::)?[A-Z][A-Z0-9-]*$"

// #PeriodDate is a calendar date, a month or a year (YYYY-MM-DD, YYYY-MM,
// YYYY): a strategy target is often due in a month, not on a day.
#PeriodDate: #NonEmpty & =~"^[0-9]{4}(-(0[1-9]|1[0-2])(-(0[1-9]|[12][0-9]|3[01]))?)?$"

// #InfoClass is the information class of a record: a level of the class
// ladder of the environment, and optional axes. The ladder itself is not
// part of the engine.
#InfoClass: {
	level:          #NonEmpty
	scheme?:        #NonEmpty
	exportControl?: #NonEmpty
	owner?:         #NonEmpty
	releasability?: [...#NonEmpty]
	needToKnow?:    [...#NonEmpty]
}

// #Provenance says who wrote a record: a person or an agent (createdBy),
// for whom, in which agent role and run, and the evidence it rests on.
#Provenance: {
	createdBy:   #NonEmpty
	onBehalfOf?: #NonEmpty
	agentRole?:  #NonEmpty
	run?:        #NonEmpty
	sources?:    [...#ModelRef]
}

// #Target is a number to reach on a measure: a key result, a leading
// indicator or a need's acceptance level. op compares the observed value to
// threshold.
#Target: {
	measure:     #ModelRef
	threshold?:  number
	objective?:  number
	op?:         "<" | "<=" | "=" | ">=" | ">"
	baseline?:   number
	unit?:       #NonEmpty
	due?:        #PeriodDate
	conditions?: string
}

// #Scope is what a record is about: an entity of a system model (a
// capability, a system), optionally its level and the repository that holds
// the work.
#Scope: {
	subject: #ModelRef
	level?:  #NonEmpty
	repo?:   #NonEmpty
}

// #RecordCore is what every record of the strategy documents carries: its
// ID, its information class and the optional common fields. A document's
// own definition narrows the ID to its prefix and sets the status ladder.
#RecordCore: {
	id:           #StableID
	infoClass:    #InfoClass
	title?:       #NonEmpty
	statement?:   #NonEmpty
	owner?:       #NonEmpty
	source?:      #NonEmpty
	when?:        #PeriodDate
	evidencedBy?: [...#ModelRef]
	provenance?:  #Provenance
	scope?:       #Scope
	horizon?:     #StableID
	notes?:       string
}

// The status ladders of the strategy records. A record an agent writes is
// proposed; a person moves it on.
#DefinitionStatus: "proposed" | "approved" | "retired" | "rejected"
#EvidenceStatus:   "proposed" | "accepted" | "retired" | "rejected"
#OutcomeStatus:    "proposed" | "approved" | "active" | "achieved" | "missed" | "stopped" | "retired" | "rejected"
