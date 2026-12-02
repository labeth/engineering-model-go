// ENGMODEL-OWNER-UNIT: FU-ALLOCATION-TRACE
package trace

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/labeth/engineering-model-go/internal/codescan"
	"github.com/labeth/engineering-model-go/internal/kani"
	"github.com/labeth/engineering-model-go/internal/model"
	"github.com/labeth/engineering-model-go/internal/testutil"
	"github.com/labeth/engineering-model-go/internal/validate"
)

// kaniDemo is the fixture of a real Kani run: the crate the output in
// internal/kani/testdata/cargo-kani-0.68.0.log was produced from. It is made
// absolute before any test changes the working directory.
var kaniDemo = func() string {
	dir, err := filepath.Abs(filepath.Join("..", "kani", "testdata"))
	if err != nil {
		panic(err)
	}
	return dir
}()

// kaniDemoModel writes the demo crate into a fresh model root as crate/ and,
// when record is set, the run record of the real output with the current hash
// of the crate. It returns the root.
func kaniDemoModel(t *testing.T, record bool) string {
	t.Helper()
	root := t.TempDir()
	for src, dst := range map[string]string{"kanidemo/lib.rs.txt": "crate/src/lib.rs", "kanidemo/Cargo.toml.txt": "crate/Cargo.toml"} {
		data, err := os.ReadFile(filepath.Join(kaniDemo, src))
		if err != nil {
			t.Fatal(err)
		}
		testutil.WriteFile(t, filepath.Join(root, filepath.FromSlash(dst)), string(data))
	}
	if record {
		recordDemoRun(t, root)
	}
	return root
}

// recordDemoRun writes generated/kani/results.json from the real output as
// engkani record does.
func recordDemoRun(t *testing.T, root string) {
	t.Helper()
	f, err := os.Open(filepath.Join(kaniDemo, "cargo-kani-0.68.0.log"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	run, err := kani.Parse(f)
	if err != nil {
		t.Fatal(err)
	}
	sha, err := kani.SourceHash(filepath.Join(root, "crate"))
	if err != nil {
		t.Fatal(err)
	}
	var rows []kani.Row
	for _, h := range run.Harnesses {
		rows = append(rows, kani.Row{Crate: "kanidemo", CrateDir: "crate", Harness: h.Harness, Verdict: h.Verdict, Checks: h.Checks,
			FailedChecks: h.Failed, UnreachableChecks: h.Unreachable, Covers: h.Covers, Failures: h.Failures, VacuousChecks: h.Vacuous, SourceSha256: sha})
	}
	if err := (kani.Results{}).Merge(run, rows).Write(filepath.Join(root, filepath.FromSlash(kani.ResultsPath))); err != nil {
		t.Fatal(err)
	}
}

// demoTrace builds the trace of the demo model with lifecycle mvp, so the
// tier diagnostics (verification.failed) are reported.
func demoTrace(t *testing.T, root string) (Matrix, []validate.Diagnostic) {
	t.Helper()
	bundle := model.Bundle{ManifestPath: filepath.Join(root, "engmod.yml"), Manifest: model.ManifestDocument{SchemaVersion: model.CurrentSchemaVersion}}
	reqs := model.RequirementsDocument{}
	for _, id := range []string{"REQ-DEMO-001", "REQ-DEMO-002", "REQ-DEMO-003", "REQ-DEMO-004"} {
		reqs.Requirements = append(reqs.Requirements, model.Requirement{ID: id, VerificationMethods: []string{"analysis"}})
	}
	bundle.Requirements = reqs
	code, codeDiags := codescan.InferCodeItems(bundle, root)
	checks, verDiags := codescan.InferVerificationChecks(codescan.VerificationScan{Bundle: bundle, Requirements: reqs, InferredCode: code, CodeRoot: root})
	return buildTraceMatrix(bundle, Evidence{reqs, code, checks}), append(codeDiags, verDiags...)
}

// proofResults are the harness results of a row as harness=result.
func proofResults(row Row) []string {
	var out []string
	for _, p := range row.Proofs {
		out = append(out, strings.TrimPrefix(p.Harness, "verification::")+"="+p.Result)
	}
	return out
}

// proofState is what a test reads of a row's proof state.
func proofState(row Row) string {
	return fmt.Sprintf("status=%s linked=%v proved=%v result=%s methods=%s", row.Status, row.ProofLinked, row.Proved, row.Result, strings.Join(row.EvidenceMethods, ","))
}

// harnessCode lists the code of a row that is a harness of the demo crate.
func harnessCode(row Row) []string {
	var out []string
	for _, c := range row.Code {
		if strings.Contains(c.Symbol, "NEVERWRAPS") || strings.Contains(c.Symbol, "HALFIS") {
			out = append(out, c.Symbol)
		}
	}
	return out
}

// With a current record of the real run, each requirement a harness links is
// proof-linked and verified, not implemented by its harness; it is proved
// (analysis evidence) when a linked harness passed, and failed when one
// failed; a successful but vacuous run proves nothing, so REQ-DEMO-003, whose
// other two harnesses are vacuous, is not proved; the summary counts both.
// TRLC-LINKS: REQ-EMG-253, REQ-EMG-255, REQ-EMG-257
func TestTraceShowsProofLinkedAndProvedRequirements(t *testing.T) {
	m, diags := demoTrace(t, kaniDemoModel(t, true))
	rows := rowsByID(m)
	one, three := rows["REQ-DEMO-001"], rows["REQ-DEMO-003"]
	requireEqual(t, []string{proofState(one), proofState(three)}, []string{
		"status=implemented linked=true proved=true result=passed methods=analysis",
		"status=implemented linked=true proved=false result=failed methods=",
	})
	requireEqual(t, len(harnessCode(one))+len(harnessCode(three)), 0)
	requireEqual(t, proofResults(one), []string{"clamp_add_never_wraps=pass"})
	requireEqual(t, *one.Proofs[0].Covers, ProofCovers{Total: 1, Satisfied: 1})
	requireEqual(t, proofResults(three), []string{"half_is_wrong=failed", "half_vacuous=vacuous", "half_cover_unsatisfied=vacuous"})
	requireEqual(t, []int{m.Summary.ProofLinked, m.Summary.Proved}, []int{4, 3})
	requireEqual(t, proofFindings(diags), []string{
		"verification.proof_failed@crate/src/lib.rs:52",
		"verification.proof_vacuous@crate/src/lib.rs:59",
		"verification.proof_vacuous@crate/src/lib.rs:69",
	})
}

// proofFindings are the proof rule findings as code@path.
func proofFindings(diags []validate.Diagnostic) []string {
	var out []string
	for _, d := range diags {
		if strings.HasPrefix(d.Code, "verification.proof_") {
			out = append(out, d.Code+"@"+d.Path)
		}
	}
	slices.Sort(out)
	return out
}

// codeCounts counts the findings of each code, in the order given.
func codeCounts(diags []validate.Diagnostic, codes ...string) []int {
	out := make([]int, 0, len(codes))
	for _, code := range codes {
		out = append(out, len(diagsOf(diags, code)))
	}
	return out
}

// Without a record every harness is unrecorded, and after a change of the
// crate every row is stale: the requirements stay proof-linked but are not
// proved and have no result.
// TRLC-LINKS: REQ-EMG-253, REQ-EMG-255
func TestTraceRefusesStaleAndUnrecordedProofs(t *testing.T) {
	m, diags := demoTrace(t, kaniDemoModel(t, false))
	requireEqual(t, proofState(rowsByID(m)["REQ-DEMO-001"]), "status=implemented linked=true proved=false result=not-run methods=")
	requireEqual(t, codeCounts(diags, "verification.proof_unrecorded"), []int{6})
	root := kaniDemoModel(t, true)
	lib := filepath.Join(root, "crate", "src", "lib.rs")
	data, _ := os.ReadFile(lib)
	testutil.WriteFile(t, lib, string(data)+"\n// a change after the run\n")
	m, diags = demoTrace(t, root)
	three := rowsByID(m)["REQ-DEMO-003"]
	requireEqual(t, proofState(three), "status=implemented linked=true proved=false result=not-run methods=")
	requireEqual(t, proofResults(three), []string{"half_is_wrong=stale", "half_vacuous=stale", "half_cover_unsatisfied=stale"})
	requireEqual(t, codeCounts(diags, "verification.proof_stale", "verification.proof_failed", "verification.proof_vacuous"), []int{6, 0, 0})
	requireEqual(t, m.Summary.Proved, 0)
}

// A failed current proof fails the requirement with a message that names the
// harness, and a dependency's requirement verified only by harnesses has the
// delegated status proof-linked.
// TRLC-LINKS: REQ-EMG-253, REQ-EMG-255
func TestFailedProofNamesTheHarness(t *testing.T) {
	requireEqual(t, failedMessage("REQ-X", failure{harnesses: []string{"verification::half_is_wrong"}}),
		"requirement REQ-X has a failed Kani proof: verification::half_is_wrong; fix the code or the harness and record a passing run with engkani record")
	both := failedMessage("REQ-X", failure{testFailed: true, harnesses: []string{"h"}})
	requireEqual(t, []bool{strings.Contains(both, "linked test result"), strings.Contains(both, "Kani proof failed: h")}, []bool{true, true})
	requireEqual(t, linkedStatus(Row{ProofLinked: true, Verifications: []string{"VER-INF-PROOF-LIB-ABC123"}}), "proof-linked")
	requireEqual(t, linkedStatus(Row{ProofLinked: true, Verifications: []string{"VER-INF-PROOF-LIB-ABC123", "VER-INF-TEST-X-1"}}), "test-linked")
	requireEqual(t, linkedStatus(Row{Verifications: []string{"VER-INF-TEST-X-1"}}), "test-linked")
}
