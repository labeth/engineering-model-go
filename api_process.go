// ENGMODEL-OWNER-UNIT: FU-PROCESS-EXPORTER
package engmodel

// Process and method documents composed across modules (ADR-EMG-264): the
// process projection, the standards coverage, the flow version check and the
// Gemara mapping documents of the standards mappings. Thin facade over
// internal/process; TestFacadeReexportsEngine keeps it complete.

import (
	"github.com/labeth/engineering-model-go/internal/process"
)

// The types of the process projection; see internal/process for each field.
// ENGMODEL-LINKS: FU-PROCESS-EXPORTER, DO-PROCESS-PROJECTION, IF-GO-PROCESS
type (
	ProcessProjection              = process.Projection
	ProcessProjectionModule        = process.Module
	ProcessProjectionEntity        = process.Entity
	ProcessProjectionPhase         = process.Phase
	ProcessProjectionRole          = process.Role
	ProcessProjectionTool          = process.Tool
	ProcessProjectionLink          = process.Link
	ProcessProjectionArtifactType  = process.ArtifactType
	ProcessProjectionFlow          = process.Flow
	ProcessProjectionStep          = process.Step
	ProcessProjectionPerformer     = process.Performer
	ProcessProjectionRAPID         = process.RAPID
	ProcessProjectionCriterion     = process.Criterion
	ProcessProjectionCheck         = process.Check
	ProcessProjectionBranch        = process.Branch
	ProcessProjectionBinding       = process.Binding
	ProcessProjectionGuidance      = process.Guidance
	ProcessProjectionStandard      = process.Standard
	ProcessProjectionClause        = process.Clause
	ProcessProjectionApplicability = process.Applicability
	ProcessProjectionNotApplicable = process.NotApplicable
	ProcessProjectionExternal      = process.External
	ProcessProjectionMapping       = process.Mapping
	ProcessProjectionConfirmation  = process.Confirmation
	ProcessCoverageOptions         = process.CoverageOptions
	ProcessStandardCoverage        = process.StandardCoverage
	ProcessCoverageCounts          = process.CoverageCounts
	ProcessClauseCoverage          = process.ClauseCoverage
	ProcessClauseSource            = process.ClauseSource
	ProcessBump                    = process.Bump
	ProcessFlowChange              = process.FlowChange
	ProcessGemaraOptions           = process.GemaraOptions
	ProcessGemaraDocument          = process.GemaraDocument
)

// The constants of the process projection: its schema, the mapping layers,
// the clause coverage statuses and the version bumps.
const (
	ProcessProjectionSchema      = process.ProjectionSchema
	ProcessLayerProcess          = process.LayerProcess
	ProcessLayerMethod           = process.LayerMethod
	ProcessCoverageCovered       = process.CoverageCovered
	ProcessCoveragePartly        = process.CoveragePartly
	ProcessCoverageGap           = process.CoverageGap
	ProcessCoverageNotApplicable = process.CoverageNotApplicable
	ProcessCoverageExternal      = process.CoverageExternal
	ProcessBumpNone              = process.BumpNone
	ProcessBumpPatch             = process.BumpPatch
	ProcessBumpMinor             = process.BumpMinor
	ProcessBumpMajor             = process.BumpMajor
)

// LoadProcessProjection loads the model at manifestPath, resolves the
// dependencies its process and method documents and subsystems name and
// returns its process projection with the process and composition
// diagnostics.
// TRLC-LINKS: REQ-EMG-268, REQ-EMG-270, REQ-EMG-274
// ENGMODEL-LINKS: FU-PROCESS-EXPORTER, IF-GO-PROCESS, DO-PROCESS-PROJECTION
func LoadProcessProjection(manifestPath string, resolution ResolutionOptions) (ProcessProjection, error) {
	return process.LoadProjection(manifestPath, resolution)
}

// ProjectProcessBundle is LoadProcessProjection for a loaded bundle.
// TRLC-LINKS: REQ-EMG-270, REQ-EMG-274
// ENGMODEL-LINKS: FU-PROCESS-EXPORTER, IF-GO-PROCESS
func ProjectProcessBundle(bundle Bundle, resolution ResolutionOptions) (ProcessProjection, error) {
	return process.ProjectBundle(bundle, resolution)
}

// BuildProcessProjection builds the projection of a resolved composition.
// TRLC-LINKS: REQ-EMG-270, REQ-EMG-274
// ENGMODEL-LINKS: FU-PROCESS-EXPORTER, IF-GO-PROCESS
func BuildProcessProjection(result CompositionResult) ProcessProjection {
	return process.Build(result)
}

// BuildProcessProjectionFromBundle builds the projection of a bundle without
// resolving its dependencies.
// TRLC-LINKS: REQ-EMG-270, REQ-EMG-274
// ENGMODEL-LINKS: FU-PROCESS-EXPORTER, IF-GO-PROCESS
func BuildProcessProjectionFromBundle(bundle Bundle) ProcessProjection {
	return process.BuildBundle(bundle)
}

// EncodeProcessProjection writes the projection as indented JSON.
// TRLC-LINKS: REQ-EMG-270, REQ-EMG-274
// ENGMODEL-LINKS: FU-PROCESS-EXPORTER, IF-GO-PROCESS
func EncodeProcessProjection(p ProcessProjection) ([]byte, error) {
	return process.EncodeProjection(p)
}

// ProcessCoverage computes the coverage of the standards of a projection:
// covered, partly, gap, n/a or external per clause, rolled up through the
// subflows of the selected flows and filtered by tier and bundles.
// TRLC-LINKS: REQ-EMG-269, REQ-EMG-274
// ENGMODEL-LINKS: FU-PROCESS-EXPORTER, IF-GO-PROCESS
func ProcessCoverage(p ProcessProjection, options ProcessCoverageOptions) []ProcessStandardCoverage {
	return process.Coverage(p, options)
}

// DiffProcessFlow compares two revisions of a flow: the bump its changes
// require and the bump its versions make.
// TRLC-LINKS: REQ-EMG-271, REQ-EMG-274
// ENGMODEL-LINKS: FU-PROCESS-EXPORTER, IF-GO-PROCESS
func DiffProcessFlow(previous, current ProcessFlow) ProcessFlowChange {
	return process.DiffFlow(previous, current)
}

// DiffProcessFlows compares every flow two revisions of a model share.
// TRLC-LINKS: REQ-EMG-271, REQ-EMG-274
// ENGMODEL-LINKS: FU-PROCESS-EXPORTER, IF-GO-PROCESS
func DiffProcessFlows(previous, current Bundle) []ProcessFlowChange {
	return process.DiffFlows(previous, current)
}

// CheckProcessFlowVersions reports process.flow_version_unbumped for every
// flow whose version bump is smaller than its changes require.
// TRLC-LINKS: REQ-EMG-271, REQ-EMG-274
// ENGMODEL-LINKS: FU-PROCESS-EXPORTER, IF-GO-PROCESS
func CheckProcessFlowVersions(previous, current Bundle) []Diagnostic {
	return process.CheckFlowVersions(previous, current)
}

// LargestProcessBump is the largest bump the flow changes require.
// TRLC-LINKS: REQ-EMG-271, REQ-EMG-274
// ENGMODEL-LINKS: FU-PROCESS-EXPORTER, IF-GO-PROCESS
func LargestProcessBump(changes []ProcessFlowChange) ProcessBump {
	return process.LargestBump(changes)
}

// ProcessGemaraMappingDocuments renders the standards mappings of a
// projection as one OpenSSF Gemara mapping document per standard.
// TRLC-LINKS: REQ-EMG-272, REQ-EMG-274
// ENGMODEL-LINKS: FU-PROCESS-EXPORTER, IF-GO-PROCESS
func ProcessGemaraMappingDocuments(p ProcessProjection, options ProcessGemaraOptions) ([]ProcessGemaraDocument, error) {
	return process.GemaraMappingDocuments(p, options)
}
