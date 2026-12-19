// ENGMODEL-OWNER-UNIT: FU-MODEL-LOADER
package model

// The process and method documents (ADR-EMG-264): optional documents of any
// module, and the only content of a module of kind process besides its
// catalog and decisions. The process document defines flows of steps, the
// roles, tools and artifact types they name, the standards catalogs and the
// statements of applicability; the method document binds steps to the
// skills, agents, checks and CI jobs that perform them today. Both hold
// definitions only: no run of a flow, no measurement and no product
// identifier (a step names the types of its start and end events, never an
// event).

import (
	"strings"
)

// ModuleKindProcess is module.kind of a module that only describes a
// process: it needs the catalog, decisions and process documents only.
const ModuleKindProcess = "process"

// Step kinds of a process flow.
const (
	StepKindAction     = "action"
	StepKindDecision   = "decision"
	StepKindCheckpoint = "checkpoint"
	StepKindCICheck    = "ci-check"
	StepKindSubflow    = "subflow"
	StepKindHandoff    = "handoff"
)

// Performer and role kinds.
const (
	RoleKindPerson = "person"
	RoleKindAgent  = "agent"
	RoleKindCI     = "ci"
)

// Automation levels of a performer, A0 (manual) to A4 (fully automatic).
const (
	AutomationA2 = "A2"
	AutomationA3 = "A3"
)

// Relations and statuses of a standards mapping.
const (
	RelationSatisfies   = "satisfies"
	RelationContributes = "contributes"
	RelationEvidences   = "evidences"
	MappingProposed     = "proposed"
	MappingConfirmed    = "confirmed"
	MappingRetired      = "retired"
)

// ProcessDocument is the process document (documents.process).
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
// TRLC-LINKS: REQ-EMG-263, REQ-EMG-264
type ProcessDocument struct {
	SchemaVersion int          `yaml:"schemaVersion"`
	Process       ProcessModel `yaml:"process"`
}

// ProcessModel is the content of a process document; every list is optional.
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
// TRLC-LINKS: REQ-EMG-263, REQ-EMG-264
type ProcessModel struct {
	Phases        []ProcessPhase          `yaml:"phases,omitempty"`
	Roles         []ProcessRole           `yaml:"roles,omitempty"`
	Tools         []ProcessTool           `yaml:"tools,omitempty"`
	ArtifactTypes []ArtifactType          `yaml:"artifactTypes,omitempty"`
	Standards     []Standard              `yaml:"standards,omitempty"`
	Applicability []StandardApplicability `yaml:"applicability,omitempty"`
	Flows         []ProcessFlow           `yaml:"flows,omitempty"`
}

// ProcessPhase is a life-cycle phase (PH-) a flow belongs to.
// TRLC-LINKS: REQ-EMG-264
type ProcessPhase struct {
	ID          string     `yaml:"id"`
	Title       string     `yaml:"title"`
	Description string     `yaml:"description,omitempty"`
	InfoClass   *InfoClass `yaml:"infoClass,omitempty" json:",omitempty"`
}

// ProcessRole is a role (ROLE-) of kind person, agent or ci.
// TRLC-LINKS: REQ-EMG-264
type ProcessRole struct {
	ID          string     `yaml:"id"`
	Title       string     `yaml:"title"`
	Kind        string     `yaml:"kind"`
	Description string     `yaml:"description,omitempty"`
	InfoClass   *InfoClass `yaml:"infoClass,omitempty" json:",omitempty"`
}

// ProcessTool is a tool (TOOL-) that owns artifact types.
// TRLC-LINKS: REQ-EMG-264
type ProcessTool struct {
	ID          string     `yaml:"id"`
	Title       string     `yaml:"title"`
	Description string     `yaml:"description,omitempty"`
	URL         string     `yaml:"url,omitempty"`
	InfoClass   *InfoClass `yaml:"infoClass,omitempty" json:",omitempty"`
}

// ArtifactType is a kind of thing a step reads or writes (ATY-), owned by a
// tool, with the link templates that open one in a tool or the reason it
// cannot be linked.
// TRLC-LINKS: REQ-EMG-264, REQ-EMG-267
type ArtifactType struct {
	ID          string         `yaml:"id"`
	Title       string         `yaml:"title"`
	Description string         `yaml:"description,omitempty"`
	Owner       string         `yaml:"owner,omitempty"`
	OpenIn      []ArtifactLink `yaml:"openIn,omitempty"`
	NotLinkable string         `yaml:"notLinkable,omitempty"`
	InfoClass   *InfoClass     `yaml:"infoClass,omitempty" json:",omitempty"`
}

// ArtifactLink is a link template: the tool and a URL with {placeholders}.
// TRLC-LINKS: REQ-EMG-264, REQ-EMG-267
type ArtifactLink struct {
	Tool string `yaml:"tool"`
	URL  string `yaml:"url"`
}

// Standard is a standards catalog (STD-): its edition and clauses, each with
// the standard's own clause ID and a short title in our words, never the
// text of the standard.
// TRLC-LINKS: REQ-EMG-264
type Standard struct {
	ID          string           `yaml:"id"`
	Title       string           `yaml:"title"`
	Edition     string           `yaml:"edition,omitempty"`
	Href        string           `yaml:"href,omitempty"`
	Description string           `yaml:"description,omitempty"`
	Clauses     []StandardClause `yaml:"clauses"`
	InfoClass   *InfoClass       `yaml:"infoClass,omitempty" json:",omitempty"`
	// Origin is external (the default) or organisation; a standard of the
	// organisation has an Owner and a Status (ADR-EMG-297).
	Origin          string  `yaml:"origin,omitempty" json:",omitempty"`
	Owner           string  `yaml:"owner,omitempty" json:",omitempty"`
	Status          string  `yaml:"status,omitempty" json:",omitempty"`
	Standardisation string  `yaml:"standardisation,omitempty" json:",omitempty"`
	ExtRef          *ExtRef `yaml:"extRef,omitempty" json:",omitempty"`
}

// StandardClause is one clause or control of a standard; Previous names the
// clause of the previous edition it replaces (a crosswalk).
// TRLC-LINKS: REQ-EMG-264
type StandardClause struct {
	ID       string `yaml:"id"`
	Title    string `yaml:"title"`
	Group    string `yaml:"group,omitempty"`
	Previous string `yaml:"previous,omitempty"`
	// Family is the sensitivity family of the clause, which a qualification
	// item of the clause takes when it names none (ADR-EMG-338).
	Family string `yaml:"family,omitempty" json:",omitempty"`
}

// StandardApplicability is a statement of applicability of one standard:
// the clauses that are not applicable and the clauses a named flow outside
// the mapped ones handles.
// TRLC-LINKS: REQ-EMG-264, REQ-EMG-266
type StandardApplicability struct {
	Standard      string                `yaml:"standard"`
	NotApplicable []ClauseNotApplicable `yaml:"notApplicable,omitempty"`
	External      []ClauseExternal      `yaml:"external,omitempty"`
}

// ClauseNotApplicable marks clauses of the standard not applicable, with the
// reason and the owning role.
// TRLC-LINKS: REQ-EMG-264, REQ-EMG-266
type ClauseNotApplicable struct {
	Clauses []string `yaml:"clauses"`
	Reason  string   `yaml:"reason,omitempty"`
	Owner   string   `yaml:"owner,omitempty"`
	Agreed  bool     `yaml:"agreed,omitempty"`
}

// ClauseExternal names the flow that handles clauses outside the mapped
// steps, and its owner.
// TRLC-LINKS: REQ-EMG-264, REQ-EMG-266
type ClauseExternal struct {
	Clauses []string `yaml:"clauses"`
	Flow    string   `yaml:"flow"`
	Owner   string   `yaml:"owner,omitempty"`
	Note    string   `yaml:"note,omitempty"`
}

// ProcessFlow is one flow (PROC-) with its own semantic version.
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
// TRLC-LINKS: REQ-EMG-264
type ProcessFlow struct {
	ID       string        `yaml:"id"`
	Title    string        `yaml:"title"`
	Version  string        `yaml:"version,omitempty"`
	Owner    string        `yaml:"owner,omitempty"`
	Group    string        `yaml:"group,omitempty"`
	Purpose  string        `yaml:"purpose,omitempty"`
	Why      string        `yaml:"why,omitempty"`
	Trigger  string        `yaml:"trigger,omitempty"`
	Outcomes *FlowOutcomes `yaml:"outcomes,omitempty"`
	Phases   []string      `yaml:"phases,omitempty"`
	Steps    []ProcessStep `yaml:"steps"`
	// InfoClass is the information class of the flow; Realizes the value
	// stages (VS-X/STAGE) it realises (ADR-EMG-299).
	InfoClass *InfoClass `yaml:"infoClass,omitempty" json:",omitempty"`
	Realizes  []string   `yaml:"realizes,omitempty" json:",omitempty"`
	// StepGroups are the groups of the steps, which a step names in Group
	// (ADR-EMG-305).
	StepGroups []StepGroup `yaml:"stepGroups,omitempty" json:",omitempty"`
}

// StepGroup is a group of the steps of a flow, with an ID local to the flow
// (ADR-EMG-305).
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
// TRLC-LINKS: REQ-EMG-357
type StepGroup struct {
	ID    string `yaml:"id"`
	Title string `yaml:"title"`
	When  string `yaml:"when,omitempty" json:",omitempty"`
}

// FlowOutcomes are the success and failure outcomes of a flow.
// TRLC-LINKS: REQ-EMG-264
type FlowOutcomes struct {
	Success string `yaml:"success,omitempty"`
	Failure string `yaml:"failure,omitempty"`
}

// ProcessStep is one step of a flow; its ID is local to the flow and it is
// addressed as FLOW/STEP, or alias::FLOW/STEP from another module.
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
// TRLC-LINKS: REQ-EMG-264
type ProcessStep struct {
	ID          string            `yaml:"id"`
	Title       string            `yaml:"title"`
	Description string            `yaml:"description,omitempty"`
	Kind        string            `yaml:"kind"`
	Group       string            `yaml:"group,omitempty" json:",omitempty"`
	Performer   *StepPerformer    `yaml:"performer,omitempty"`
	Accountable string            `yaml:"accountable,omitempty"`
	RAPID       *StepRAPID        `yaml:"rapid,omitempty"`
	Inputs      []string          `yaml:"inputs,omitempty"`
	Outputs     []string          `yaml:"outputs,omitempty"`
	DoneWhen    string            `yaml:"doneWhen,omitempty"`
	Light       string            `yaml:"light,omitempty"`
	Applies     *Applies          `yaml:"applies,omitempty"`
	Entry       []StepCriterion   `yaml:"entry,omitempty"`
	Exit        []StepCriterion   `yaml:"exit,omitempty"`
	Events      *StepEvents       `yaml:"events,omitempty"`
	Next        []string          `yaml:"next,omitempty"`
	Branches    []StepBranch      `yaml:"branches,omitempty"`
	Target      string            `yaml:"target,omitempty"`
	Lock        bool              `yaml:"lock,omitempty"`
	Standards   []StandardMapping `yaml:"standards,omitempty"`
	// Uses names the capabilities, Follows the guardrails and Cites the
	// whole standards of the step (ADR-EMG-299).
	Uses    []string `yaml:"uses,omitempty" json:",omitempty"`
	Follows []string `yaml:"follows,omitempty" json:",omitempty"`
	Cites   []string `yaml:"cites,omitempty" json:",omitempty"`
}

// StepPerformer is who does a step: a role, its kind and the automation
// level; an A2 step names the role that accepts the result, an A3 step says
// how to reverse it.
// TRLC-LINKS: REQ-EMG-264, REQ-EMG-265
type StepPerformer struct {
	Role       string `yaml:"role"`
	Kind       string `yaml:"kind"`
	Level      string `yaml:"level"`
	AcceptedBy string `yaml:"acceptedBy,omitempty"`
	Reverse    string `yaml:"reverse,omitempty"`
}

// StepRAPID are the decision rights of a decision or checkpoint: role lists
// for Recommend, Agree, Perform, Input and Decide (exactly one person).
// TRLC-LINKS: REQ-EMG-264, REQ-EMG-265
type StepRAPID struct {
	R []string `yaml:"R,omitempty"`
	A []string `yaml:"A,omitempty"`
	P []string `yaml:"P,omitempty"`
	I []string `yaml:"I,omitempty"`
	D []string `yaml:"D,omitempty"`
}

// Applies is the tailoring of a step, criterion or mapping: the tier it
// applies from and the bundles it applies to (empty: every bundle).
// TRLC-LINKS: REQ-EMG-264, REQ-EMG-269
type Applies struct {
	From    string   `yaml:"from,omitempty"`
	Bundles []string `yaml:"bundles,omitempty"`
}

// StepCriterion is an entry or exit criterion of a step: what must hold,
// who checks it and the artifact types that evidence it.
// TRLC-LINKS: REQ-EMG-264
type StepCriterion struct {
	ID       string         `yaml:"id"`
	Text     string         `yaml:"text"`
	Check    CriterionCheck `yaml:"check"`
	Evidence []string       `yaml:"evidence,omitempty"`
	Applies  *Applies       `yaml:"applies,omitempty"`
}

// CriterionCheck is the checker of a criterion: ci (with rule codes), human
// or agent, optionally the role that checks.
// TRLC-LINKS: REQ-EMG-264
type CriterionCheck struct {
	Kind  string   `yaml:"kind"`
	Rules []string `yaml:"rules,omitempty"`
	Role  string   `yaml:"role,omitempty"`
}

// StepEvents are the types of the events that start and end a step.
// TRLC-LINKS: REQ-EMG-264
type StepEvents struct {
	Start string `yaml:"start,omitempty"`
	End   string `yaml:"end,omitempty"`
}

// StepBranch is a named branch of a decision and the step it leads to.
// TRLC-LINKS: REQ-EMG-264
type StepBranch struct {
	Label string `yaml:"label"`
	Next  string `yaml:"next"`
}

// StandardMapping maps a step or a method binding to a clause of a
// standard: the relation, the artifact types that evidence it, its status
// and the record of its confirmation.
// TRLC-LINKS: REQ-EMG-264, REQ-EMG-266
type StandardMapping struct {
	Clause    string               `yaml:"clause"`
	Relation  string               `yaml:"relation"`
	Evidence  []string             `yaml:"evidence,omitempty"`
	Status    string               `yaml:"status,omitempty"`
	Confirmed *MappingConfirmation `yaml:"confirmed,omitempty"`
	Note      string               `yaml:"note,omitempty"`
	Applies   *Applies             `yaml:"applies,omitempty"`
}

// EffectiveStatus is the status of the mapping, proposed when unset.
// TRLC-LINKS: REQ-EMG-266, REQ-EMG-269
func (m StandardMapping) EffectiveStatus() string {
	if s := strings.TrimSpace(m.Status); s != "" {
		return s
	}
	return MappingProposed
}

// MappingConfirmation records who confirmed a mapping, when, and the flow
// version and standard edition it was confirmed for.
// TRLC-LINKS: REQ-EMG-264, REQ-EMG-266
type MappingConfirmation struct {
	By          string `yaml:"by,omitempty"`
	On          string `yaml:"on,omitempty"`
	FlowVersion string `yaml:"flowVersion,omitempty"`
	Edition     string `yaml:"edition,omitempty"`
}

// MethodDocument is the method document (documents.method).
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
// TRLC-LINKS: REQ-EMG-263, REQ-EMG-264
type MethodDocument struct {
	SchemaVersion int         `yaml:"schemaVersion"`
	Method        MethodModel `yaml:"method"`
}

// MethodModel is the content of a method document.
// TRLC-LINKS: REQ-EMG-264
type MethodModel struct {
	Bindings []MethodBinding `yaml:"bindings,omitempty"`
}

// MethodBinding binds a step to what performs it today (MB-), with the
// coverage of the step, the gap and the mappings that belong to the method.
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
// TRLC-LINKS: REQ-EMG-264
type MethodBinding struct {
	ID        string            `yaml:"id"`
	Title     string            `yaml:"title,omitempty"`
	Step      string            `yaml:"step"`
	Skills    []string          `yaml:"skills,omitempty"`
	Agents    []string          `yaml:"agents,omitempty"`
	Checks    []string          `yaml:"checks,omitempty"`
	CIJobs    []string          `yaml:"ciJobs,omitempty"`
	Guidance  *GuidanceLink     `yaml:"guidance,omitempty"`
	Coverage  string            `yaml:"coverage"`
	Gap       string            `yaml:"gap,omitempty"`
	Standards []StandardMapping `yaml:"standards,omitempty"`
}

// GuidanceLink links the page that owns the how of a step: the tool, the
// artifact type and the reference inside the tool.
// TRLC-LINKS: REQ-EMG-264
type GuidanceLink struct {
	Tool string `yaml:"tool"`
	Type string `yaml:"type,omitempty"`
	Ref  string `yaml:"ref"`
}

// ProcessRef is a reference of a process or method document split at "::":
// Alias is empty for the module's own entities.
type ProcessRef struct {
	Alias string
	ID    string
}

// ParseProcessRef splits alias::ID; a reference without "::" is local.
// TRLC-LINKS: REQ-EMG-265, REQ-EMG-268
func ParseProcessRef(ref string) ProcessRef {
	ref = strings.TrimSpace(ref)
	if alias, id, ok := strings.Cut(ref, "::"); ok {
		return ProcessRef{Alias: strings.TrimSpace(alias), ID: strings.TrimSpace(id)}
	}
	return ProcessRef{ID: ref}
}

// Qualified reports whether the reference names another module.
// TRLC-LINKS: REQ-EMG-268
func (r ProcessRef) Qualified() bool { return r.Alias != "" }

// SplitPath splits the ID of the reference at its first "/": a step
// (FLOW/STEP) or a clause of a named standard (STD-X/CLAUSE). Without "/"
// the head is empty and the tail is the ID.
// TRLC-LINKS: REQ-EMG-265, REQ-EMG-266
func (r ProcessRef) SplitPath() (head, tail string) {
	if h, t, ok := strings.Cut(r.ID, "/"); ok {
		return h, t
	}
	return "", r.ID
}

// ProcessDependencyAliases returns the dependency aliases that the process and
// method documents of the bundle reference, sorted and without duplicates.
// TRLC-LINKS: REQ-EMG-268
// ENGMODEL-LINKS: FU-MODEL-LOADER, FU-SYSTEM-COMPOSITION
func ProcessDependencyAliases(b Bundle) []string {
	seen := map[string]bool{}
	for _, ref := range ProcessReferences(b) {
		if r := ParseProcessRef(ref); r.Qualified() {
			seen[r.Alias] = true
		}
	}
	return sortedKeys(seen)
}
