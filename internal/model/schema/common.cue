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

// The building blocks of the record documents: the strategy documents
// (ADR-EMG-293: needs, intelligence, strategy, measures, roadmap, capacity
// and traceLinks) and the enterprise and governance documents (ADR-EMG-294).
// They hold durable, reviewable intent; volatile state (a signal inbox, task
// state, KPI series) stays outside the model and is referenced by ID.
//
// Every record ID starts with the prefix of its kind, and the prefix
// registry of the authoring contract (stableIdentifiers.registry) lists
// them: needs STK- SN- GAP-; intelligence SRC- EVD- SIG- TRD- SCN-; strategy
// VIS- MSN- DIAG- GPOL- CH- OPT- ASMT- STRAT- GOAL- OBJ- KR- CINC- CPH-;
// measures MEAS-; roadmap INI- BET- MS- WP- HO- (buckets by their own id);
// capacity TEAM- SKILL- PI- CAPP-; traceLinks LNK- (shared with reqLinks);
// enterprise BCM- BCAP- VS- DD- ORG- APP-; governance OBL- PRIN- POL- GR-
// DRL-. NSET- MIS- CRD- CMP- CMO- TEC- OPP- THEME- INT- WS- are reserved for
// planned kinds. The registry keeps clear of prefixes in use elsewhere:
// a process phase is PH-, so a capability phase is CPH-; a threat
// assumption is ASM-, so a strategy assumption is an ASMT- assessment. An ID
// of any document with a registry prefix that belongs to another document,
// or is reserved, is model.prefix_reserved (warn in v0.17, enforce-new in
// v0.18, enforced since v0.19).
//
// The references between records, of every record document and of the
// fields of other documents that name a record (a decision's authority, a
// standard's owner, a data object's domain), are checked by internal/validate:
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

// #PartRef is a reference to a record or to a part of it that has an ID
// local to the record: a stage of a value stream (VS-X/STAGE), a clause of a
// policy (POL-X/1), local or of a dependency (alias::VS-X/STAGE). A record
// that a publication exposes exposes its parts.
#PartRef: #NonEmpty & =~"^([a-z][a-z0-9-]*::)?[A-Z][A-Z0-9-]*(/[A-Z0-9][A-Z0-9-]*)?$"

// #PartID is the ID of a part of a record (a stage, a policy clause), local
// to the record: 1, DEFINE, STAGE-2.
#PartID: #NonEmpty & =~"^[A-Z0-9][A-Z0-9-]*$"

// #OwnerRef names the one accountable owner of a record: a role (ROLE-), an
// organisational unit (ORG-), a team (TEAM-), an actor (ACT-) or a
// stakeholder (STK-), of this model or alias::ID of a dependency. The
// enterprise and governance records, the decision authority and the
// standards of origin organisation take it; the validator reports one that
// names nothing (strategy.reference_unknown) and a kind or level that needs
// an owner and has none, set or inherited (ownership.owner_missing,
// ADR-EMG-295).
#OwnerRef: #ModelRef

// #ExtRef is the identity of a record in the system it was first recorded
// in: the system, the kind of record there, its own reference (a path, a
// slug, a number) and optionally the version read and a URI. The record's
// stable ID is minted once from it and never derived again, so a record
// regrouped in its source keeps its ID; the source reference stays
// searchable (ADR-EMG-294).
#ExtRef: {
	system:   #NonEmpty & =~"^[a-z][a-z0-9-]*$"
	kind:     #NonEmpty
	ref:      #NonEmpty
	version?: #NonEmpty
	uri?:     #NonEmpty
}

// #XRef is an opaque reference to a record of another environment, at an
// information class this model may not hold: the environment and the ID
// there. Nothing resolves it and nothing of the record comes back; it only
// says that the record exists (ADR-EMG-294).
#XRef: {
	env: #NonEmpty & =~"^[a-z][a-z0-9-]*$"
	id:  #NonEmpty
}

// #PeriodDate is a calendar date, a month or a year (YYYY-MM-DD, YYYY-MM,
// YYYY): a strategy target is often due in a month, not on a day.
#PeriodDate: #NonEmpty & =~"^[0-9]{4}(-(0[1-9]|1[0-2])(-(0[1-9]|[12][0-9]|3[01]))?)?$"

// #SourceLink is a source a record cites: its label and, optionally, where
// it is (a URL or a path).
#SourceLink: {
	label: #NonEmpty
	url?:  #NonEmpty
}

// #KeyDate is a date that matters to a record, with what happens on it.
#KeyDate: {
	date: #PeriodDate
	text: #NonEmpty
}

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

// #RecordCore is what every record of the record documents carries: its
// ID, its information class and the optional common fields. A document's
// own definition narrows the ID to its prefix and sets the status ladder.
// owner is free text or an #OwnerRef; the enterprise and governance records
// resolve it when it is an ID. extRef is the record's identity in its source
// system and xrefs are opaque references to records of other environments.
#RecordCore: {
	id:           #StableID
	infoClass:    #InfoClass
	title?:       #NonEmpty
	statement?:   #NonEmpty
	owner?:       #NonEmpty
	source?:      #NonEmpty
	extRef?:      #ExtRef
	xrefs?:       [...#XRef]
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
