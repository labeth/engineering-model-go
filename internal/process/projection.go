// ENGMODEL-OWNER-UNIT: FU-PROCESS-EXPORTER

// Package process composes the process and method documents of a module and
// of the dependencies it resolves into one process projection (ADR-EMG-264):
// the flows, steps, roles, tools, artifact types, method bindings,
// standards, clauses, statements of applicability and standards mappings,
// every reference resolved to a canonical reference, and the coverage of
// each standard. It holds definitions only: no run of a flow and no
// measurement.
//
// # Modules
//
// documents.process and documents.method are optional for every module
// kind. A module of kind process needs only the catalog, decisions and
// process documents and has no requirement switches. A company repository
// composes the released process modules of the teams with shared role and
// standards catalog modules. A publication has two more facets: process lists
// top-level IDs of the process document (a published flow exposes its steps,
// a published standard its clauses) and method lists method bindings. A
// process or method reference alias::ID resolves the dependency it names
// without a subsystem; a module of kind process resolves every dependency it
// declares, only what the selected publications expose is visible, and the
// dependency is locked in engmod.lock.yml.
//
// # IDs and references
//
//	flow            PROC-*            PROC-CHANGE, alias::PROC-CHANGE
//	step            local to its flow REQS (same flow), PROC-CHANGE/REQS, alias::PROC-CHANGE/REQS
//	role            ROLE-*            ROLE-DEVELOPER, roles::ROLE-DEVELOPER
//	tool            TOOL-*            TOOL-GIT-HOST, alias::TOOL-GIT-HOST
//	artifact type   ATY-*             ATY-PULL-REQUEST, alias::ATY-PULL-REQUEST
//	phase           PH-*              PH-CONCEPT, frame::PH-CONCEPT
//	standard        STD-*             STD-EXQ, std::STD-EXQ
//	clause          the standard's    8.3.3, STD-EXQ/8.3.3, std::8.3.3, std::STD-EXQ/8.3.3
//	method binding  MB-*              not referenced
//
// Criteria are local to their step and not referenced.
//
// # Coverage
//
// For each standard a clause is covered when a satisfies mapping in scope
// names it, partly when only contributes or evidences mappings do, n/a when a
// statement of applicability marks it not applicable, external when one names
// the external flow that handles it, and a gap otherwise. The scope is every
// flow, or the selected flows rolled up through their subflow steps. Steps
// and mappings whose applies does not hold at the selected tier or bundles do
// not count, nor do retired mappings, nor, with confirmed-only, proposed
// ones. The statements of applicability are those of the root module. A step
// without a method binding and an uncovered clause are gaps, not errors.
//
// # Gemara mapping documents
//
// One mapping document per standard that has a mapping: the sources are the
// steps and method bindings (entry type Control), the targets the clauses
// (entry type Guideline); satisfies is implements, contributes is supports,
// evidences is relates-to; a confirmed mapping has confidence High, any other
// Low.
package process

import (
	"github.com/labeth/engineering-model-go/internal/model"
	"github.com/labeth/engineering-model-go/internal/validate"
)

// ProjectionSchema names the format of the process projection.
const ProjectionSchema = "engmod-process-projection/1"

// Projection is the composed process of a root module. Every reference is
// canonical: "<module path>::<ID>" for an entity, "<module path>::PROC-ID/STEP"
// for a step and "<module path>::STD-ID/CLAUSE" for a clause; a reference
// that does not resolve keeps its authored text and has a diagnostic.
// ENGMODEL-LINKS: FU-PROCESS-EXPORTER, DO-PROCESS-PROJECTION
type Projection struct {
	Schema        string                `json:"schema"`
	Root          string                `json:"root"`
	Modules       []Module              `json:"modules"`
	Phases        []Phase               `json:"phases"`
	Roles         []Role                `json:"roles"`
	Tools         []Tool                `json:"tools"`
	ArtifactTypes []ArtifactType        `json:"artifactTypes"`
	Flows         []Flow                `json:"flows"`
	Bindings      []Binding             `json:"methodBindings"`
	Standards     []Standard            `json:"standards"`
	Applicability []Applicability       `json:"applicability"`
	Mappings      []Mapping             `json:"mappings"`
	Coverage      []StandardCoverage    `json:"coverage"`
	UnboundSteps  []string              `json:"unboundSteps"`
	Diagnostics   []validate.Diagnostic `json:"diagnostics"`
}

// Module is one module of the composition: its identity, whether it is the
// root, whether a workspace checkout provided it, and its dependency aliases
// with the module path each names.
// ENGMODEL-LINKS: FU-PROCESS-EXPORTER, DO-PROCESS-PROJECTION
type Module struct {
	Path         string            `json:"path"`
	Version      string            `json:"version"`
	ModelID      string            `json:"modelId"`
	Kind         string            `json:"kind"`
	Title        string            `json:"title"`
	Root         bool              `json:"root,omitempty"`
	Local        bool              `json:"local,omitempty"`
	Dependencies map[string]string `json:"dependencies,omitempty"`
}

// Entity is what every exported entity carries: its canonical reference,
// its module path and its ID in that module.
type Entity struct {
	Ref    string `json:"ref"`
	Module string `json:"module"`
	ID     string `json:"id"`
}

// Phase is a life-cycle phase.
type Phase struct {
	Entity
	Title       string `json:"title"`
	Description string `json:"description,omitempty"`
}

// Role is a role of kind person, agent or ci.
type Role struct {
	Entity
	Title       string `json:"title"`
	Kind        string `json:"kind"`
	Description string `json:"description,omitempty"`
}

// Tool is a tool that owns artifact types.
type Tool struct {
	Entity
	Title       string `json:"title"`
	Description string `json:"description,omitempty"`
	URL         string `json:"url,omitempty"`
}

// Link is a link template of an artifact type.
type Link struct {
	Tool string `json:"tool"`
	URL  string `json:"url"`
}

// ArtifactType is a kind of artifact with its owner tool and link templates.
type ArtifactType struct {
	Entity
	Title       string `json:"title"`
	Description string `json:"description,omitempty"`
	Owner       string `json:"owner,omitempty"`
	OpenIn      []Link `json:"openIn,omitempty"`
	NotLinkable string `json:"notLinkable,omitempty"`
}

// Flow is a flow with its steps.
// ENGMODEL-LINKS: FU-PROCESS-EXPORTER, DO-PROCESS-PROJECTION
type Flow struct {
	Entity
	Title    string              `json:"title"`
	Version  string              `json:"version"`
	Owner    string              `json:"owner"`
	Group    string              `json:"group,omitempty"`
	Purpose  string              `json:"purpose,omitempty"`
	Why      string              `json:"why,omitempty"`
	Trigger  string              `json:"trigger,omitempty"`
	Outcomes *model.FlowOutcomes `json:"outcomes,omitempty"`
	Phases   []string            `json:"phases,omitempty"`
	Steps    []Step              `json:"steps"`
}

// Step is a step of a flow; Ref is "<module>::PROC-ID/STEP" and Bindings the
// method bindings of the step.
// ENGMODEL-LINKS: FU-PROCESS-EXPORTER, DO-PROCESS-PROJECTION
type Step struct {
	Ref         string            `json:"ref"`
	ID          string            `json:"id"`
	Flow        string            `json:"flow"`
	Title       string            `json:"title"`
	Description string            `json:"description,omitempty"`
	Kind        string            `json:"kind"`
	Performer   *Performer        `json:"performer,omitempty"`
	Accountable string            `json:"accountable,omitempty"`
	RAPID       *RAPID            `json:"rapid,omitempty"`
	Inputs      []string          `json:"inputs,omitempty"`
	Outputs     []string          `json:"outputs,omitempty"`
	DoneWhen    string            `json:"doneWhen,omitempty"`
	Light       string            `json:"light,omitempty"`
	Applies     *model.Applies    `json:"applies,omitempty"`
	Entry       []Criterion       `json:"entry,omitempty"`
	Exit        []Criterion       `json:"exit,omitempty"`
	Events      *model.StepEvents `json:"events,omitempty"`
	Next        []string          `json:"next,omitempty"`
	Branches    []Branch          `json:"branches,omitempty"`
	Target      string            `json:"target,omitempty"`
	Lock        bool              `json:"lock,omitempty"`
	Bindings    []string          `json:"bindings,omitempty"`
}

// Performer is who does a step.
type Performer struct {
	Role       string `json:"role"`
	Kind       string `json:"kind"`
	Level      string `json:"level"`
	AcceptedBy string `json:"acceptedBy,omitempty"`
	Reverse    string `json:"reverse,omitempty"`
}

// RAPID are the decision rights of a step.
type RAPID struct {
	R []string `json:"R,omitempty"`
	A []string `json:"A,omitempty"`
	P []string `json:"P,omitempty"`
	I []string `json:"I,omitempty"`
	D []string `json:"D,omitempty"`
}

// Criterion is an entry or exit criterion.
type Criterion struct {
	ID       string         `json:"id"`
	Text     string         `json:"text"`
	Check    Check          `json:"check"`
	Evidence []string       `json:"evidence,omitempty"`
	Applies  *model.Applies `json:"applies,omitempty"`
}

// Check is the checker of a criterion.
type Check struct {
	Kind  string   `json:"kind"`
	Rules []string `json:"rules,omitempty"`
	Role  string   `json:"role,omitempty"`
}

// Branch is a named branch of a decision.
type Branch struct {
	Label string `json:"label"`
	Next  string `json:"next"`
}

// Binding is a method binding of a step.
// ENGMODEL-LINKS: FU-PROCESS-EXPORTER, DO-PROCESS-PROJECTION
type Binding struct {
	Entity
	Title    string    `json:"title,omitempty"`
	Step     string    `json:"step"`
	Skills   []string  `json:"skills,omitempty"`
	Agents   []string  `json:"agents,omitempty"`
	Checks   []string  `json:"checks,omitempty"`
	CIJobs   []string  `json:"ciJobs,omitempty"`
	Guidance *Guidance `json:"guidance,omitempty"`
	Coverage string    `json:"coverage"`
	Gap      string    `json:"gap,omitempty"`
}

// Guidance is the link to the page that owns the how of a step.
type Guidance struct {
	Tool string `json:"tool"`
	Type string `json:"type,omitempty"`
	Ref  string `json:"ref"`
}

// Standard is a standards catalog with its clauses.
// ENGMODEL-LINKS: FU-PROCESS-EXPORTER, DO-PROCESS-PROJECTION
type Standard struct {
	Entity
	Title       string   `json:"title"`
	Edition     string   `json:"edition"`
	Href        string   `json:"href,omitempty"`
	Description string   `json:"description,omitempty"`
	Clauses     []Clause `json:"clauses"`
}

// Clause is one clause of a standard; Ref is "<module>::STD-ID/CLAUSE".
type Clause struct {
	Ref      string `json:"ref"`
	ID       string `json:"id"`
	Title    string `json:"title"`
	Group    string `json:"group,omitempty"`
	Previous string `json:"previous,omitempty"`
}

// Applicability is a statement of applicability of one standard, from the
// module that states it.
type Applicability struct {
	Module        string          `json:"module"`
	Standard      string          `json:"standard"`
	NotApplicable []NotApplicable `json:"notApplicable,omitempty"`
	External      []External      `json:"external,omitempty"`
}

// NotApplicable lists clauses (canonical references) not applicable.
type NotApplicable struct {
	Clauses []string `json:"clauses"`
	Reason  string   `json:"reason,omitempty"`
	Owner   string   `json:"owner,omitempty"`
	Agreed  bool     `json:"agreed,omitempty"`
}

// External lists clauses a named flow handles.
type External struct {
	Clauses []string `json:"clauses"`
	Flow    string   `json:"flow"`
	Owner   string   `json:"owner,omitempty"`
	Note    string   `json:"note,omitempty"`
}

// Mapping is one standards mapping of a step (layer process) or a method
// binding (layer method).
// ENGMODEL-LINKS: FU-PROCESS-EXPORTER, DO-PROCESS-PROJECTION
type Mapping struct {
	Source    string         `json:"source"`
	Layer     string         `json:"layer"`
	Module    string         `json:"module"`
	Clause    string         `json:"clause"`
	Standard  string         `json:"standard"`
	Relation  string         `json:"relation"`
	Evidence  []string       `json:"evidence,omitempty"`
	Status    string         `json:"status"`
	Confirmed *Confirmation  `json:"confirmed,omitempty"`
	Note      string         `json:"note,omitempty"`
	Applies   *model.Applies `json:"applies,omitempty"`
}

// Confirmation is who confirmed a mapping, when, for which flow version and
// edition.
type Confirmation struct {
	By          string `json:"by,omitempty"`
	On          string `json:"on,omitempty"`
	FlowVersion string `json:"flowVersion,omitempty"`
	Edition     string `json:"edition,omitempty"`
}

// Mapping layers.
const (
	LayerProcess = "process"
	LayerMethod  = "method"
)
