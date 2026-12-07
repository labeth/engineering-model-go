// ENGMODEL-OWNER-UNIT: FU-QUINT-EXPORTER
package check

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const kindsFixtureDir = "../testdata/kinds"

// newKindsEnv is newEnv on a copy of the requirement kinds fixture.
func newKindsEnv(t *testing.T) env {
	t.Helper()
	e := newEnv(t)
	root := filepath.Join(e.dir, "kinds-root")
	copyTree(t, kindsFixtureDir, root)
	e.manifest = filepath.Join(root, "engmod.yml")
	e.outDir = filepath.Join(root, "generated", "quint")
	generateInto(t, e.manifest, e.outDir)
	return e
}

// temporal returns the result of the temporal property name of a module.
func temporal(t *testing.T, m ModuleResult, name string) InvariantResult {
	t.Helper()
	for _, r := range m.Temporal {
		if r.Name == name {
			return r
		}
	}
	t.Fatalf("no temporal property %s in %+v", name, m.Temporal)
	return InvariantResult{}
}

// In run mode a liveness property is not checked and says so; it is neither
// a pass nor evidence, and it does not fail the check.
//
// TRLC-LINKS: REQ-EMG-287
func TestLivenessIsNotCheckedInRunMode(t *testing.T) {
	e := newKindsEnv(t)
	report := mustCheck(t, e.opts())
	if report.Failed() {
		t.Fatalf("report %+v", report.Modules)
	}
	requireNotCheckedInRun(t, temporal(t, report.Modules[0], "live_req_fw_003"))
	for _, call := range e.calls(t, "run") {
		requireNone(t, call, "live_req_fw_003")
	}
	evidence := evidenceOf(t, e)
	requireNone(t, evidence, `"requirement": "REQ-FW-003"`)
	requireAll(t, readFile(t, report.ResultsPath), `"status": "not-checked"`, `"message": "not checked in run mode"`, `"kind": "liveness"`)
}

// requireNotCheckedInRun checks that a temporal property is not checked and
// says so in run mode only.
func requireNotCheckedInRun(t *testing.T, live InvariantResult) {
	t.Helper()
	if live.Status != "not-checked" || live.Verify != nil {
		t.Fatalf("liveness in run mode %+v", live)
	}
	if live.Run == nil || live.Run.Status+": "+live.Run.Message != "not-checked: not checked in run mode" {
		t.Fatalf("run step %+v", live.Run)
	}
}

// tlcCalls are the logged quint verify calls on the TLC backend.
func tlcCalls(t *testing.T, e env) []string {
	t.Helper()
	var tlc []string
	for _, call := range e.calls(t, "verify") {
		if strings.Contains(call, "backend=tlc") {
			tlc = append(tlc, call)
		}
	}
	return tlc
}

// Verify mode checks a liveness property with quint verify on the TLC
// backend, which handles fairness, and records it as verify evidence.
//
// TRLC-LINKS: REQ-EMG-287
func TestLivenessIsVerifiedWithTLC(t *testing.T) {
	e := newKindsEnv(t)
	home := provision(t, e)
	fakeJava(t, e, java21)
	opts := e.opts()
	opts.Mode, opts.QuintHome = ModeVerify, home
	report := mustCheck(t, opts)
	if report.Failed() {
		t.Fatalf("report %+v", report.Modules)
	}
	tlc := tlcCalls(t, e)
	if len(tlc) != 1 || !strings.Contains(tlc[0], "temporal=live_req_fw_003") || !strings.Contains(tlc[0], "QUINT_HOME="+home) {
		t.Fatalf("want one TLC verify of live_req_fw_003, got %v", tlc)
	}
	if live := temporal(t, report.Modules[0], "live_req_fw_003"); live.Status != StatusPass || live.Run != nil {
		t.Fatalf("liveness %+v", live)
	}
	requireAll(t, evidenceOf(t, e), `"requirement": "REQ-FW-003"`, `"invariant": "live_req_fw_003"`, "quint verify, tlc backend of the apalache 0.62.4 distribution, weak fairness of step")
}

// A violated liveness property fails the check with the transitions of the
// TLC counterexample, read from its text output.
//
// TRLC-LINKS: REQ-EMG-287
func TestLivenessViolationNamesTheTLCCounterexample(t *testing.T) {
	e := newKindsEnv(t)
	home := provision(t, e)
	fakeJava(t, e, java21)
	t.Setenv("FAKE_QUINT_VIOLATE", "live_req_fw_003")
	t.Setenv("FAKE_QUINT_SEQUENCE", "TR-FW-001 TR-FW-006")
	opts := e.opts()
	opts.Mode, opts.QuintHome = ModeBoth, home
	report := mustCheck(t, opts)
	live := temporal(t, report.Modules[0], "live_req_fw_003")
	if !report.Failed() || live.Status != StatusViolated || strings.Join(live.Verify.Counterexample, ">") != "TR-FW-001>TR-FW-006" {
		t.Fatalf("liveness %+v verify %+v", live, live.Verify)
	}
	if live.Run == nil || live.Run.Status != "not-checked" {
		t.Errorf("run step %+v", live.Run)
	}
	requireAll(t, evidenceOf(t, e), `"requirement": "REQ-FW-003"`, `"status": "fail"`, "TR-FW-001 -> TR-FW-006")
}

// The deadline check of a bounded-response requirement runs like an
// invariant and is evidence for its requirement.
//
// TRLC-LINKS: REQ-EMG-286
func TestDeadlineCheckRunsAsAnInvariant(t *testing.T) {
	e := newKindsEnv(t)
	t.Setenv("FAKE_QUINT_VIOLATE", "deadline_req_fw_002")
	report := mustCheck(t, e.opts())
	dl := invariant(t, report.Modules[0], "deadline_req_fw_002")
	if !report.Failed() || dl.Status != StatusViolated || dl.Kind != "deadline" {
		t.Fatalf("deadline %+v", dl)
	}
	runs := strings.Join(e.calls(t, "run"), "\n")
	requireAll(t, runs, "inv=deadline_req_fw_002")
	requireAll(t, evidenceOf(t, e), `"requirement": "REQ-FW-002"`, `"invariant": "deadline_req_fw_002"`, `"status": "fail"`)
}

// The relational requirement is in the report of the check, which says it
// has no Quint output.
//
// TRLC-LINKS: REQ-EMG-290
func TestCheckReportsTheRelationalRequirement(t *testing.T) {
	e := newKindsEnv(t)
	report := mustCheck(t, e.opts())
	for _, c := range report.Requirements {
		if c.Requirement == "REQ-FW-006" && strings.HasPrefix(c.Note, "relational: no Quint output") {
			return
		}
	}
	t.Fatalf("no relational entry in %+v", report.Requirements)
}

// addDropLoop gives the kinds fixture a transition that drops the block
// being processed, so blocks can arrive and be dropped forever without a
// delivery: the deadline and the liveness property both fail. (A self-loop
// that changes no variable would not do: under fairness it is a stuttering
// step.) It regenerates the module.
func addDropLoop(t *testing.T, e env) {
	t.Helper()
	behavior := filepath.Join(filepath.Dir(e.manifest), "model", "behavior.yml")
	text := readFile(t, behavior)
	retry := "    - id: TR-FW-006\n      from: STATE-FW-PROCESSING\n      to: STATE-FW-IDLE\n    invariants:\n"
	broken := strings.Replace(text, "    invariants:\n", retry, 1)
	if broken == text {
		t.Fatal("fixture invariants not found")
	}
	writeFile(t, behavior, broken)
	generateInto(t, e.manifest, e.outDir)
}

// realKindsEnv copies the kinds fixture for the real quint, Apalache and
// TLC; it skips unless they are provisioned.
func realKindsEnv(t *testing.T) (env, string) {
	t.Helper()
	e, home := realVerifyEnv(t)
	root := filepath.Join(e.dir, "kinds-root")
	copyTree(t, kindsFixtureDir, root)
	e.manifest = filepath.Join(root, "engmod.yml")
	e.outDir = filepath.Join(root, "generated", "quint")
	generateInto(t, e.manifest, e.outDir)
	return e, home
}

// The real Quint passes the kinds fixture in both modes: the scoped and
// quantified invariants and the deadline in run and verify, the liveness
// property with TLC.
//
// TRLC-LINKS: REQ-EMG-285, REQ-EMG-286, REQ-EMG-287, REQ-EMG-288, REQ-EMG-289
func TestRealQuintChecksTheKindsFixture(t *testing.T) {
	e, home := realKindsEnv(t)
	report := mustCheck(t, CheckOptions{ModelPath: e.manifest, QuintPath: e.quint, QuintHome: home, Mode: ModeBoth, MaxSamples: 1000})
	if report.Failed() {
		t.Fatalf("the kinds fixture must pass: %+v", report.Modules)
	}
	m := report.Modules[0]
	for _, inv := range m.Invariants {
		if inv.Run.Status != StatusPass || inv.Verify.Status != StatusPass {
			t.Errorf("%s run %+v verify %+v", inv.ID, inv.Run, inv.Verify)
		}
	}
	if live := temporal(t, m, "live_req_fw_003"); live.Status != StatusPass {
		t.Errorf("liveness %+v verify %+v", live, live.Verify)
	}
}

// requireMissedDeadline checks the verify counterexample of the deadline of
// the drop loop: the trigger, the drop and two more steps, as the third tick
// after the trigger is one past the bound of 2.
func requireMissedDeadline(t *testing.T, dl InvariantResult) {
	t.Helper()
	if dl.Status != StatusViolated || dl.Verify == nil {
		t.Fatalf("deadline %+v", dl)
	}
	if ce := dl.Verify.Counterexample; len(ce) != 4 || ce[0] != "TR-FW-001" || ce[1] != "TR-FW-006" {
		t.Fatalf("deadline counterexample %v", ce)
	}
}

// With a drop loop the real Quint finds the missed deadline and the real
// TLC the response that never comes, both with their transitions.
//
// TRLC-LINKS: REQ-EMG-286, REQ-EMG-287
func TestRealQuintFindsAMissedDeadlineAndAMissingResponse(t *testing.T) {
	e, home := realKindsEnv(t)
	addDropLoop(t, e)
	report := mustCheck(t, CheckOptions{ModelPath: e.manifest, QuintPath: e.quint, QuintHome: home, Mode: ModeBoth, MaxSamples: 1000})
	m := report.Modules[0]
	requireMissedDeadline(t, invariant(t, m, "deadline_req_fw_002"))
	live := temporal(t, m, "live_req_fw_003")
	if live.Status != StatusViolated || !strings.Contains(strings.Join(live.Verify.Counterexample, " "), "TR-FW-006") {
		t.Fatalf("liveness %+v verify %+v", live, live.Verify)
	}
	if inv := invariant(t, m, "INV-FW-002"); inv.Status != StatusPass {
		t.Errorf("the scoped invariant must still pass: %+v", inv)
	}
	if _, err := os.Stat(report.ResultsPath); err != nil {
		t.Error(err)
	}
}
