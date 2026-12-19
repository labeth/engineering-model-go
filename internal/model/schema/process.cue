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

// #ISODate is a calendar date, YYYY-MM-DD.
#ISODate: #NonEmpty & =~"^[0-9]{4}-[0-9]{2}-[0-9]{2}$"

// #RoleKind says who holds a role: a person, an AI agent or a CI job. Only a
// person may be the D or A of a RAPID or confirm a mapping.
#RoleKind: "person" | "agent" | "ci"

// #AutomationLevel runs from A0 (manual) to A4 (fully automatic). An A2 step
// names performer.acceptedBy (process.accepted_by_missing); an A3 step says in
// performer.reverse how its result is reversed (process.reverse_missing).
#AutomationLevel: "A0" | "A1" | "A2" | "A3" | "A4"

// #StepKind is the kind of a step. A decision or checkpoint names exactly one
// rapid.D (process.decider_missing, process.decider_multiple). A subflow calls
// the flow of target and waits; a handoff ends here and continues at target
// (process.target_missing).
#StepKind: "action" | "decision" | "checkpoint" | "ci-check" | "subflow" | "handoff"

// #MappingRelation says how a step or binding meets a clause: satisfies covers
// the clause; contributes and evidences cover it partly. A satisfies mapping
// without evidence is process.mapping_without_evidence (a warning).
#MappingRelation: "satisfies" | "contributes" | "evidences"

// #MappingStatus is proposed by default. A confirmed mapping needs confirmed
// {by, on, flowVersion, edition}; a retired one counts for no coverage.
#MappingStatus: "proposed" | "confirmed" | "retired"

// #Applies limits a step, criterion or mapping to the tiers from "from" up and
// to the bundles listed (foundation always applies); coverage at a lower tier
// or other bundles leaves it out.
#Applies: {
	from?:    #Tier
	bundles?: [...#Bundle]
}

// #ProcessPhase is a life-cycle phase a flow belongs to.
#ProcessPhase: {
	id:           #StableID & =~"^PH-"
	title:        #NonEmpty
	infoClass?:   #InfoClass
	description?: string
}

// #ProcessRole is a role a step names as performer, accountable or in its
// RAPID; never a person's name.
#ProcessRole: {
	id:           #StableID & =~"^ROLE-"
	title:        #NonEmpty
	infoClass?:   #InfoClass
	kind:         #RoleKind
	description?: string
}

// #ProcessTool is a tool that owns artifact types or opens them.
#ProcessTool: {
	id:           #StableID & =~"^TOOL-"
	title:        #NonEmpty
	infoClass?:   #InfoClass
	description?: string
	url?:         #NonEmpty
}

// #ArtifactLink is a link template of an artifact type in a tool, such as
// {repoUrl}/pull/{number}.
#ArtifactLink: {
	tool: #ProcessRef
	url:  #NonEmpty
}

// #ArtifactType is a kind of artifact a step takes or makes.
#ArtifactType: {
	id:           #StableID & =~"^ATY-"
	title:        #NonEmpty
	infoClass?:   #InfoClass
	description?: string
	// owner is the tool that owns it; required by validation
	// (process.artifact_type_unowned).
	owner?: #ProcessRef
	// openIn gives the link templates; without them notLinkable says why there
	// is no stable address (process.artifact_type_unlinkable).
	openIn?:      [...#ArtifactLink]
	notLinkable?: #NonEmpty
}

// #StandardClause is a clause of a standard by its own ID and a short title
// of ours, never the text of the standard.
#StandardClause: {
	id:     #ClauseID
	title:  #NonEmpty
	group?: string
	// previous names the clause of the previous edition.
	previous?: #ClauseID
	// family is the sensitivity family of the clause (emc-conducted,
	// thermal, mechanical, ...), which a qualification item of the clause
	// takes when it names none (ADR-EMG-338).
	family?: #NonEmpty
}

// #Standard is a standards catalog of one edition: a normative document
// with clauses, whether an external body wrote it (origin external, the
// default) or the organisation itself (origin organisation, ADR-EMG-297).
// A new edition is a new catalog (a new major module path), because clause
// IDs change; a draft of the organisation's own standard has an edition such
// as "draft 2026-12". A clause reference without STD-ID/ resolves when one
// standard of the module defines it, else process.clause_ambiguous. An
// obligation (OBL-, the governance document) names the catalog of the
// standard it binds the organisation to.
#Standard: {
	id:    #StableID & =~"^STD-"
	title: #NonEmpty
	// edition is optional in the schema; a standard without one is
	// process.standard_edition_missing, keyed by the tier (ADR-EMG-299).
	edition?:   #NonEmpty
	infoClass?: #InfoClass
	// href is where the licensed copy is kept.
	href?:        #NonEmpty
	description?: string
	clauses:      [...#StandardClause]
	// origin says who wrote the standard. A standard of origin organisation
	// needs an owner (ownership.owner_missing) and has a status.
	origin?: "external" | "organisation"
	owner?:  #OwnerRef
	status?: #DefinitionStatus
	// standardisation is the organisation's own word for how binding the
	// standard is (mandatory, recommended, experimental); the ladder of
	// words is the organisation's, not the engine's.
	standardisation?: #NonEmpty
	extRef?:          #ExtRef
}

// #ClauseNotApplicable marks clauses not applicable; reason and owner are
// required by validation (process.not_applicable_unreasoned).
#ClauseNotApplicable: {
	clauses: [#ClauseID, ...#ClauseID]
	reason?: string
	owner?:  #ProcessRef
	agreed?: bool
}

// #ClauseExternal names the external flow that handles the clauses.
#ClauseExternal: {
	clauses: [#ClauseID, ...#ClauseID]
	flow:    #ProcessRef
	owner?:  #ProcessRef
	note?:   string
}

// #StandardApplicability is the statement of applicability of a standard,
// normally in the company module; coverage uses those of the root module.
#StandardApplicability: {
	standard:       #ProcessRef
	notApplicable?: [...#ClauseNotApplicable]
	external?:      [...#ClauseExternal]
}

// #MappingConfirmation records who confirmed a mapping (a person role, never
// an agent or ci: process.mapping_confirmed_by_agent), when, and for which
// flow version and edition. All four are needed
// (process.mapping_confirmation_incomplete); for another major flow version
// or another edition it is process.mapping_confirmation_stale.
#MappingConfirmation: {
	by?:          #ProcessRef
	on?:          #ISODate
	flowVersion?: #FlowVersion
	edition?:     #NonEmpty
}

// #StandardMapping maps a step or method binding to a clause. A clause about
// what is done maps to the step; one about how (a platform, pinned tools) maps
// to the method binding, so a method change leaves the process claims alone.
#StandardMapping: {
	clause:     #ClauseRef
	relation:   #MappingRelation
	evidence?:  [...#ProcessRef]
	status?:    #MappingStatus
	confirmed?: #MappingConfirmation
	note?:      string
	applies?:   #Applies
}

// #StepPerformer is the role that performs a step, its kind and automation
// level.
#StepPerformer: {
	role:        #ProcessRef
	kind:        #RoleKind
	level:       #AutomationLevel
	acceptedBy?: #ProcessRef
	reverse?:    #NonEmpty
}

// #StepRAPID is the RAPID of a step (Recommend, Agree, Perform, Input,
// Decide). Every list is optional; every D and A is a role of kind person
// (process.rapid_not_person).
#StepRAPID: {
	R?: [...#ProcessRef]
	A?: [...#ProcessRef]
	P?: [...#ProcessRef]
	I?: [...#ProcessRef]
	D?: [...#ProcessRef]
}

// #CriterionCheck says who checks a criterion: a CI job with its policy rules,
// a person or an agent.
#CriterionCheck: {
	kind:   "ci" | "human" | "agent"
	rules?: [...#NonEmpty]
	role?:  #ProcessRef
}

// #StepCriterion is an entry or exit criterion of a step, with the artifact
// types that evidence it.
#StepCriterion: {
	id:        #StepID
	text:      #NonEmpty
	check:     #CriterionCheck
	evidence?: [...#ProcessRef]
	applies?:  #Applies
}

// #StepEvents names the types of the events that start and end a step, never
// an event of a run.
#StepEvents: {
	start?: #EventType
	end?:   #EventType
}

// #StepBranch is a labelled successor of a decision or checkpoint.
#StepBranch: {
	label: #NonEmpty
	next:  #StepRef
}

// #StepGroup is a group of the steps of a flow (a lane or a block of a
// drawing), with an ID local to the flow, a title and optionally when the
// group applies. A step names its group in group
// (process.step_group_unknown when the flow has no such group, ADR-EMG-305).
#StepGroup: {
	id:    #StepID
	title: #NonEmpty
	when?: string
}

#ProcessStep: {
	id:           #StepID
	title:        #NonEmpty
	description?: string
	kind:         #StepKind
	group?:       #StepID
	performer?:   #StepPerformer
	accountable?: #ProcessRef
	rapid?:       #StepRAPID
	inputs?:      [...#ProcessRef]
	outputs?:     [...#ProcessRef]
	doneWhen?:    string
	// light is the done-when text below the tier of applies.
	light?: string
	applies?:     #Applies
	entry?:       [...#StepCriterion]
	exit?:        [...#StepCriterion]
	events?:      #StepEvents
	next?:        [...#StepRef]
	branches?:    [...#StepBranch]
	target?:      #FlowTarget
	lock?:      bool
	standards?: [...#StandardMapping]
	// uses names the capabilities (CAP-, BCAP-) the step uses, follows the
	// guardrails (GR-) it follows and cites the standards (STD-) it cites as
	// a whole, without a clause mapping; each local or alias::.
	uses?:    [...#ModelRef]
	follows?: [...#ModelRef]
	cites?:   [...#ModelRef]
}

#FlowOutcomes: {
	success?: string
	failure?: string
}

// #ProcessFlow is a flow with its own semantic version. MAJOR: a step added,
// removed or reordered, or its kind, performer, RAPID, criteria, successors,
// target, tailoring or lock changed, an input or output or a mapping removed.
// MINOR: a compatible addition or a changed owner, group or phase (of the
// flow or of a step, and a step group added or removed). PATCH: wording. A smaller bump than the changes need is process.flow_version_unbumped.
#ProcessFlow: {
	id:    #StableID & =~"^PROC-"
	title: #NonEmpty
	// version and owner are optional in the schema; a flow without them is
	// process.flow_version_missing or ownership.owner_missing, keyed by the
	// tier (ADR-EMG-299).
	version?:   #FlowVersion
	owner?:     #ProcessRef
	infoClass?: #InfoClass
	// realizes names the value stages (VS-X/STAGE, local or alias::) the
	// flow realises.
	realizes?: [...#PartRef]
	// stepGroups are the groups of the steps; a group ID given twice in
	// the flow is process.duplicate_id.
	stepGroups?: [...#StepGroup]
	group?:      string
	purpose?:  string
	why?:      string
	trigger?:  string
	outcomes?: #FlowOutcomes
	phases?:   [...#ProcessRef]
	steps:     [...#ProcessStep]
}

// #ProcessModel holds the definitions of the process; every list is optional.
// A top-level ID, a step or a step group of a flow, a criterion of a step or
// a clause of a standard given twice is process.duplicate_id.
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
