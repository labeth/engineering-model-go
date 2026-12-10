// ENGMODEL-OWNER-UNIT: FU-MODEL-LOADER
package model

// The Go types of the strategy documents (ADR-EMG-293): needs, intelligence,
// strategy, measures, roadmap, capacity and traceLinks. Each document is a
// set of top-level record lists, validated by its CUE file in schema/ and
// decoded strictly into these types. A record's references are resolved by
// internal/validate (StrategyIndex, StrategyReferences).

// InfoClass is the information class of a record: a level of the class
// ladder of the environment and optional axes.
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type InfoClass struct {
	Level         string   `yaml:"level"`
	Scheme        string   `yaml:"scheme,omitempty"`
	ExportControl string   `yaml:"exportControl,omitempty"`
	Owner         string   `yaml:"owner,omitempty"`
	Releasability []string `yaml:"releasability,omitempty"`
	NeedToKnow    []string `yaml:"needToKnow,omitempty"`
}

// Provenance says who wrote a record (a person or an agent), for whom, in
// which agent role and run, and the evidence it rests on.
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type Provenance struct {
	CreatedBy  string   `yaml:"createdBy"`
	OnBehalfOf string   `yaml:"onBehalfOf,omitempty"`
	AgentRole  string   `yaml:"agentRole,omitempty"`
	Run        string   `yaml:"run,omitempty"`
	Sources    []string `yaml:"sources,omitempty"`
}

// Target is a number to reach on a measure (a key result, a leading
// indicator, a need's acceptance level).
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type Target struct {
	Measure    string   `yaml:"measure"`
	Threshold  *float64 `yaml:"threshold,omitempty"`
	Objective  *float64 `yaml:"objective,omitempty"`
	Op         string   `yaml:"op,omitempty"`
	Baseline   *float64 `yaml:"baseline,omitempty"`
	Unit       string   `yaml:"unit,omitempty"`
	Due        string   `yaml:"due,omitempty"`
	Conditions string   `yaml:"conditions,omitempty"`
}

// Scope is what a record is about: an entity of a system model, its level
// and the repository that holds the work.
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type Scope struct {
	Subject string `yaml:"subject"`
	Level   string `yaml:"level,omitempty"`
	Repo    string `yaml:"repo,omitempty"`
}

// ExtRef is the identity of a record in the system it was first recorded
// in: the system, its kind of record, its own reference and optionally the
// version read and a URI (ADR-EMG-294).
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type ExtRef struct {
	System  string `yaml:"system"`
	Kind    string `yaml:"kind"`
	Ref     string `yaml:"ref"`
	Version string `yaml:"version,omitempty"`
	URI     string `yaml:"uri,omitempty"`
}

// XRef is an opaque reference to a record of another environment: the
// environment and the ID there; nothing resolves it (ADR-EMG-294).
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type XRef struct {
	Env string `yaml:"env"`
	ID  string `yaml:"id"`
}

// RecordCore is what every record of the record documents (strategy,
// enterprise, governance) carries.
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type RecordCore struct {
	ID          string      `yaml:"id"`
	InfoClass   InfoClass   `yaml:"infoClass"`
	Title       string      `yaml:"title,omitempty"`
	Statement   string      `yaml:"statement,omitempty"`
	Owner       string      `yaml:"owner,omitempty"`
	Source      string      `yaml:"source,omitempty"`
	ExtRef      *ExtRef     `yaml:"extRef,omitempty"`
	XRefs       []XRef      `yaml:"xrefs,omitempty"`
	When        string      `yaml:"when,omitempty"`
	EvidencedBy []string    `yaml:"evidencedBy,omitempty"`
	Provenance  *Provenance `yaml:"provenance,omitempty"`
	Scope       *Scope      `yaml:"scope,omitempty"`
	Horizon     string      `yaml:"horizon,omitempty"`
	Notes       string      `yaml:"notes,omitempty"`
	Status      string      `yaml:"status,omitempty"`
}

// NeedsDocument is the needs document (documents.needs).
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type NeedsDocument struct {
	SchemaVersion int           `yaml:"schemaVersion"`
	Stakeholders  []Stakeholder `yaml:"stakeholders,omitempty"`
	Needs         []Need        `yaml:"needs,omitempty"`
	Gaps          []Gap         `yaml:"gaps,omitempty"`
}

// Stakeholder is an STK- stakeholder role, optionally an actor of a model.
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type Stakeholder struct {
	RecordCore `yaml:",inline"`
	Actor      string `yaml:"actor,omitempty"`
}

// Need is an SN- stakeholder need: what was said, word for word, by whom
// and when, matured under the same ID.
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type Need struct {
	RecordCore    `yaml:",inline"`
	Said          string   `yaml:"said"`
	HeldBy        string   `yaml:"heldBy,omitempty"`
	Theme         string   `yaml:"theme,omitempty"`
	ContributesTo []string `yaml:"contributesTo,omitempty"`
	Refines       []string `yaml:"refines,omitempty"`
	MergedInto    string   `yaml:"mergedInto,omitempty"`
	MeasuredBy    []Target `yaml:"measuredBy,omitempty"`
}

// Gap is a GAP- capability gap.
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type Gap struct {
	RecordCore `yaml:",inline"`
	Capability string   `yaml:"capability,omitempty"`
	Needs      []string `yaml:"needs,omitempty"`
}

// IntelligenceDocument is the intelligence document (documents.intelligence).
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type IntelligenceDocument struct {
	SchemaVersion int            `yaml:"schemaVersion"`
	Sources       []Source       `yaml:"sources,omitempty"`
	Evidence      []EvidenceItem `yaml:"evidence,omitempty"`
	Signals       []Signal       `yaml:"signals,omitempty"`
	Trends        []Trend        `yaml:"trends,omitempty"`
	Scenarios     []Scenario     `yaml:"scenarios,omitempty"`
}

// Source is an SRC- source the owner approved.
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type Source struct {
	RecordCore `yaml:",inline"`
	Kind       string `yaml:"kind,omitempty"`
	Locator    string `yaml:"locator,omitempty"`
	Approval   string `yaml:"approval,omitempty"`
}

// EvidenceItem is an EVD- verbatim quote of a source with its locator and
// the digest of the snapshot.
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type EvidenceItem struct {
	RecordCore `yaml:",inline"`
	Said       string `yaml:"said"`
	Locator    string `yaml:"locator,omitempty"`
	SHA256     string `yaml:"sha256,omitempty"`
}

// SignalOrigin is the loop a signal comes from.
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type SignalOrigin struct {
	Kind string `yaml:"kind"`
}

// Dismissal is why a signal was dismissed, by whom and when.
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type Dismissal struct {
	Reason string `yaml:"reason"`
	By     string `yaml:"by"`
	When   string `yaml:"when"`
}

// Signal is a SIG- signal, said word for word.
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type Signal struct {
	RecordCore `yaml:",inline"`
	Said       string        `yaml:"said"`
	Origin     *SignalOrigin `yaml:"origin,omitempty"`
	Dismissed  *Dismissal    `yaml:"dismissed,omitempty"`
}

// Radar places a trend on the radar.
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type Radar struct {
	Sector      *int     `yaml:"sector,omitempty"`
	Ring        *int     `yaml:"ring,omitempty"`
	Impact      *float64 `yaml:"impact,omitempty"`
	Uncertainty *float64 `yaml:"uncertainty,omitempty"`
	Critical    bool     `yaml:"critical,omitempty"`
}

// Trend is a TRD- trend formed by signals.
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type Trend struct {
	RecordCore `yaml:",inline"`
	Signals    []string `yaml:"signals,omitempty"`
	Radar      *Radar   `yaml:"radar,omitempty"`
}

// Scenario is an SCN- scenario with the bets that hold in it.
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type Scenario struct {
	RecordCore `yaml:",inline"`
	Meaning    string   `yaml:"meaning,omitempty"`
	Robust     []string `yaml:"robust,omitempty"`
}

// StrategyDocument is the strategy document (documents.strategy).
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type StrategyDocument struct {
	SchemaVersion int                   `yaml:"schemaVersion"`
	Visions       []Vision              `yaml:"visions,omitempty"`
	Missions      []Mission             `yaml:"missions,omitempty"`
	Diagnoses     []Diagnosis           `yaml:"diagnoses,omitempty"`
	Policies      []GuidingPolicy       `yaml:"policies,omitempty"`
	Options       []StrategyOption      `yaml:"options,omitempty"`
	Assessments   []Assessment          `yaml:"assessments,omitempty"`
	Strategies    []StrategyKernel      `yaml:"strategies,omitempty"`
	Goals         []Goal                `yaml:"goals,omitempty"`
	Objectives    []Objective           `yaml:"objectives,omitempty"`
	KeyResults    []KeyResult           `yaml:"keyResults,omitempty"`
	Increments    []CapabilityIncrement `yaml:"increments,omitempty"`
	Phases        []CapabilityPhase     `yaml:"phases,omitempty"`
}

// Vision is a VIS- vision.
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type Vision struct {
	RecordCore `yaml:",inline"`
}

// MissionPillar is a verb of a mission and the strategic choice it is.
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type MissionPillar struct {
	Verb   string `yaml:"verb"`
	Choice string `yaml:"choice"`
}

// Mission is an MSN- mission and the vision it serves.
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type Mission struct {
	RecordCore `yaml:",inline"`
	Serves     string          `yaml:"serves,omitempty"`
	Pillars    []MissionPillar `yaml:"pillars,omitempty"`
}

// Diagnosis is a DIAG- diagnosis of the situation, with its crux.
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type Diagnosis struct {
	RecordCore        `yaml:",inline"`
	Crux              string   `yaml:"crux,omitempty"`
	Uncertainty       int      `yaml:"uncertainty,omitempty"`
	UncertaintyReason string   `yaml:"uncertaintyReason,omitempty"`
	MotivatedBy       []string `yaml:"motivatedBy,omitempty"`
	Unknowns          []string `yaml:"unknowns,omitempty"`
}

// StrategicChoice is a CH- high-level choice of a guiding policy.
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type StrategicChoice struct {
	ID        string `yaml:"id"`
	Title     string `yaml:"title"`
	Statement string `yaml:"statement,omitempty"`
	NotDoing  string `yaml:"notDoing,omitempty"`
	Source    string `yaml:"source,omitempty"`
}

// GuidingPolicy is a GPOL- guiding policy with its strategic choices.
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type GuidingPolicy struct {
	RecordCore `yaml:",inline"`
	Will       []string          `yaml:"will,omitempty"`
	WillNot    []string          `yaml:"willNot,omitempty"`
	Addresses  []string          `yaml:"addresses,omitempty"`
	Serves     string            `yaml:"serves,omitempty"`
	Rules      []string          `yaml:"rules,omitempty"`
	Choices    []StrategicChoice `yaml:"choices,omitempty"`
}

// OptionArgument is the pyramid argument of an option.
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type OptionArgument struct {
	DealWith string `yaml:"dealWith,omitempty"`
	Does     string `yaml:"does,omitempty"`
	Why      string `yaml:"why,omitempty"`
}

// OptionEvaluation is how an option was weighed.
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type OptionEvaluation struct {
	Diagnosis     string `yaml:"diagnosis,omitempty"`
	Cost          string `yaml:"cost,omitempty"`
	Risk          string `yaml:"risk,omitempty"`
	Reversibility string `yaml:"reversibility,omitempty"`
}

// StrategyOption is an OPT- option of the choice and what became of it.
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type StrategyOption struct {
	RecordCore `yaml:",inline"`
	Kind       string            `yaml:"kind,omitempty"`
	Severity   string            `yaml:"severity,omitempty"`
	About      []string          `yaml:"about,omitempty"`
	Argument   *OptionArgument   `yaml:"argument,omitempty"`
	Evaluation *OptionEvaluation `yaml:"evaluation,omitempty"`
	Outcome    string            `yaml:"outcome,omitempty"`
}

// Assessment is an ASMT- risk or load-bearing assumption of the choice.
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type Assessment struct {
	RecordCore `yaml:",inline"`
	Kind       string   `yaml:"kind"`
	About      []string `yaml:"about,omitempty"`
}

// RAPID names who Recommends, Agrees, Performs, is Input and Decides.
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type RAPID struct {
	R string `yaml:"R,omitempty"`
	A string `yaml:"A,omitempty"`
	P string `yaml:"P,omitempty"`
	I string `yaml:"I,omitempty"`
	D string `yaml:"D,omitempty"`
}

// StrategyKernel is a STRAT- strategy: a Rumelt kernel, a published strategy
// at a level, or both.
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type StrategyKernel struct {
	RecordCore `yaml:",inline"`
	Level      string   `yaml:"level,omitempty"`
	Serves     RefList  `yaml:"serves,omitempty"`
	Channels   []string `yaml:"channels,omitempty"`
	Diagnosis  string   `yaml:"diagnosis,omitempty"`
	Policy     string   `yaml:"policy,omitempty"`
	Choices    []string `yaml:"choices,omitempty"`
	Actions    []string `yaml:"actions,omitempty"`
	Decision   string   `yaml:"decision,omitempty"`
	Tier       *int     `yaml:"tier,omitempty"`
	RAPID      *RAPID   `yaml:"rapid,omitempty"`
}

// Drive is a cause-to-effect link to a parent with its strength 1 to 3.
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type Drive struct {
	To       string `yaml:"to"`
	Strength int    `yaml:"strength,omitempty"`
}

// Goal is a GOAL- enduring goal.
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type Goal struct {
	RecordCore  `yaml:",inline"`
	Kind        string   `yaml:"kind,omitempty"`
	Drives      []Drive  `yaml:"drives,omitempty"`
	Refines     []string `yaml:"refines,omitempty"`
	MotivatedBy []string `yaml:"motivatedBy,omitempty"`
	MeasuredBy  []Target `yaml:"measuredBy,omitempty"`
	DependsOn   []string `yaml:"dependsOn,omitempty"`
	RealizedBy  []string `yaml:"realizedBy,omitempty"`
}

// CapabilityTarget is a capability an objective targets, with its fit.
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type CapabilityTarget struct {
	Capability string `yaml:"capability"`
	Fit        string `yaml:"fit"`
	Status     string `yaml:"status,omitempty"`
}

// Objective is an OBJ- period-bound objective.
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type Objective struct {
	RecordCore  `yaml:",inline"`
	Drives      []Drive            `yaml:"drives,omitempty"`
	MotivatedBy []string           `yaml:"motivatedBy,omitempty"`
	Targets     []CapabilityTarget `yaml:"targets,omitempty"`
	Measure     string             `yaml:"measure,omitempty"`
	Due         string             `yaml:"due,omitempty"`
}

// ObservedValue is a value of a measure found at a date.
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type ObservedValue struct {
	Value    float64 `yaml:"value"`
	When     string  `yaml:"when,omitempty"`
	Evidence string  `yaml:"evidence,omitempty"`
}

// KeyResult is a KR- key result: a named target on a measure.
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type KeyResult struct {
	RecordCore `yaml:",inline"`
	Of         string         `yaml:"of"`
	Baseline   *ObservedValue `yaml:"baseline,omitempty"`
	Target     Target         `yaml:"target"`
}

// CapabilityIncrement is a CINC- capability increment of a phase.
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type CapabilityIncrement struct {
	RecordCore `yaml:",inline"`
	Capability string `yaml:"capability"`
	Phase      string `yaml:"phase,omitempty"`
	Gap        string `yaml:"gap,omitempty"`
}

// CapabilityPhase is a CPH- period of the capability phasing.
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type CapabilityPhase struct {
	RecordCore `yaml:",inline"`
	From       string `yaml:"from,omitempty"`
	To         string `yaml:"to,omitempty"`
}

// MeasuresDocument is the measures document (documents.measures).
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type MeasuresDocument struct {
	SchemaVersion int       `yaml:"schemaVersion"`
	Measures      []Measure `yaml:"measures,omitempty"`
}

// Measure is a MEAS- measure definition.
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type Measure struct {
	RecordCore `yaml:",inline"`
	Unit       string `yaml:"unit"`
	Direction  string `yaml:"direction"`
	Kind       string `yaml:"kind,omitempty"`
	Definition string `yaml:"definition,omitempty"`
	Formula    string `yaml:"formula,omitempty"`
	Window     string `yaml:"window,omitempty"`
	Population string `yaml:"population,omitempty"`
}

// RoadmapDocument is the roadmap document (documents.roadmap).
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type RoadmapDocument struct {
	SchemaVersion int           `yaml:"schemaVersion"`
	Buckets       []Bucket      `yaml:"buckets,omitempty"`
	Initiatives   []Initiative  `yaml:"initiatives,omitempty"`
	Bets          []Bet         `yaml:"bets,omitempty"`
	Milestones    []Milestone   `yaml:"milestones,omitempty"`
	WorkPackages  []WorkPackage `yaml:"workPackages,omitempty"`
	Handoffs      []Handoff     `yaml:"handoffs,omitempty"`
}

// Bucket is a horizon guardrail bucket with the share it targets.
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type Bucket struct {
	ID          string   `yaml:"id"`
	Title       string   `yaml:"title"`
	TargetPct   *float64 `yaml:"targetPct,omitempty"`
	Description string   `yaml:"description,omitempty"`
}

// Advance is an X-matrix correlation of an initiative to an objective.
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type Advance struct {
	Ref         string `yaml:"ref"`
	Correlation string `yaml:"correlation,omitempty"`
}

// Stacey places an initiative on the Stacey matrix.
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type Stacey struct {
	Agreement *float64 `yaml:"agreement,omitempty"`
	Certainty *float64 `yaml:"certainty,omitempty"`
}

// Initiative is an INI- initiative, a coherent action of the strategy.
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type Initiative struct {
	RecordCore  `yaml:",inline"`
	Outcome     string    `yaml:"outcome"`
	ChangeType  string    `yaml:"changeType,omitempty"`
	Uncertainty int       `yaml:"uncertainty,omitempty"`
	Advances    []Advance `yaml:"advances,omitempty"`
	OrgArea     string    `yaml:"orgArea,omitempty"`
	Enables     []string  `yaml:"enables,omitempty"`
	Stacey      *Stacey   `yaml:"stacey,omitempty"`
	Impact      *float64  `yaml:"impact,omitempty"`
	Governance  string    `yaml:"governance,omitempty"`
}

// Indicator is a leading indicator of a bet on a measure.
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type Indicator struct {
	Statement  string `yaml:"statement"`
	MeasuredBy Target `yaml:"measuredBy"`
}

// BetScore holds the Cost-of-Delay inputs of a bet's rank.
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type BetScore struct {
	Value           *int     `yaml:"value,omitempty"`
	TimeCriticality *int     `yaml:"timeCriticality,omitempty"`
	RiskReduction   *int     `yaml:"riskReduction,omitempty"`
	Confidence      *float64 `yaml:"confidence,omitempty"`
	ConfidenceLabel string   `yaml:"confidenceLabel,omitempty"`
}

// Bet is a BET- bet with its hypothesis, indicators and kill criteria.
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type Bet struct {
	RecordCore     `yaml:",inline"`
	PartOf         string      `yaml:"partOf"`
	Hypothesis     string      `yaml:"hypothesis"`
	Indicators     []Indicator `yaml:"indicators"`
	KillCriteria   string      `yaml:"killCriteria"`
	Goal           string      `yaml:"goal,omitempty"`
	Mandatory      bool        `yaml:"mandatory,omitempty"`
	OnHold         bool        `yaml:"onHold,omitempty"`
	DependsOn      []string    `yaml:"dependsOn,omitempty"`
	Tier           *int        `yaml:"tier,omitempty"`
	OrgArea        string      `yaml:"orgArea,omitempty"`
	Enables        []string    `yaml:"enables,omitempty"`
	Score          *BetScore   `yaml:"score,omitempty"`
	MonthsToImpact *float64    `yaml:"monthsToImpact,omitempty"`
	Uncertainty    *float64    `yaml:"uncertainty,omitempty"`
	Impact         *float64    `yaml:"impact,omitempty"`
}

// Milestone is an MS- milestone, gate or review.
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type Milestone struct {
	RecordCore `yaml:",inline"`
	Kind       string `yaml:"kind"`
	Due        string `yaml:"due"`
}

// DemandHours are the human hours a work package needs of one skill.
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type DemandHours struct {
	Skill string   `yaml:"skill"`
	Kind  string   `yaml:"kind,omitempty"`
	P50   *float64 `yaml:"p50,omitempty"`
	P85   *float64 `yaml:"p85,omitempty"`
}

// AgentSpend is the agent spend envelope of a work package.
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type AgentSpend struct {
	Estimate *float64 `yaml:"estimate,omitempty"`
	Cap      *float64 `yaml:"cap,omitempty"`
	Currency string   `yaml:"currency,omitempty"`
}

// Demand is what a work package needs: human hours and agent spend.
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type Demand struct {
	Hours []DemandHours `yaml:"hours,omitempty"`
	Agent *AgentSpend   `yaml:"agent,omitempty"`
}

// AcceptanceCriterion is how a work package or hand-off is accepted.
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type AcceptanceCriterion struct {
	ID                 string   `yaml:"id"`
	VerificationMethod string   `yaml:"verificationMethod,omitempty"`
	EvidenceKind       string   `yaml:"evidenceKind,omitempty"`
	Refs               []string `yaml:"refs,omitempty"`
}

// WorkPackage is a WP- work package with its demand.
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type WorkPackage struct {
	RecordCore `yaml:",inline"`
	Outcome    string                `yaml:"outcome"`
	PartOf     string                `yaml:"partOf,omitempty"`
	Discipline string                `yaml:"discipline,omitempty"`
	Demand     *Demand               `yaml:"demand,omitempty"`
	Acceptance []AcceptanceCriterion `yaml:"acceptance,omitempty"`
	Column     string                `yaml:"column,omitempty"`
	Milestone  string                `yaml:"milestone,omitempty"`
	OnHold     bool                  `yaml:"onHold,omitempty"`
}

// Handoff is an HO- hand-off of a work package to a receiving repository.
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type Handoff struct {
	RecordCore    `yaml:",inline"`
	WorkPackage   string                `yaml:"workPackage"`
	ReceivingRepo string                `yaml:"receivingRepo"`
	Trace         []string              `yaml:"trace,omitempty"`
	Acceptance    []AcceptanceCriterion `yaml:"acceptance,omitempty"`
	Team          string                `yaml:"team,omitempty"`
}

// CapacityDocument is the capacity document (documents.capacity).
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type CapacityDocument struct {
	SchemaVersion int                `yaml:"schemaVersion"`
	Teams         []Team             `yaml:"teams,omitempty"`
	Skills        []Skill            `yaml:"skills,omitempty"`
	Intervals     []PlanningInterval `yaml:"intervals,omitempty"`
	Plans         []CapacityPlan     `yaml:"plans,omitempty"`
}

// Team is a TEAM- unit with its parent unit; there are no person records.
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type Team struct {
	RecordCore `yaml:",inline"`
	Parent     string `yaml:"parent,omitempty"`
}

// Skill is a SKILL- entry of the skill taxonomy.
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type Skill struct {
	RecordCore `yaml:",inline"`
}

// PlanningInterval is a PI- planning interval and its roadmap column.
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type PlanningInterval struct {
	RecordCore `yaml:",inline"`
	From       string `yaml:"from"`
	To         string `yaml:"to"`
	Column     string `yaml:"column,omitempty"`
}

// CapacityPlan is a CAPP- plan: the hours of one unit in one interval per
// skill.
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type CapacityPlan struct {
	RecordCore `yaml:",inline"`
	Unit       string             `yaml:"unit"`
	Interval   string             `yaml:"interval"`
	Hours      map[string]float64 `yaml:"hours"`
	Split      map[string]float64 `yaml:"split,omitempty"`
	Pooled     bool               `yaml:"pooled,omitempty"`
	Declared   bool               `yaml:"declared,omitempty"`
	Basis      string             `yaml:"basis,omitempty"`
}

// TraceLinksDocument is the trace links document (documents.traceLinks).
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type TraceLinksDocument struct {
	SchemaVersion int         `yaml:"schemaVersion"`
	TraceLinks    []TraceLink `yaml:"traceLinks,omitempty"`
}

// Trace link types of a traceLinks entry (ADR-EMG-293).
const (
	TraceLinkDelivers   = "delivers"
	TraceLinkProvidedBy = "providedBy"
)

// TraceLink is an LNK- typed link from a record of this model to an entity
// of this model or a published entity of a dependency, claimed or accepted
// and, to a dependency, pinned to the version it was reviewed at.
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type TraceLink struct {
	ID         string      `yaml:"id"`
	Title      string      `yaml:"title,omitempty"`
	Type       string      `yaml:"type"`
	From       string      `yaml:"from"`
	To         string      `yaml:"to"`
	Fit        string      `yaml:"fit,omitempty"`
	Status     string      `yaml:"status"`
	Pinned     *ReqLinkPin `yaml:"pinned,omitempty"`
	Rationale  string      `yaml:"rationale,omitempty"`
	ReviewedBy string      `yaml:"reviewedBy,omitempty"`
	ReviewedOn string      `yaml:"reviewedOn,omitempty"`
	InfoClass  *InfoClass  `yaml:"infoClass,omitempty"`
	Provenance *Provenance `yaml:"provenance,omitempty"`
}
