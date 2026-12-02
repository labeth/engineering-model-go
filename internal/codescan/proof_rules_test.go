// ENGMODEL-OWNER-UNIT: FU-CODEMAP-INFERENCE
package codescan

import (
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"testing"

	"github.com/labeth/engineering-model-go/internal/kani"
	"github.com/labeth/engineering-model-go/internal/model"
	"github.com/labeth/engineering-model-go/internal/validate"
)

// cargoToml is the manifest of the synthetic crates.
const cargoToml = "[package]\nname = \"demo\"\nversion = \"0.1.0\"\n"

// proofScan writes files into a fresh model root (engmod.yml, a crate) and
// runs the verification inference over it with the requirements.
func proofScan(t *testing.T, files map[string]string, reqs ...model.Requirement) ([]VerificationCheck, []validate.Diagnostic, string) {
	t.Helper()
	root := t.TempDir()
	writeFiles(t, root, files)
	return inferAt(t, root, reqs...)
}

// writeFiles writes files below root.
func writeFiles(t *testing.T, root string, files map[string]string) {
	t.Helper()
	for name, content := range files {
		path := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// inferAt runs the code and verification inference of the model at root.
func inferAt(t *testing.T, root string, reqs ...model.Requirement) ([]VerificationCheck, []validate.Diagnostic, string) {
	t.Helper()
	bundle := model.Bundle{ManifestPath: filepath.Join(root, "engmod.yml")}
	code, _ := InferCodeItems(bundle, root)
	checks, diags := InferVerificationChecks(VerificationScan{Bundle: bundle, Requirements: model.RequirementsDocument{Requirements: reqs}, InferredCode: code, CodeRoot: root})
	return checks, diags, root
}

// proofCodes are the proof rule findings as code@path, sorted.
func proofCodes(diags []validate.Diagnostic) []string {
	var out []string
	for _, d := range diags {
		if strings.HasPrefix(d.Code, "verification.proof_") {
			out = append(out, d.Code+"@"+d.Path)
		}
	}
	sort.Strings(out)
	return out
}

// withoutRecord drops the unrecorded findings, which every crate without a
// run record has.
func withoutRecord(codes []string) []string {
	return slices.DeleteFunc(codes, func(c string) bool { return strings.HasPrefix(c, "verification.proof_unrecorded@") })
}

// requireCodes fails unless the proof findings (unrecorded ones left out) are want.
func requireCodes(t *testing.T, diags []validate.Diagnostic, want ...string) {
	t.Helper()
	got := withoutRecord(proofCodes(diags))
	sort.Strings(want)
	if !slices.Equal(got, want) {
		t.Fatalf("proof findings:\n got %v\nwant %v\nall: %+v", got, want, diags)
	}
}

// A #[kani::proof] harness without an assertion or a cover is vacuous; one
// with kani::assert or a cover is not, and a proof_for_contract harness checks
// the contract instead.
// TRLC-LINKS: REQ-EMG-257
func TestProofVacuousStatic(t *testing.T) {
	_, diags, _ := proofScan(t, map[string]string{"Cargo.toml": cargoToml, "src/lib.rs": "" +
		"#[kani::requires(x > 0)]\n// TRLC-" + "LINKS: REQ-D-001\nfn f(x: u8) -> u8 { x }\n" +
		"#[cfg(kani)]\nmod proofs {\n" +
		"    // TRLC-" + "LINKS: REQ-D-001\n    #[kani::proof]\n    fn nothing() { let _ = super::f(kani::any()); }\n" +
		"    // TRLC-" + "LINKS: REQ-D-001\n    #[kani::proof]\n    fn covered() { let x = super::f(kani::any()); kani::cover!(x == 1); }\n" +
		"    // TRLC-" + "LINKS: REQ-D-001\n    #[kani::proof]\n    fn asserted() { kani::assert(super::f(1) == 1, \"one\"); }\n" +
		"    // TRLC-" + "LINKS: REQ-D-001\n    #[kani::proof_for_contract(f)]\n    fn contract() { super::f(kani::any()); }\n" +
		"}\n"})
	requireCodes(t, diags, "verification.proof_vacuous@src/lib.rs:8")
}

// A successful current run proves nothing when the harness states no property
// or the run is vacuous: the harness result is vacuous, not pass, so it is no
// evidence that its requirement is proved.
// TRLC-LINKS: REQ-EMG-253, REQ-EMG-257
func TestProofVacuousRunIsNoPass(t *testing.T) {
	root := t.TempDir()
	writeFiles(t, root, map[string]string{"Cargo.toml": cargoToml, "src/lib.rs": "" +
		"// TRLC-" + "LINKS: REQ-D-001\npub fn f(x: u8) -> u8 { x }\n" +
		"#[cfg(kani)]\nmod proofs {\n" +
		"    // TRLC-" + "LINKS: REQ-D-001\n    #[kani::proof]\n    fn nothing() { let _ = super::f(kani::any()); }\n" +
		"    // TRLC-" + "LINKS: REQ-D-001\n    #[kani::proof]\n    fn excluded() { let x: u8 = kani::any(); kani::assume(x > 5 && x < 2); assert!(super::f(x) == x); }\n" +
		"    // TRLC-" + "LINKS: REQ-D-001\n    #[kani::proof]\n    fn holds() { let x: u8 = kani::any(); assert!(super::f(x) == x); }\n" +
		"}\n"})
	ok := kani.Row{Verdict: kani.VerdictSuccessful, Checks: 1}
	excluded := ok
	excluded.VacuousChecks = []string{"proofs::excluded.assertion.1"}
	writeRecord(t, demoRecord{root: root, crateDir: ".", rows: map[string]kani.Row{"proofs::nothing": ok, "proofs::excluded": excluded, "proofs::holds": ok}})
	checks, _, _ := inferAt(t, root, model.Requirement{ID: "REQ-D-001", VerificationMethods: []string{"analysis"}})
	var got []string
	for _, c := range checks {
		for _, p := range c.Proofs {
			got = append(got, p.Harness+"="+p.Result)
		}
	}
	sort.Strings(got)
	want := []string{"proofs::excluded=vacuous", "proofs::holds=pass", "proofs::nothing=vacuous"}
	if !slices.Equal(got, want) {
		t.Fatalf("harness results:\n got %v\nwant %v", got, want)
	}
}

// A harness that loops, or reaches a crate function that loops, needs a stated
// bound: #[kani::unwind(N)] or a recorded --default-unwind.
// TRLC-LINKS: REQ-EMG-258
func TestProofUnbounded(t *testing.T) {
	lib := "// TRLC-" + "LINKS: REQ-D-001\npub fn total(xs: &[u8]) -> u32 { inner(xs) }\n" +
		"// TRLC-" + "LINKS: REQ-D-001\nfn inner(xs: &[u8]) -> u32 { let mut t = 0; for x in xs { t += *x as u32; } t }\n" +
		"#[cfg(kani)]\nmod proofs {\n" +
		"    // TRLC-" + "LINKS: REQ-D-001\n    #[kani::proof]\n    fn via_call() { let xs: [u8; 3] = kani::any(); assert!(super::total(&xs) <= 765); }\n" +
		"    // TRLC-" + "LINKS: REQ-D-001\n    #[kani::proof]\n    fn own_loop() { let mut i = 0; while i < 3 { i += 1; } assert!(i == 3); }\n" +
		"    // TRLC-" + "LINKS: REQ-D-001\n    #[kani::proof]\n    #[kani::unwind(4)]\n    fn bounded() { let xs: [u8; 3] = kani::any(); assert!(super::total(&xs) <= 765); }\n" +
		"}\n"
	_, diags, root := proofScan(t, map[string]string{"Cargo.toml": cargoToml, "src/lib.rs": lib})
	requireCodes(t, diags, "verification.proof_unbounded@src/lib.rs:9", "verification.proof_unbounded@src/lib.rs:12")
	if d := diags[slices.IndexFunc(diags, func(d validate.Diagnostic) bool {
		return d.Path == "src/lib.rs:9" && d.Code == "verification.proof_unbounded"
	})]; !strings.Contains(d.Message, "in inner, which it calls") {
		t.Errorf("the message names the looping function: %s", d.Message)
	}
	writeRecord(t, demoRecord{root: root, crateDir: ".", rows: map[string]kani.Row{"proofs::via_call": {Verdict: kani.VerdictSuccessful, Unwind: 4, UnwindSource: kani.UnwindDefault}}})
	_, diags, _ = inferAt(t, root)
	requireCodes(t, diags, "verification.proof_unbounded@src/lib.rs:12")
}

// A #[kani::stub] needs a reason on its line or the line above; a trace marker
// is no reason.
// TRLC-LINKS: REQ-EMG-259
func TestProofStubUnreasoned(t *testing.T) {
	_, diags, _ := proofScan(t, map[string]string{"Cargo.toml": cargoToml, "src/lib.rs": "" +
		"#[cfg(kani)]\nmod proofs {\n" +
		"    // TRLC-" + "LINKS: REQ-D-001\n    #[kani::proof]\n    #[kani::stub(std::time::now, fake_now)]\n    fn a() { assert!(true); }\n" +
		"    // TRLC-" + "LINKS: REQ-D-001\n    #[kani::proof]\n    #[kani::stub(read, fake_read)] // returns every byte value, as read can\n" +
		"    // the fake keeps the error path of write\n    #[kani::stub(write, fake_write)]\n    fn b() { assert!(true); }\n" +
		"}\n"})
	requireCodes(t, diags, "verification.proof_stub_unreasoned@src/lib.rs:5")
}

// An unsafe fn of a crate with harnesses is unproved unless a harness reaches
// it (through calls) or a proof_for_contract names it; a function with
// contracts needs a proof_for_contract; a crate without a harness is not
// judged.
// TRLC-LINKS: REQ-EMG-260
func TestProofUnsafeAndContractsUnchecked(t *testing.T) {
	lib := "// TRLC-" + "LINKS: REQ-D-001\npub unsafe fn raw_read(p: *const u8) -> u8 { *p }\n" +
		"// TRLC-" + "LINKS: REQ-D-001\npub unsafe fn raw_write(p: *mut u8) { *p = 0 }\n" +
		"// TRLC-" + "LINKS: REQ-D-001\npub fn safe_read(v: &u8) -> u8 { unsafe { raw_read(v) } }\n" +
		"// TRLC-" + "LINKS: REQ-D-001\n#[cfg_attr(kani, kani::requires(b != 0))]\npub unsafe fn ratio(a: u8, b: u8) -> u8 { a / b }\n" +
		"// TRLC-" + "LINKS: REQ-D-001\n#[kani::ensures(|r: &u8| *r == 0)]\npub fn zero() -> u8 { 0 }\n" +
		"#[cfg(kani)]\nmod proofs {\n" +
		"    // TRLC-" + "LINKS: REQ-D-001\n    #[kani::proof]\n    fn reads() { let v: u8 = kani::any(); assert!(super::safe_read(&v) == v); }\n" +
		"    // TRLC-" + "LINKS: REQ-D-001\n    #[kani::proof_for_contract(super::ratio)]\n    fn ratio_contract() { unsafe { super::ratio(kani::any(), kani::any()); } }\n" +
		"}\n"
	_, diags, _ := proofScan(t, map[string]string{"Cargo.toml": cargoToml, "src/lib.rs": lib,
		"other/Cargo.toml": strings.Replace(cargoToml, "demo", "other", 1), "other/src/lib.rs": "// TRLC-" + "LINKS: REQ-D-001\npub unsafe fn free(p: *mut u8) {}\n"})
	requireCodes(t, diags, "verification.proof_unsafe_unproved@src/lib.rs:4", "verification.proof_contract_unchecked@src/lib.rs:12")
}

// A requirement with analysis realized in Rust (Rust code links it, or a unit
// it applies to owns Rust code) needs a linked harness; a test-only
// requirement, a linked one and a retired one are not reported.
// TRLC-LINKS: REQ-EMG-256
func TestProofMissing(t *testing.T) {
	lib := "// ENGMODEL-OWNER-UNIT: FU-DEMO\n// TRLC-" + "LINKS: REQ-D-001\npub fn a() -> u8 { 1 }\n" +
		"// TRLC-" + "LINKS: REQ-D-002\npub fn b() -> u8 { 2 }\n" +
		"#[cfg(kani)]\nmod proofs {\n    // TRLC-" + "LINKS: REQ-D-002\n    #[kani::proof]\n    fn b_is_two() { assert!(super::b() == 2); }\n}\n"
	analysis := []string{"analysis"}
	reqs := []model.Requirement{
		{ID: "REQ-D-001", VerificationMethods: analysis},
		{ID: "REQ-D-002", VerificationMethods: analysis},
		{ID: "REQ-D-003", VerificationMethods: analysis, AppliesTo: []string{"FU-DEMO"}},
		{ID: "REQ-D-004", VerificationMethods: []string{"test"}, AppliesTo: []string{"FU-DEMO"}},
		{ID: "REQ-D-005", VerificationMethods: analysis, AppliesTo: []string{"FU-DEMO"}, Status: "retired"},
		{ID: "REQ-D-006", VerificationMethods: analysis, AppliesTo: []string{"FU-OTHER"}},
	}
	_, diags, _ := proofScan(t, map[string]string{"Cargo.toml": cargoToml, "src/lib.rs": lib}, reqs...)
	requireCodes(t, diags, "verification.proof_missing@requirements[0]", "verification.proof_missing@requirements[2]")
}

// demoRecord is a run record of the crate at crateDir (relative to root) with
// the given rows by harness.
type demoRecord struct {
	root, crateDir string
	rows           map[string]kani.Row
}

// writeRecord writes the record with the current hash of the crate sources
// for each row without one.
func writeRecord(t *testing.T, rec demoRecord) {
	t.Helper()
	sha, err := kani.SourceHash(filepath.Join(rec.root, filepath.FromSlash(rec.crateDir)))
	if err != nil {
		t.Fatal(err)
	}
	var out []kani.Row
	for harness, row := range rec.rows {
		row.Crate, row.CrateDir, row.Harness = "demo", rec.crateDir, harness
		row.SourceSha256 = textOr(row.SourceSha256, sha)
		out = append(out, row)
	}
	if err := (kani.Results{}).Merge(kani.Run{}, out).Write(filepath.Join(rec.root, filepath.FromSlash(kani.ResultsPath))); err != nil {
		t.Fatal(err)
	}
}

// A requirement a machine invariant lists still needs a harness when Rust
// code realizes it: Quint proves the modeled machine, not the code.
// TRLC-LINKS: REQ-EMG-256
func TestProofMissingCountsInvariantRequirements(t *testing.T) {
	root := t.TempDir()
	writeFiles(t, root, map[string]string{"Cargo.toml": cargoToml, "src/lib.rs": "// TRLC-" + "LINKS: REQ-D-001\npub fn a() -> u8 { 1 }\n"})
	bundle := model.Bundle{ManifestPath: filepath.Join(root, "engmod.yml")}
	bundle.Architecture.AuthoredArchitecture.Machines = []model.Machine{{ID: "SM-D", Invariants: []model.MachineInvariant{{ID: "INV-D", Requirements: []string{"REQ-D-001"}}}}}
	reqs := model.RequirementsDocument{Requirements: []model.Requirement{{ID: "REQ-D-001", VerificationMethods: []string{"analysis"}}}}
	code, _ := InferCodeItems(bundle, root)
	_, diags := InferVerificationChecks(VerificationScan{Bundle: bundle, Requirements: reqs, InferredCode: code, CodeRoot: root})
	requireCodes(t, diags, "verification.proof_missing@requirements[0]")
}
