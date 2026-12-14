// ENGMODEL-OWNER-UNIT: FU-MODEL-LOADER
package model

// The Go types of the enterprise and governance documents (ADR-EMG-294).
// Each document is a set of top-level record lists, validated by its CUE file
// in schema/ (enterprise.cue, governance.cue) and decoded strictly into these
// types. The records join the strategy records in one index (StrategyIndex),
// whose references internal/validate resolves.

// EnterpriseDocument is the enterprise document (documents.enterprise).
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type EnterpriseDocument struct {
	SchemaVersion        int                  `yaml:"schemaVersion"`
	CapabilityMaps       []CapabilityMap      `yaml:"capabilityMaps,omitempty"`
	BusinessCapabilities []BusinessCapability `yaml:"businessCapabilities,omitempty"`
	ValueStreams         []ValueStream        `yaml:"valueStreams,omitempty"`
	DataDomains          []DataDomain         `yaml:"dataDomains,omitempty"`
	OrgUnits             []OrgUnit            `yaml:"orgUnits,omitempty"`
	Applications         []Application        `yaml:"applications,omitempty"`
}

// CapabilityMap is a business capability map (BCM-).
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type CapabilityMap struct {
	RecordCore `yaml:",inline"`
	Category   string `yaml:"category,omitempty"`
}

// BusinessCapability is what the organisation must be able to do (BCAP-),
// at a level of a capability map; levels below 1 name a parent.
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type BusinessCapability struct {
	RecordCore              `yaml:",inline"`
	Map                     string   `yaml:"map"`
	Level                   int      `yaml:"level"`
	Parent                  string   `yaml:"parent,omitempty"`
	CapabilityType          string   `yaml:"capabilityType,omitempty"`
	OperatingModel          string   `yaml:"operatingModel,omitempty"`
	OperatingModelRationale string   `yaml:"operatingModelRationale,omitempty"`
	Collaborators           []string `yaml:"collaborators,omitempty"`
}

// ValueStage is a stage of a value stream, with an ID local to the stream.
// TRLC-LINKS: REQ-EMG-355
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type ValueStage struct {
	ID          string   `yaml:"id"`
	Title       string   `yaml:"title"`
	Description string   `yaml:"description,omitempty"`
	EnabledBy   []string `yaml:"enabledBy,omitempty"`
	Entry       RefList  `yaml:"entry,omitempty"`
	Exit        RefList  `yaml:"exit,omitempty"`
	Value       RefList  `yaml:"value,omitempty"`
	// ExtRef is the stage's identity in its source system, Refines the
	// stages of other value streams it refines (VS-X/STAGE) and
	// Stakeholders the stakeholders it involves (ADR-EMG-306).
	ExtRef       *ExtRef  `yaml:"extRef,omitempty"`
	Refines      []string `yaml:"refines,omitempty"`
	Stakeholders []string `yaml:"stakeholders,omitempty"`
}

// ValueStream is a value stream (VS-) and its stages; Category and Group
// classify it in the organisation's own words (ADR-EMG-306).
// TRLC-LINKS: REQ-EMG-355
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type ValueStream struct {
	RecordCore       `yaml:",inline"`
	Stages           []ValueStage `yaml:"stages"`
	Specialises      []string     `yaml:"specialises,omitempty"`
	Category         string       `yaml:"category,omitempty"`
	Group            string       `yaml:"group,omitempty"`
	ValueProposition string       `yaml:"valueProposition,omitempty"`
	Stakeholders     []string     `yaml:"stakeholders,omitempty"`
}

// DataDomain is an enterprise data domain (DD-), with the classification
// and handling of its data in the organisation's own words (ADR-EMG-302).
// CreatedBy and UsedBy name capabilities (CAP-, BCAP-).
// TRLC-LINKS: REQ-EMG-355
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type DataDomain struct {
	RecordCore     `yaml:",inline"`
	Classes        []string             `yaml:"classes,omitempty"`
	Home           string               `yaml:"home,omitempty"`
	Scopes         []DataDomainScope    `yaml:"scopes,omitempty"`
	Markings       []string             `yaml:"markings,omitempty"`
	Includes       string               `yaml:"includes,omitempty"`
	Excludes       string               `yaml:"excludes,omitempty"`
	Concepts       string               `yaml:"concepts,omitempty"`
	Why            string               `yaml:"why,omitempty"`
	CreatedBy      []string             `yaml:"createdBy,omitempty"`
	UsedBy         []string             `yaml:"usedBy,omitempty"`
	Placement      *DataDomainPlacement `yaml:"placement,omitempty"`
	Platform       string               `yaml:"platform,omitempty"`
	OpenQuestions  []string             `yaml:"openQuestions,omitempty"`
	SchemeMappings []SchemeMapping      `yaml:"schemeMappings,omitempty"`
}

// DataDomainScope says whether a data domain holds data of an information
// class.
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type DataDomainScope struct {
	Class       string `yaml:"class"`
	Present     bool   `yaml:"present"`
	Description string `yaml:"description,omitempty"`
}

// DataDomainPlacement is a verdict per place, and per group of places,
// where the records of a data domain may be kept.
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type DataDomainPlacement struct {
	Places map[string]string `yaml:"places,omitempty"`
	Groups map[string]string `yaml:"groups,omitempty"`
}

// SchemeMapping is how a data domain maps onto the domains of another
// classification scheme.
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type SchemeMapping struct {
	Scheme  string   `yaml:"scheme"`
	To      []string `yaml:"to"`
	Whole   *bool    `yaml:"whole,omitempty"`
	Partial *bool    `yaml:"partial,omitempty"`
}

// OrgUnit is an organisational unit (ORG-).
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type OrgUnit struct {
	RecordCore `yaml:",inline"`
	Parent     string `yaml:"parent,omitempty"`
	Code       string `yaml:"code,omitempty"`
	Level      *int   `yaml:"level,omitempty"`
}

// CapabilitySupport is a business capability an application supports.
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type CapabilitySupport struct {
	Capability string `yaml:"capability"`
	Fit        string `yaml:"fit,omitempty"`
	Status     string `yaml:"status"`
}

// Application is an application of the portfolio (APP-).
// TRLC-LINKS: REQ-EMG-355
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type Application struct {
	RecordCore            `yaml:",inline"`
	ApplicationType       string              `yaml:"applicationType,omitempty"`
	ApplicationTypeReview string              `yaml:"applicationTypeReview,omitempty"`
	UserBase              string              `yaml:"userBase,omitempty"`
	UsedBy                []string            `yaml:"usedBy,omitempty"`
	Supports              []CapabilitySupport `yaml:"supports,omitempty"`
}

// GovernanceDocument is the governance document (documents.governance).
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type GovernanceDocument struct {
	SchemaVersion  int             `yaml:"schemaVersion"`
	Obligations    []Obligation    `yaml:"obligations,omitempty"`
	Principles     []Principle     `yaml:"principles,omitempty"`
	Policies       []Policy        `yaml:"policies,omitempty"`
	Guardrails     []Guardrail     `yaml:"guardrails,omitempty"`
	DecisionLevels []DecisionLevel `yaml:"decisionLevels,omitempty"`
}

// ObligationBinding is a capability or stage an obligation binds.
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type ObligationBinding struct {
	Capability  string `yaml:"capability,omitempty"`
	Stage       string `yaml:"stage,omitempty"`
	Requirement string `yaml:"requirement,omitempty"`
	Status      string `yaml:"status"`
}

// DataEffect is what an obligation does to the data of a data domain.
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type DataEffect struct {
	DataDomain  string `yaml:"dataDomain"`
	Effect      string `yaml:"effect"`
	Requirement string `yaml:"requirement,omitempty"`
}

// ObligationScope is a value stream or stage an obligation is, or is not,
// inherited by.
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type ObligationScope struct {
	ValueStream string `yaml:"valueStream,omitempty"`
	Stage       string `yaml:"stage,omitempty"`
	Why         string `yaml:"why,omitempty"`
}

// Obligation is that, and where, the organisation is bound (OBL-), with
// the organisation's own account of it: area, why, sources, dates, basis,
// confirmation and asks (ADR-EMG-303).
// TRLC-LINKS: REQ-EMG-355
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type Obligation struct {
	RecordCore     `yaml:",inline"`
	Class          string              `yaml:"class"`
	Regions        []string            `yaml:"regions,omitempty"`
	Catalog        string              `yaml:"catalog,omitempty"`
	Bindings       []ObligationBinding `yaml:"bindings,omitempty"`
	DataEffects    []DataEffect        `yaml:"dataEffects,omitempty"`
	InheritedBy    []ObligationScope   `yaml:"inheritedBy,omitempty"`
	NotInheritedBy []ObligationScope   `yaml:"notInheritedBy,omitempty"`
	Area           string              `yaml:"area,omitempty"`
	Why            string              `yaml:"why,omitempty"`
	Sources        []SourceLink        `yaml:"sources,omitempty"`
	Dates          []KeyDate           `yaml:"dates,omitempty"`
	Basis          string              `yaml:"basis,omitempty"`
	Confirmation   string              `yaml:"confirmation,omitempty"`
	Asks           []ObligationAsk     `yaml:"asks,omitempty"`
}

// SourceLink is a source a record cites: a label and where it is.
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type SourceLink struct {
	Label string `yaml:"label"`
	URL   string `yaml:"url,omitempty"`
}

// KeyDate is a date that matters to a record and what happens on it.
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type KeyDate struct {
	Date string `yaml:"date"`
	Text string `yaml:"text"`
}

// ObligationAsk is what an obligation asks of a part of the platform or
// tooling and what that part gives.
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type ObligationAsk struct {
	Of    string `yaml:"of"`
	Asks  string `yaml:"asks"`
	Gives string `yaml:"gives,omitempty"`
}

// Principle is an enduring rule that guides decisions (PRIN-).
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type Principle struct {
	RecordCore `yaml:",inline"`
}

// PolicyClause is a numbered requirement of a policy, local to it.
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type PolicyClause struct {
	ID   string `yaml:"id"`
	Text string `yaml:"text"`
}

// Policy is a directive policy (POL-) with numbered clauses.
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type Policy struct {
	RecordCore `yaml:",inline"`
	Clauses    []PolicyClause `yaml:"clauses,omitempty"`
	Principles []string       `yaml:"principles,omitempty"`
}

// Guardrail is a checkable rule that carries out policy clauses (GR-).
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type Guardrail struct {
	RecordCore `yaml:",inline"`
	Implements []string `yaml:"implements,omitempty"`
	Standards  []string `yaml:"standards,omitempty"`
	Evidence   string   `yaml:"evidence,omitempty"`
	EnforcedBy []string `yaml:"enforcedBy,omitempty"`
}

// DecisionLevel is a level of decision rights (DRL-).
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type DecisionLevel struct {
	RecordCore  `yaml:",inline"`
	Order       int      `yaml:"order"`
	Roles       []string `yaml:"roles,omitempty"`
	AppliesWhen string   `yaml:"appliesWhen,omitempty"`
}
