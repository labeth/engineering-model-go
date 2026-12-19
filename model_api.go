// ENGMODEL-OWNER-UNIT: FU-MODEL-LOADER
package engmodel

import (
	"github.com/labeth/engineering-model-go/internal/codescan"
	"github.com/labeth/engineering-model-go/internal/model"
)

// Model types. Each is an alias of the internal model type, so values move
// freely between the facade and every generator in this package. With the
// strategy record types of strategy_api.go, the set is every exported type
// reachable from Bundle, CanonicalBundle, WorkspaceDocument, ManifestDocument,
// AuthoringContract and SemanticModel (TestFacadeAliasesEveryReachableModelType).
type (
	AcceptanceRecord            = model.AcceptanceRecord
	Actor                       = model.Actor
	AirborneApproval            = model.AirborneApproval
	AirborneProfile             = model.AirborneProfile
	AirborneReview              = model.AirborneReview
	AirborneTool                = model.AirborneTool
	AirborneVerificationCase    = model.AirborneVerificationCase
	Applies                     = model.Applies
	ArchitectureDocument        = model.ArchitectureDocument
	ArtifactLink                = model.ArtifactLink
	ArtifactType                = model.ArtifactType
	AssuranceDocument           = model.AssuranceDocument
	AssuranceModel              = model.AssuranceModel
	AttackVector                = model.AttackVector
	AuthoredArchitecture        = model.AuthoredArchitecture
	AuthoringContract           = model.AuthoringContract
	AuthoringDocument           = model.AuthoringDocument
	AviationDocument            = model.AviationDocument
	AviationProfile             = model.AviationProfile
	AviationValidationError     = model.AviationValidationError
	BehaviorDocument            = model.BehaviorDocument
	BehaviorModel               = model.BehaviorModel
	Block                       = model.Block
	Board                       = model.Board
	Bundle                      = model.Bundle
	CanonicalBundle             = model.CanonicalBundle
	CatalogDocument             = model.CatalogDocument
	CatalogEntry                = model.CatalogEntry
	CatalogGroups               = model.CatalogGroups
	CertificationLiaison        = model.CertificationLiaison
	ClauseExternal              = model.ClauseExternal
	ClauseNotApplicable         = model.ClauseNotApplicable
	CodeCoverage                = model.CodeCoverage
	CodeExemption               = model.CodeExemption
	ComplianceDocument          = model.ComplianceDocument
	ComplianceMapping           = model.ComplianceMapping
	ComplianceModel             = model.ComplianceModel
	ComplianceProfile           = model.ComplianceProfile
	CompositionModel            = model.CompositionModel
	ConfigurationArtifact       = model.ConfigurationArtifact
	ConfigurationBaseline       = model.ConfigurationBaseline
	ConfigurationBuild          = model.ConfigurationBuild
	ContractAssumption          = model.ContractAssumption
	ContractEntry               = model.ContractEntry
	ContractModel               = model.ContractModel
	Control                     = model.Control
	ControlEvidence             = model.ControlEvidence
	ControlVerification         = model.ControlVerification
	ControlVerificationEvidence = model.ControlVerificationEvidence
	CriterionCheck              = model.CriterionCheck
	DataObject                  = model.DataObject
	Datasheet                   = model.Datasheet
	Decision                    = model.Decision
	DecisionsDocument           = model.DecisionsDocument
	DependencyGuide             = model.DependencyGuide
	DeploymentModel             = model.DeploymentModel
	DeploymentTarget            = model.DeploymentTarget
	DeploymentVariant           = model.DeploymentVariant
	DesignDocument              = model.DesignDocument
	DesignFunctionalGroup       = model.DesignFunctionalGroup
	DesignFunctionalUnit        = model.DesignFunctionalUnit
	DesignModel                 = model.DesignModel
	DesignView                  = model.DesignView
	DocumentControl             = model.DocumentControl
	DocumentDefinition          = model.DocumentDefinition
	DocumentReferences          = model.DocumentReferences
	DocumentSection             = model.DocumentSection
	DocumentSource              = model.DocumentSource
	DocumentSources             = model.DocumentSources
	ElectronicsDocument         = model.ElectronicsDocument
	ElectronicsModel            = model.ElectronicsModel
	ElectronicsOutputs          = model.ElectronicsOutputs
	ElectronicsVerification     = model.ElectronicsVerification
	Event                       = model.Event
	EvidenceReference           = model.EvidenceReference
	Expected                    = model.Expected
	Flow                        = model.Flow
	FlowOutcomes                = model.FlowOutcomes
	FlowChoices                 = model.FlowChoices
	FlowNext                    = model.FlowNext
	FlowReplay                  = model.FlowReplay
	FlowReplayStep              = model.FlowReplayStep
	FlowStep                    = model.FlowStep
	FlowWay                     = model.FlowWay
	FunctionalGroup             = model.FunctionalGroup
	FunctionalUnit              = model.FunctionalUnit
	GuidanceLink                = model.GuidanceLink
	HardwareInterface           = model.HardwareInterface
	HardwareItem                = model.HardwareItem
	HardwareSignal              = model.HardwareSignal
	HealthBaseline              = model.HealthBaseline
	HealthCodeDoc               = model.HealthCodeDoc
	HealthGuide                 = model.HealthGuide
	HealthOverride              = model.HealthOverride
	HealthThreshold             = model.HealthThreshold
	HealthWaiver                = model.HealthWaiver
	I2CAddress                  = model.I2CAddress
	IndependenceRecord          = model.IndependenceRecord
	InferenceHints              = model.InferenceHints
	Interface                   = model.Interface
	LayoutConstraint            = model.LayoutConstraint
	BoardMate                   = model.BoardMate
	BoardRelease                = model.BoardRelease
	BoardSimulator              = model.BoardSimulator
	BoardVariant                = model.BoardVariant
	MateEnd                     = model.MateEnd
	PartAlternate               = model.PartAlternate
	PartRegulator               = model.PartRegulator
	PartSubstitution            = model.PartSubstitution
	PartThermal                 = model.PartThermal
	PartValueSource             = model.PartValueSource
	PinPair                     = model.PinPair
	PlacedHost                  = model.PlacedHost
	Placement                   = model.Placement
	PlacementLine               = model.PlacementLine
	RailSupply                  = model.RailSupply
	ReportWaiver                = model.ReportWaiver
	SimulationMeasure           = model.SimulationMeasure
	SimulatorTool               = model.SimulatorTool
	LifecycleDataRecord         = model.LifecycleDataRecord
	LintRun                     = model.LintRun
	LintWaiver                  = model.LintWaiver
	Machine                     = model.Machine
	MachineAt                   = model.MachineAt
	MachineGuide                = model.MachineGuide
	MachineInvariant            = model.MachineInvariant
	MachineMove                 = model.MachineMove
	MachineOperatorDoc          = model.MachineOperatorDoc
	MachineState                = model.MachineState
	MachineTransition           = model.MachineTransition
	MachineVariable             = model.MachineVariable
	ManifestDependency          = model.ManifestDependency
	ManifestDocument            = model.ManifestDocument
	ManifestHealth              = model.ManifestHealth
	ManifestLifecycle           = model.ManifestLifecycle
	ManifestPublication         = model.ManifestPublication
	Mapping                     = model.Mapping
	MappingConfirmation         = model.MappingConfirmation
	MetamodelPropertyValue      = model.MetamodelPropertyValue
	MetamodelValue              = model.MetamodelValue
	MethodBinding               = model.MethodBinding
	MethodDocument              = model.MethodDocument
	MethodModel                 = model.MethodModel
	ModelMeta                   = model.ModelMeta
	ModuleIdentity              = model.ModuleIdentity
	Multiplicity                = model.Multiplicity
	NAFConcern                  = model.NAFConcern
	NAFProduct                  = model.NAFProduct
	NAFProfile                  = model.NAFProfile
	NAFStakeholder              = model.NAFStakeholder
	NetClass                    = model.NetClass
	ObjectiveReference          = model.ObjectiveReference
	POAMArtifact                = model.POAMArtifact
	POAMDefer                   = model.POAMDefer
	POAMItem                    = model.POAMItem
	Part                        = model.Part
	Port                        = model.Port
	Position                    = model.Position
	ProblemReport               = model.ProblemReport
	ProcessDocument             = model.ProcessDocument
	ProcessFlow                 = model.ProcessFlow
	ProcessModel                = model.ProcessModel
	ProcessPhase                = model.ProcessPhase
	ProcessRole                 = model.ProcessRole
	ProcessStep                 = model.ProcessStep
	ProcessTool                 = model.ProcessTool
	Rail                        = model.Rail
	RailLoad                    = model.RailLoad
	ReferencedElement           = model.ReferencedElement
	ReplayFinding               = model.ReplayFinding
	ReqLink                     = model.ReqLink
	ReqLinkPin                  = model.ReqLinkPin
	ReqLinksDocument            = model.ReqLinksDocument
	Requirement                 = model.Requirement
	RequirementAssurance        = model.RequirementAssurance
	RequirementDeadline         = model.RequirementDeadline
	RequirementQuantity         = model.RequirementQuantity
	RequirementsDocument        = model.RequirementsDocument
	Risk                        = model.Risk
	RiskEvidence                = model.RiskEvidence
	SQAAudit                    = model.SQAAudit
	Satisfaction                = model.Satisfaction
	SemanticContent             = model.SemanticContent
	SemanticDiagnostic          = model.SemanticDiagnostic
	SemanticElement             = model.SemanticElement
	SemanticElementKind         = model.SemanticElementKind
	SemanticExpression          = model.SemanticExpression
	SemanticFeature             = model.SemanticFeature
	SemanticFeatureKind         = model.SemanticFeatureKind
	SemanticImport              = model.SemanticImport
	SemanticMetadata            = model.SemanticMetadata
	SemanticModel               = model.SemanticModel
	SemanticQuantity            = model.SemanticQuantity
	SemanticRelationship        = model.SemanticRelationship
	SemanticRelationshipKind    = model.SemanticRelationshipKind
	SemanticSeverity            = model.SemanticSeverity
	SemanticValue               = model.SemanticValue
	StableIdentifierGuide       = model.StableIdentifierGuide
	Standard                    = model.Standard
	StandardApplicability       = model.StandardApplicability
	StandardClause              = model.StandardClause
	StandardMapping             = model.StandardMapping
	StepBranch                  = model.StepBranch
	StepGroup                   = model.StepGroup
	StepCriterion               = model.StepCriterion
	StepEvents                  = model.StepEvents
	StepPerformer               = model.StepPerformer
	StepRAPID                   = model.StepRAPID
	StructuralCoverage          = model.StructuralCoverage
	Subsystem                   = model.Subsystem
	SupplyPin                   = model.SupplyPin
	ThreatAssumption            = model.ThreatAssumption
	ThreatAssumptionEvidence    = model.ThreatAssumptionEvidence
	ThreatMitigation            = model.ThreatMitigation
	ThreatMitigationEvidence    = model.ThreatMitigationEvidence
	ThreatOutOfScope            = model.ThreatOutOfScope
	ThreatOutOfScopeEvidence    = model.ThreatOutOfScopeEvidence
	ThreatScenario              = model.ThreatScenario
	ThreatScenarioEvidence      = model.ThreatScenarioEvidence
	ToolAssessment              = model.ToolAssessment
	TrustBoundary               = model.TrustBoundary
	UncoveredDisposition        = model.UncoveredDisposition
	VerificationExecution       = model.VerificationExecution
	VerificationProcedure       = model.VerificationProcedure
	UnitPlacement               = model.UnitPlacement
	ValueSource                 = model.ValueSource
	ValueEvidence               = model.ValueEvidence
	ValueVerified               = model.ValueVerified
	View                        = model.View
	ViewsDocument               = model.ViewsDocument
	WorkspaceDocument           = model.WorkspaceDocument
	WorkspaceReplacement        = model.WorkspaceReplacement
)

// Model constants.
const (
	// CurrentSchemaVersion is the document schemaVersion this release reads.
	CurrentSchemaVersion = model.CurrentSchemaVersion
	// AuthoringContractVersion identifies the authoring contract format.
	AuthoringContractVersion = model.AuthoringContractVersion
	// WorkspaceFileName is the workspace file looked up from a model directory upwards.
	WorkspaceFileName = model.WorkspaceFileName
	// WorkspaceEnv names the environment variable that selects the workspace.
	WorkspaceEnv = model.WorkspaceEnv
	// WorkspaceOff is the workspace mode that disables workspace lookup.
	WorkspaceOff = model.WorkspaceOff
	// RequirementLinksStrict makes the requirement link rules errors in every model.
	RequirementLinksStrict = model.RequirementLinksStrict
	// RequirementLinksGuided (the default) makes them warnings where links apply.
	RequirementLinksGuided = model.RequirementLinksGuided
	// ReqLinkClaimed is the status of a requirement link nobody reviewed yet.
	ReqLinkClaimed = model.ReqLinkClaimed
	// ReqLinkAccepted is the status of a reviewed requirement link.
	ReqLinkAccepted = model.ReqLinkAccepted
)

// Continuum tiers (deploymentTargets, hardwareItems and referencedElements
// continuum, functionalUnits deployableTo and defaultContinuum), stack layers
// (functionalUnits and hardwareItems stackLayer) and the sources of a unit's
// placement (UnitPlacements), ADR-EMG-335.
const (
	ContinuumConstrainedDevice = model.ContinuumConstrainedDevice
	ContinuumSmartDevice       = model.ContinuumSmartDevice
	ContinuumOnPremDC          = model.ContinuumOnPremDC
	ContinuumAccessEdge        = model.ContinuumAccessEdge
	ContinuumRegionalEdge      = model.ContinuumRegionalEdge
	ContinuumCentralDC         = model.ContinuumCentralDC
	ContinuumWithUsers         = model.ContinuumWithUsers
	StackLayerHardware         = model.StackLayerHardware
	StackLayerHAL              = model.StackLayerHAL
	StackLayerOS               = model.StackLayerOS
	StackLayerMiddleware       = model.StackLayerMiddleware
	StackLayerApplication      = model.StackLayerApplication
	PlacementSourcePlacement   = model.PlacementSourcePlacement
	PlacementSourceDefault     = model.PlacementSourceDefault
	PlacementSourceNone        = model.PlacementSourceNone
)

// The kinds of a ReplayFinding of ReplayFlow, and the choice of the
// otherwise way of a fork in FlowPath (ADR-EMG-336).
const (
	ReplayEventUnhandled      = model.ReplayEventUnhandled
	ReplayEventIgnored        = model.ReplayEventIgnored
	ReplayTransitionAmbiguous = model.ReplayTransitionAmbiguous
	FlowChoiceOtherwise       = model.FlowChoiceOtherwise
)

// The extractors of the source of a part's value group (ValueSource.By),
// the evidence of a value group (ValueSource.Evidence, PartValueSource) and
// the value groups, ADR-EMG-337.
const (
	SourceByHuman           = model.SourceByHuman
	SourceByAI              = model.SourceByAI
	SourceByTool            = model.SourceByTool
	ValueEvidenceVerified   = model.ValueEvidenceVerified
	ValueEvidenceUnverified = model.ValueEvidenceUnverified
	ValueEvidenceAssumed    = model.ValueEvidenceAssumed
	ValueGroupSupplyPin     = model.ValueGroupSupplyPin
	ValueGroupThermal       = model.ValueGroupThermal
	ValueGroupRegulator     = model.ValueGroupRegulator
	ValueGroupI2C           = model.ValueGroupI2C
)

// Life-cycle tiers (engmod.yml lifecycle.tier) in ascending rank, and the
// assurance bundles (lifecycle.bundles).
const (
	TierPoC          = model.TierPoC
	TierPrototype    = model.TierPrototype
	TierMVP          = model.TierMVP
	TierProduct      = model.TierProduct
	TierOperational  = model.TierOperational
	BundleFoundation = model.BundleFoundation
	BundleSafety     = model.BundleSafety
	BundleSecurity   = model.BundleSecurity
)

// Requirement kinds (Requirement.Kind, ADR-EMG-275; an empty kind is a
// reaction) and the evidence kinds of Requirement.Evidence.
const (
	RequirementKindReaction                  = model.RequirementKindReaction
	RequirementKindInvariant                 = model.RequirementKindInvariant
	RequirementKindBoundedResponse           = model.RequirementKindBoundedResponse
	RequirementKindLiveness                  = model.RequirementKindLiveness
	RequirementKindRelational                = model.RequirementKindRelational
	RequirementEvidenceTest                  = model.RequirementEvidenceTest
	RequirementEvidenceTranslationValidation = model.RequirementEvidenceTranslationValidation
	RequirementEvidenceAnalysis              = model.RequirementEvidenceAnalysis
)

// NextSteps is the ways out of a flow step to the steps, none with a
// condition (ADR-EMG-334); FlowNext.Steps gives the steps of the ways and
// each FlowWay its condition (When, Otherwise, Condition, Conditional).
// ENGMODEL-LINKS: FU-MODEL-LOADER, IF-GO-MODEL-LOADING
// TRLC-LINKS: REQ-EMG-362
func NextSteps(ids ...string) FlowNext {
	return model.NextSteps(ids...)
}

// RequirementKindOf returns the kind of a requirement: its trimmed kind, or
// RequirementKindReaction when it writes none.
// ENGMODEL-LINKS: FU-MODEL-LOADER
// TRLC-LINKS: REQ-EMG-275
func RequirementKindOf(r Requirement) string {
	return model.RequirementKindOf(r)
}

// TierRank returns the rank 1..5 of a life-cycle tier, 0 for an unknown one.
// ENGMODEL-LINKS: FU-MODEL-LOADER
// TRLC-LINKS: REQ-EMG-124
func TierRank(tier string) int {
	return model.TierRank(tier)
}

// RequirementLinkMode returns the effective requirementLinks strictness of a
// manifest: strict, or guided when unset.
// ENGMODEL-LINKS: FU-MODEL-LOADER
// TRLC-LINKS: REQ-EMG-090
func RequirementLinkMode(manifest ManifestDocument) string {
	return model.RequirementLinkMode(manifest)
}

// LoadBundle reads the engmod.yml manifest at manifestPath and every domain
// document it names, validated against the canonical CUE schema, and attaches
// the engine's CODE identifier index of the model's code scope, so
// ValidateBundle resolves a CODE-* reference (sourceRefs, mappings, control
// verifications) against the module's files and declarations exactly as the
// engine's own check does. The index is built once, on the first CODE-*
// reference validated; a caller that never validates one reads no file for it.
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-ARCHITECTURE-MODEL, IF-GO-MODEL-LOADING, DO-MODEL-BUNDLE, SM-GO-BUNDLE-SESSION, STATE-GO-BUNDLE-ABSENT, STATE-GO-BUNDLE-LOADED, TR-GO-BUNDLE-LOADS, TR-GO-BUNDLE-LOAD-FAILS, EVT-GO-BUNDLE-LOADED, EVT-GO-BUNDLE-LOAD-FAILED, FLOW-GO-READ-MODEL
// TRLC-LINKS: REQ-EMG-001, REQ-EMG-044, REQ-EMG-046, REQ-EMG-049, REQ-EMG-051, REQ-EMG-053, REQ-EMG-054, REQ-EMG-194, REQ-EMG-206, REQ-EMG-262
func LoadBundle(manifestPath string) (Bundle, error) {
	return codescan.LoadBundle(manifestPath)
}

// CanonicalModel returns the canonical form of the model of the manifest: the
// manifest without its documents entry and every document merged from its
// files, as plain YAML data with the lists the files share sorted by id. Two
// models hold the same content exactly when their canonical forms are equal,
// whatever files their documents are split over (engws normalize).
// ENGMODEL-LINKS: FU-MODEL-LOADER, IF-GO-MODEL-LOADING
// TRLC-LINKS: REQ-EMG-217
func CanonicalModel(manifestPath string) ([]byte, error) {
	return model.CanonicalModel(manifestPath)
}

// WriteMergedModel writes the model of the manifest into dir with one file
// per document: engmod.yml naming model/<kind>.yml, each document merged
// from its files in load order.
// ENGMODEL-LINKS: FU-MODEL-LOADER, IF-GO-MODEL-LOADING
// TRLC-LINKS: REQ-EMG-217
func WriteMergedModel(manifestPath, dir string) error {
	return model.WriteMergedModel(manifestPath, dir)
}

// LoadCanonicalBundle loads the manifest at manifestPath and projects it into
// the canonical semantic model; projection errors are returned as an error.
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-CANONICAL-SEMANTIC-MODEL
// TRLC-LINKS: REQ-EMG-035, REQ-EMG-036, REQ-EMG-044, REQ-EMG-046
func LoadCanonicalBundle(manifestPath string) (CanonicalBundle, error) {
	return model.LoadCanonicalBundle(manifestPath)
}

// NewCanonicalBundle projects an already loaded bundle into the canonical
// semantic model.
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-CANONICAL-SEMANTIC-MODEL
// TRLC-LINKS: REQ-EMG-035, REQ-EMG-036
func NewCanonicalBundle(bundle Bundle) (CanonicalBundle, error) {
	return model.NewCanonicalBundle(bundle)
}

// ProjectSemanticModel projects a bundle into the canonical semantic model
// and returns the projection diagnostics.
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-CANONICAL-SEMANTIC-MODEL, DO-ARCHITECTURE-MODEL
// TRLC-LINKS: REQ-EMG-035
func ProjectSemanticModel(bundle Bundle) (SemanticModel, []SemanticDiagnostic) {
	return model.ProjectSemanticModel(bundle)
}

// ValidateSemanticModel checks identity, relationship and ownership
// invariants of a semantic model.
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-CANONICAL-SEMANTIC-MODEL
// TRLC-LINKS: REQ-EMG-035, REQ-EMG-036, REQ-EMG-037
func ValidateSemanticModel(semantic SemanticModel) []SemanticDiagnostic {
	return model.ValidateSemanticModel(semantic)
}

// HasSemanticErrors reports whether any semantic diagnostic is an error.
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-CANONICAL-SEMANTIC-MODEL
// TRLC-LINKS: REQ-EMG-035, REQ-EMG-036
func HasSemanticErrors(diagnostics []SemanticDiagnostic) bool {
	return model.HasSemanticErrors(diagnostics)
}

// BuildAuthoringContract describes the documents, schemas, identifiers and
// dependency rules an author or agent needs to edit the model.
// ENGMODEL-LINKS: FU-MODEL-LOADER, DO-MODEL-AUTHORING-CONTRACT
// TRLC-LINKS: REQ-EMG-044, REQ-EMG-045, REQ-EMG-047, REQ-EMG-048, REQ-EMG-049, REQ-EMG-053
func BuildAuthoringContract(bundle Bundle) AuthoringContract {
	return model.BuildAuthoringContract(bundle)
}

// LoadWorkspace reads the workspace file at path.
// ENGMODEL-LINKS: FU-MODEL-LOADER, FU-SYSTEM-COMPOSITION
// TRLC-LINKS: REQ-EMG-048, REQ-EMG-049
func LoadWorkspace(path string) (WorkspaceDocument, error) {
	return model.LoadWorkspace(path)
}

// FindWorkspace looks for engmod.work.yml from start upwards, honouring
// ENGMOD_WORK, and returns the document and its path (empty when none).
// ENGMODEL-LINKS: FU-MODEL-LOADER, FU-SYSTEM-COMPOSITION
// TRLC-LINKS: REQ-EMG-048
func FindWorkspace(start string) (WorkspaceDocument, string, error) {
	return model.FindWorkspace(start)
}

// FindWorkspaceWith is FindWorkspace with an explicit mode: "" (look up,
// honouring ENGMOD_WORK), WorkspaceOff, or a path to one workspace file.
// ENGMODEL-LINKS: FU-MODEL-LOADER, FU-SYSTEM-COMPOSITION
// TRLC-LINKS: REQ-EMG-048, REQ-EMG-063
func FindWorkspaceWith(start, mode string) (WorkspaceDocument, string, error) {
	return model.FindWorkspaceWith(start, mode)
}

// QualifyReference joins a dependency alias and a local ID into alias::ID.
// ENGMODEL-LINKS: FU-MODEL-LOADER, FU-SYSTEM-COMPOSITION
// TRLC-LINKS: REQ-EMG-049, REQ-EMG-051
func QualifyReference(alias, id string) (string, error) {
	return model.QualifyReference(alias, id)
}

// ParseQualifiedReference splits an alias::ID reference.
// ENGMODEL-LINKS: FU-MODEL-LOADER, FU-SYSTEM-COMPOSITION
// TRLC-LINKS: REQ-EMG-049, REQ-EMG-051
func ParseQualifiedReference(ref string) (alias, id string, err error) {
	return model.ParseQualifiedReference(ref)
}
