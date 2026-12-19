// ENGMODEL-OWNER-UNIT: FU-MODEL-LOADER
package model

// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
// TRLC-LINKS: REQ-EMG-001
type CatalogEntry struct {
	ID         string   `yaml:"id"`
	Name       string   `yaml:"name"`
	Definition string   `yaml:"definition"`
	Aliases    []string `yaml:"aliases"`
}

// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type CatalogGroups struct {
	Systems            []CatalogEntry `yaml:"systems"`
	FunctionalGroups   []CatalogEntry `yaml:"functionalGroups"`
	FunctionalUnits    []CatalogEntry `yaml:"functionalUnits"`
	ReferencedElements []CatalogEntry `yaml:"referencedElements"`
	Actors             []CatalogEntry `yaml:"actors"`
	AttackVectors      []CatalogEntry `yaml:"attackVectors"`
	Events             []CatalogEntry `yaml:"events"`
	States             []CatalogEntry `yaml:"states"`
	Features           []CatalogEntry `yaml:"features"`
	Modes              []CatalogEntry `yaml:"modes"`
	Conditions         []CatalogEntry `yaml:"conditions"`
	DataTerms          []CatalogEntry `yaml:"dataTerms"`
}

// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type CatalogDocument struct {
	SchemaVersion int           `yaml:"schemaVersion"`
	Catalog       CatalogGroups `yaml:"catalog"`
}

// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL, FU-VALIDATION-ENGINE, CTRL-TRACEABILITY-COVERAGE, STATE-MODEL-INVALID, EVT-VALIDATION-FAILED
type LintRun struct {
	ID         string `yaml:"id"`
	Mode       string `yaml:"mode"`
	CommaAsAnd bool   `yaml:"commaAsAnd"`
	CatalogRef string `yaml:"catalogRef"`
}

// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type Requirement struct {
	ID                   string       `yaml:"id"`
	Title                string       `yaml:"title,omitempty"`
	Text                 string       `yaml:"text"`
	Notes                string       `yaml:"notes"`
	Category             string       `yaml:"category,omitempty"`
	Rationale            string       `yaml:"rationale,omitempty"`
	SourceRefs           []string     `yaml:"sourceRefs,omitempty"`
	VerificationMethods  []string     `yaml:"verificationMethods,omitempty"`
	VerificationCriteria string       `yaml:"verificationCriteria,omitempty"`
	Priority             string       `yaml:"priority,omitempty"`
	Criticality          string       `yaml:"criticality,omitempty"`
	Status               string       `yaml:"status,omitempty"`
	Derived              bool         `yaml:"derived,omitempty"`
	DerivedRationale     string       `yaml:"derivedRationale,omitempty"`
	Tags                 []string     `yaml:"tags,omitempty"`
	AppliesTo            []string     `yaml:"appliesTo"`
	LintWaivers          []LintWaiver `yaml:"lintWaivers,omitempty"`
	// Realizes names the local contract items (contract.provides capabilities
	// CAP-* or contract.assumptions AOU-*) this requirement exists to deliver
	// or make true: the child half of an upward requirement trace.
	Realizes []string `yaml:"realizes,omitempty"`
	// Kind is the property the requirement states (ADR-EMG-275):
	// reaction (the default when empty), invariant, bounded-response,
	// liveness or relational (RequirementKinds, RequirementKindOf).
	Kind string `yaml:"kind,omitempty" json:"kind,omitempty"`
	// ForEach names the catalog term the requirement quantifies over (for
	// every memory block): a catalog entry ID.
	ForEach string `yaml:"forEach,omitempty" json:"forEach,omitempty"`
	// Deadline is the bound of a bounded-response requirement.
	Deadline *RequirementDeadline `yaml:"deadline,omitempty" json:"deadline,omitempty"`
	// Until names the event that ends the While scope of the requirement and
	// After the event that has to happen before it applies: catalog or
	// behavior event IDs.
	Until string `yaml:"until,omitempty" json:"until,omitempty"`
	After string `yaml:"after,omitempty" json:"after,omitempty"`
	// Evidence names where the engine looks for the verification of a
	// requirement no machine models: test, translation-validation or
	// analysis (RequirementEvidenceKinds); a relational requirement needs one.
	Evidence []string `yaml:"evidence,omitempty" json:"evidence,omitempty"`
	// Quantity is the value and limits a parametric requirement states
	// (kind parametric, ADR-EMG-310).
	Quantity *RequirementQuantity `yaml:"quantity,omitempty" json:"quantity,omitempty"`
}

// LintWaiver records an accepted EARS lint warning for one requirement, with
// the reason it does not apply. Errors are never waived.
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type LintWaiver struct {
	Code   string `yaml:"code"`
	Reason string `yaml:"reason"`
}

// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type RequirementsDocument struct {
	SchemaVersion int           `yaml:"schemaVersion"`
	LintRun       LintRun       `yaml:"lintRun"`
	Requirements  []Requirement `yaml:"requirements"`
	Expected      []Expected    `yaml:"expected"`
}

// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type DecisionsDocument struct {
	SchemaVersion int        `yaml:"schemaVersion"`
	Decisions     []Decision `yaml:"decisions"`
}

// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type Expected struct {
	ID      string `yaml:"id"`
	Pattern string `yaml:"pattern"`
}

// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL, FU-VIEW-PROJECTION
type DesignView struct {
	Title     string `yaml:"title"`
	Narrative string `yaml:"narrative"`
}

// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type DesignFunctionalGroup struct {
	ID    string                `yaml:"id"`
	Views map[string]DesignView `yaml:"views"`
}

// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type DesignFunctionalUnit struct {
	ID    string                `yaml:"id"`
	Group string                `yaml:"group"`
	Views map[string]DesignView `yaml:"views"`
}

// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type DesignModel struct {
	ID               string                  `yaml:"id"`
	Title            string                  `yaml:"title"`
	FunctionalGroups []DesignFunctionalGroup `yaml:"functionalGroups"`
	FunctionalUnits  []DesignFunctionalUnit  `yaml:"functionalUnits"`
}

// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type DesignDocument struct {
	SchemaVersion int         `yaml:"schemaVersion"`
	Design        DesignModel `yaml:"design"`
}

// DocumentReferences names the files of each domain document: for every
// kind a list of paths or globs relative to the manifest directory, whose
// files are read as one document (documents.go). A document in one file is a
// list of one path.
// TRLC-LINKS: REQ-EMG-044, REQ-EMG-046, REQ-EMG-212
type DocumentReferences struct {
	Catalog      []string `yaml:"catalog"`
	Requirements []string `yaml:"requirements"`
	Architecture []string `yaml:"architecture"`
	Behavior     []string `yaml:"behavior"`
	Assurance    []string `yaml:"assurance"`
	Compliance   []string `yaml:"compliance"`
	Views        []string `yaml:"views"`
	Decisions    []string `yaml:"decisions"`
	Aviation     []string `yaml:"aviation,omitempty"`
	// Electronics is the optional electronics document (ADR-EMG-310).
	Electronics []string `yaml:"electronics,omitempty"`
	// Qualification is the optional qualification document (ADR-EMG-338).
	Qualification []string `yaml:"qualification,omitempty"`
	// ReqLinks is the optional requirement link document (model/req-links.yml):
	// links from this model's requirements to dependency contract items.
	ReqLinks []string `yaml:"reqLinks,omitempty"`
	// Process and Method are the optional process and method documents
	// (ADR-EMG-264); a module of kind process requires Process and needs no
	// system document.
	Process []string `yaml:"process,omitempty"`
	Method  []string `yaml:"method,omitempty"`
	// Needs, Intelligence, Strategy, Measures, Roadmap, Capacity and
	// TraceLinks are the optional strategy documents (ADR-EMG-293); a module
	// of kind strategy requires Strategy and needs no system document.
	Needs        []string `yaml:"needs,omitempty"`
	Intelligence []string `yaml:"intelligence,omitempty"`
	Strategy     []string `yaml:"strategy,omitempty"`
	Measures     []string `yaml:"measures,omitempty"`
	Roadmap      []string `yaml:"roadmap,omitempty"`
	Capacity     []string `yaml:"capacity,omitempty"`
	TraceLinks   []string `yaml:"traceLinks,omitempty"`
	// Enterprise and Governance are the optional enterprise architecture
	// documents (ADR-EMG-294).
	Enterprise []string `yaml:"enterprise,omitempty"`
	Governance []string `yaml:"governance,omitempty"`
	// Extensions is the optional extension document of any module kind
	// (ADR-EMG-300).
	Extensions []string `yaml:"extensions,omitempty"`
}

// ModuleIdentity is the published identity and human-facing metadata of a model.
// TRLC-LINKS: REQ-EMG-044, REQ-EMG-047
type ModuleIdentity struct {
	Path         string `yaml:"path"`
	Version      string `yaml:"version"`
	ModelID      string `yaml:"modelId"`
	Title        string `yaml:"title"`
	Introduction string `yaml:"introduction"`
	Kind         string `yaml:"kind"`
}

// ManifestDependency selects publications from an exact external module.
// TRLC-LINKS: REQ-EMG-047, REQ-EMG-049, REQ-EMG-051
type ManifestDependency struct {
	Alias        string   `yaml:"alias"`
	Path         string   `yaml:"path"`
	Version      string   `yaml:"version"`
	Publications []string `yaml:"publications"`
}

// ManifestPublication exports typed stable identifiers from this module.
// TRLC-LINKS: REQ-EMG-047, REQ-EMG-049, REQ-EMG-051
type ManifestPublication struct {
	ID           string   `yaml:"id"`
	Architecture []string `yaml:"architecture"`
	Behavior     []string `yaml:"behavior"`
	Assurance    []string `yaml:"assurance"`
	Compliance   []string `yaml:"compliance"`
	Requirements []string `yaml:"requirements"`
	Views        []string `yaml:"views"`
	// Process exposes top-level IDs of the process document (flows with their
	// steps, roles, tools, artifact types, standards with their clauses,
	// phases) and Method the method bindings (ADR-EMG-264).
	Process []string `yaml:"process,omitempty"`
	Method  []string `yaml:"method,omitempty"`
	// Strategy exposes records of the strategy documents that a model above
	// may link to (ADR-EMG-293).
	Strategy []string `yaml:"strategy,omitempty"`
	// Enterprise and Governance expose records of the enterprise and
	// governance documents; a value stream exposes its stages and a policy
	// its clauses (ADR-EMG-294).
	Enterprise []string `yaml:"enterprise,omitempty"`
	Governance []string `yaml:"governance,omitempty"`
}

// ManifestHealth is engmod.yml health: the optional code health
// configuration (ADR-EMG-051). Exclude lists paths left out of the report
// (the inferenceHints.exclude dialect), Thresholds overrides the default
// warn and high limit per smell code, Overrides does so for the paths it
// names, Waivers waives single findings on an accepted decision, Baseline
// accepts a whole file of existing findings on one and PolicyDecision records
// a weakening of this very block. Value
// rules are checked by internal/validate; a manifest without health leaves
// every output unchanged.
// TRLC-LINKS: REQ-EMG-153, REQ-EMG-154, REQ-EMG-160
type ManifestHealth struct {
	Exclude    []string                   `yaml:"exclude,omitempty"`
	Thresholds map[string]HealthThreshold `yaml:"thresholds,omitempty"`
	Overrides  []HealthOverride           `yaml:"overrides,omitempty"`
	Waivers    []HealthWaiver             `yaml:"waivers,omitempty"`
	// Baseline names the committed file of accepted existing findings
	// (ADR-EMG-059); nil means no baseline.
	Baseline *HealthBaseline `yaml:"baseline,omitempty"`
	// PolicyDecision is an accepted decision that records a weakening of the
	// health policy (a higher limit, a wider exclude, a lower tier) that a
	// change makes against its base revision (ADR-EMG-051, amended by the review). It is validated
	// like a waiver decision; without it enghealth check reports the weakening
	// as health.policy_weakened.
	PolicyDecision string `yaml:"policyDecision,omitempty"`
	// Floor is the lowest file score that needs no baseline cover
	// (ADR-EMG-087); nil means DefaultHealthFloor, the highest score. It is
	// validated by internal/validate (model.invalid_health_floor) and lowering
	// it against the base revision is a weakening (health.policy_weakened).
	Floor *float64 `yaml:"floor,omitempty"`
}

// HealthBaseline is health.baseline: File is a path relative to the manifest
// directory of a JSON file in the format engmod-health-baseline/1 (see
// health_baseline.go) and Decision the accepted decision that justifies
// carrying that debt.
// TRLC-LINKS: REQ-EMG-153, REQ-EMG-154
type HealthBaseline struct {
	File     string `yaml:"file"`
	Decision string `yaml:"decision"`
}

// HealthThreshold is the limit pair of one smell code: a value at or above
// Warn is a warning finding, at or above High a high finding.
// TRLC-LINKS: REQ-EMG-153
type HealthThreshold struct {
	Warn int `yaml:"warn"`
	High int `yaml:"high"`
}

// HealthOverride replaces thresholds for the paths matching Path.
// TRLC-LINKS: REQ-EMG-153
type HealthOverride struct {
	Path       string                     `yaml:"path"`
	Thresholds map[string]HealthThreshold `yaml:"thresholds,omitempty"`
}

// HealthWaiver waives the finding of Code in Function of the file Path; the
// Decision must be an accepted decision.
// TRLC-LINKS: REQ-EMG-154
type HealthWaiver struct {
	Code     string `yaml:"code"`
	Path     string `yaml:"path"`
	Function string `yaml:"function"`
	Decision string `yaml:"decision"`
}

// CodeCoverage is engmod.yml codeCoverage (ADR-EMG-069): the optional
// configuration of the element to code coverage checks. Exempt lists the
// model elements that are deliberately not implemented in this repository.
// TRLC-LINKS: REQ-EMG-176
// ENGMODEL-LINKS: FU-MODEL-LOADER
type CodeCoverage struct {
	Exempt []CodeExemption `yaml:"exempt,omitempty"`
}

// CodeExemption exempts the model element ID from the element to code
// coverage checks. Reason says why no code names it (at least
// CodeExemptionMinReason characters) and Decision is the accepted decision
// that justifies it, shaped like a HealthWaiver.
// TRLC-LINKS: REQ-EMG-176
// ENGMODEL-LINKS: FU-MODEL-LOADER
type CodeExemption struct {
	ID       string `yaml:"id"`
	Reason   string `yaml:"reason"`
	Decision string `yaml:"decision"`
}

// CodeExemptionMinReason is the least length, in characters, of the reason of
// a code exemption; manifest.cue states the same limit.
const CodeExemptionMinReason = 20

// ManifestDocument is the only schema-v2 model entry point.
// TRLC-LINKS: REQ-EMG-044, REQ-EMG-046, REQ-EMG-047, REQ-EMG-049, REQ-EMG-051
type ManifestDocument struct {
	SchemaVersion  int                   `yaml:"schemaVersion"`
	Module         ModuleIdentity        `yaml:"module"`
	Documents      DocumentReferences    `yaml:"documents"`
	Dependencies   []ManifestDependency  `yaml:"dependencies"`
	Publications   []ManifestPublication `yaml:"publications"`
	InferenceHints InferenceHints        `yaml:"inferenceHints"`
	// RequirementLinks is the requirement link strictness: strict or guided.
	// Validation requires it (model.requirement_links_missing); the library
	// reads empty as guided. See RequirementLinkMode.
	RequirementLinks string `yaml:"requirementLinks,omitempty"`
	// CodeCoverage lists the model elements that are deliberately not
	// implemented here (ADR-EMG-069); nil means no exemption. It sits before
	// Lifecycle so that lifecycle and health stay the last two fields.
	CodeCoverage *CodeCoverage `yaml:"codeCoverage,omitempty"`
	// Lifecycle declares the life-cycle tier of the module. Validation
	// requires it (lifecycle.missing); the library accepts nil so that tools
	// can load and report a model without one. See ManifestLifecycle.
	Lifecycle *ManifestLifecycle `yaml:"lifecycle,omitempty"`
	// Health configures the code health report; validation requires it from
	// tier product (health.block_missing); the library reads nil as no
	// health block (nothing is validated or reported). See ManifestHealth.
	Health *ManifestHealth `yaml:"health,omitempty"`
}

// ModelMeta is the aggregate model identity retained for downstream consumers.
type ModelMeta struct {
	ID           string             `yaml:"id"`
	Title        string             `yaml:"title"`
	Introduction string             `yaml:"introduction"`
	Documents    DocumentReferences `yaml:"-"`
}

// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type Decision struct {
	ID           string   `yaml:"id"`
	Title        string   `yaml:"title"`
	Status       string   `yaml:"status"`
	Date         string   `yaml:"date"`
	Context      string   `yaml:"context"`
	Decision     string   `yaml:"decision"`
	Consequences []string `yaml:"consequences"`
	// AcceptedBy records the person who accepted the decision (REQ-EMG-230):
	// expected on an accepted DEC-TIER-* or DEC-INFO-CLASS decision
	// (decision.acceptance_unrecorded). The json omitempty keeps the semantic
	// metadata of a decision without it unchanged.
	AcceptedBy *AcceptanceRecord `yaml:"acceptedBy" json:",omitempty"`
	// InfoClass is the information class of the decision (ADR-EMG-299).
	InfoClass *InfoClass `yaml:"infoClass,omitempty" json:",omitempty"`
	// Authority is the decision-rights level the decision is made at and the
	// deciding role (ADR-EMG-298); ExtRef its identity in a source system.
	Authority *DecisionAuthority `yaml:"authority,omitempty" json:",omitempty"`
	// Supersedes lists the decisions this one replaces and SupersededBy the
	// decision that replaced it (ADR-EMG-298).
	Supersedes   []string `yaml:"supersedes,omitempty" json:",omitempty"`
	SupersededBy string   `yaml:"supersededBy,omitempty" json:",omitempty"`
	ExtRef       *ExtRef  `yaml:"extRef,omitempty" json:",omitempty"`
}

// DecisionAuthority is where a decision is made: a decision-rights level
// (DRL-) and the deciding role, an owner reference (ADR-EMG-298).
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type DecisionAuthority struct {
	Level   string `yaml:"level,omitempty"`
	Decider string `yaml:"decider,omitempty"`
}

// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type FunctionalGroup struct {
	ID          string   `yaml:"id"`
	Name        string   `yaml:"name"`
	Description string   `yaml:"description"`
	Prose       string   `yaml:"prose"`
	Tags        []string `yaml:"tags"`
}

// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type FunctionalUnit struct {
	ID    string   `yaml:"id"`
	Name  string   `yaml:"name"`
	Group string   `yaml:"group"`
	Tags  []string `yaml:"tags"`
	Prose string   `yaml:"prose"`
	// StackLayer, DeployableTo and DefaultContinuum are intrinsic to the
	// product (ADR-EMG-335): the stack layer of the unit, the continuum tiers
	// it can run on and the tier it runs on when no placement puts it on a
	// host. Where it is deployed is the deployment of a project.
	StackLayer       string   `yaml:"stackLayer,omitempty" json:",omitempty"`
	DeployableTo     []string `yaml:"deployableTo,omitempty" json:",omitempty"`
	DefaultContinuum string   `yaml:"defaultContinuum,omitempty" json:",omitempty"`
}

// Actor is an actor of the architecture. Kind, optional, says what it is:
// person (a person or a role people hold), agent (an AI model, agent or bot)
// or system (a pipeline, service or other automation); an acceptance by an
// actor of kind agent or system never counts (REQ-EMG-240).
// TRLC-LINKS: REQ-EMG-240
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type Actor struct {
	ID          string `yaml:"id"`
	Name        string `yaml:"name"`
	Description string `yaml:"description"`
	Kind        string `yaml:"kind,omitempty" json:",omitempty"`
}

// The kinds of an actor (Actor.Kind).
const (
	ActorKindPerson = "person"
	ActorKindAgent  = "agent"
	ActorKindSystem = "system"
)

// ActorKinds are the values of Actor.Kind.
var ActorKinds = []string{ActorKindPerson, ActorKindAgent, ActorKindSystem}

// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL, FU-THREAT-EXPORTER
type AttackVector struct {
	ID          string `yaml:"id"`
	Name        string `yaml:"name"`
	Description string `yaml:"description"`
}

// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type ReferencedElement struct {
	ID          string `yaml:"id"`
	Kind        string `yaml:"kind"`
	Layer       string `yaml:"layer"`
	Name        string `yaml:"name"`
	Description string `yaml:"description"`
	Version     string `yaml:"version"`
	Date        string `yaml:"date"`
	URI         string `yaml:"uri"`
	Publisher   string `yaml:"publisher"`
	// Continuum is the continuum tier the external element runs on, or
	// with-users for one that runs where its users run (ADR-EMG-335).
	Continuum string `yaml:"continuum,omitempty" json:",omitempty"`
}

// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type Mapping struct {
	Type        string `yaml:"type"`
	From        string `yaml:"from"`
	To          string `yaml:"to"`
	Description string `yaml:"description"`
}

// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type Interface struct {
	ID        string `yaml:"id"`
	Name      string `yaml:"name"`
	Protocol  string `yaml:"protocol"`
	Endpoint  string `yaml:"endpoint"`
	SchemaRef string `yaml:"schemaRef"`
	Owner     string `yaml:"owner"`
	// CarriedBy are the hardware interfaces, buses or network links, that
	// carry the interface, in order from its source (ADR-EMG-335).
	CarriedBy []string `yaml:"carriedBy,omitempty" json:",omitempty"`
}

// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type DataObject struct {
	ID              string   `yaml:"id"`
	Name            string   `yaml:"name"`
	TermRef         string   `yaml:"termRef"`
	SchemaRef       string   `yaml:"schemaRef"`
	Sensitivity     string   `yaml:"sensitivity"`
	Classification  string   `yaml:"classification"`
	RegulatoryTags  []string `yaml:"regulatoryTags"`
	Retention       string   `yaml:"retention"`
	Confidentiality string   `yaml:"confidentiality"`
	Integrity       string   `yaml:"integrity"`
	Availability    string   `yaml:"availability"`
	// Domain names the enterprise data domain (DD-) of the data object
	// (ADR-EMG-294).
	Domain string `yaml:"domain,omitempty" json:",omitempty"`
}

// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL, DEP-LOCAL-WORKSPACE, DEP-CI-PIPELINE
type DeploymentTarget struct {
	ID          string `yaml:"id"`
	Name        string `yaml:"name"`
	Environment string `yaml:"environment"`
	Region      string `yaml:"region"`
	Account     string `yaml:"account"`
	Cluster     string `yaml:"cluster"`
	Namespace   string `yaml:"namespace"`
	TrustZone   string `yaml:"trustZone"`
	// Continuum is the continuum tier of the target (ADR-EMG-335).
	Continuum string `yaml:"continuum,omitempty" json:",omitempty"`
}

// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL, CTRL-TRACEABILITY-COVERAGE
type Control struct {
	ID          string `yaml:"id"`
	Name        string `yaml:"name"`
	Category    string `yaml:"category"`
	Description string `yaml:"description"`
}

// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL, CTRL-TRACEABILITY-COVERAGE
type ControlEvidence struct {
	Path        string `yaml:"path"`
	Description string `yaml:"description"`
}

// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL, CTRL-TRACEABILITY-COVERAGE, FU-OSCAL-EXPORTER
type ComplianceProfile struct {
	ID          string `yaml:"id"`
	Href        string `yaml:"href"`
	CatalogHref string `yaml:"catalogHref"`
}

// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL, CTRL-TRACEABILITY-COVERAGE, FU-OSCAL-EXPORTER
type ComplianceMapping struct {
	ID                   string            `yaml:"id"`
	ProfileRef           string            `yaml:"profileRef"`
	ControlIDs           []string          `yaml:"controlIds"`
	ModelControlRef      string            `yaml:"modelControlRef"`
	AppliesTo            []string          `yaml:"appliesTo"`
	ImplementationType   string            `yaml:"implementationType"`
	ImplementationStatus string            `yaml:"implementationStatus"`
	Status               string            `yaml:"status"`
	Narrative            string            `yaml:"narrative"`
	Rationale            string            `yaml:"rationale"`
	Evidence             []ControlEvidence `yaml:"evidence"`
	InheritedFrom        []string          `yaml:"inheritedFrom"`
	ResponsibleRoles     []string          `yaml:"responsibleRoles"`
}

// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL, CTRL-TRACEABILITY-COVERAGE, FU-OSCAL-EXPORTER
type ComplianceModel struct {
	Profiles []ComplianceProfile `yaml:"profiles"`
	Mappings []ComplianceMapping `yaml:"mappings"`
}

// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL, FU-THREAT-EXPORTER
type RiskEvidence struct {
	Path        string `yaml:"path"`
	Description string `yaml:"description"`
}

// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL, FU-THREAT-EXPORTER
type Risk struct {
	ID         string   `yaml:"id"`
	Title      string   `yaml:"title"`
	Statement  string   `yaml:"statement"`
	Status     string   `yaml:"status"`
	Likelihood string   `yaml:"likelihood"`
	Impact     string   `yaml:"impact"`
	Response   string   `yaml:"response"`
	Owner      string   `yaml:"owner"`
	AppliesTo  []string `yaml:"appliesTo"`
	// Dependencies names manifest dependency aliases (engmod.yml
	// dependencies[].alias) the risk is about: an accepted risk listing an
	// alias accepts that dependency below the system's life-cycle tier.
	Dependencies    []string       `yaml:"dependencies,omitempty"`
	RelatedControls []string       `yaml:"relatedControls"`
	AttackVectors   []string       `yaml:"attackVectors"`
	ThreatScenarios []string       `yaml:"threatScenarios"`
	Evidence        []RiskEvidence `yaml:"evidence"`
	ResidualRisk    string         `yaml:"residualRisk"`
	Rationale       string         `yaml:"rationale"`
	// AcceptedBy records the owner's acceptance; required when the risk is
	// accepted (status accepted or response accept).
	AcceptedBy *AcceptanceRecord `yaml:"acceptedBy"`
	// AcceptsFindings names the blocking findings (engine diagnostic codes or
	// engineering-flow policy codes, for example a missing human review or a
	// pull request over its size limit) the owner accepted as this risk for
	// the one revision in acceptedBy.revision, which is then required
	// (REQ-EMG-234).
	AcceptsFindings []string `yaml:"acceptsFindings,omitempty" json:",omitempty"`
}

// AcceptanceRecord is the evidence that a person accepted a decision, a risk
// or a threat scenario: who (an ACT-* actor, an @login or a name, never an AI
// model or agent), when (YYYY-MM-DD), the person's own words (statement) or a
// decision whose context quotes them (decisionRef), how independent the
// accepting person is of the author of what it accepts (independence: author
// or other-person) and, optionally, the RAPID or
// life-cycle role it was given in and the git tree or commit SHA it applies
// to (revision; required when the record accepts blocking findings).
// TRLC-LINKS: REQ-EMG-230, REQ-EMG-231, REQ-EMG-239
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL, FU-THREAT-EXPORTER
type AcceptanceRecord struct {
	Actor        string `yaml:"actor"`
	Date         string `yaml:"date"`
	Statement    string `yaml:"statement"`
	DecisionRef  string `yaml:"decisionRef"`
	Role         string `yaml:"role,omitempty" json:",omitempty"`
	Revision     string `yaml:"revision,omitempty" json:",omitempty"`
	Independence string `yaml:"independence,omitempty" json:",omitempty"`
}

// The independence values of an acceptance record: how far the accepting
// person is from the author of what they accept (REQ-EMG-231, REQ-EMG-239).
// An acceptance is a person's, so only the two values of a person apply; the
// values same-model and other-model of a review line describe a check by an
// AI model and are no acceptance.
const (
	// IndependenceAuthor: the accepting person wrote it.
	IndependenceAuthor = "author"
	// IndependenceOtherPerson: a person other than its author accepted it.
	IndependenceOtherPerson = "other-person"
)

// Independences are the independence values of an acceptance record, from
// the least to the most independent.
var Independences = []string{IndependenceAuthor, IndependenceOtherPerson}

// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type POAMArtifact struct {
	Path        string `yaml:"path"`
	Description string `yaml:"description"`
}

// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL, FU-THREAT-EXPORTER
type POAMItem struct {
	ID              string         `yaml:"id"`
	RiskRef         string         `yaml:"riskRef"`
	Milestone       string         `yaml:"milestone"`
	DueDate         string         `yaml:"dueDate"`
	Status          string         `yaml:"status"`
	ResponsibleRole string         `yaml:"responsibleRole"`
	Artifacts       []POAMArtifact `yaml:"artifacts"`
	// Defers names the findings the item accepts as existing (ADR-EMG-095):
	// while the item is open, its milestone is tier:<project tier> and its
	// DueDate has not passed, each named finding is reported as a deferred
	// warning.
	Defers []POAMDefer `yaml:"defers,omitempty"`
	// Reason says why the findings of Defers are accepted until DueDate
	// (ADR-EMG-095); an item with defers needs one
	// (lifecycle.poam_defers_unreasoned).
	Reason string `yaml:"reason,omitempty"`
}

// POAMDefer is one finding set a POA&M item defers: the exact code and the
// location, by Path (the diagnostic path or its stable location) or by Ref
// (the ID of an item on the stable location). There is no code pattern and
// no code-wide entry (ADR-EMG-095).
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type POAMDefer struct {
	Code string `yaml:"code"`
	Path string `yaml:"path,omitempty"`
	Ref  string `yaml:"ref,omitempty"`
}

// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL, TB-REPO-WORKSPACE, TB-EXTERNAL-VALIDATION-TOOLS
type TrustBoundary struct {
	ID           string   `yaml:"id"`
	Name         string   `yaml:"name"`
	Description  string   `yaml:"description"`
	BoundaryType string   `yaml:"boundaryType"`
	ParentRef    string   `yaml:"parentRef"`
	Members      []string `yaml:"members"`
}

// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL, EVT-MODEL-UPDATED, EVT-GENERATION-RUN-REQUESTED, EVT-VALIDATION-FAILED, EVT-ARTIFACT-GENERATED
type Event struct {
	ID          string `yaml:"id"`
	Name        string `yaml:"name"`
	Description string `yaml:"description"`
	// Requirements are the REQ-* IDs the event realizes; behavior.event_unlinked
	// asks for them on each event a machine transition uses (REQ-EMG-177). The
	// json omitempty keeps the event's semantic metadata unchanged when unset.
	Requirements []string `yaml:"requirements" json:",omitempty"`
}

// FlowStep is one step of a flow. Next are the ways out of the step, each a
// step ID or a step with its condition (ADR-EMG-334); Next.Steps() gives the
// step IDs. Raises are the events the step raises when it happens
// (ADR-EMG-336), the events that drive the transitions of the machines while
// the flow plays (AuthoredArchitecture.ReplayFlow).
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
// TRLC-LINKS: REQ-EMG-368
type FlowStep struct {
	ID                  string   `yaml:"id"`
	Ref                 string   `yaml:"ref"`
	Kind                string   `yaml:"kind"`
	FlowType            string   `yaml:"flowType"`
	Direction           string   `yaml:"direction"`
	Frequency           string   `yaml:"frequency"`
	SourceRef           string   `yaml:"sourceRef"`
	DestinationRef      string   `yaml:"destinationRef"`
	Action              string   `yaml:"action"`
	Channel             string   `yaml:"channel"`
	Protocol            string   `yaml:"protocol"`
	DataIn              []string `yaml:"dataIn"`
	DataOut             []string `yaml:"dataOut"`
	DataRefs            []string `yaml:"dataRefs"`
	InterfaceRef        string   `yaml:"interfaceRef"`
	TrustBoundaryRef    string   `yaml:"trustBoundaryRef"`
	BoundaryCrossing    bool     `yaml:"boundaryCrossing"`
	Authentication      string   `yaml:"authentication"`
	EncryptionInTransit string   `yaml:"encryptionInTransit"`
	IntegrityProtection string   `yaml:"integrityProtection"`
	Next                FlowNext `yaml:"next"`
	OnError             []string `yaml:"onError"`
	Async               bool     `yaml:"async"`
	Optional            bool     `yaml:"optional"`
	// Raises are the behavior or catalog events (EVT-*) the step raises; the
	// JSON omits an empty list, so a flow without raises encodes as before.
	Raises []string `yaml:"raises,omitempty" json:",omitempty"`
}

// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type Flow struct {
	ID                  string            `yaml:"id"`
	Title               string            `yaml:"title"`
	Kind                string            `yaml:"kind"`
	Methodology         string            `yaml:"methodology"`
	Direction           string            `yaml:"direction"`
	Frequency           string            `yaml:"frequency"`
	SourceRef           string            `yaml:"sourceRef"`
	DestinationRef      string            `yaml:"destinationRef"`
	Protocol            string            `yaml:"protocol"`
	Channel             string            `yaml:"channel"`
	Authentication      string            `yaml:"authentication"`
	EncryptionInTransit string            `yaml:"encryptionInTransit"`
	IntegrityProtection string            `yaml:"integrityProtection"`
	DataRefs            []string          `yaml:"dataRefs"`
	Description         string            `yaml:"description"`
	Criticality         string            `yaml:"criticality"`
	Threats             []string          `yaml:"threats"`
	Entry               []string          `yaml:"entry"`
	Exits               []string          `yaml:"exits"`
	Steps               []FlowStep        `yaml:"steps"`
	Properties          map[string]string `yaml:"properties"`
}

// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL, FU-THREAT-EXPORTER
type ThreatScenarioEvidence struct {
	Path        string `yaml:"path"`
	Description string `yaml:"description"`
}

// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL, FU-THREAT-EXPORTER
type ThreatScenario struct {
	ID               string                   `yaml:"id"`
	Title            string                   `yaml:"title"`
	Summary          string                   `yaml:"summary"`
	Category         string                   `yaml:"category"`
	Stride           string                   `yaml:"stride"`
	CWE              []string                 `yaml:"cwe"`
	AttackVectorRef  string                   `yaml:"attackVectorRef"`
	AppliesTo        []string                 `yaml:"appliesTo"`
	FlowRefs         []string                 `yaml:"flowRefs"`
	EntryPoint       string                   `yaml:"entryPoint"`
	Preconditions    []string                 `yaml:"preconditions"`
	ExploitPath      []string                 `yaml:"exploitPath"`
	Likelihood       string                   `yaml:"likelihood"`
	Impact           string                   `yaml:"impact"`
	Severity         string                   `yaml:"severity"`
	Status           string                   `yaml:"status"`
	Owner            string                   `yaml:"owner"`
	RiskRef          string                   `yaml:"riskRef"`
	RelatedControls  []string                 `yaml:"relatedControls"`
	AssumptionRefs   []string                 `yaml:"assumptionRefs"`
	OutOfScopeRefs   []string                 `yaml:"outOfScopeRefs"`
	MitigationRefs   []string                 `yaml:"mitigationRefs"`
	VerificationRefs []string                 `yaml:"verificationRefs"`
	Detection        []string                 `yaml:"detection"`
	Evidence         []ThreatScenarioEvidence `yaml:"evidence"`
	// AcceptedBy records the owner's acceptance; required when status is accepted.
	AcceptedBy *AcceptanceRecord `yaml:"acceptedBy"`
}

// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL, FU-THREAT-EXPORTER
type ThreatAssumptionEvidence struct {
	Path        string `yaml:"path"`
	Description string `yaml:"description"`
}

// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL, FU-THREAT-EXPORTER
type ThreatAssumption struct {
	ID        string                     `yaml:"id"`
	Title     string                     `yaml:"title"`
	Statement string                     `yaml:"statement"`
	Status    string                     `yaml:"status"`
	Owner     string                     `yaml:"owner"`
	AppliesTo []string                   `yaml:"appliesTo"`
	Rationale string                     `yaml:"rationale"`
	Evidence  []ThreatAssumptionEvidence `yaml:"evidence"`
}

// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL, FU-THREAT-EXPORTER
type ThreatOutOfScopeEvidence struct {
	Path        string `yaml:"path"`
	Description string `yaml:"description"`
}

// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL, FU-THREAT-EXPORTER
type ThreatOutOfScope struct {
	ID        string                     `yaml:"id"`
	Title     string                     `yaml:"title"`
	Reason    string                     `yaml:"reason"`
	Status    string                     `yaml:"status"`
	Owner     string                     `yaml:"owner"`
	AppliesTo []string                   `yaml:"appliesTo"`
	ExpiresOn string                     `yaml:"expiresOn"`
	Evidence  []ThreatOutOfScopeEvidence `yaml:"evidence"`
}

// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL, FU-THREAT-EXPORTER
type ThreatMitigationEvidence struct {
	Path        string `yaml:"path"`
	Description string `yaml:"description"`
}

// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL, FU-THREAT-EXPORTER, CTRL-TRACEABILITY-COVERAGE
type ThreatMitigation struct {
	ID                string                     `yaml:"id"`
	ThreatScenarioRef string                     `yaml:"threatScenarioRef"`
	ControlRef        string                     `yaml:"controlRef"`
	Status            string                     `yaml:"status"`
	Effectiveness     string                     `yaml:"effectiveness"`
	Owner             string                     `yaml:"owner"`
	Notes             string                     `yaml:"notes"`
	VerificationRefs  []string                   `yaml:"verificationRefs"`
	Evidence          []ThreatMitigationEvidence `yaml:"evidence"`
}

// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL, CTRL-TRACEABILITY-COVERAGE
type ControlVerificationEvidence struct {
	Path        string `yaml:"path"`
	Description string `yaml:"description"`
}

// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL, CTRL-TRACEABILITY-COVERAGE
type ControlVerification struct {
	ID                 string                        `yaml:"id"`
	ControlRef         string                        `yaml:"controlRef"`
	ThreatScenarioRefs []string                      `yaml:"threatScenarioRefs"`
	RiskRefs           []string                      `yaml:"riskRefs"`
	Method             string                        `yaml:"method"`
	Status             string                        `yaml:"status"`
	Owner              string                        `yaml:"owner"`
	LastTested         string                        `yaml:"lastTested"`
	Findings           []string                      `yaml:"findings"`
	Evidence           []ControlVerificationEvidence `yaml:"evidence"`
	// VerificationRefs names the tests that verify the control: inferred CODE
	// identifiers of test declarations (CODE-<PATH>--<NAME>) or requirement IDs
	// whose linked tests verify it.
	VerificationRefs []string `yaml:"verificationRefs"`
}

// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type AuthoredArchitecture struct {
	FunctionalGroups     []FunctionalGroup     `yaml:"functionalGroups"`
	FunctionalUnits      []FunctionalUnit      `yaml:"functionalUnits"`
	Actors               []Actor               `yaml:"actors"`
	AttackVectors        []AttackVector        `yaml:"attackVectors"`
	ReferencedElements   []ReferencedElement   `yaml:"referencedElements"`
	Interfaces           []Interface           `yaml:"interfaces"`
	DataObjects          []DataObject          `yaml:"dataObjects"`
	DeploymentTargets    []DeploymentTarget    `yaml:"deploymentTargets"`
	HardwareItems        []HardwareItem        `yaml:"hardwareItems"`
	HardwareInterfaces   []HardwareInterface   `yaml:"hardwareInterfaces"`
	Controls             []Control             `yaml:"controls"`
	Risks                []Risk                `yaml:"risks"`
	POAMItems            []POAMItem            `yaml:"poamItems"`
	TrustBoundaries      []TrustBoundary       `yaml:"trustBoundaries"`
	Events               []Event               `yaml:"events"`
	Flows                []Flow                `yaml:"flows"`
	Machines             []Machine             `yaml:"machines"`
	ThreatScenarios      []ThreatScenario      `yaml:"threatScenarios"`
	ThreatAssumptions    []ThreatAssumption    `yaml:"threatAssumptions"`
	ThreatOutOfScope     []ThreatOutOfScope    `yaml:"threatOutOfScope"`
	ThreatMitigations    []ThreatMitigation    `yaml:"threatMitigations"`
	ControlVerifications []ControlVerification `yaml:"controlVerifications"`
	Mappings             []Mapping             `yaml:"mappings"`
	// Deployment is the deployment of the project (ADR-EMG-335).
	Deployment *DeploymentModel `yaml:"deployment,omitempty" json:",omitempty"`
}

// ArchitectureInput owns schema-v2 structural architecture declarations.
type ArchitectureInput struct {
	FunctionalGroups   []FunctionalGroup   `yaml:"functionalGroups"`
	FunctionalUnits    []FunctionalUnit    `yaml:"functionalUnits"`
	Actors             []Actor             `yaml:"actors"`
	ReferencedElements []ReferencedElement `yaml:"referencedElements"`
	Interfaces         []Interface         `yaml:"interfaces"`
	DataObjects        []DataObject        `yaml:"dataObjects"`
	DeploymentTargets  []DeploymentTarget  `yaml:"deploymentTargets"`
	HardwareItems      []HardwareItem      `yaml:"hardwareItems"`
	HardwareInterfaces []HardwareInterface `yaml:"hardwareInterfaces"`
	Contract           ContractModel       `yaml:"contract"`
	Composition        InputComposition    `yaml:"composition"`
	Semantics          SemanticContent     `yaml:"semantics"`
	// Deployment places units on hosts (ADR-EMG-335).
	Deployment *DeploymentModel `yaml:"deployment,omitempty" json:",omitempty"`
}

// InputComposition references manifest dependencies and their selected publications.
type InputComposition struct {
	Subsystems    []InputSubsystem `yaml:"subsystems"`
	Satisfactions []Satisfaction   `yaml:"satisfactions"`
}

// InputSubsystem identifies a child solely through a manifest dependency publication.
type InputSubsystem struct {
	ID          string `yaml:"id"`
	Name        string `yaml:"name"`
	Dependency  string `yaml:"dependency"`
	Publication string `yaml:"publication"`
	Description string `yaml:"description"`
}

// ArchitectureInputDocument is the schema-v2 structural architecture document.
// TRLC-LINKS: REQ-EMG-044, REQ-EMG-046
type ArchitectureInputDocument struct {
	SchemaVersion int               `yaml:"schemaVersion"`
	Architecture  ArchitectureInput `yaml:"architecture"`
}

// BehaviorModel owns authored behavior and typed relationships.
type BehaviorModel struct {
	Events        []Event   `yaml:"events"`
	Flows         []Flow    `yaml:"flows"`
	Relationships []Mapping `yaml:"relationships"`
	Machines      []Machine `yaml:"machines"`
}

// Machine is a first-class state machine authored in behavior.machines. It
// has exactly one initial state, typed variables, guarded transitions and
// invariants. Guards, effects and invariant expressions stay source strings in
// the authored model and are parsed during semantic projection.
//
// TRLC-LINKS: REQ-EMG-135
type Machine struct {
	ID          string              `yaml:"id"`
	Name        string              `yaml:"name"`
	Description string              `yaml:"description"`
	Owner       string              `yaml:"owner"`   // implementing functional unit
	Initial     string              `yaml:"initial"` // id of the initial machine state
	Variables   []MachineVariable   `yaml:"variables"`
	States      []MachineState      `yaml:"states"`
	Transitions []MachineTransition `yaml:"transitions"`
	Invariants  []MachineInvariant  `yaml:"invariants"`
}

// MachineVariable is one typed machine variable with its initial literal.
// TRLC-LINKS: REQ-EMG-135
type MachineVariable struct {
	Name    string `yaml:"name"`
	Type    string `yaml:"type"`    // Integer|Boolean|String
	Initial any    `yaml:"initial"` // int, bool or string literal matching Type
}

// MachineState is one state of a machine; final states end the machine.
// TRLC-LINKS: REQ-EMG-135
type MachineState struct {
	ID          string `yaml:"id"`
	Name        string `yaml:"name"`
	Description string `yaml:"description"`
	Final       bool   `yaml:"final"`
	// Requirements are the REQ-* IDs the state realizes (REQ-EMG-177).
	Requirements []string `yaml:"requirements"`
}

// MachineTransition moves a machine between two of its states, optionally
// triggered by an event and constrained by a guard and an effect.
// TRLC-LINKS: REQ-EMG-135
type MachineTransition struct {
	ID          string `yaml:"id"`
	From        string `yaml:"from"`
	To          string `yaml:"to"`
	On          string `yaml:"on"`
	Guard       string `yaml:"guard"`
	Effect      string `yaml:"effect"`
	Description string `yaml:"description"`
	// Requirements are the REQ-* IDs the transition realizes (REQ-EMG-177).
	Requirements []string `yaml:"requirements"`
}

// MachineInvariant is a boolean expression over machine variables that must
// hold in every reachable state, tied to the requirements it protects.
// TRLC-LINKS: REQ-EMG-135
type MachineInvariant struct {
	ID           string   `yaml:"id"`
	Requirements []string `yaml:"requirements"`
	Expr         string   `yaml:"expr"`
	Description  string   `yaml:"description"`
}

// BehaviorDocument is the schema-v2 behavioral document.
// TRLC-LINKS: REQ-EMG-044, REQ-EMG-046
type BehaviorDocument struct {
	SchemaVersion int           `yaml:"schemaVersion"`
	Behavior      BehaviorModel `yaml:"behavior"`
}

// AssuranceModel owns schema-v2 security and assurance declarations.
type AssuranceModel struct {
	AttackVectors        []AttackVector        `yaml:"attackVectors"`
	Controls             []Control             `yaml:"controls"`
	Risks                []Risk                `yaml:"risks"`
	POAMItems            []POAMItem            `yaml:"poamItems"`
	TrustBoundaries      []TrustBoundary       `yaml:"trustBoundaries"`
	ThreatScenarios      []ThreatScenario      `yaml:"threatScenarios"`
	ThreatAssumptions    []ThreatAssumption    `yaml:"threatAssumptions"`
	ThreatOutOfScope     []ThreatOutOfScope    `yaml:"threatOutOfScope"`
	ThreatMitigations    []ThreatMitigation    `yaml:"threatMitigations"`
	ControlVerifications []ControlVerification `yaml:"controlVerifications"`
}

// AssuranceDocument is the schema-v2 assurance document.
// TRLC-LINKS: REQ-EMG-044, REQ-EMG-046
type AssuranceDocument struct {
	SchemaVersion int            `yaml:"schemaVersion"`
	Assurance     AssuranceModel `yaml:"assurance"`
}

// ComplianceDocument is the schema-v2 compliance document.
// TRLC-LINKS: REQ-EMG-044, REQ-EMG-046
type ComplianceDocument struct {
	SchemaVersion int             `yaml:"schemaVersion"`
	Compliance    ComplianceModel `yaml:"compliance"`
}

// ViewsDocument owns projections, NAF metadata, and authored narratives.
// TRLC-LINKS: REQ-EMG-044, REQ-EMG-046
type ViewsDocument struct {
	SchemaVersion int                  `yaml:"schemaVersion"`
	Views         []View               `yaml:"views"`
	NAF           NAFProfile           `yaml:"naf"`
	Design        DesignModel          `yaml:"design"`
	Documents     []DocumentDefinition `yaml:"documents"`
}

// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL, FU-CODEMAP-INFERENCE, CTRL-TRACEABILITY-COVERAGE, DEP-LOCAL-WORKSPACE
type InferenceHints struct {
	RuntimeSources []string `yaml:"runtimeSources"`
	// CodeSources is no longer supported: the code scope is the module root minus Exclude.
	// It is still decoded so validation can report it instead of failing to load.
	CodeSources              []string `yaml:"codeSources"`
	Exclude                  []string `yaml:"exclude"`
	ExpectedRuntimeKinds     []string `yaml:"expectedRuntimeKinds"`
	OwnershipResolutionOrder []string `yaml:"ownershipResolutionOrder"`
}

// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL, FU-VIEW-PROJECTION
type View struct {
	ID                        string   `yaml:"id"`
	Kind                      string   `yaml:"kind"`
	Roots                     []string `yaml:"roots"`
	AuthoredStatus            string   `yaml:"authoredStatus"`
	AuthoredStatusExplanation string   `yaml:"authoredStatusExplanation"`
	IncludeKinds              []string `yaml:"includeKinds"`
	ExcludeKinds              []string `yaml:"excludeKinds"`
	IncludeMappings           []string `yaml:"includeMappings"`
	ExcludeMappings           []string `yaml:"excludeMappings"`
	MaxDepth                  int      `yaml:"maxDepth"`
	Audience                  string   `yaml:"audience"`
	Abstraction               string   `yaml:"abstraction"`
}

// DocumentControl captures format-neutral identity, lifecycle, and handling metadata.
// TRLC-LINKS: REQ-EMG-044, REQ-EMG-046
type DocumentControl struct {
	Identifier             string `yaml:"identifier"`
	Revision               string `yaml:"revision"`
	Status                 string `yaml:"status"`
	IssuedBy               string `yaml:"issuedBy"`
	IssueDate              string `yaml:"issueDate"`
	Language               string `yaml:"language"`
	DocumentType           string `yaml:"documentType"`
	Confidentiality        string `yaml:"confidentiality"`
	SecurityClassification string `yaml:"securityClassification"`
	ExportControlled       bool   `yaml:"exportControlled"`
	CountryOfOrigin        string `yaml:"countryOfOrigin"`
	ConfidentialityStamp   bool   `yaml:"confidentialityStamp"`
}

// DocumentSection adds authored prose and optional model selections to a document.
// TRLC-LINKS: REQ-EMG-044, REQ-EMG-046
type DocumentSection struct {
	ID          string   `yaml:"id"`
	Title       string   `yaml:"title"`
	Narrative   string   `yaml:"narrative"`
	IncludeRefs []string `yaml:"includeRefs"`
}

// DocumentDefinition selects canonical model content for a formal document.
// TRLC-LINKS: REQ-EMG-044, REQ-EMG-046
type DocumentDefinition struct {
	ID              string            `yaml:"id"`
	Title           string            `yaml:"title"`
	Kind            string            `yaml:"kind"`
	Purpose         string            `yaml:"purpose"`
	Audience        []string          `yaml:"audience"`
	StakeholderRefs []string          `yaml:"stakeholderRefs"`
	ReferenceRefs   []string          `yaml:"referenceRefs"`
	ContentRefs     []string          `yaml:"contentRefs"`
	Sections        []DocumentSection `yaml:"sections"`
	Control         DocumentControl   `yaml:"control"`
}

// NAFProfile adds NATO Architecture Framework metadata to canonical model views.
// It does not define another architecture element graph.
// TRLC-LINKS: REQ-EMG-041
// ENGMODEL-LINKS: FU-MODEL-LOADER, FU-NAF-EXPORTER, REF-NAF-V4-1-SPECIFICATION
type NAFProfile struct {
	Framework               string           `yaml:"framework"`
	Version                 string           `yaml:"version"`
	ArchitectureDescription string           `yaml:"architectureDescription"`
	Stakeholders            []NAFStakeholder `yaml:"stakeholders"`
	Concerns                []NAFConcern     `yaml:"concerns"`
	Products                []NAFProduct     `yaml:"products"`
}

// Enabled reports whether a NAF profile was authored.
// TRLC-LINKS: REQ-EMG-041
func (p NAFProfile) Enabled() bool {
	return p.hasIdentity() || p.hasContent()
}

// hasIdentity reports an authored framework, version or description.
// TRLC-LINKS: REQ-EMG-041
func (p NAFProfile) hasIdentity() bool {
	return p.Framework != "" || p.Version != "" || p.ArchitectureDescription != ""
}

// hasContent reports authored stakeholders, concerns or products.
// TRLC-LINKS: REQ-EMG-041
func (p NAFProfile) hasContent() bool {
	return len(p.Stakeholders) > 0 || len(p.Concerns) > 0 || len(p.Products) > 0
}

// NAFStakeholder binds a NAF stakeholder role to an existing canonical actor.
// TRLC-LINKS: REQ-EMG-041
type NAFStakeholder struct {
	ActorRef string `yaml:"actorRef"`
	Role     string `yaml:"role"`
}

// NAFConcern identifies an architecture concern and its existing stakeholders.
// TRLC-LINKS: REQ-EMG-041
type NAFConcern struct {
	ID              string   `yaml:"id"`
	Name            string   `yaml:"name"`
	Description     string   `yaml:"description"`
	StakeholderRefs []string `yaml:"stakeholderRefs"`
}

// NAFProduct applies an official NAF viewpoint to an existing Engmod view.
// TRLC-LINKS: REQ-EMG-041, REQ-EMG-042
type NAFProduct struct {
	ID          string   `yaml:"id"`
	Viewpoint   string   `yaml:"viewpoint"`
	Title       string   `yaml:"title"`
	ViewRef     string   `yaml:"viewRef"`
	ConcernRefs []string `yaml:"concernRefs"`
}

// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type ArchitectureDocument struct {
	SchemaVersion        int                  `yaml:"schemaVersion"`
	Model                ModelMeta            `yaml:"model"`
	Semantics            SemanticContent      `yaml:"semantics"`
	Decisions            []Decision           `yaml:"-"`
	AuthoredArchitecture AuthoredArchitecture `yaml:"authoredArchitecture"`
	Compliance           ComplianceModel      `yaml:"compliance"`
	Contract             ContractModel        `yaml:"contract"`
	Composition          CompositionModel     `yaml:"composition"`
	InferenceHints       InferenceHints       `yaml:"inferenceHints"`
	NAF                  NAFProfile           `yaml:"naf"`
	Views                []View               `yaml:"views"`
}

// HardwareItem represents a physical platform element (the DO-254 side of the HW/SW boundary).
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type HardwareItem struct {
	ID          string   `yaml:"id"`
	Name        string   `yaml:"name"`
	Kind        string   `yaml:"kind"` // processor|board|lru|sensor|actuator|bus|fpga|gateway|cloud
	PartNumber  string   `yaml:"partNumber"`
	Supplier    string   `yaml:"supplier"`
	SafetyLevel string   `yaml:"safetyLevel"` // DO-254 design assurance level (optional)
	Description string   `yaml:"description"`
	Hosts       []string `yaml:"hosts"` // functional unit or subsystem ids hosted on this item
	// Continuum is the continuum tier of the item and StackLayer its stack
	// layer, hardware or hal (ADR-EMG-335).
	Continuum  string `yaml:"continuum,omitempty" json:",omitempty"`
	StackLayer string `yaml:"stackLayer,omitempty" json:",omitempty"`
}

// HardwareInterface represents a physical connection between hardware items (ICD/IRS data).
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type HardwareInterface struct {
	ID                   string `yaml:"id"`
	Name                 string `yaml:"name"`
	BusType              string `yaml:"busType"` // ARINC429|CAN|SPI|I2C|ethernet|cellular|discrete|analog
	From                 string `yaml:"from"`    // hardware item id
	To                   string `yaml:"to"`      // hardware item id
	Direction            string `yaml:"direction"`
	SoftwareInterfaceRef string `yaml:"softwareInterfaceRef"`
	Description          string `yaml:"description"`
	// SpeedHz is the bus speed and Signals the signals of the interface with
	// the KiCad nets that carry them (ADR-EMG-310); the ports of the
	// electronics document place the signals on connector pins.
	SpeedHz int              `yaml:"speedHz,omitempty"`
	Signals []HardwareSignal `yaml:"signals,omitempty"`
	// DataObjects are the data objects (DATA-*) the interface carries; the
	// code that produces or consumes each is marked with its ID in a unit
	// linked to the interface (ADR-EMG-328).
	DataObjects []string `yaml:"dataObjects,omitempty"`
	// External marks an interface that leaves the product, to which the EMC
	// and power conditions of a qualification profile apply (ADR-EMG-338).
	External bool `yaml:"external,omitempty" json:",omitempty"`
}

// ContractModel is a system's published, parent-agnostic boundary: what it provides and requires.
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type ContractModel struct {
	Provides []ContractEntry `yaml:"provides"` // the public surface a parent may allocate onto
	Requires []ContractEntry `yaml:"requires"` // what the system needs from its environment
	// Assumptions are the assumptions of use (AOU-*): conditions this model
	// relies on and every using system must show hold.
	Assumptions []ContractAssumption `yaml:"assumptions,omitempty"`
}

// ContractAssumption is one assumption of use: a condition the model relies
// on, published like a capability and evidenced by each using system.
// TRLC-LINKS: REQ-EMG-091
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type ContractAssumption struct {
	ID                   string `yaml:"id"`
	Text                 string `yaml:"text"`
	VerificationCriteria string `yaml:"verificationCriteria,omitempty"`
}

// ContractEntry is a single provided or required interface/capability/assumption.
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type ContractEntry struct {
	ID   string `yaml:"id"`
	Kind string `yaml:"kind"` // interface|capability|assumption
	Note string `yaml:"note"`
}

// CompositionModel holds parent-only composition data: referenced subsystems and satisfactions.
// Absent in a leaf system.
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type CompositionModel struct {
	Subsystems    []Subsystem    `yaml:"subsystems"`
	Satisfactions []Satisfaction `yaml:"satisfactions"`
}

// Subsystem is a downward reference to one publication selected from a manifest
// dependency.
// TRLC-LINKS: REQ-EMG-047, REQ-EMG-049, REQ-EMG-051
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type Subsystem struct {
	ID          string `yaml:"id"`
	Name        string `yaml:"name"`
	Dependency  string `yaml:"dependency"`
	Publication string `yaml:"publication"`
	Description string `yaml:"description"`
}

// WorkspaceDocument provides local development replacements for published CUE
// module identities. It is never included in a published module.
// ENGMODEL-LINKS: FU-MODEL-LOADER, FU-SYSTEM-COMPOSITION
type WorkspaceDocument struct {
	SchemaVersion int                    `yaml:"schemaVersion"`
	Replacements  []WorkspaceReplacement `yaml:"replacements"`
}

// WorkspaceReplacement maps one CUE module identity to a local repository.
// ENGMODEL-LINKS: FU-MODEL-LOADER, FU-SYSTEM-COMPOSITION
type WorkspaceReplacement struct {
	Module string `yaml:"module"`
	Path   string `yaml:"path"`
}

// Satisfaction records how a published subsystem need is satisfied by a
// publication-qualified provider or a local hardware item.
// TRLC-LINKS: REQ-EMG-049, REQ-EMG-051
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type Satisfaction struct {
	Need string `yaml:"need"` // alias::ID
	By   string `yaml:"by"`   // alias::ID or local hardware item id
}

// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type Bundle struct {
	ManifestPath string
	// Sources are, per document kind, the files the document was read from
	// and the file and line of each of its stable IDs, keys and list items.
	Sources DocumentSources

	Manifest     ManifestDocument
	Architecture ArchitectureDocument
	Behavior     BehaviorDocument
	Assurance    AssuranceDocument
	Compliance   ComplianceDocument
	Views        ViewsDocument
	Catalog      CatalogDocument
	Decisions    DecisionsDocument
	Requirements RequirementsDocument
	Design       DesignDocument
	Aviation     *AviationDocument
	// Electronics is the electronics document; empty when the manifest names
	// none (Sources.Has tells, ADR-EMG-310).
	Electronics ElectronicsDocument
	// Qualification is the qualification document; empty when the manifest
	// names none (Sources.Has tells, ADR-EMG-338).
	Qualification QualificationDocument
	// ReqLinks is the requirement link file; empty when the manifest names none.
	ReqLinks ReqLinksDocument
	// Process and Method are the process and method documents; empty when the
	// manifest names none (Sources.Has tells).
	Process ProcessDocument
	Method  MethodDocument
	// Needs, Intelligence, Strategy, Measures, Roadmap, Capacity and
	// TraceLinks are the strategy documents; empty when the manifest names
	// none (Sources.Has tells, ADR-EMG-293).
	Needs        NeedsDocument
	Intelligence IntelligenceDocument
	Strategy     StrategyDocument
	Measures     MeasuresDocument
	Roadmap      RoadmapDocument
	Capacity     CapacityDocument
	TraceLinks   TraceLinksDocument
	// Enterprise and Governance are the enterprise architecture documents;
	// empty when the manifest names none (ADR-EMG-294).
	Enterprise EnterpriseDocument
	Governance GovernanceDocument
	// Extensions is the extension document; empty when the manifest names
	// none (ADR-EMG-300).
	Extensions ExtensionDocument

	// CodeIndex, when set, returns how many in-scope files or declarations produce each
	// inferred CODE identifier. It is built lazily, so validation only scans code when the
	// model references a CODE identifier.
	CodeIndex func() map[string]int `yaml:"-" json:"-"`

	// CodeScopeRoot, when set, is the directory the model owns for code instead of the
	// one derived from the git working tree. Composition sets it for a resolved
	// dependency to the dependency's own module directory.
	CodeScopeRoot string `yaml:"-" json:"-"`
}
