// ENGMODEL-OWNER-UNIT: FU-QUINT-EXPORTER
package check

import (
	"fmt"
	"regexp"

	"github.com/labeth/engineering-model-go/internal/export/quint"
)

// StatusNotChecked is the verdict of a temporal property in run mode: quint
// run cannot check one, so it is neither a pass nor evidence.
const StatusNotChecked = "not-checked"

// NotCheckedInRunMode is the message of a temporal property's run step.
const NotCheckedInRunMode = "not checked in run mode"

// TemporalBackend is the backend that verifies temporal properties. Apalache
// cannot handle fairness; TLC can and runs from the jar of the pinned
// Apalache distribution, so it needs no download either.
const TemporalBackend = "tlc"

// tlcLastTransition finds the lastTransition of each state of a TLC
// counterexample in the output.
var tlcLastTransition = regexp.MustCompile(`(?m)^/\\ lastTransition = "([^"]*)"`)

// newTemporalResults starts an unjudged result per temporal property.
//
// TRLC-LINKS: REQ-EMG-287
func newTemporalResults(file quint.File) []InvariantResult {
	var results []InvariantResult
	for _, prop := range file.Temporal {
		results = append(results, InvariantResult{Name: prop.Name, ID: prop.ID, Kind: prop.Kind, Requirements: prop.Requirements})
	}
	return results
}

// skipTemporalInRun records that run mode did not check the temporal
// properties of a module.
//
// TRLC-LINKS: REQ-EMG-287
func skipTemporalInRun(m *ModuleResult) {
	for i := range m.Temporal {
		m.Temporal[i].Run = &StepResult{Status: StatusNotChecked, Message: NotCheckedInRunMode}
	}
}

// verifyTemporal runs quint verify on the TLC backend once per temporal
// property of the module, in the scratch directory with the verify
// environment.
//
// TRLC-LINKS: REQ-EMG-287
func (c *checker) verifyTemporal(m *ModuleResult, path string) error {
	for i := range m.Temporal {
		args := []string{"verify", path, "--main=" + m.Module, "--backend=" + TemporalBackend, "--temporal=" + m.Temporal[i].Name}
		env := verifyEnv(c.verifyBaseEnv, verifyDirs{quintHome: c.opts.QuintHome, tmpDir: c.scratch, javaDir: c.javaDir})
		out, err := c.call(Command{Path: c.quint, Args: args, Dir: c.scratch, Env: env})
		if err != nil {
			return err
		}
		step := temporalStep(out)
		m.Temporal[i].Verify = &step
	}
	return nil
}

// temporalStep turns the output of a TLC verify call into a step result; TLC
// writes no ITF trace, so the counterexample comes from its text output.
//
// TRLC-LINKS: REQ-EMG-287
func temporalStep(out Output) StepResult {
	p := parseQuintOutput(out)
	step := StepResult{Status: p.Status, ExitCode: p.ExitCode, Message: p.Message}
	if p.Status != StatusViolated {
		return step
	}
	step.Counterexample = tlcCounterexample(out.Stdout + "\n" + out.Stderr)
	if len(step.Counterexample) == 0 {
		step.TraceUnavailable = true
		step.Message = "violation without a readable trace: the TLC output names no lastTransition after the initial state"
	}
	return step
}

// tlcCounterexample reads the TR-* IDs of a TLC counterexample in order; the
// first state is the initial one, which no transition led to.
//
// TRLC-LINKS: REQ-EMG-287
func tlcCounterexample(output string) []string {
	matches := tlcLastTransition.FindAllStringSubmatch(output, -1)
	var ids []string
	for i, m := range matches {
		if i > 0 {
			ids = append(ids, m[1])
		}
	}
	return ids
}

// temporalStatus is the verdict of a temporal property: that of its verify
// step, not-checked when only run mode ran.
//
// TRLC-LINKS: REQ-EMG-287
func temporalStatus(r InvariantResult) string {
	if r.Verify == nil {
		return StatusNotChecked
	}
	return r.Verify.Status
}

// finishTemporal sets the status of each temporal property and returns the
// worst of the checked ones for the module; a property run mode did not check
// does not change the module status.
//
// TRLC-LINKS: REQ-EMG-287
func finishTemporal(m *ModuleResult) string {
	status := StatusPass
	for i := range m.Temporal {
		m.Temporal[i].Status = temporalStatus(m.Temporal[i])
		if m.Temporal[i].Status != StatusNotChecked {
			status = worst(status, m.Temporal[i].Status)
		}
	}
	return status
}

// temporalNotes describes how a temporal entry of the evidence was obtained.
//
// TRLC-LINKS: REQ-EMG-287
func temporalNotes(m ModuleResult, r InvariantResult) string {
	if r.Status == StatusViolated && r.Verify != nil {
		return fmt.Sprintf("%s of %s violated: %s", r.ID, m.Machine, FormatCounterexample(*r.Verify))
	}
	return fmt.Sprintf("%s of %s holds: quint verify, %s backend of the apalache %s distribution, weak fairness of step; quint %s", r.ID, m.Machine, TemporalBackend, ApalacheVersion, m.QuintVersion)
}

// temporalEvidence builds the evidence entries of the conclusive temporal
// properties of one module; their mode is verify, the only one that checks
// them.
//
// TRLC-LINKS: REQ-EMG-287
func temporalEvidence(m ModuleResult) []EvidenceEntry {
	var entries []EvidenceEntry
	for _, r := range m.Temporal {
		if !conclusive(r.Status) {
			continue
		}
		status := "pass"
		if r.Status == StatusViolated {
			status = "fail"
		}
		for _, req := range r.Requirements {
			entries = append(entries, EvidenceEntry{
				Requirement: req, Status: status, Method: "analysis", Kind: "formal",
				Machine: m.Machine, Invariant: r.ID, Mode: string(ModeVerify),
				QntFile: m.QntFile, QntSha256: m.QntSha256, Notes: temporalNotes(m, r),
			})
		}
	}
	return entries
}
