// ENGMODEL-OWNER-UNIT: FU-ALLOCATION-TRACE
package trace

// Kani proof evidence in the trace (ADR-EMG-252). The codescan verification
// inference makes one check of Kind "proof" per Rust file whose harnesses
// link requirements, each harness with the result of its run record
// (codescan.ProofHarness). A requirement a harness links is proof-linked
// (Row.ProofLinked): it is verified, like a requirement a test links, and its
// status in a dependency's trace is "proof-linked" when harnesses are all that
// verifies it. It is proved (Row.Proved, "analysis" in Row.EvidenceMethods)
// only when a linked harness has a recorded run that is successful, not
// vacuous and of the current crate sources; a failed current run fails the
// requirement (Row.Result "failed", verification.failed), and a vacuous, stale
// or unrecorded one is no result (not-run).

import (
	"fmt"
	"sort"
	"strings"

	"github.com/labeth/engineering-model-go/internal/codescan"
	"github.com/labeth/engineering-model-go/internal/textutil"
)

// ProofCovers is the cover summary of a recorded harness run.
// ENGMODEL-LINKS: FU-ALLOCATION-TRACE
type ProofCovers struct {
	Total         int `json:"total"`
	Satisfied     int `json:"satisfied"`
	Unsatisfiable int `json:"unsatisfiable"`
	Unreachable   int `json:"unreachable"`
}

// ProofRef is one Kani harness that links a requirement, with the result of
// its run record.
// TRLC-LINKS: REQ-EMG-253
// ENGMODEL-LINKS: FU-ALLOCATION-TRACE
type ProofRef struct {
	// Harness is the harness path as Kani prints it.
	Harness string `json:"harness"`
	Path    string `json:"path"`
	Line    int    `json:"line,omitempty"`
	// Kind is proof or proof_for_contract.
	Kind     string `json:"kind"`
	Crate    string `json:"crate,omitempty"`
	CrateDir string `json:"crateDir,omitempty"`
	// Result is pass, failed, vacuous, stale or unrecorded; Reason says why
	// a result is vacuous, stale or unrecorded.
	Result string `json:"result"`
	Reason string `json:"reason,omitempty"`
	// Verdict and the counts are those of the recorded run, when there is one.
	Verdict           string       `json:"verdict,omitempty"`
	Checks            int          `json:"checks,omitempty"`
	FailedChecks      int          `json:"failedChecks,omitempty"`
	UnreachableChecks int          `json:"unreachableChecks,omitempty"`
	Covers            *ProofCovers `json:"covers,omitempty"`
	Unwind            int          `json:"unwind,omitempty"`
}

// proofRef converts a harness of the inference.
// TRLC-LINKS: REQ-EMG-253
func proofRef(p codescan.ProofHarness) ProofRef {
	ref := ProofRef{Harness: p.Harness, Path: p.Path, Line: p.Line, Kind: p.Kind, Crate: p.Crate, CrateDir: p.CrateDir,
		Result: p.Result, Reason: p.Reason, Verdict: p.Verdict, Checks: p.Checks, FailedChecks: p.FailedChecks,
		UnreachableChecks: p.UnreachableChecks, Unwind: p.Unwind}
	if p.Covers != nil {
		ref.Covers = &ProofCovers{Total: p.Covers.Total, Satisfied: p.Covers.Satisfied, Unsatisfiable: p.Covers.Unsatisfiable, Unreachable: p.Covers.Unreachable}
	}
	return ref
}

// proofRefsByRequirement lists the harnesses of the proof checks by the
// requirements they link, each list sorted by path, line and harness.
// TRLC-LINKS: REQ-EMG-253
func proofRefsByRequirement(verification []codescan.VerificationCheck) map[string][]ProofRef {
	out := map[string][]ProofRef{}
	for _, p := range proofHarnesses(verification) {
		for _, req := range p.Requirements {
			id := strings.TrimSpace(req)
			out[id] = append(out[id], proofRef(p))
		}
	}
	for id := range out {
		sortProofRefs(out[id])
	}
	return out
}

// proofHarnesses are the harnesses of the proof checks.
// TRLC-LINKS: REQ-EMG-253
func proofHarnesses(verification []codescan.VerificationCheck) []codescan.ProofHarness {
	var out []codescan.ProofHarness
	for _, v := range verification {
		if v.Kind == codescan.ProofCheckKind {
			out = append(out, v.Proofs...)
		}
	}
	return out
}

// sortProofRefs orders harnesses by path, line and harness.
// TRLC-LINKS: REQ-EMG-253
func sortProofRefs(refs []ProofRef) {
	sort.SliceStable(refs, func(i, j int) bool {
		a, b := refs[i], refs[j]
		if a.Path != b.Path {
			return a.Path < b.Path
		}
		if a.Line != b.Line {
			return a.Line < b.Line
		}
		return a.Harness < b.Harness
	})
}

// proved reports whether a harness has a current passing recorded run.
// TRLC-LINKS: REQ-EMG-253, REQ-EMG-255
func proved(proofs []ProofRef) bool {
	for _, p := range proofs {
		if p.Result == codescan.ProofPass {
			return true
		}
	}
	return false
}

// linkedStatus is the delegated status of a verified row: "proof-linked"
// when Kani harnesses are all that verifies it, else "test-linked".
// TRLC-LINKS: REQ-EMG-253
func linkedStatus(row Row) string {
	if !row.ProofLinked {
		return "test-linked"
	}
	for _, id := range row.Verifications {
		if !strings.HasPrefix(id, "VER-INF-PROOF-") {
			return "test-linked"
		}
	}
	return "proof-linked"
}

// proofFailureReasons names, by requirement, each harness whose current
// recorded run failed.
// TRLC-LINKS: REQ-EMG-255
func proofFailureReasons(verification []codescan.VerificationCheck) map[string][]string {
	out := map[string][]string{}
	for _, p := range proofHarnesses(verification) {
		if p.Result != codescan.ProofFailed {
			continue
		}
		for _, req := range p.Requirements {
			id := strings.TrimSpace(req)
			out[id] = append(out[id], p.Harness)
		}
	}
	return out
}

// failure is what failed for a requirement: its failing formal results,
// whether a test failed, and its failed Kani harnesses.
type failure struct {
	formal     []string
	testFailed bool
	harnesses  []string
}

// failedMessage is the message of verification.failed for a requirement:
// failedVerificationMessage, with the failed harnesses named when a Kani
// proof failed.
// TRLC-LINKS: REQ-EMG-255
func failedMessage(id string, f failure) string {
	if len(f.harnesses) == 0 {
		return failedVerificationMessage(id, f.formal, f.testFailed)
	}
	names := strings.Join(textutil.UniqueSorted(f.harnesses), ", ")
	fix := "fix the code or the harness and record a passing run with engkani record"
	if !f.testFailed && len(f.formal) == 0 {
		return fmt.Sprintf("requirement %s has a failed Kani proof: %s; %s", id, names, fix)
	}
	return fmt.Sprintf("%s; Kani proof failed: %s; %s", failedVerificationMessage(id, f.formal, f.testFailed), names, fix)
}
