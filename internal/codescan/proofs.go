// ENGMODEL-OWNER-UNIT: FU-CODEMAP-INFERENCE
package codescan

// Kani proofs in the verification inference (ADR-EMG-252). Every Rust file
// the inference scans is noted; after the scan, each crate with a harness is
// read for its Kani facts (codemap.KaniFactsOf), each harness is given the
// result of its row in the run record generated/kani/results.json (pass,
// failed, vacuous, stale or unrecorded) and each Rust file whose harnesses link
// requirements becomes one check of Kind "proof" and Method "analysis". A
// requirement is proof-linked when a harness links it; it is proved only by a
// current passing row. The rules on the harnesses and their record are in
// proof_rules.go.

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/labeth/engineering-model-go/internal/codemap"
	"github.com/labeth/engineering-model-go/internal/kani"
	"github.com/labeth/engineering-model-go/internal/textutil"
)

// Proof results of a harness.
const (
	// ProofPass is a harness whose current recorded run is successful.
	ProofPass = "pass"
	// ProofFailed is a harness whose current recorded run failed.
	ProofFailed = "failed"
	// ProofStale is a harness whose recorded run is of other crate sources.
	ProofStale = "stale"
	// ProofUnrecorded is a harness without a recorded run.
	ProofUnrecorded = "unrecorded"
	// ProofVacuous is a harness whose current recorded run is successful but
	// proves nothing: the harness states no property, or the run has an
	// unsatisfiable cover or an unreachable assertion or cover of its own.
	// It is no evidence, like an unrecorded run (verification.proof_vacuous).
	ProofVacuous = "vacuous"
)

// ProofCheckKind is the Kind of the verification check of a file's harnesses.
const ProofCheckKind = "proof"

// ProofHarness is one Kani harness of the scanned code with the result its
// run record gives it.
// ENGMODEL-LINKS: FU-CODEMAP-INFERENCE, FU-ALLOCATION-TRACE
type ProofHarness struct {
	// Harness is the harness path as Kani prints it (verification::check_x).
	Harness string `json:"harness"`
	// Path and Line locate the harness function, relative to the model root.
	Path string `json:"path"`
	Line int    `json:"line"`
	// Kind is proof or proof_for_contract.
	Kind     string `json:"kind"`
	Crate    string `json:"crate,omitempty"`
	CrateDir string `json:"crateDir,omitempty"`
	// Requirements are the requirements its TRLC-LINKS name.
	Requirements []string `json:"requirements,omitempty"`
	// Result is pass, failed, vacuous, stale or unrecorded; Reason says why
	// a result is vacuous, stale or unrecorded.
	Result string `json:"result"`
	Reason string `json:"reason,omitempty"`
	// The rest is copied from the recorded row, when there is one.
	Verdict           string       `json:"verdict,omitempty"`
	Checks            int          `json:"checks,omitempty"`
	FailedChecks      int          `json:"failedChecks,omitempty"`
	UnreachableChecks int          `json:"unreachableChecks,omitempty"`
	Covers            *kani.Covers `json:"covers,omitempty"`
	Unwind            int          `json:"unwind,omitempty"`
	SourceSha256      string       `json:"sourceSha256,omitempty"`
	// facts and row are what the rules read.
	facts codemap.KaniHarness
	row   *kani.Row
}

// rustSource is one scanned Rust file: its model-relative path, whether it
// may hold a harness, and the symbols of its linked harnesses.
type rustSource struct {
	rel       string
	harnesses bool
	proofs    []codemap.Symbol
}

// noteRustSource records a scanned Rust file for the proof inference.
// TRLC-LINKS: REQ-EMG-252, REQ-EMG-253
func (inf *verificationInference) noteRustSource(src testSource, proofs []codemap.Symbol) {
	if !strings.EqualFold(filepath.Ext(src.path), ".rs") {
		return
	}
	abs, err := filepath.Abs(src.path)
	if err != nil {
		abs = src.path
	}
	inf.rust[abs] = &rustSource{rel: src.rel, harnesses: strings.Contains(src.content, "kani::proof"), proofs: proofs}
}

// proofCrate is one crate with harnesses: its directories, name, current
// hash and the facts of each of its Rust files.
type proofCrate struct {
	abs, rel, name, sha string
	hashErr             error
	files               []crateFile
}

// crateFile is one Rust file of a crate with its Kani facts.
type crateFile struct {
	abs    string
	source *rustSource
	facts  codemap.KaniFacts
}

// proofRun is one evaluation of the proofs of a scan.
type proofRun struct {
	inf       *verificationInference
	scan      VerificationScan
	record    kani.Results
	recordErr error
	crates    []*proofCrate
	harnesses []*ProofHarness
}

// inferProofs reads the crates with harnesses, evaluates each harness against
// the run record, adds the proof checks and reports the proof rules.
// TRLC-LINKS: REQ-EMG-252, REQ-EMG-253, REQ-EMG-255, REQ-EMG-256
// ENGMODEL-LINKS: FU-CODEMAP-INFERENCE
func (inf *verificationInference) inferProofs(scan VerificationScan) {
	run := &proofRun{inf: inf, scan: scan}
	run.crates = run.readCrates()
	if len(run.crates) > 0 {
		run.record, run.recordErr = kani.ReadResults(filepath.Join(inf.baseDir, filepath.FromSlash(kani.ResultsPath)))
	}
	for _, c := range run.crates {
		run.evaluate(c)
	}
	run.addChecks()
	inf.diags = append(inf.diags, run.diagnostics()...)
	inf.diags = append(inf.diags, run.missingProofs()...)
}

// readCrates groups the scanned Rust files by crate and reads the facts of
// every file of each crate that has a harness, ordered by crate directory.
// TRLC-LINKS: REQ-EMG-252, REQ-EMG-255
func (r *proofRun) readCrates() []*proofCrate {
	var out []*proofCrate
	for _, c := range r.inf.cratesOfRust() {
		if c.hasHarness() {
			out = append(out, r.loadCrate(c))
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].abs < out[j].abs })
	return out
}

// cratesOfRust groups the scanned Rust files by the crate that holds them; a
// file outside a crate is left out.
// TRLC-LINKS: REQ-EMG-252, REQ-EMG-255
func (inf *verificationInference) cratesOfRust() map[string]*proofCrate {
	cache := kani.CrateCache{}
	byDir := map[string]*proofCrate{}
	for abs, src := range inf.rust {
		dir := cache.CrateDir(abs)
		if dir == "" {
			continue
		}
		if byDir[dir] == nil {
			byDir[dir] = &proofCrate{abs: dir}
		}
		byDir[dir].files = append(byDir[dir].files, crateFile{abs: abs, source: src})
	}
	return byDir
}

// hasHarness reports whether a file of the crate may hold a harness.
// TRLC-LINKS: REQ-EMG-252
func (c *proofCrate) hasHarness() bool {
	for _, f := range c.files {
		if f.source.harnesses {
			return true
		}
	}
	return false
}

// loadCrate reads the name, hash and file facts of a crate.
// TRLC-LINKS: REQ-EMG-252, REQ-EMG-255
func (r *proofRun) loadCrate(c *proofCrate) *proofCrate {
	c.rel = r.inf.relToModel(c.abs)
	c.name, _ = kani.PackageName(filepath.Join(c.abs, "Cargo.toml"))
	c.sha, c.hashErr = kani.SourceHash(c.abs)
	sort.Slice(c.files, func(i, j int) bool { return c.files[i].abs < c.files[j].abs })
	for i := range c.files {
		data, err := os.ReadFile(c.files[i].abs)
		if err != nil {
			continue
		}
		c.files[i].facts, _ = codemap.KaniFactsOf(data)
	}
	return c
}

// relToModel is a path relative to the model root, with slashes.
// TRLC-LINKS: REQ-EMG-255
func (inf *verificationInference) relToModel(abs string) string {
	rel, err := filepath.Rel(inf.baseDir, abs)
	if err != nil {
		return filepath.ToSlash(abs)
	}
	return filepath.ToSlash(rel)
}

// evaluate gives each harness of a crate its result.
// TRLC-LINKS: REQ-EMG-253, REQ-EMG-255
func (r *proofRun) evaluate(c *proofCrate) {
	for _, f := range c.files {
		module := kani.FileModule(c.abs, f.abs)
		for _, h := range f.facts.Harnesses {
			p := &ProofHarness{
				Harness: kani.HarnessPath(module, h.Module, h.Name), Path: f.source.rel, Line: h.Line, Kind: h.Kind,
				Crate: c.name, CrateDir: c.rel, Requirements: harnessRequirements(f.source.proofs, h.Line), facts: h,
			}
			r.judge(p, c, kani.HarnessPath(module, h.Module, ""))
			r.harnesses = append(r.harnesses, p)
		}
	}
}

// harnessRequirements are the requirements the symbol of the harness at line links.
// TRLC-LINKS: REQ-EMG-253
func harnessRequirements(symbols []codemap.Symbol, line int) []string {
	for _, s := range symbols {
		if s.Line == line {
			return textutil.UniqueSorted(s.Implements)
		}
	}
	return nil
}

// judge sets the result of a harness from its row: unrecorded without a row
// (or a readable record), stale when the crate's hash is not the recorded
// one, failed by the verdict, vacuous when a successful run proves nothing,
// else pass. Only pass is evidence that the requirement is proved.
// TRLC-LINKS: REQ-EMG-255, REQ-EMG-257
func (r *proofRun) judge(p *ProofHarness, c *proofCrate, module string) {
	if r.recordErr != nil {
		p.Result, p.Reason = ProofUnrecorded, recordProblem(r.recordErr)
		return
	}
	row, ok := r.record.Find(c.rel, strings.TrimSuffix(module, "::"), p.facts.Name)
	if !ok {
		p.Result, p.Reason = ProofUnrecorded, "no row for it in "+kani.ResultsPath
		return
	}
	p.row = &row
	p.Verdict, p.Checks, p.FailedChecks, p.UnreachableChecks = row.Verdict, row.Checks, row.FailedChecks, row.UnreachableChecks
	p.Covers, p.Unwind, p.SourceSha256 = &row.Covers, row.Unwind, row.SourceSha256
	switch {
	case c.hashErr != nil:
		p.Result, p.Reason = ProofStale, "the crate sources cannot be hashed: "+c.hashErr.Error()
	case row.SourceSha256 != c.sha:
		p.Result, p.Reason = ProofStale, fmt.Sprintf("the sources of crate %s changed since the run was recorded (recorded sha256 %s, now %s)", c.label(), shortSha(row.SourceSha256), shortSha(c.sha))
	default:
		p.Result, p.Reason = p.currentResult(row)
	}
}

// currentResult is the result of a harness from its current row: failed by
// the verdict, vacuous when a successful run proves nothing (the harness
// states no property, or the run has vacuous checks), else pass.
// TRLC-LINKS: REQ-EMG-255, REQ-EMG-257
func (p *ProofHarness) currentResult(row kani.Row) (result, reason string) {
	switch {
	case row.Verdict != kani.VerdictSuccessful:
		return ProofFailed, ""
	case len(row.VacuousChecks) > 0:
		return ProofVacuous, "its recorded run is vacuous: " + strings.Join(row.VacuousChecks, ", ") + " are unreachable or unsatisfiable"
	case p.statesNothing():
		return ProofVacuous, "it has no assertion and no cover, so its run states no property"
	}
	return ProofPass, ""
}

// recordProblem says why the run record gives no result.
// TRLC-LINKS: REQ-EMG-255
func recordProblem(err error) string {
	if errors.Is(err, kani.ErrNoResults) {
		return kani.ResultsPath + " does not exist"
	}
	return kani.ResultsPath + " cannot be read: " + err.Error()
}

// shortSha is the first 12 characters of a hash, or "(none)".
// TRLC-LINKS: REQ-EMG-255
func shortSha(sha string) string {
	if len(sha) > 12 {
		return sha[:12]
	}
	return textutil.NonEmpty(sha, "(none)")
}

// addChecks adds one proof check per Rust file whose harnesses link
// requirements: a requirement's result there is failed when a linking
// harness failed, else pass when one passed, else not-run.
// TRLC-LINKS: REQ-EMG-253, REQ-EMG-255
func (r *proofRun) addChecks() {
	byFile := map[string][]ProofHarness{}
	var files []string
	for _, p := range r.harnesses {
		if len(p.Requirements) == 0 {
			continue
		}
		if byFile[p.Path] == nil {
			files = append(files, p.Path)
		}
		byFile[p.Path] = append(byFile[p.Path], *p)
	}
	for _, rel := range files {
		r.inf.addProofCheck(rel, byFile[rel])
	}
}

// addProofCheck adds the proof check of one file.
// TRLC-LINKS: REQ-EMG-253, REQ-EMG-255
func (inf *verificationInference) addProofCheck(rel string, proofs []ProofHarness) {
	results := map[string]string{}
	var reqs []string
	for _, p := range proofs {
		for _, req := range p.Requirements {
			reqs = append(reqs, req)
			results[req] = strongerProofStatus(results[req], p.Result)
		}
	}
	reqs = uniqueStrings(reqs)
	id := proofCheckID(rel)
	check := &VerificationCheck{
		ID: id, Name: verificationNameFromPath(rel) + " Proofs", Kind: ProofCheckKind, Method: "analysis", Status: "not-run",
		Description:  "Kani proof harnesses (analysis); a harness counts as proved only while its recorded run in " + kani.ResultsPath + " is successful and of the current crate sources.",
		Verifies:     reqs,
		CodeElements: verificationCodeElementsForPath(rel, inf.codeBySource), DerivedOwners: ownersForRequirements(inf.reqOwners, reqs),
		Evidence: []string{rel}, Proofs: proofs,
	}
	for _, req := range reqs {
		check.Results = append(check.Results, VerificationResult{Requirement: req, Status: results[req], Evidence: kani.ResultsPath})
	}
	inf.checkByID[id] = check
}

// strongerProofStatus is the check status of a requirement given one more
// harness result: fail over pass over not-run.
// TRLC-LINKS: REQ-EMG-253, REQ-EMG-255
func strongerProofStatus(current, result string) string {
	next := "not-run"
	switch result {
	case ProofFailed:
		next = "fail"
	case ProofPass:
		next = "pass"
	}
	rank := map[string]int{"": 0, "not-run": 1, "pass": 2, "fail": 3}
	if rank[next] > rank[current] {
		return next
	}
	return current
}

// proofCheckID is the ID of the proof check of a file.
// TRLC-LINKS: REQ-EMG-253
func proofCheckID(rel string) string {
	return strings.Replace(verificationIDFromPath(rel), "VER-INF-"+strings.ToUpper(SanitizeNode(verificationKindFromPath(rel)))+"-", "VER-INF-PROOF-", 1)
}
