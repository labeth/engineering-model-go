// ENGMODEL-OWNER-UNIT: FU-ALLOCATION-TRACE
package engmodel

// Requirement, code and test traceability.
// Thin facade over internal/trace; TestFacadeReexportsEngine keeps it complete.

import (
	"github.com/labeth/engineering-model-go/internal/trace"
	"github.com/labeth/engineering-model-go/internal/validate"
)

// TraceMatrix is the consolidated, machine-readable traceability matrix for one model.
// ENGMODEL-LINKS: FU-ALLOCATION-TRACE, CTRL-TRACEABILITY-COVERAGE
type TraceMatrix = trace.Matrix

// TraceRow is one requirement and everything that traces to it.
// ENGMODEL-LINKS: FU-ALLOCATION-TRACE, CTRL-TRACEABILITY-COVERAGE
type TraceRow = trace.Row

// TraceProvenance identifies the selected dependency publication that supplied
// an imported requirement.
// TRLC-LINKS: REQ-EMG-050, REQ-EMG-051
type TraceProvenance = trace.Provenance

// TraceDelegatedStatus is the trace status of a linked child requirement
// computed in the dependency itself. Status is "implemented",
// "test-linked" or "orphan" as in that repository's own matrix,
// "not-available" when the dependency has no code sources, and
// "unknown-requirement" when the target requirement does not exist there.
// ENGMODEL-LINKS: FU-ALLOCATION-TRACE, FU-SYSTEM-COMPOSITION
type TraceDelegatedStatus = trace.DelegatedStatus

// TraceCodeRef is a code symbol that implements a requirement.
// ENGMODEL-LINKS: FU-CODEMAP-INFERENCE
type TraceCodeRef = trace.CodeRef

// TraceInterfaceRow is one hardware interface of the matrix with the KiCad
// sheets and symbols and the code that realize it, and its status.
// TRLC-LINKS: REQ-EMG-319
// ENGMODEL-LINKS: FU-ALLOCATION-TRACE, FU-ELECTRONICS-CHECKS
type TraceInterfaceRow = trace.InterfaceRow

// TraceSimulatorRow is one board simulator of the matrix with the board
// parts it covers and the markers or configuration file that record it.
// TRLC-LINKS: REQ-EMG-343
// ENGMODEL-LINKS: FU-ALLOCATION-TRACE, FU-ELECTRONICS-CHECKS
type TraceSimulatorRow = trace.SimulatorRow

// The status values of a TraceSimulatorRow: it covers board parts, or none.
// TRLC-LINKS: REQ-EMG-343
const (
	TraceSimulatorCovering = trace.SimulatorCovering
	TraceSimulatorNone     = trace.SimulatorNone
)

// The status values of a TraceInterfaceRow: realized by both hardware and
// software, by one of them, or by neither.
// TRLC-LINKS: REQ-EMG-319
const (
	TraceInterfaceBoth     = trace.InterfaceBoth
	TraceInterfaceHardware = trace.InterfaceHardware
	TraceInterfaceSoftware = trace.InterfaceSoftware
	TraceInterfaceNone     = trace.InterfaceNone
)

// TraceProofRef is a Kani proof harness that links a requirement, with the
// result of its recorded run (pass, failed, vacuous, stale or unrecorded).
// TRLC-LINKS: REQ-EMG-253
// ENGMODEL-LINKS: FU-ALLOCATION-TRACE
type TraceProofRef = trace.ProofRef

// TraceProofCovers is the cover summary of a recorded Kani harness run.
// TRLC-LINKS: REQ-EMG-253
// ENGMODEL-LINKS: FU-ALLOCATION-TRACE
type TraceProofCovers = trace.ProofCovers

// DanglingLink is a code trace link that resolves to nothing in the model.
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE, CTRL-TRACEABILITY-COVERAGE
type DanglingLink = trace.DanglingLink

// TraceLinkRef is one requirement link of a trace row with its evaluated state.
// TRLC-LINKS: REQ-EMG-105
type TraceLinkRef = trace.LinkRef

// TraceSummary is the headline coverage roll-up.
// ENGMODEL-LINKS: FU-ALLOCATION-TRACE
type TraceSummary = trace.Summary

// TraceOptions configures BuildTraceMatrixFromFilesWith.
// TRLC-LINKS: REQ-EMG-063, REQ-EMG-064, REQ-EMG-066
type TraceOptions = trace.Options

// BuildTraceMatrixFromFiles loads a model, scans its code root, scopes the code to the
// model, validates trace integrity, and returns the matrix together with diagnostics.
// TRLC-LINKS: REQ-EMG-028, REQ-EMG-030, REQ-EMG-050, REQ-EMG-051, REQ-EMG-198
// ENGMODEL-LINKS: FU-ALLOCATION-TRACE, FU-MODEL-LOADER, FU-CODEMAP-INFERENCE, IF-GO-TRACE, DO-TRACE-MATRIX, DO-MODEL-DIAGNOSTICS, FLOW-GO-READ-MODEL
func BuildTraceMatrixFromFiles(modelPath, codeRoot string) (TraceMatrix, []Diagnostic, error) {
	return trace.BuildFromFiles(modelPath, codeRoot)
}

// TraceFiles are the model and code-root paths of a trace build.
// ENGMODEL-LINKS: FU-ALLOCATION-TRACE, FU-MODEL-LOADER
type TraceFiles = trace.FileRequest

// BuildTraceMatrixFromFilesWith is BuildTraceMatrixFromFiles with explicit
// resolution options. With composition it composes once, resolves code
// ENGMODEL-LINKS alias::ID against the dependencies' published entities
// (requirements stay local), returns the composition diagnostics, and reports
// each linked requirement's own status in its target repository.
// TRLC-LINKS: REQ-EMG-028, REQ-EMG-030, REQ-EMG-050, REQ-EMG-051, REQ-EMG-065, REQ-EMG-066, REQ-EMG-067
// ENGMODEL-LINKS: FU-ALLOCATION-TRACE, FU-MODEL-LOADER, FU-CODEMAP-INFERENCE, FU-SYSTEM-COMPOSITION
func BuildTraceMatrixFromFilesWith(files TraceFiles, options TraceOptions) (TraceMatrix, []Diagnostic, error) {
	return trace.BuildFromFilesWith(files, options)
}

// TierGapReport lists what a target life-cycle tier requires that the model
// does not meet: findings that become errors, counts by code, aviation
// records below the target floor and lower-tier dependencies.
// ENGMODEL-LINKS: FU-ALLOCATION-TRACE
type TierGapReport = trace.TierGapReport

// TierGapFinding is one diagnostic the target tier makes an error.
// ENGMODEL-LINKS: FU-ALLOCATION-TRACE
type TierGapFinding = trace.TierGapFinding

// TierGapDependency is a composed dependency below the target tier.
// ENGMODEL-LINKS: FU-ALLOCATION-TRACE, FU-SYSTEM-COMPOSITION
type TierGapDependency = trace.TierGapDependency

// AviationFloorGap is one aviation record below a tier's evidence floor.
// ENGMODEL-LINKS: FU-VALIDATION-ENGINE
type AviationFloorGap = validate.AviationFloorGap

// TierGapFromFiles computes the tier gap of a model towards a target tier
// (engtrace --tier-gap, MCP tier.gap).
// TRLC-LINKS: REQ-EMG-134
// ENGMODEL-LINKS: FU-ALLOCATION-TRACE, FU-VALIDATION-ENGINE
func TierGapFromFiles(files TraceFiles, target string) (TierGapReport, error) {
	return trace.TierGapFromFiles(files, target, trace.Options{})
}

// TierGapFromFilesWith is TierGapFromFiles with explicit resolution options.
// TRLC-LINKS: REQ-EMG-134
// ENGMODEL-LINKS: FU-ALLOCATION-TRACE, FU-VALIDATION-ENGINE
func TierGapFromFilesWith(files TraceFiles, target string, options TraceOptions) (TierGapReport, error) {
	return trace.TierGapFromFiles(files, target, options)
}
