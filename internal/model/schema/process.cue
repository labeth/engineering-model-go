// process.cue validates the process document, documents.process in engmod.yml
// (#ProcessDocument), and holds the types the process and method documents
// share (ADR-EMG-264). The document holds definitions only: flows, steps,
// roles, tools, artifact types, standards catalogs and statements of
// applicability; never a run of a flow, a measurement or a product
// identifier. Cross-document rules (unknown references, RAPID, automation
// levels, mapping confirmations) are reported by internal/validate.
package model

// #ProcessAlias is a dependency alias, as in engmod.yml dependencies.
#ProcessAlias: =~"^[a-z][a-z0-9-]*$"

// #ProcessRef is a reference to an entity with a stable ID, local (ROLE-X)
// or of a dependency (alias::ROLE-X).
#ProcessRef: #NonEmpty & =~"^([a-z][a-z0-9-]*::)?[A-Z][A-Z0-9-]*$"

// #StepID is the ID of a step or criterion, local to its flow or step.
#StepID: #NonEmpty & =~"^[A-Z0-9][A-Z0-9-]*$"

// #StepRef is a step: STEP of the same flow, FLOW/STEP or alias::FLOW/STEP.
#StepRef: #NonEmpty & =~"^(([a-z][a-z0-9-]*::)?[A-Z][A-Z0-9-]*/)?[A-Z0-9][A-Z0-9-]*$"

// #FlowTarget is the target of a subflow or hand-off: a flow, or a step of
// a flow, local or of a dependency.
#FlowTarget: #NonEmpty & =~"^([a-z][a-z0-9-]*::)?[A-Z][A-Z0-9-]*(/[A-Z0-9][A-Z0-9-]*)?$"

// #ClauseID is a clause or control ID in the standard's own form (8.3.3,
// A.8.32, PO.1.2, BUILD-L1); no "/" and no "::".
#ClauseID: #NonEmpty & =~"^[A-Za-z0-9][A-Za-z0-9.()_-]*$"

// #ClauseRef is a clause: CLAUSE or STD-X/CLAUSE, local or alias::.
#ClauseRef: #NonEmpty & =~"^([a-z][a-z0-9-]*::)?([A-Z][A-Z0-9-]*/)?[A-Za-z0-9][A-Za-z0-9.()_-]*$"

// #FlowVersion is the semantic version of a flow (MAJOR.MINOR.PATCH).
#FlowVersion: #NonEmpty & =~"^(0|[1-9][0-9]*)\\.(0|[1-9][0-9]*)\\.(0|[1-9][0-9]*)$"

// #EventType names the type of an event, never an event of a run.
#EventType: #NonEmpty & =~"^[A-Za-z0-9][A-Za-z0-9._/-]*$"

#ISODate: #NonEmpty & =~"^[0-9]{4}-[0-9]{2}-[0-9]{2}$"

#RoleKind: "person" | "agent" | "ci"

#AutomationLevel: "A0" | "A1" | "A2" | "A3" | "A4"

#StepKind: "action" | "decision" | "checkpoint" | "ci-check" | "subflow" | "handoff"

#MappingRelation: "satisfies" | "contributes" | "evidences"

#MappingStatus: "proposed" | "confirmed" | "retired"

#Applies: {
	from?:    #Tier
	bundles?: [...#Bundle]
}

#ProcessPhase: {
	id:           #StableID & =~"^PH-"
	title:        #NonEmpty
	description?: string
}

#ProcessRole: {
	id:           #StableID & =~"^ROLE-"
	title:        #NonEmpty
	kind:         #RoleKind
	description?: string
}

#ProcessTool: {
	id:           #StableID & =~"^TOOL-"
	title:        #NonEmpty
	description?: string
	url?:         #NonEmpty
}

#ArtifactLink: {
	tool: #ProcessRef
	url:  #NonEmpty
}

#ArtifactType: {
	id:           #StableID & =~"^ATY-"
	title:        #NonEmpty
	description?: string
	owner?:       #ProcessRef
	openIn?:      [...#ArtifactLink]
	notLinkable?: #NonEmpty
}

#StandardClause: {
	id:        #ClauseID
	title:     #NonEmpty
	group?:    string
	previous?: #ClauseID
}

#Standard: {
	id:           #StableID & =~"^STD-"
	title:        #NonEmpty
	edition:      #NonEmpty
	href?:        #NonEmpty
	description?: string
	clauses:      [...#StandardClause]
}

#ClauseNotApplicable: {
	clauses: [#ClauseID, ...#ClauseID]
	reason?: string
	owner?:  #ProcessRef
	agreed?: bool
}

#ClauseExternal: {
	clauses: [#ClauseID, ...#ClauseID]
	flow:    #ProcessRef
	owner?:  #ProcessRef
	note?:   string
}

#StandardApplicability: {
	standard:       #ProcessRef
	notApplicable?: [...#ClauseNotApplicable]
	external?:      [...#ClauseExternal]
}

#MappingConfirmation: {
	by?:          #ProcessRef
	on?:          #ISODate
	flowVersion?: #FlowVersion
	edition?:     #NonEmpty
}

#StandardMapping: {
	clause:     #ClauseRef
	relation:   #MappingRelation
	evidence?:  [...#ProcessRef]
	status?:    #MappingStatus
	confirmed?: #MappingConfirmation
	note?:      string
	applies?:   #Applies
}

#StepPerformer: {
	role:        #ProcessRef
	kind:        #RoleKind
	level:       #AutomationLevel
	acceptedBy?: #ProcessRef
	reverse?:    #NonEmpty
}

#StepRAPID: {
	R?: [...#ProcessRef]
	A?: [...#ProcessRef]
	P?: [...#ProcessRef]
	I?: [...#ProcessRef]
	D?: [...#ProcessRef]
}

#CriterionCheck: {
	kind:   "ci" | "human" | "agent"
	rules?: [...#NonEmpty]
	role?:  #ProcessRef
}

#StepCriterion: {
	id:        #StepID
	text:      #NonEmpty
	check:     #CriterionCheck
	evidence?: [...#ProcessRef]
	applies?:  #Applies
}

#StepEvents: {
	start?: #EventType
	end?:   #EventType
}

#StepBranch: {
	label: #NonEmpty
	next:  #StepRef
}

#ProcessStep: {
	id:           #StepID
	title:        #NonEmpty
	description?: string
	kind:         #StepKind
	performer?:   #StepPerformer
	accountable?: #ProcessRef
	rapid?:       #StepRAPID
	inputs?:      [...#ProcessRef]
	outputs?:     [...#ProcessRef]
	doneWhen?:    string
	light?:       string
	applies?:     #Applies
	entry?:       [...#StepCriterion]
	exit?:        [...#StepCriterion]
	events?:      #StepEvents
	next?:        [...#StepRef]
	branches?:    [...#StepBranch]
	target?:      #FlowTarget
	lock?:        bool
	standards?:   [...#StandardMapping]
}

#FlowOutcomes: {
	success?: string
	failure?: string
}

#ProcessFlow: {
	id:        #StableID & =~"^PROC-"
	title:     #NonEmpty
	version:   #FlowVersion
	owner:     #ProcessRef
	group?:    string
	purpose?:  string
	why?:      string
	trigger?:  string
	outcomes?: #FlowOutcomes
	phases?:   [...#ProcessRef]
	steps:     [...#ProcessStep]
}

#ProcessModel: {
	phases?:        [...#ProcessPhase]
	roles?:         [...#ProcessRole]
	tools?:         [...#ProcessTool]
	artifactTypes?: [...#ArtifactType]
	standards?:     [...#Standard]
	applicability?: [...#StandardApplicability]
	flows?:         [...#ProcessFlow]
}

#ProcessDocument: {
	schemaVersion: #SchemaVersion
	process:       #ProcessModel
}
