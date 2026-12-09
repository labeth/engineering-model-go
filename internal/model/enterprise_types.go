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
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type ValueStage struct {
	ID          string   `yaml:"id"`
	Title       string   `yaml:"title"`
	Description string   `yaml:"description,omitempty"`
	EnabledBy   []string `yaml:"enabledBy,omitempty"`
	Entry       string   `yaml:"entry,omitempty"`
	Exit        string   `yaml:"exit,omitempty"`
	Value       string   `yaml:"value,omitempty"`
}

// ValueStream is a value stream (VS-) and its stages.
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type ValueStream struct {
	RecordCore  `yaml:",inline"`
	Stages      []ValueStage `yaml:"stages"`
	Specialises []string     `yaml:"specialises,omitempty"`
}

// DataDomain is an enterprise data domain (DD-).
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type DataDomain struct {
	RecordCore `yaml:",inline"`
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
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type Application struct {
	RecordCore      `yaml:",inline"`
	ApplicationType string              `yaml:"applicationType,omitempty"`
	UsedBy          []string            `yaml:"usedBy,omitempty"`
	Supports        []CapabilitySupport `yaml:"supports,omitempty"`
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

// Obligation is that, and where, the organisation is bound (OBL-).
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
