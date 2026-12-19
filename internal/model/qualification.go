// ENGMODEL-OWNER-UNIT: FU-MODEL-LOADER
package model

// The qualification document (ADR-EMG-338) says what a product must be
// qualified to and what was shown on which configuration: the certification
// basis of a product (CB-*), its environment, EMC and power profiles
// (ENV-*) with their conditions, and the qualification items (QI-*), the
// rows of the qualification matrix. internal/validate checks it against the
// electronics document and the requirements.

// The statuses of a run of a qualification item, and the derived state
// QualSuspect of an item whose last result is on a configuration that is no
// longer the current one. QualSuspect is never written.
const (
	QualPlanned             = "planned"
	QualClaimed             = "claimed"
	QualPassed              = "passed"
	QualPassedWithDeviation = "passed_with_deviation"
	QualFailed              = "failed"
	QualSuspect             = "suspect"
)

// IsResult reports whether a run status is a result a person sets: passed,
// passed_with_deviation or failed.
// TRLC-LINKS: REQ-EMG-393, REQ-EMG-399
// ENGMODEL-LINKS: FU-MODEL-LOADER
func IsResult(status string) bool {
	return status == QualPassed || status == QualPassedWithDeviation || status == QualFailed
}

// IsPass reports whether a run status passes: passed or
// passed_with_deviation.
// TRLC-LINKS: REQ-EMG-394
// ENGMODEL-LINKS: FU-MODEL-LOADER
func IsPass(status string) bool {
	return status == QualPassed || status == QualPassedWithDeviation
}

// QualificationDocument is the optional qualification document,
// documents.qualification in engmod.yml.
// TRLC-LINKS: REQ-EMG-390
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type QualificationDocument struct {
	SchemaVersion int                `yaml:"schemaVersion" json:"schemaVersion"`
	Qualification QualificationModel `yaml:"qualification" json:"qualification"`
}

// QualificationModel is the content of the qualification document: the
// ladders of the information and export classes, low to high, the
// certification bases, the profiles and the items.
// TRLC-LINKS: REQ-EMG-390
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type QualificationModel struct {
	Ladders     *QualificationLadders `yaml:"ladders,omitempty" json:"ladders,omitempty"`
	Bases       []CertificationBasis  `yaml:"bases,omitempty" json:"bases,omitempty"`
	Profiles    []EnvironmentProfile  `yaml:"profiles,omitempty" json:"profiles,omitempty"`
	Items       []QualificationItem   `yaml:"items,omitempty" json:"items,omitempty"`
	Deltas      []QualificationDelta  `yaml:"deltas,omitempty" json:"deltas,omitempty"`
	Sensitivity []Sensitivity         `yaml:"sensitivity,omitempty" json:"sensitivity,omitempty"`
}

// QualificationLadders are the information classes and the export classes
// of the organisation, low to high.
// TRLC-LINKS: REQ-EMG-390, REQ-EMG-397, REQ-EMG-398
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type QualificationLadders struct {
	InfoClass   []string `yaml:"infoClass,omitempty" json:"infoClass,omitempty"`
	ExportClass []string `yaml:"exportClass,omitempty" json:"exportClass,omitempty"`
}

// CertificationBasis is what a product (a hardware item, normally of kind
// lru) must be qualified to, and for whom.
// TRLC-LINKS: REQ-EMG-390
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type CertificationBasis struct {
	RecordCore  `yaml:",inline"`
	Product     string               `yaml:"product" json:"product"`
	Obligation  string               `yaml:"obligation,omitempty" json:"obligation,omitempty"`
	Domain      string               `yaml:"domain" json:"domain"`
	Authority   string               `yaml:"authority,omitempty" json:"authority,omitempty"`
	Standards   []BasisStandard      `yaml:"standards" json:"standards"`
	Safety      *BasisSafety         `yaml:"safety,omitempty" json:"safety,omitempty"`
	Workmanship *Workmanship         `yaml:"workmanship,omitempty" json:"workmanship,omitempty"`
	Derating    string               `yaml:"derating,omitempty" json:"derating,omitempty"`
	PartsPolicy *PartsPolicy         `yaml:"partsPolicy,omitempty" json:"partsPolicy,omitempty"`
	Export      *ExportDetermination `yaml:"export,omitempty" json:"export,omitempty"`
	Baseline    *ProductBaseline     `yaml:"baseline,omitempty" json:"baseline,omitempty"`
	Sources     []ExtRef             `yaml:"sources,omitempty" json:"sources,omitempty"`
}

// BasisStandard is a standard of a basis, its edition and the profile that
// tailors it.
// TRLC-LINKS: REQ-EMG-390
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type BasisStandard struct {
	Standard string `yaml:"standard" json:"standard"`
	Edition  string `yaml:"edition,omitempty" json:"edition,omitempty"`
	Profile  string `yaml:"profile,omitempty" json:"profile,omitempty"`
}

// BasisSafety is the safety standard and level of a product.
// TRLC-LINKS: REQ-EMG-390
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type BasisSafety struct {
	Standard string `yaml:"standard,omitempty" json:"standard,omitempty"`
	Level    string `yaml:"level,omitempty" json:"level,omitempty"`
}

// Workmanship is a workmanship class and its standards.
// TRLC-LINKS: REQ-EMG-390
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type Workmanship struct {
	Class         string `yaml:"class" json:"class"`
	Assembly      string `yaml:"assembly,omitempty" json:"assembly,omitempty"`
	Acceptability string `yaml:"acceptability,omitempty" json:"acceptability,omitempty"`
	PCB           string `yaml:"pcb,omitempty" json:"pcb,omitempty"`
}

// PartsPolicy is the parts policy of a basis.
// TRLC-LINKS: REQ-EMG-390, REQ-EMG-396
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type PartsPolicy struct {
	Decision      string  `yaml:"decision,omitempty" json:"decision,omitempty"`
	List          *ExtRef `yaml:"list,omitempty" json:"list,omitempty"`
	BrokerAllowed bool    `yaml:"brokerAllowed,omitempty" json:"brokerAllowed,omitempty"`
}

// ExportDetermination is an export classification and its basis: vendor
// (evidence only) or trade_compliance.
// TRLC-LINKS: REQ-EMG-390, REQ-EMG-391, REQ-EMG-398
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type ExportDetermination struct {
	Jurisdiction string  `yaml:"jurisdiction,omitempty" json:"jurisdiction,omitempty"`
	Class        string  `yaml:"class" json:"class"`
	Basis        string  `yaml:"basis" json:"basis"`
	Ref          *ExtRef `yaml:"ref,omitempty" json:"ref,omitempty"`
}

// ProductBaseline is the current revision of a product and the current
// firmware version of each unit.
// TRLC-LINKS: REQ-EMG-390, REQ-EMG-393
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type ProductBaseline struct {
	Revision  string            `yaml:"revision,omitempty" json:"revision,omitempty"`
	Firmware  []FirmwareVersion `yaml:"firmware,omitempty" json:"firmware,omitempty"`
	Enclosure *ExtRef           `yaml:"enclosure,omitempty" json:"enclosure,omitempty"`
}

// FirmwareVersion is the firmware version of a functional unit.
// TRLC-LINKS: REQ-EMG-390, REQ-EMG-393
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type FirmwareVersion struct {
	Unit    string `yaml:"unit" json:"unit"`
	Version string `yaml:"version" json:"version"`
	Digest  string `yaml:"digest,omitempty" json:"digest,omitempty"`
}

// EnvironmentProfile is an environment, EMC or power profile of a basis.
// TRLC-LINKS: REQ-EMG-390
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type EnvironmentProfile struct {
	RecordCore `yaml:",inline"`
	Kind       string      `yaml:"kind" json:"kind"`
	Basis      string      `yaml:"basis" json:"basis"`
	AppliesTo  []string    `yaml:"appliesTo,omitempty" json:"appliesTo,omitempty"`
	Phases     []string    `yaml:"phases,omitempty" json:"phases,omitempty"`
	Sources    []ExtRef    `yaml:"sources,omitempty" json:"sources,omitempty"`
	Conditions []Condition `yaml:"conditions" json:"conditions"`
}

// Condition is one condition of a profile, with an ID local to it.
// TRLC-LINKS: REQ-EMG-390
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type Condition struct {
	ID           string             `yaml:"id" json:"id"`
	Title        string             `yaml:"title,omitempty" json:"title,omitempty"`
	Clauses      []string           `yaml:"clauses,omitempty" json:"clauses,omitempty"`
	Procedure    string             `yaml:"procedure,omitempty" json:"procedure,omitempty"`
	Category     string             `yaml:"category,omitempty" json:"category,omitempty"`
	Phase        string             `yaml:"phase,omitempty" json:"phase,omitempty"`
	Quantity     *ConditionQuantity `yaml:"quantity,omitempty" json:"quantity,omitempty"`
	LevelRef     *QualEvidence      `yaml:"levelRef,omitempty" json:"levelRef,omitempty"`
	Requirements []string           `yaml:"requirements,omitempty" json:"requirements,omitempty"`
	Ports        []string           `yaml:"ports,omitempty" json:"ports,omitempty"`
	ApplicableAs *bool              `yaml:"applicable,omitempty" json:"applicable,omitempty"`
	Reason       string             `yaml:"reason,omitempty" json:"reason,omitempty"`
	Decision     string             `yaml:"decision,omitempty" json:"decision,omitempty"`
}

// Applicable reports whether the condition is not tailored out
// (applicable: false).
// TRLC-LINKS: REQ-EMG-390, REQ-EMG-395
// ENGMODEL-LINKS: FU-MODEL-LOADER
func (c Condition) Applicable() bool {
	return c.ApplicableAs == nil || *c.ApplicableAs
}

// ConditionQuantity is a number of a condition that a check reads.
// TRLC-LINKS: REQ-EMG-390, REQ-EMG-392
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type ConditionQuantity struct {
	Kind string   `yaml:"kind" json:"kind"`
	Unit string   `yaml:"unit" json:"unit"`
	Min  *float64 `yaml:"min,omitempty" json:"min,omitempty"`
	Max  *float64 `yaml:"max,omitempty" json:"max,omitempty"`
}

// QualificationItem is one row of the qualification matrix: a stable
// identity with the runs on the configurations it was run on.
// TRLC-LINKS: REQ-EMG-390
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type QualificationItem struct {
	RecordCore   `yaml:",inline"`
	Condition    string             `yaml:"condition,omitempty" json:"condition,omitempty"`
	Requirements []string           `yaml:"requirements" json:"requirements"`
	Clause       string             `yaml:"clause,omitempty" json:"clause,omitempty"`
	Method       string             `yaml:"method" json:"method"`
	Board        string             `yaml:"board,omitempty" json:"board,omitempty"`
	Port         string             `yaml:"port,omitempty" json:"port,omitempty"`
	Family       string             `yaml:"family,omitempty" json:"family,omitempty"`
	SimilarTo    string             `yaml:"similarTo,omitempty" json:"similarTo,omitempty"`
	Runs         []QualificationRun `yaml:"runs,omitempty" json:"runs,omitempty"`
}

// QualificationRun is one run of an item on a configuration.
// TRLC-LINKS: REQ-EMG-390, REQ-EMG-393, REQ-EMG-399
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type QualificationRun struct {
	Configuration *QualifiedConfiguration `yaml:"configuration,omitempty" json:"configuration,omitempty"`
	Status        string                  `yaml:"status" json:"status"`
	By            RunBy                   `yaml:"by" json:"by"`
	Date          string                  `yaml:"date,omitempty" json:"date,omitempty"`
	Evidence      []QualEvidence          `yaml:"evidence,omitempty" json:"evidence,omitempty"`
	Deviation     *RunDeviation           `yaml:"deviation,omitempty" json:"deviation,omitempty"`
	Envelope      []ConditionQuantity     `yaml:"envelope,omitempty" json:"envelope,omitempty"`
	Statement     string                  `yaml:"statement,omitempty" json:"statement,omitempty"`
	ToolResult    string                  `yaml:"toolResult,omitempty" json:"toolResult,omitempty"`
	AcceptedBy    *AcceptanceRecord       `yaml:"acceptedBy,omitempty" json:"acceptedBy,omitempty"`
}

// RunBy is who ran or recorded a run: a person, an agent or a tool.
// TRLC-LINKS: REQ-EMG-390, REQ-EMG-399
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type RunBy struct {
	Kind string `yaml:"kind" json:"kind"`
	Who  string `yaml:"who" json:"who"`
	Role string `yaml:"role,omitempty" json:"role,omitempty"`
}

// RunDeviation is the deviation of a run and the request that accepts it.
// TRLC-LINKS: REQ-EMG-390
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type RunDeviation struct {
	Text string  `yaml:"text" json:"text"`
	Ref  *ExtRef `yaml:"ref,omitempty" json:"ref,omitempty"`
}

// QualificationDelta is how a person disposed of the items a change made
// suspect; only an accepted one carries results over.
// TRLC-LINKS: REQ-EMG-390, REQ-EMG-393
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type QualificationDelta struct {
	RecordCore    `yaml:",inline"`
	Change        *ExtRef                 `yaml:"change,omitempty" json:"change,omitempty"`
	Configuration *QualifiedConfiguration `yaml:"configuration,omitempty" json:"configuration,omitempty"`
	Dispositions  []DeltaDisposition      `yaml:"dispositions" json:"dispositions"`
	AcceptedBy    *AcceptanceRecord       `yaml:"acceptedBy,omitempty" json:"acceptedBy,omitempty"`
}

// DeltaDisposition is the disposition of one item in a delta.
// TRLC-LINKS: REQ-EMG-390, REQ-EMG-393
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type DeltaDisposition struct {
	Item        string         `yaml:"item" json:"item"`
	Disposition string         `yaml:"disposition" json:"disposition"`
	Rationale   string         `yaml:"rationale" json:"rationale"`
	Evidence    []QualEvidence `yaml:"evidence,omitempty" json:"evidence,omitempty"`
}

// CarriesOver reports whether a disposition carries a result over:
// unaffected, analysis or similarity.
// TRLC-LINKS: REQ-EMG-393
// ENGMODEL-LINKS: FU-MODEL-LOADER
func (d DeltaDisposition) CarriesOver() bool {
	return d.Disposition == "unaffected" || d.Disposition == "analysis" || d.Disposition == "similarity"
}

// Sensitivity is a row of the change-sensitivity table.
// TRLC-LINKS: REQ-EMG-390, REQ-EMG-400
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type Sensitivity struct {
	RecordCore  `yaml:",inline"`
	Change      string            `yaml:"change" json:"change"`
	Qualifier   string            `yaml:"qualifier,omitempty" json:"qualifier,omitempty"`
	Family      string            `yaml:"family" json:"family"`
	Disposition string            `yaml:"disposition" json:"disposition"`
	Rationale   string            `yaml:"rationale,omitempty" json:"rationale,omitempty"`
	AcceptedBy  *AcceptanceRecord `yaml:"acceptedBy,omitempty" json:"acceptedBy,omitempty"`
}

// QualifiedConfiguration is the configuration an item ran on.
// TRLC-LINKS: REQ-EMG-390, REQ-EMG-393
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type QualifiedConfiguration struct {
	Item       string            `yaml:"item" json:"item"`
	Revision   string            `yaml:"revision,omitempty" json:"revision,omitempty"`
	Boards     []QualifiedBoard  `yaml:"boards,omitempty" json:"boards,omitempty"`
	Firmware   []FirmwareVersion `yaml:"firmware,omitempty" json:"firmware,omitempty"`
	Enclosure  *ExtRef           `yaml:"enclosure,omitempty" json:"enclosure,omitempty"`
	Deviations []string          `yaml:"deviations,omitempty" json:"deviations,omitempty"`
	Units      *XRef             `yaml:"units,omitempty" json:"units,omitempty"`
}

// QualifiedBoard is a board of a configuration and the sha256 of its
// release manifest.
// TRLC-LINKS: REQ-EMG-390, REQ-EMG-393
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type QualifiedBoard struct {
	Board    string `yaml:"board" json:"board"`
	Revision string `yaml:"revision" json:"revision"`
	Manifest string `yaml:"manifest,omitempty" json:"manifest,omitempty"`
}

// QualEvidence is a piece of evidence or the place of a tailored level.
// TRLC-LINKS: REQ-EMG-390, REQ-EMG-397
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type QualEvidence struct {
	What      string     `yaml:"what,omitempty" json:"what,omitempty"`
	ExtRef    *ExtRef    `yaml:"extRef,omitempty" json:"extRef,omitempty"`
	Path      string     `yaml:"path,omitempty" json:"path,omitempty"`
	SHA256    string     `yaml:"sha256,omitempty" json:"sha256,omitempty"`
	XRef      *XRef      `yaml:"xref,omitempty" json:"xref,omitempty"`
	InfoClass *InfoClass `yaml:"infoClass,omitempty" json:"infoClass,omitempty"`
}

// Stored reports whether the evidence holds more than its existence: a
// record of another system or a file of the repository.
// TRLC-LINKS: REQ-EMG-397
// ENGMODEL-LINKS: FU-MODEL-LOADER
func (e QualEvidence) Stored() bool {
	return e.ExtRef != nil || e.Path != ""
}

// PartTempRange is the operating temperature range of a part in degrees
// Celsius, of the ambient (tamb), the junction (tj) or the case (tcase),
// and where each bound was read.
// TRLC-LINKS: REQ-EMG-391, REQ-EMG-392
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type PartTempRange struct {
	Param     string  `yaml:"param,omitempty" json:"param,omitempty"`
	Min       float64 `yaml:"min" json:"min"`
	Max       float64 `yaml:"max" json:"max"`
	Source    string  `yaml:"source,omitempty" json:"source,omitempty"`
	MinSource string  `yaml:"minSource,omitempty" json:"minSource,omitempty"`
	MaxSource string  `yaml:"maxSource,omitempty" json:"maxSource,omitempty"`
}

// BoundSource is where a bound of the range (min or max) was read: its own
// source, else the source of both.
// TRLC-LINKS: REQ-EMG-391, REQ-EMG-392
// ENGMODEL-LINKS: FU-MODEL-LOADER
func (r PartTempRange) BoundSource(max bool) string {
	own := r.MinSource
	if max {
		own = r.MaxSource
	}
	if own != "" {
		return own
	}
	return r.Source
}

// PartQualification is how a part is qualified and bought.
// TRLC-LINKS: REQ-EMG-391, REQ-EMG-396
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type PartQualification struct {
	Grade     string        `yaml:"grade,omitempty" json:"grade,omitempty"`
	Standard  string        `yaml:"standard,omitempty" json:"standard,omitempty"`
	Screening string        `yaml:"screening,omitempty" json:"screening,omitempty"`
	Approval  *PartApproval `yaml:"approval,omitempty" json:"approval,omitempty"`
	Channel   string        `yaml:"channel,omitempty" json:"channel,omitempty"`
	Finish    string        `yaml:"finish,omitempty" json:"finish,omitempty"`
}

// PartApproval is the status of a part against the approved parts list.
// TRLC-LINKS: REQ-EMG-391, REQ-EMG-396
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL
type PartApproval struct {
	Status   string  `yaml:"status" json:"status"`
	List     *ExtRef `yaml:"list,omitempty" json:"list,omitempty"`
	Decision string  `yaml:"decision,omitempty" json:"decision,omitempty"`
}
