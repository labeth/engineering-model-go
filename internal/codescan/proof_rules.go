// ENGMODEL-OWNER-UNIT: FU-CODEMAP-INFERENCE
package codescan

// The rules on Kani proofs (ADR-EMG-252). Each is deterministic: it reads the
// syntax tree of the crate (codemap.KaniFactsOf) and the run record, never
// runs Kani. All are in rollout at warn in v0.14 (validate.RuleRollouts).
//
//   - verification.proof_unrecorded, proof_stale, proof_failed: the run record
//     of a harness is missing, of other crate sources, or failed. A proof is
//     evidence only as a current passing run.
//   - verification.proof_vacuous: a #[kani::proof] harness with no assertion
//     and no cover, or whose recorded run has an unsatisfiable cover or an
//     unreachable assertion or cover of its own: a proof that proves nothing.
//   - verification.proof_unbounded: a harness that runs a loop (its own, or of
//     a crate function it reaches by name) without #[kani::unwind(N)] or a
//     recorded unwind bound: the proof's bound is left to chance.
//   - verification.proof_stub_unreasoned: a #[kani::stub] without a comment
//     saying why the replacement is sound: an unsound stub proves the harness
//     for code that never runs.
//   - verification.proof_unsafe_unproved: an unsafe fn of a crate that has
//     harnesses, which no harness reaches and no proof_for_contract names:
//     the code Kani is most useful for is left out.
//   - verification.proof_contract_unchecked: a function with Kani contracts
//     that no proof_for_contract harness checks: the contract is only an
//     assumption for every proof that relies on it.
//   - verification.proof_missing: a requirement with analysis among its
//     verificationMethods, realized in Rust (a unit it applies to owns Rust
//     code, or Rust production code links it), that no harness links and no
//     machine invariant lists.

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"github.com/labeth/engineering-model-go/internal/codemap"
	"github.com/labeth/engineering-model-go/internal/kani"
	"github.com/labeth/engineering-model-go/internal/model"
	"github.com/labeth/engineering-model-go/internal/validate"
)

// proofWarning is a warning of a proof rule.
// TRLC-LINKS: REQ-EMG-255
func proofWarning(code, path, message string) validate.Diagnostic {
	return validate.Diagnostic{Code: code, Severity: validate.SeverityWarning, Path: path, Message: message}
}

// at is the path:line of a harness.
// TRLC-LINKS: REQ-EMG-255
func (p *ProofHarness) at() string { return fmt.Sprintf("%s:%d", p.Path, p.Line) }

// diagnostics are the record and quality findings of the harnesses and of the
// crates that hold them.
// TRLC-LINKS: REQ-EMG-255, REQ-EMG-257, REQ-EMG-258, REQ-EMG-259, REQ-EMG-260
func (r *proofRun) diagnostics() []validate.Diagnostic {
	var diags []validate.Diagnostic
	for _, c := range r.crates {
		diags = append(diags, r.crateFindings(c)...)
	}
	return diags
}

// crateFindings are the findings of the harnesses of one crate and of the
// code they leave unchecked.
// TRLC-LINKS: REQ-EMG-255, REQ-EMG-257, REQ-EMG-258, REQ-EMG-259, REQ-EMG-260
func (r *proofRun) crateFindings(c *proofCrate) []validate.Diagnostic {
	calls := c.callGraph()
	var diags []validate.Diagnostic
	for _, p := range r.harnessesOf(c) {
		diags = append(diags, recordFindings(p)...)
		diags = append(diags, vacuityFindings(p)...)
		diags = append(diags, boundFindings(p, calls)...)
		diags = append(diags, stubFindings(p)...)
	}
	proven := r.provenNames(c, calls)
	for _, f := range c.files {
		diags = append(diags, proven.findings(c, f)...)
	}
	return diags
}

// harnessesOf are the harnesses of one crate.
// TRLC-LINKS: REQ-EMG-255
func (r *proofRun) harnessesOf(c *proofCrate) []*ProofHarness {
	var out []*ProofHarness
	for _, p := range r.harnesses {
		if p.CrateDir == c.rel {
			out = append(out, p)
		}
	}
	return out
}

// recordFindings reports a harness whose run is unrecorded, stale or failed.
// TRLC-LINKS: REQ-EMG-255
func recordFindings(p *ProofHarness) []validate.Diagnostic {
	switch p.Result {
	case ProofUnrecorded:
		return []validate.Diagnostic{proofWarning("verification.proof_unrecorded", p.at(), fmt.Sprintf(
			"Kani harness %s has no recorded run (%s), so it proves nothing yet; run cargo kani in crate %s and record the output with engkani record --model engmod.yml --crate %s --log <output>", p.Harness, p.Reason, p.CrateDir, p.CrateDir))}
	case ProofStale:
		return []validate.Diagnostic{proofWarning("verification.proof_stale", p.at(), fmt.Sprintf(
			"the recorded run of Kani harness %s is stale and counts as no evidence: %s; rerun cargo kani and engkani record", p.Harness, p.Reason))}
	case ProofFailed:
		return []validate.Diagnostic{proofWarning("verification.proof_failed", p.at(), fmt.Sprintf(
			"Kani harness %s failed in its recorded run (verdict %s, %d of %d checks failed%s); fix the code or the harness and record a passing run", p.Harness, p.Verdict, p.FailedChecks, p.Checks, failureList(p.row)))}
	}
	return nil
}

// failureList names the failed checks of a row.
// TRLC-LINKS: REQ-EMG-255
func failureList(row *kani.Row) string {
	if row == nil || len(row.Failures) == 0 {
		return ""
	}
	return ": " + strings.Join(row.Failures, "; ")
}

// vacuityFindings reports a vacuous harness: a #[kani::proof] without any
// assertion or cover (a proof_for_contract checks the contract instead), or a
// current recorded run with vacuous checks.
// TRLC-LINKS: REQ-EMG-257
func vacuityFindings(p *ProofHarness) []validate.Diagnostic {
	var diags []validate.Diagnostic
	if p.statesNothing() {
		diags = append(diags, proofWarning("verification.proof_vacuous", p.at(), fmt.Sprintf(
			"Kani harness %s has no assert!, assert_eq!, kani::assert or kani::cover!: nothing states the property it proves or shows that the code under proof is reached; assert the property, or add kani::cover! for each path the inputs must reach", p.Harness)))
	}
	if checks := p.vacuousChecks(); len(checks) > 0 {
		diags = append(diags, proofWarning("verification.proof_vacuous", p.at(), fmt.Sprintf(
			"the recorded run of Kani harness %s is vacuous: %s are unreachable or unsatisfiable, so its assumptions exclude the inputs they should cover; relax the kani::assume calls or the input bounds until every assertion is reached and every cover is satisfied", p.Harness, strings.Join(checks, ", "))))
	}
	return diags
}

// statesNothing reports a #[kani::proof] harness without an assertion or a cover.
// TRLC-LINKS: REQ-EMG-257
func (p *ProofHarness) statesNothing() bool {
	return p.Kind == codemap.KaniProof && !p.facts.Asserts && !p.facts.Covers
}

// vacuousChecks are the vacuous checks of a current recorded run.
// TRLC-LINKS: REQ-EMG-257
func (p *ProofHarness) vacuousChecks() []string {
	if p.row == nil || p.Result == ProofStale {
		return nil
	}
	return p.row.VacuousChecks
}

// boundFindings reports a harness that runs a loop with no stated bound.
// TRLC-LINKS: REQ-EMG-258
func boundFindings(p *ProofHarness, calls callGraph) []validate.Diagnostic {
	if p.bounded() {
		return nil
	}
	where := ""
	if p.facts.Loops {
		where = "in its own body"
	} else if fn := calls.firstLooping(p.facts.Calls); fn != "" {
		where = "in " + fn + ", which it calls"
	}
	if where == "" {
		return nil
	}
	return []validate.Diagnostic{proofWarning("verification.proof_unbounded", p.at(), fmt.Sprintf(
		"Kani harness %s runs a loop %s without a stated bound: add #[kani::unwind(N)] with N one more than the most iterations its inputs allow, or record the run with engkani record --default-unwind N", p.Harness, where))}
}

// bounded reports a harness with #[kani::unwind] or a recorded unwind bound.
// TRLC-LINKS: REQ-EMG-258
func (p *ProofHarness) bounded() bool {
	return p.facts.Unwind > 0 || p.row != nil && p.row.Unwind > 0
}

// stubFindings reports each stub of a harness that gives no reason.
// TRLC-LINKS: REQ-EMG-259
func stubFindings(p *ProofHarness) []validate.Diagnostic {
	var diags []validate.Diagnostic
	for _, s := range p.facts.Stubs {
		if s.Reason != "" {
			continue
		}
		diags = append(diags, proofWarning("verification.proof_stub_unreasoned", fmt.Sprintf("%s:%d", p.Path, s.Line), fmt.Sprintf(
			"#[kani::stub(%s)] of Kani harness %s gives no reason: say in a comment on the attribute line or the line above why the replacement covers every behaviour of the original, because an unsound stub proves the harness for code that never runs", s.Args, p.Harness)))
	}
	return diags
}

// provenSet is what the harnesses of a crate check, by function name: the
// functions they reach through calls and those a proof_for_contract names.
type provenSet struct {
	reached, contracted map[string]bool
}

// provenNames is the proven set of a crate.
// TRLC-LINKS: REQ-EMG-260
func (r *proofRun) provenNames(c *proofCrate, calls callGraph) provenSet {
	set := provenSet{reached: map[string]bool{}, contracted: map[string]bool{}}
	for _, p := range r.harnessesOf(c) {
		for name := range calls.reach(p.facts.Calls) {
			set.reached[name] = true
		}
		if target := p.facts.ContractTarget; target != "" {
			set.contracted[target[strings.LastIndex(target, ":")+1:]] = true
		}
	}
	return set
}

// findings reports the production unsafe functions of a file that no harness
// reaches or names, and the functions whose contracts no proof_for_contract
// harness checks.
// TRLC-LINKS: REQ-EMG-260
func (set provenSet) findings(c *proofCrate, f crateFile) []validate.Diagnostic {
	var diags []validate.Diagnostic
	for _, fn := range f.facts.Functions {
		if fn.TestOnly {
			continue
		}
		at := fmt.Sprintf("%s:%d", f.source.rel, fn.Line)
		if set.unsafeUnproved(fn) {
			diags = append(diags, proofWarning("verification.proof_unsafe_unproved", at, fmt.Sprintf(
				"unsafe fn %s of crate %s, which has Kani harnesses, is reached by no harness and named by no #[kani::proof_for_contract]: write a harness that calls it with kani::any() inputs under its safety preconditions (kani::assume) so the proof checks its memory safety", fn.Name, c.label())))
		}
		if len(fn.Contracts) > 0 && !set.contracted[fn.Name] {
			diags = append(diags, proofWarning("verification.proof_contract_unchecked", at, fmt.Sprintf(
				"function %s has Kani contracts (%s) that no #[kani::proof_for_contract(%s)] harness checks: an unchecked contract is only an assumption for every proof that relies on it; add the harness", fn.Name, strings.Join(fn.Contracts, ", "), fn.Name)))
		}
	}
	return diags
}

// unsafeUnproved reports an unsafe function that no harness reaches or names.
// TRLC-LINKS: REQ-EMG-260
func (set provenSet) unsafeUnproved(fn codemap.KaniFunction) bool {
	return fn.Unsafe && !set.reached[fn.Name] && !set.contracted[fn.Name]
}

// label names a crate by its package name, else its directory.
// TRLC-LINKS: REQ-EMG-260
func (c *proofCrate) label() string {
	if c.name != "" {
		return c.name
	}
	return c.rel
}

// callGraph maps a function name of a crate to what its bodies hold: whether
// one loops and the names they call.
type callGraph map[string]*callNode

// callNode is the union of the functions of one name.
type callNode struct {
	loops bool
	calls []string
}

// callGraph indexes the non-harness functions of a crate by name.
// TRLC-LINKS: REQ-EMG-258, REQ-EMG-260
func (c *proofCrate) callGraph() callGraph {
	g := callGraph{}
	for _, f := range c.files {
		for _, fn := range f.facts.Functions {
			g.add(fn)
		}
	}
	return g
}

// add merges one function into the node of its name.
// TRLC-LINKS: REQ-EMG-258, REQ-EMG-260
func (g callGraph) add(fn codemap.KaniFunction) {
	n := g[fn.Name]
	if n == nil {
		n = &callNode{}
		g[fn.Name] = n
	}
	n.loops = n.loops || fn.Loops
	n.calls = append(n.calls, fn.Calls...)
}

// reach is every function of the crate reached from the names, transitively.
// TRLC-LINKS: REQ-EMG-258, REQ-EMG-260
func (g callGraph) reach(names []string) map[string]bool {
	seen := map[string]bool{}
	queue := slices.Clone(names)
	for len(queue) > 0 {
		name := queue[0]
		queue = queue[1:]
		if seen[name] || g[name] == nil {
			continue
		}
		seen[name] = true
		queue = append(queue, g[name].calls...)
	}
	return seen
}

// firstLooping is the first function, in name order, reached from the names
// whose body loops; "" when none does.
// TRLC-LINKS: REQ-EMG-258
func (g callGraph) firstLooping(names []string) string {
	var looping []string
	for name := range g.reach(names) {
		if g[name].loops {
			looping = append(looping, name)
		}
	}
	slices.Sort(looping)
	if len(looping) == 0 {
		return ""
	}
	return looping[0]
}

// missingProofs reports verification.proof_missing at each requirement with
// analysis among its verificationMethods that is realized in Rust, is linked
// by no harness and is listed by no machine invariant (Quint evidence).
// Retired and rejected requirements are left out.
// TRLC-LINKS: REQ-EMG-256
// ENGMODEL-LINKS: FU-CODEMAP-INFERENCE
func (r *proofRun) missingProofs() []validate.Diagnostic {
	covered := r.proofLinked()
	addTrimmed(covered, invariantRequirements(r.scan)...)
	rust := rustRealized(r.scan.InferredCode)
	var diags []validate.Diagnostic
	for i, req := range r.scan.Requirements.Requirements {
		id := strings.TrimSpace(req.ID)
		if !needsProof(req, covered) || !rust.realizes(id, req.AppliesTo) {
			continue
		}
		diags = append(diags, proofWarning("verification.proof_missing", fmt.Sprintf("requirements[%d]", i), fmt.Sprintf(
			"requirement %s is verified by analysis and realized in Rust, and no Kani harness links it; write a #[kani::proof] harness for the property with // TRLC-LINKS: %s directly above it, or state another verification method", id, id)))
	}
	return diags
}

// needsProof reports a requirement with analysis that is neither retired nor
// rejected and that no harness or invariant covers.
// TRLC-LINKS: REQ-EMG-256
func needsProof(req model.Requirement, covered map[string]bool) bool {
	if !slices.Contains(req.VerificationMethods, "analysis") || retiredOrRejected(req.Status) {
		return false
	}
	return !covered[strings.TrimSpace(req.ID)]
}

// addTrimmed adds the trimmed values to a set.
// TRLC-LINKS: REQ-EMG-256
func addTrimmed(set map[string]bool, values ...string) {
	for _, v := range values {
		set[strings.TrimSpace(v)] = true
	}
}

// proofLinked is the requirements a harness symbol links, in any scanned file.
// TRLC-LINKS: REQ-EMG-256
func (r *proofRun) proofLinked() map[string]bool {
	out := map[string]bool{}
	for _, src := range r.inf.rust {
		for _, s := range src.proofs {
			addTrimmed(out, s.Implements...)
		}
	}
	return out
}

// invariantRequirements are the requirements the machine invariants list.
// TRLC-LINKS: REQ-EMG-256
func invariantRequirements(scan VerificationScan) []string {
	var out []string
	for _, m := range scan.Bundle.Architecture.AuthoredArchitecture.Machines {
		for _, inv := range m.Invariants {
			out = append(out, inv.Requirements...)
		}
	}
	return out
}

// retiredOrRejected reports a requirement status that needs no verification.
// TRLC-LINKS: REQ-EMG-256
func retiredOrRejected(status string) bool {
	status = strings.ToLower(strings.TrimSpace(status))
	return status == "retired" || status == "rejected"
}

// rustCode is the units that own Rust production code and the requirements
// Rust production code links.
type rustCode struct {
	units, requirements map[string]bool
}

// rustRealized indexes the Rust production code items.
// TRLC-LINKS: REQ-EMG-256
func rustRealized(items []CodeItem) rustCode {
	out := rustCode{units: map[string]bool{}, requirements: map[string]bool{}}
	for _, it := range items {
		path, _ := SplitSourceLine(it.Source)
		if !strings.EqualFold(filepath.Ext(path), ".rs") || IsVerificationCodeItem(it) {
			continue
		}
		out.units[strings.TrimSpace(it.Owner)] = true
		addTrimmed(out.requirements, it.Implements...)
	}
	return out
}

// realizes reports whether Rust production code links the requirement or a
// unit it applies to owns Rust production code.
// TRLC-LINKS: REQ-EMG-256
func (c rustCode) realizes(id string, appliesTo []string) bool {
	if c.requirements[id] {
		return true
	}
	return slices.ContainsFunc(appliesTo, func(unit string) bool { return c.units[strings.TrimSpace(unit)] })
}
