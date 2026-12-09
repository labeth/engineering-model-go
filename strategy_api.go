// ENGMODEL-OWNER-UNIT: FU-MODEL-LOADER
package engmodel

// The strategy API (ADR-EMG-293): the record types of the strategy documents
// of Bundle, the strategy index, the prefix registry and the strategy checks
// a tool that reads or edits strategy records reuses instead of its own.

import (
	"github.com/labeth/engineering-model-go/internal/model"
	"github.com/labeth/engineering-model-go/internal/validate"
)

// Strategy record types: the needs, intelligence, strategy, measures,
// roadmap, capacity and traceLinks documents of Bundle and the parts every
// record shares. Each is an alias of the internal model type, like the model
// types of model_api.go.
type (
	// Parts every strategy record shares.
	InfoClass  = model.InfoClass
	Provenance = model.Provenance
	Target     = model.Target
	Scope      = model.Scope
	RecordCore = model.RecordCore

	// The needs document.
	NeedsDocument = model.NeedsDocument
	Stakeholder   = model.Stakeholder
	Need          = model.Need
	Gap           = model.Gap

	// The intelligence document.
	IntelligenceDocument = model.IntelligenceDocument
	Source               = model.Source
	EvidenceItem         = model.EvidenceItem
	SignalOrigin         = model.SignalOrigin
	Dismissal            = model.Dismissal
	Signal               = model.Signal
	Radar                = model.Radar
	Trend                = model.Trend
	Scenario             = model.Scenario

	// The strategy document.
	StrategyDocument    = model.StrategyDocument
	Vision              = model.Vision
	MissionPillar       = model.MissionPillar
	Mission             = model.Mission
	Diagnosis           = model.Diagnosis
	StrategicChoice     = model.StrategicChoice
	GuidingPolicy       = model.GuidingPolicy
	OptionArgument      = model.OptionArgument
	OptionEvaluation    = model.OptionEvaluation
	StrategyOption      = model.StrategyOption
	Assessment          = model.Assessment
	RAPID               = model.RAPID
	StrategyKernel      = model.StrategyKernel
	Drive               = model.Drive
	Goal                = model.Goal
	CapabilityTarget    = model.CapabilityTarget
	Objective           = model.Objective
	ObservedValue       = model.ObservedValue
	KeyResult           = model.KeyResult
	CapabilityIncrement = model.CapabilityIncrement
	CapabilityPhase     = model.CapabilityPhase

	// The measures document.
	MeasuresDocument = model.MeasuresDocument
	Measure          = model.Measure

	// The roadmap document.
	RoadmapDocument     = model.RoadmapDocument
	Bucket              = model.Bucket
	Advance             = model.Advance
	Stacey              = model.Stacey
	Initiative          = model.Initiative
	Indicator           = model.Indicator
	BetScore            = model.BetScore
	Bet                 = model.Bet
	Milestone           = model.Milestone
	DemandHours         = model.DemandHours
	AgentSpend          = model.AgentSpend
	Demand              = model.Demand
	AcceptanceCriterion = model.AcceptanceCriterion
	WorkPackage         = model.WorkPackage
	Handoff             = model.Handoff

	// The capacity document.
	CapacityDocument = model.CapacityDocument
	Team             = model.Team
	Skill            = model.Skill
	PlanningInterval = model.PlanningInterval
	CapacityPlan     = model.CapacityPlan

	// The traceLinks document.
	TraceLinksDocument = model.TraceLinksDocument
	TraceLink          = model.TraceLink
)

// The strategy index and the prefix registry.
type (
	// StrategyIndex is every record and reference of the strategy documents
	// of a bundle, in document order (NewStrategyIndex); Record looks a
	// record up by ID.
	StrategyIndex = model.StrategyIndex
	// StrategyRecord is one record of the strategy documents: its ID, kind,
	// document, YAML path, title and statement.
	StrategyRecord = model.StrategyRecord
	// StrategyRef is one reference a strategy record makes, with the prefixes
	// (or WantBucket, WantDecision) the field may name.
	StrategyRef = model.StrategyRef
	// PrefixRule is one entry of the prefix registry: the ID prefix, the
	// record kind and the documents that may define it; AllowedIn tells.
	PrefixRule = model.PrefixRule
	// StrategyImport is a resolved dependency as the strategy references of a
	// module see it (StrategyImportDiagnostics).
	StrategyImport = validate.StrategyImport
)

// Strategy constants.
const (
	// ModuleKindStrategy is module.kind of a strategy module.
	ModuleKindStrategy = model.ModuleKindStrategy
	// TraceLinkDelivers and TraceLinkProvidedBy are the trace link types
	// whose ends the checks constrain.
	TraceLinkDelivers   = model.TraceLinkDelivers
	TraceLinkProvidedBy = model.TraceLinkProvidedBy
	// WantBucket and WantDecision are the StrategyRef.Want entries of a
	// reference to a roadmap horizon bucket and to a decision.
	WantBucket   = model.WantBucket
	WantDecision = model.WantDecision
)

// HasStrategyDocuments reports whether the bundle names a strategy document.
// ENGMODEL-LINKS: FU-MODEL-LOADER
// TRLC-LINKS: REQ-EMG-293, REQ-EMG-300
func HasStrategyDocuments(b Bundle) bool {
	return model.HasStrategyDocuments(b)
}

// NewStrategyIndex returns every record and reference of the strategy
// documents of the bundle, with each record's ID, kind and title.
// ENGMODEL-LINKS: FU-MODEL-LOADER
// TRLC-LINKS: REQ-EMG-294, REQ-EMG-300
func NewStrategyIndex(b Bundle) StrategyIndex {
	return model.NewStrategyIndex(b)
}

// StrategyPrefixes returns the prefix registry, sorted by prefix.
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-MODEL-AUTHORING-CONTRACT
// TRLC-LINKS: REQ-EMG-296, REQ-EMG-300
func StrategyPrefixes() []PrefixRule {
	return model.StrategyPrefixes()
}

// PrefixRuleOf returns the prefix registry entry whose prefix the ID starts
// with, and false when no entry has it.
// ENGMODEL-LINKS: FU-MODEL-LOADER
// TRLC-LINKS: REQ-EMG-296, REQ-EMG-300
func PrefixRuleOf(id string) (PrefixRule, bool) {
	return model.PrefixRuleOf(id)
}

// VerbFirst reports whether a statement starts like an imperative verb
// phrase, the heuristic of the statement.verb_first warning.
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
// TRLC-LINKS: REQ-EMG-298, REQ-EMG-300
func VerbFirst(statement string) bool {
	return validate.VerbFirst(statement)
}

// StrategyRemedy returns the remedy of a strategy rule code, or "" for any
// other code.
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
// TRLC-LINKS: REQ-EMG-294, REQ-EMG-300
func StrategyRemedy(code string) string {
	return validate.StrategyRemedy(code)
}

// StrategyImportDiagnostics reports the strategy references of the bundle to
// its resolved dependencies, keyed by alias, that name an ID the dependency
// does not define or does not publish. ValidateBundle runs the local strategy
// rules; this is the composed pass.
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE, FU-SYSTEM-COMPOSITION
// TRLC-LINKS: REQ-EMG-295, REQ-EMG-300
func StrategyImportDiagnostics(b Bundle, imports map[string]StrategyImport) []Diagnostic {
	return validate.StrategyImportDiagnostics(b, imports)
}
